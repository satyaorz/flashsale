// Package sale defines a one-unit-per-buyer flash sale and its accounting rules.
package sale

import (
	"errors"
	"regexp"
)

type Strategy string

const (
	ForUpdate  Strategy = "for_update"
	Optimistic Strategy = "optimistic"
	Atomic     Strategy = "atomic"
	MaxStock            = 100_000
)

func Strategies() []Strategy { return []Strategy{ForUpdate, Optimistic, Atomic} }

var (
	ErrInvalid   = errors.New("invalid sale or buyer")
	ErrExists    = errors.New("sale already exists")
	ErrMissing   = errors.New("sale not found")
	ErrNoReceipt = errors.New("receipt not found")

	identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)
)

func ValidID(id string) bool { return identifier.MatchString(id) }

type Sale struct {
	ID        string   `json:"id"`
	Strategy  Strategy `json:"strategy"`
	Stock     int      `json:"stock"`
	Remaining int      `json:"remaining"`
	Version   int      `json:"version"`
}

func New(id string, strategy Strategy, stock int) (Sale, error) {
	s := Sale{ID: id, Strategy: strategy, Stock: stock, Remaining: stock}
	if !s.Valid() {
		return Sale{}, ErrInvalid
	}
	return s, nil
}

func (s Sale) Valid() bool {
	return ValidID(s.ID) && (s.Strategy == ForUpdate || s.Strategy == Optimistic || s.Strategy == Atomic) &&
		s.Stock >= 1 && s.Stock <= MaxStock && s.Remaining >= 0 && s.Remaining <= s.Stock &&
		s.Version == s.Stock-s.Remaining
}

type Outcome string

const (
	Reserved Outcome = "reserved"
	Replayed Outcome = "replayed"
	SoldOut  Outcome = "sold_out"
)

// Result reports the outcome of one request, including any failed version comparisons.
type Result struct {
	Outcome   Outcome `json:"outcome"`
	Ticket    int     `json:"ticket,omitempty"`
	Conflicts int     `json:"version_conflicts"`
}

type Receipt struct {
	Buyer  string `json:"buyer"`
	Ticket int    `json:"ticket"`
}
