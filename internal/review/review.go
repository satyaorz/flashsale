// Package review asks a local model to prioritize a follow-up investigation.
// Inventory verdicts, quantities, and the experiment designs are deterministic.
package review

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/satyaorz/flashsale/internal/artifact"
)

const DefaultModel = "qwen2.5:1.5b"
const endpoint = "http://127.0.0.1:11434/api/chat"

var modelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,127}$`)
var metrics = map[string]string{
	"winner_p99": "p99 for buyers who obtained a ticket",
	"all_p95":    "p95 across all buyers",
	"all_p99":    "p99 across all buyers",
	"mean_wait":  "mean connection pool wait per request",
	"conflicts":  "lost version comparisons per buyer",
}

type topic struct {
	ID    string
	Title string
	Next  string
}

var topics = []topic{
	{"pool", "Connection pool pressure", "Hold the workload fixed and vary only the pool size. Track mean pool wait alongside winner and overall p99."},
	{"conflicts", "Optimistic retry cost", "Run the optimistic strategy at several buyer counts with fixed stock. Count failed version comparisons per buyer and compare winner p99."},
	{"mix", "The mix of winners and rejections", "Change only the stock-to-buyer ratio. Compare the successful and sold-out distributions separately."},
	{"spread", "Run-to-run variation", "Repeat complete six-round blocks on an idle host and compare the range of per-burst p99 values before choosing a strategy."},
	{"scope", "Scope of the deadlock result", "Run the separate two-row deadlock control to check detection. Repeat the sale experiment under mixed reads and writes."},
}

type choice struct {
	Area   string `json:"area"`
	Metric string `json:"metric"`
}

type Review struct {
	Model   string
	At      time.Time
	Title   string
	Metric  string
	Next    string
	Reports []artifact.Report
}

func ReviewLocal(ctx context.Context, model string, reports []artifact.Report) (Review, error) {
	client := &http.Client{
		Timeout:       2 * time.Minute,
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return ask(ctx, client, endpoint, model, reports)
}

func ask(ctx context.Context, client *http.Client, url, model string, reports []artifact.Report) (Review, error) {
	if !modelName.MatchString(model) {
		return Review{}, errors.New("invalid model name")
	}
	if len(reports) < 1 || len(reports) > 2 {
		return Review{}, errors.New("expected one or two verified reports")
	}
	if len(reports) == 2 {
		p, q := reports[0].Plan, reports[1].Plan
		if p.Pool == q.Pool || p.Buyers != q.Buyers || p.Stock != q.Stock || p.Rounds != q.Rounds || p.Warmups != q.Warmups {
			return Review{}, errors.New("compare runs with different pool sizes and otherwise identical plans")
		}
	}
	var keys []string
	for _, t := range topics {
		keys = append(keys, t.ID)
	}
	schema := map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"area", "metric"},
		"properties": map[string]any{
			"area":   map[string]any{"type": "string", "enum": keys},
			"metric": map[string]any{"type": "string", "enum": slices.Sorted(maps.Keys(metrics))},
		},
	}
	const instructions = `You are reviewing verified PostgreSQL flash sale measurements. Choose one investigation priority based on the strongest observed signal. Options: pool (connection queue pressure), conflicts (optimistic retries), mix (winners versus rejections), spread (variation across bursts), scope (deadlock coverage). Select the most informative metric for the next controlled trial: winner_p99, all_p95, all_p99, mean_wait (time to acquire a connection), or conflicts (failed version comparisons per buyer). Prioritize changes that could affect tail latency. Output only the JSON object.`
	body, err := json.Marshal(map[string]any{
		"model": model, "stream": false, "keep_alive": 0, "format": schema,
		"options":  map[string]any{"temperature": 0, "seed": 42, "num_predict": 160},
		"messages": []map[string]string{{"role": "system", "content": instructions}, {"role": "user", "content": facts(reports)}},
	})
	if err != nil {
		return Review{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Review{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return Review{}, fmt.Errorf("contact local Ollama: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Review{}, fmt.Errorf("local Ollama returned HTTP %d, check that %s is installed", resp.StatusCode, model)
	}
	var answer struct {
		Done    bool `json:"done"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&answer); err != nil || !answer.Done {
		return Review{}, errors.New("incomplete model response")
	}
	var selected choice
	dec := json.NewDecoder(strings.NewReader(answer.Message.Content))
	dec.DisallowUnknownFields()
	if dec.Decode(&selected) != nil || dec.Decode(new(any)) != io.EOF || metrics[selected.Metric] == "" {
		return Review{}, errors.New("model returned an invalid review or an unknown metric")
	}
	for _, t := range topics {
		if selected.Area == t.ID {
			return Review{Model: model, At: time.Now().UTC(), Title: t.Title, Metric: metrics[selected.Metric], Next: t.Next, Reports: reports}, nil
		}
	}
	return Review{}, errors.New("model chose an unknown investigation")
}

// Send only validated, numeric aggregates and fixed strategy names. Run IDs,
// per-buyer samples, environment strings and database URLs stay out of the prompt.
func facts(reports []artifact.Report) string {
	var b strings.Builder
	for _, r := range reports {
		fmt.Fprintf(&b, "Pool %d. %d bursts/strategy. %d buyers per burst for %d units. Zero oversells and zero deadlocks. Times in milliseconds.\n", r.Plan.Pool, r.Plan.Rounds, r.Plan.Buyers, r.Plan.Stock)
		for _, s := range r.Series {
			fmt.Fprintf(&b, "%s: p95 %.2f, p99 %.2f, winner p99 %.2f, per-burst p99 range %.2f-%.2f, version conflicts %d, waited for pool %.1f%%, mean wait %.2f.\n", s.Strategy, ms(s.All.P95), ms(s.All.P99), ms(s.Winners.P99), ms(s.MinP99), ms(s.MaxP99), s.Conflicts, s.WaitPercent, s.MeanWaitMS)
		}
	}
	return b.String()
}

func ms(n int64) float64 { return float64(n) / float64(time.Millisecond) }
