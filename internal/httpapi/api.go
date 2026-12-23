// Package httpapi exposes the same reservation path to real clients and the load driver.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/satyaorz/flashsale/internal/inventory"
	"github.com/satyaorz/flashsale/internal/sale"
)

type API struct {
	svc      inventory.Service
	log      *slog.Logger
	mux      *http.ServeMux
	counters counters
}

func New(svc inventory.Service, logger *slog.Logger) *API {
	a := &API{svc: svc, log: logger, mux: http.NewServeMux()}
	a.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, map[string]string{"status": "up"})
	})
	a.mux.HandleFunc("GET /readyz", a.ready)
	a.mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, a.Metrics())
	})
	a.mux.HandleFunc("POST /v1/sales", a.create)
	a.mux.HandleFunc("GET /v1/sales/{id}", a.get)
	a.mux.HandleFunc("GET /v1/sales/{id}/audit", a.audit)
	a.mux.HandleFunc("PUT /v1/sales/{id}/reservations/{buyer}", a.reserve)
	a.mux.HandleFunc("GET /v1/sales/{id}/reservations/{buyer}", a.receipt)
	return a
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	w.Header().Set("Cache-Control", "no-store")
	a.mux.ServeHTTP(w, r.WithContext(ctx))
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	_, err := a.svc.Store.DB.Exec(ctx, "SELECT 1 FROM flashsale.sales, flashsale.receipts LIMIT 0")
	status := http.StatusOK
	if err != nil {
		status = http.StatusServiceUnavailable
	}
	respond(w, status, map[string]bool{"postgres": err == nil, "redis": a.svc.Cache.Ping(ctx) == nil})
}

type CreateRequest struct {
	ID       string        `json:"id"`
	Strategy sale.Strategy `json:"strategy"`
	Stock    int           `json:"stock"`
}

func (a *API) create(w http.ResponseWriter, r *http.Request) {
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		respond(w, http.StatusUnsupportedMediaType, Problem{"expected_json"})
		return
	}
	var req CreateRequest
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&req) != nil || d.Decode(&struct{}{}) != io.EOF {
		respond(w, http.StatusBadRequest, Problem{"invalid_json"})
		return
	}
	item, err := a.svc.Create(r.Context(), req.ID, req.Strategy, req.Stock)
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Location", "/v1/sales/"+item.ID)
	respond(w, http.StatusCreated, item)
}

func (a *API) get(w http.ResponseWriter, r *http.Request) {
	item, hit, err := a.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	source := "postgres"
	if hit {
		source = "redis"
	}
	w.Header().Set("X-Inventory-Source", source)
	respond(w, http.StatusOK, item)
}

func (a *API) audit(w http.ResponseWriter, r *http.Request) {
	audit, err := a.svc.Audit(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	respond(w, http.StatusOK, audit)
}

func (a *API) reserve(w http.ResponseWriter, r *http.Request) {
	a.counters.enter()
	defer a.counters.active.Add(-1)
	if r.ContentLength != 0 {
		a.counters.failed.Add(1)
		respond(w, http.StatusBadRequest, Problem{"unexpected_body"})
		return
	}
	result, err := a.svc.Reserve(r.Context(), r.PathValue("id"), r.PathValue("buyer"))
	a.counters.conflicts.Add(int64(result.Conflicts))
	if err != nil {
		a.reservationError(w, err)
		return
	}
	switch result.Outcome {
	case sale.Reserved:
		a.counters.reserved.Add(1)
		respond(w, http.StatusCreated, result)
	case sale.Replayed:
		a.counters.replayed.Add(1)
		respond(w, http.StatusOK, result)
	case sale.SoldOut:
		a.counters.soldOut.Add(1)
		respond(w, http.StatusConflict, result)
	default:
		a.counters.failed.Add(1)
		a.fail(w, errors.New("invalid reservation outcome"))
	}
}

type Problem struct {
	Error string `json:"error"`
}

func (a *API) reservationError(w http.ResponseWriter, err error) {
	a.counters.failed.Add(1)
	if isDeadlock(err) {
		a.counters.deadlocks.Add(1)
	}
	a.fail(w, err)
}

func isDeadlock(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40P01"
}

func (a *API) fail(w http.ResponseWriter, err error) {
	status, code := http.StatusInternalServerError, "internal"
	switch {
	case errors.Is(err, sale.ErrInvalid):
		status, code = http.StatusBadRequest, "invalid_input"
	case errors.Is(err, sale.ErrNoReceipt):
		status, code = http.StatusNotFound, "receipt_not_found"
	case errors.Is(err, sale.ErrMissing):
		status, code = http.StatusNotFound, "sale_not_found"
	case errors.Is(err, sale.ErrExists):
		status, code = http.StatusConflict, "sale_exists"
	case isDeadlock(err):
		status, code = http.StatusServiceUnavailable, "deadlock"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		status, code = http.StatusGatewayTimeout, "timeout"
	}
	if status >= 500 {
		a.log.Error("request failed", "code", code, "err", err)
	}
	respond(w, status, Problem{code})
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (a *API) receipt(w http.ResponseWriter, r *http.Request) {
	ticket, err := a.svc.Store.Receipt(r.Context(), r.PathValue("id"), r.PathValue("buyer"))
	if err != nil {
		a.fail(w, err)
		return
	}
	respond(w, http.StatusOK, ticket)
}
