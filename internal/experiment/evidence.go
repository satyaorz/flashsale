// Package experiment records synchronized HTTP bursts and checks their raw
// evidence independently of the live services. All durations are nanoseconds.
package experiment

import (
	"fmt"
	"time"

	"github.com/satyaorz/flashsale/internal/httpapi"
	"github.com/satyaorz/flashsale/internal/sale"
)

const Format = "flashsale/v1"

type Plan struct {
	Buyers  int `json:"buyers"`
	Stock   int `json:"stock"`
	Pool    int `json:"pool"`
	Rounds  int `json:"rounds"`
	Warmups int `json:"warmups"`
}

func (p Plan) Validate() error {
	switch {
	case p.Buyers < 1 || p.Buyers > 5000:
		return fmt.Errorf("buyers must be in [1, 5000]")
	case p.Stock < 1 || p.Stock > sale.MaxStock:
		return fmt.Errorf("stock must be in [1, %d]", sale.MaxStock)
	case p.Pool < 1 || p.Pool > 1000:
		return fmt.Errorf("pool must be in [1, 1000]")
	case p.Rounds < 1 || p.Rounds > 100 || p.Warmups < 0 || p.Warmups > 10:
		return fmt.Errorf("rounds must be in [1, 100] and warmups in [0, 10]")
	case p.Buyers*3*(p.Rounds+p.Warmups) > 500_000:
		return fmt.Errorf("plan exceeds 500000 total requests")
	}
	return nil
}

type Slot struct {
	Round    int           `json:"round"` // warm-ups have round numbers <= 0
	Strategy sale.Strategy `json:"strategy"`
}

// Each block of six rounds covers all permutations. Each strategy appears in
// each position twice. Warm-ups never change the order of the measured rounds.
func (p Plan) Schedule() []Slot {
	orders := [...][3]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}}
	strategies := sale.Strategies()
	var slots []Slot
	for round := 1 - p.Warmups; round <= p.Rounds; round++ {
		index := (round - 1 + 2*len(orders)) % len(orders)
		for _, i := range orders[index] {
			slots = append(slots, Slot{round, strategies[i]})
		}
	}
	return slots
}

type Environment struct {
	Go             string `json:"go"`
	Platform       string `json:"platform"`
	CPUs           int    `json:"logical_cpus"`
	Procs          int    `json:"gomaxprocs"`
	PostgreSQL     string `json:"postgresql"`
	MaxConnections int    `json:"max_connections"`
	SyncCommit     string `json:"synchronous_commit"`
	Fsync          string `json:"fsync"`
	Redis          string `json:"redis"`
}

type Run struct {
	Format      string      `json:"format"`
	ID          string      `json:"id"`
	Started     time.Time   `json:"started_at"`
	Plan        Plan        `json:"plan"`
	Environment Environment `json:"environment"`
	Trials      []Trial     `json:"trials"`
}

type Trial struct {
	Slot
	Started   time.Time       `json:"started_at"`
	ElapsedNS int64           `json:"elapsed_ns"`
	Samples   []Sample        `json:"samples"`
	Metrics   httpapi.Metrics `json:"server"`
	Database  Database        `json:"database"`
	Ledger    sale.Ledger     `json:"ledger"`
}

// Database counts pool activity in the timed window. Deadlocks are cumulative
// pg_stat_database readings around the burst, independent of SQLSTATE counts.
type Database struct {
	Acquires        int64 `json:"acquires"`
	Waits           int64 `json:"pool_waits"`
	WaitNS          int64 `json:"pool_wait_ns"`
	DeadlocksBefore int64 `json:"deadlocks_before"`
	DeadlocksAfter  int64 `json:"deadlocks_after"`
}

type Sample struct {
	Buyer      string `json:"buyer"`
	DispatchNS int64  `json:"dispatch_ns"`
	LatencyNS  int64  `json:"latency_ns"`
	Status     int    `json:"status"`
	sale.Result
	Error string `json:"error,omitempty"`
}

func buyerID(i int) string            { return fmt.Sprintf("b%04d", i+1) }
func saleID(run string, i int) string { return fmt.Sprintf("%s-%03d", run, i+1) }
