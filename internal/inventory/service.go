package inventory

import (
	"context"

	"github.com/satyaorz/flashsale/internal/postgres"
	"github.com/satyaorz/flashsale/internal/sale"
)

type Service struct {
	Store postgres.Store
	Cache *Cache
}

func (s Service) Create(ctx context.Context, id string, strategy sale.Strategy, stock int) (sale.Sale, error) {
	item, err := s.Store.Create(ctx, id, strategy, stock)
	if err == nil {
		s.Cache.put(ctx, item)
	}
	return item, err
}

// Get returns an eventually consistent stock display and whether Redis served it.
func (s Service) Get(ctx context.Context, id string) (sale.Sale, bool, error) {
	if !sale.ValidID(id) {
		return sale.Sale{}, false, sale.ErrInvalid
	}
	if item, ok := s.Cache.get(ctx, id); ok {
		return item, true, nil
	}
	item, err := s.Store.Get(ctx, id)
	if err == nil {
		s.Cache.put(ctx, item)
	}
	return item, false, err
}

func (s Service) Reserve(ctx context.Context, id, buyer string) (sale.Result, error) {
	result, committed, err := s.Store.Reserve(ctx, id, buyer)
	if err == nil && committed != nil {
		s.Cache.put(ctx, *committed)
	}
	return result, err
}

func (s Service) Audit(ctx context.Context, id string) (sale.Audit, error) {
	l, err := s.Store.Ledger(ctx, id)
	if err != nil {
		return sale.Audit{}, err
	}
	return l.Audit(), nil
}
