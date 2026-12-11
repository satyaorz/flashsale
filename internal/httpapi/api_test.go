package httpapi

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/satyaorz/flashsale/internal/inventory"
	"github.com/satyaorz/flashsale/internal/sale"
)

func quietAPI(svc inventory.Service) *API {
	return New(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func request(a *API, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}

func TestRejectBeforeDatabase(t *testing.T) {
	a := quietAPI(inventory.Service{})
	for _, test := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/healthz", "", 200},
		{"GET", "/v1/sales", "", 405},
		{"POST", "/v1/sales", "", 415},
		{"POST", "/v1/sales", `{"id":"a","stock":1,"strategy":"other"}`, 400},
		{"POST", "/v1/sales", `{"unexpected":true}`, 400},
		{"POST", "/v1/sales", `{}{}`, 400},
		{"POST", "/v1/sales", strings.Repeat(" ", 4096) + "{}", 400},
		{"GET", "/v1/sales/bad%2Fid", "", 400},
		{"PUT", "/v1/sales/s/reservations/buyer", "{}", 400},
		{"PUT", "/v1/sales/s/reservations/%20", "", 400},
	} {
		if w := request(a, test.method, test.path, test.body); w.Code != test.status {
			t.Errorf("%s %s: %d, expected %d", test.method, test.path, w.Code, test.status)
		}
	}
}

func TestErrorCodes(t *testing.T) {
	a := quietAPI(inventory.Service{})
	for _, test := range []struct {
		err    error
		status int
		code   string
	}{
		{sale.ErrMissing, 404, "sale_not_found"},
		{sale.ErrExists, 409, "sale_exists"},
		{fmt.Errorf("rollback: %w", &pgconn.PgError{Code: "40P01"}), 503, "deadlock"},
		{&pgconn.PgError{Code: "40001", Message: "secret"}, 500, "internal"},
	} {
		w := httptest.NewRecorder()
		a.fail(w, test.err)
		if w.Code != test.status || !strings.Contains(w.Body.String(), test.code) || strings.Contains(w.Body.String(), "secret") ||
			w.Header().Get("Content-Type") != "application/json" {
			t.Fatal(w)
		}
	}
	if isDeadlock(http.ErrServerClosed) {
		t.Fatal("transport error counted as deadlock")
	}
}
