// Package interrupted checks the preserved negative control and its later replay.
package interrupted

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/satyaorz/flashsale/internal/artifact"
	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/sale"
)

func TestInterruptedBurstAndRecovery(t *testing.T) {
	const raw = "interrupted.json.gz"
	if _, err := artifact.Load(raw); err == nil {
		t.Fatal("interrupted run qualified for a performance report")
	}
	f, err := os.Open(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	var run experiment.Run
	if err := json.NewDecoder(z).Decode(&run); err != nil {
		t.Fatal(err)
	}
	if len(run.Trials) != 33 || run.Check() == nil {
		t.Fatal("expected 33 recorded bursts and an incomplete run")
	}
	last := run.Trials[len(run.Trials)-1]
	if last.Round != 10 || last.Strategy != sale.ForUpdate || !last.Ledger.Audit().OK || last.Ledger.Sale.Remaining != 2 {
		t.Fatal(last.Ledger.Audit())
	}
	responses := map[string]int{}
	codes := map[int]int{}
	for _, s := range last.Samples {
		responses[s.Buyer] = s.Status
		codes[s.Status]++
	}
	if len(responses) != 500 || codes[201] != 48 || codes[504] != 452 {
		t.Fatal(codes)
	}
	for _, r := range last.Ledger.Receipts {
		if responses[r.Buyer] != 201 {
			t.Fatalf("initial ticket for %s did not match HTTP 201", r.Buyer)
		}
	}

	var result struct {
		Ledger   sale.Ledger `json:"ledger"`
		Before   sale.Audit  `json:"before"`
		After    sale.Audit  `json:"after"`
		Buyer    string      `json:"buyer"`
		Status   int         `json:"status"`
		Response sale.Result `json:"response"`
	}
	data, err := os.ReadFile("recovery.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	audit := result.Ledger.Audit()
	if !audit.OK || audit.Sale.ID != last.Ledger.Sale.ID || audit.Issued != 49 ||
		!reflect.DeepEqual(result.Before, audit) || !reflect.DeepEqual(result.After, audit) {
		t.Fatal("replay changed inventory")
	}
	if !slices.Equal(result.Ledger.Receipts[:48], last.Ledger.Receipts) {
		t.Fatal("original receipts changed")
	}
	late := result.Ledger.Receipts[48]
	if late.Buyer != result.Buyer || late.Ticket != 49 || responses[late.Buyer] != 504 || result.Status != 200 ||
		result.Response.Outcome != sale.Replayed || result.Response.Ticket != late.Ticket {
		t.Fatal("late ticket did not match the replay")
	}
}
