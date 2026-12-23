package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/satyaorz/flashsale/internal/artifact"
	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/httpapi"
	"github.com/satyaorz/flashsale/internal/sale"
)

func TestHTTPReservationLifecycle(t *testing.T) {
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 for PostgreSQL and Redis")
	}
	ctx, stop := context.WithTimeout(t.Context(), 30*time.Second)
	defer stop()
	svc, closeService, err := openService(ctx, 12)
	if err != nil {
		t.Fatal(err)
	}
	defer closeService()
	if err := svc.Store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	api := httpapi.New(svc, slog.Default())
	done := make(chan error, 1)
	go func() { done <- listen(ctx, ln, api) }()
	defer func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	origin := "http://" + ln.Addr().String()
	call := func(method, path, body string, out any) int {
		req, err := http.NewRequestWithContext(ctx, method, origin+path, strings.NewReader(body))
		if err != nil {
			t.Error(err)
			return 0
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Error(err)
			return 0
		}
		defer func() { _ = resp.Body.Close() }()
		if out != nil {
			if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
				t.Error(err)
			}
		} else {
			_, _ = io.Copy(io.Discard, resp.Body)
		}
		return resp.StatusCode
	}
	var ready map[string]bool
	if call("GET", "/readyz", "", &ready) != 200 || !ready["postgres"] || !ready["redis"] {
		t.Fatal(ready)
	}
	const copies = 30
	for _, strategy := range sale.Strategies() {
		id := fmt.Sprintf("http-%s-%d", strategy, time.Now().UnixNano())
		path := "/v1/sales/" + id
		create := fmt.Sprintf(`{"id":%q,"strategy":%q,"stock":1}`, id, strategy)
		if call("POST", "/v1/sales", create, nil) != 201 || call("POST", "/v1/sales", create, nil) != 409 {
			t.Fatal("create must reject a repeated sale ID")
		}
		if call("GET", path+"/reservations/retry", "", nil) != 404 {
			t.Fatal("receipt visible before first PUT")
		}
		var wg sync.WaitGroup
		var created atomic.Int32
		start := make(chan struct{})
		for range copies {
			wg.Go(func() {
				<-start
				var r sale.Result
				status := call("PUT", path+"/reservations/retry", "", &r)
				if status == 201 && r.Outcome == sale.Reserved {
					created.Add(1)
				} else if status != 200 || r.Outcome != sale.Replayed {
					t.Errorf("%d: %+v", status, r)
				}
				if r.Ticket != 1 {
					t.Errorf("wrong ticket %d", r.Ticket)
				}
			})
		}
		close(start)
		wg.Wait()
		if created.Load() != 1 {
			t.Fatalf("created %d times", created.Load())
		}
		var receipt sale.Receipt
		if call("GET", path+"/reservations/retry", "", &receipt) != 200 || receipt.Buyer != "retry" || receipt.Ticket != 1 {
			t.Fatal(receipt)
		}
		if call("GET", path+"/reservations/other", "", nil) != 404 {
			t.Fatal("unexpected receipt for different buyer")
		}
		var loser sale.Result
		if call("PUT", path+"/reservations/other", "", &loser) != 409 || loser.Outcome != sale.SoldOut {
			t.Fatal(loser)
		}
		var item sale.Sale
		if call("GET", path, "", &item) != 200 || item.Remaining != 0 || item.Version != 1 {
			t.Fatal(item)
		}
		var a sale.Audit
		if call("GET", path+"/audit", "", &a) != 200 || !a.OK || a.Issued != 1 || a.Sale != item {
			t.Fatal(a)
		}
	}
	var m httpapi.Metrics
	if call("GET", "/metrics", "", &m) != 200 || m.Requests != 3*(copies+1) || m.Reserved != 3 ||
		m.Replayed != 3*(copies-1) || m.SoldOut != 3 || m.Failed != 0 || m.Deadlocks != 0 || m.CacheFailures != 0 {
		t.Fatal(m)
	}
}

func TestExperiment(t *testing.T) {
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 for PostgreSQL and Redis")
	}
	ctx := t.Context()
	svc, closeService, err := openService(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	defer closeService()
	if err := svc.Store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for _, p := range []experiment.Plan{
		{Buyers: 64, Stock: 8, Pool: 8, Rounds: 1, Warmups: 1},
		{Buyers: 8, Stock: 24, Pool: 8, Rounds: 1},
	} {
		r, err := experiment.Execute(ctx, p, svc, slog.Default())
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Check(); err != nil {
			t.Fatal(err)
		}
		testReports(t, r)
		for _, strategy := range sale.Strategies() {
			st := experiment.Summarize(r.Trials, strategy)
			if st.Trials != 1 || st.All.N != p.Buyers || st.Winners.N != min(p.Buyers, p.Stock) ||
				st.Losers.N != max(0, p.Buyers-p.Stock) || st.Oversold != 0 {
				t.Fatal(st)
			}
		}
	}
}

func testReports(t *testing.T, r *experiment.Run) {
	t.Helper()
	dir := t.TempDir()
	raw, md, html := filepath.Join(dir, "run.json.gz"), filepath.Join(dir, "run.md"), filepath.Join(dir, "run.html")
	if err := artifact.Save(raw, r); err != nil {
		t.Fatal(err)
	}
	if err := verify(t.Context(), []string{"-in", raw, "-live", "-md", md, "-html", html}); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{md, html} {
		b, err := os.ReadFile(file)
		if err != nil || !strings.Contains(string(b), r.ID) || strings.Contains(string(b), "b0001") || strings.Contains(string(b), "<no value>") {
			t.Fatalf("invalid report %s: %v", file, err)
		}
	}
	old := r.Trials[0].Ledger.Receipts[0]
	r.Trials[0].Ledger.Receipts[0].Buyer = "changed"
	if err := checkLive(t.Context(), []*experiment.Run{r}); err == nil {
		t.Fatal("missed a changed persisted buyer")
	}
	r.Trials[0].Ledger.Receipts[0] = old
	f, err := os.Stat(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(raw, f.Size()-2); err != nil {
		t.Fatal(err)
	}
	if _, err := artifact.Load(raw); err == nil {
		t.Fatal("accepted corrupted gzip trailer")
	}
}
