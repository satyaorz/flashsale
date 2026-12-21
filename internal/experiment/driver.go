package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sync"
	"sync/atomic"
	"time"

	"github.com/satyaorz/flashsale/internal/httpapi"
	"github.com/satyaorz/flashsale/internal/sale"
)

// A dedicated HTTP/1.1 transport per buyer prevents two buyers from sharing a
// socket. All connections are established before opening the timing barrier.
type driver struct {
	origin  string
	clients []http.Client
	api     atomic.Pointer[httpapi.API]
	server  *http.Server
}

func newDriver(n int) (*driver, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	d := &driver{origin: "http://" + ln.Addr().String(), clients: make([]http.Client, n)}
	for i := range d.clients {
		d.clients[i] = http.Client{
			Transport:     &http.Transport{MaxConnsPerHost: 1, DisableCompression: true},
			Timeout:       25 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
	}
	d.server = httpapi.Server(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := d.api.Load()
		if a == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		a.ServeHTTP(w, r)
	}))
	go func() { _ = d.server.Serve(ln) }()
	return d, nil
}

func (d *driver) close() {
	for i := range d.clients {
		d.clients[i].CloseIdleConnections()
	}
	_ = d.server.Close()
}

func (d *driver) warm(ctx context.Context, api *httpapi.API) error {
	d.api.Store(api)
	errs := make([]error, len(d.clients))
	var wg sync.WaitGroup
	for i := range d.clients {
		wg.Go(func() {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.origin+"/healthz", nil)
			if err != nil {
				errs[i] = err
				return
			}
			resp, err := d.clients[i].Do(req)
			if err != nil {
				errs[i] = err
				return
			}
			defer func() { _ = resp.Body.Close() }()
			if _, err := io.Copy(io.Discard, resp.Body); err != nil {
				errs[i] = err
				return
			}
			if resp.StatusCode != http.StatusOK {
				errs[i] = fmt.Errorf("preflight returned HTTP %d", resp.StatusCode)
			}
		})
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			return fmt.Errorf("preflight for buyer %d failed (check file descriptor limits): %w", i+1, err)
		}
	}
	return nil
}

func (d *driver) burst(ctx context.Context, id string, t *Trial) error {
	t.Samples = make([]Sample, len(d.clients))
	requests := make([]*http.Request, len(d.clients))
	reused := make([]atomic.Bool, len(d.clients))
	for i := range d.clients {
		s := &t.Samples[i]
		s.Buyer = buyerID(i)
		trace := &httptrace.ClientTrace{GotConn: func(c httptrace.GotConnInfo) { reused[i].Store(c.Reused) }}
		req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPut,
			d.origin+"/v1/sales/"+id+"/reservations/"+s.Buyer, nil)
		if err != nil {
			return err
		}
		requests[i] = req
	}

	var ready, done sync.WaitGroup
	ready.Add(len(d.clients))
	gate := make(chan struct{})
	var start time.Time
	for i := range d.clients {
		done.Go(func() {
			ready.Done()
			<-gate
			s := &t.Samples[i]
			s.DispatchNS = time.Since(start).Nanoseconds()
			send(&d.clients[i], requests[i], s)
			s.LatencyNS = time.Since(start).Nanoseconds()
			if s.Error == "" && !reused[i].Load() {
				s.Error = "cold_connection"
			}
		})
	}
	ready.Wait()
	start = time.Now()
	close(gate)
	done.Wait()
	t.ElapsedNS = time.Since(start).Nanoseconds()
	t.Started = start.UTC()
	return ctx.Err()
}

func send(c *http.Client, req *http.Request, s *Sample) {
	resp, err := c.Do(req)
	if err != nil {
		s.Error = "transport"
		if errors.Is(err, context.DeadlineExceeded) {
			s.Error = "timeout"
		}
		return
	}
	defer func() { _ = resp.Body.Close() }()
	s.Status = resp.StatusCode
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	var body struct {
		sale.Result
		httpapi.Problem
	}
	if err != nil || len(data) > 4096 || json.Unmarshal(data, &body) != nil {
		s.Error = "invalid_response"
		return
	}
	s.Result, s.Error = body.Result, body.Error
}
