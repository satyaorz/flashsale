package sale

import (
	"errors"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	for _, strategy := range Strategies() {
		s, err := New("one_SKU-1", strategy, MaxStock)
		if err != nil || !s.Valid() || s.Remaining != MaxStock || s.Version != 0 {
			t.Fatal(s, err)
		}
	}
	for _, id := range []string{"", "-a", "a/b", "id\n", "id:buyer", strings.Repeat("a", 65)} {
		if ValidID(id) {
			t.Errorf("accepted %q", id)
		}
	}
	for _, s := range []Sale{{ID: "a", Strategy: Atomic}, {ID: "a", Strategy: Atomic, Stock: MaxStock + 1}, {ID: "a", Strategy: "unknown", Stock: 1}} {
		if _, err := New(s.ID, s.Strategy, s.Stock); !errors.Is(err, ErrInvalid) {
			t.Errorf("accepted %+v", s)
		}
	}
}

func TestLedgerAudit(t *testing.T) {
	original, _ := New("sale", Atomic, 3)
	if a := (Ledger{Sale: original}).Audit(); !a.OK {
		t.Fatal(a)
	}
	s := original
	s.Remaining, s.Version = 1, 2
	valid := []Receipt{{"b", 2}, {"a", 1}}
	if a := (Ledger{s, valid}).Audit(); !a.OK || a.Issued != 2 || a.Oversold != 0 {
		t.Fatal(a)
	}
	for name, receipts := range map[string][]Receipt{
		"missing":  valid[:1],
		"buyer":    {{"a", 1}, {"a", 2}},
		"ticket":   {{"b", 1}, {"a", 1}},
		"gap":      {{"b", 3}, {"a", 1}},
		"invalid":  {{"", 1}, {"b", 2}},
		"oversell": {{"a", 1}, {"b", 2}, {"c", 3}, {"d", 4}},
	} {
		t.Run(name, func(t *testing.T) {
			a := (Ledger{s, receipts}).Audit()
			if a.OK || len(a.Violations) == 0 || (name == "oversell" && a.Oversold != 1) {
				t.Fatal(a)
			}
		})
	}
	s.Version = 3
	if (Ledger{s, valid}).Audit().OK {
		t.Fatal("accepted inconsistent version")
	}
}
