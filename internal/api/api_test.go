package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"lab.local/orders-api/internal/metrics"
	"lab.local/orders-api/internal/store"
)

type fakeStore struct {
	orders []store.Order
}

func (f *fakeStore) Ping(context.Context) error { return nil }

func (f *fakeStore) CreateV1(_ context.Context, customer string, amount int64, currency string) (store.Order, error) {
	o := store.Order{
		ID:           uuid.New(),
		CustomerName: customer,
		AmountCents:  amount,
		Currency:     currency,
		Status:       "created",
		CreatedAt:    time.Now().UTC(),
	}
	f.orders = append(f.orders, o)
	return o, nil
}

func (f *fakeStore) CreateV2(_ context.Context, customer string, amount int64, currency string) (store.Order, error) {
	return f.CreateV1(context.Background(), customer, amount, currency)
}

func (f *fakeStore) ListV1(context.Context, string, int) ([]store.Order, error) {
	return f.orders, nil
}

func (f *fakeStore) ListV2(context.Context, string, int) ([]store.Order, error) {
	return f.orders, nil
}

func newTestRouter() http.Handler {
	return newTestRouterVersion("v2.0.0")
}

func newTestRouterVersion(version string) http.Handler {
	return NewRouter(Deps{
		Store:   &fakeStore{},
		Metrics: metrics.New(nil),
		Ready:   NewReadiness(),
		Version: version,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func do(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestV1CreateFlatResponse(t *testing.T) {
	rec := do(t, newTestRouter(), http.MethodPost, "/api/v1/orders",
		`{"customer_name":"Ada","amount_cents":1999}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Deprecation") == "" {
		t.Fatal("v1 response is missing the Deprecation header")
	}

	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got["customer_name"] != "Ada" {
		t.Fatalf("customer_name = %v, want Ada", got["customer_name"])
	}
	if _, nested := got["customer"]; nested {
		t.Fatal("v1 response must stay flat")
	}
}

func TestV1ReleaseHidesV2(t *testing.T) {
	handler := newTestRouterVersion("v1.0.0")

	rec := do(t, handler, http.MethodGet, "/api/v2/orders", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("v1.x image must not expose v2: status = %d, want 404", rec.Code)
	}

	rec = do(t, handler, http.MethodPost, "/api/v1/orders",
		`{"customer_name":"Ada","amount_cents":1999}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Deprecation") != "" {
		t.Fatal("v1.x image must not deprecate v1 before v2 exists")
	}
}

func TestV2CreateNestedEnvelope(t *testing.T) {
	rec := do(t, newTestRouter(), http.MethodPost, "/api/v2/orders",
		`{"customer":{"name":"Ada"},"amount":{"cents":1999,"currency":"USD"}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}

	var got struct {
		Data struct {
			Customer struct {
				Name string `json:"name"`
			} `json:"customer"`
			Amount struct {
				Cents int64 `json:"cents"`
			} `json:"amount"`
		} `json:"data"`
		Meta struct {
			APIVersion string `json:"api_version"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Data.Customer.Name != "Ada" || got.Data.Amount.Cents != 1999 {
		t.Fatalf("unexpected v2 body: %+v", got.Data)
	}
	if got.Meta.APIVersion != "v2" {
		t.Fatalf("api_version = %q, want v2", got.Meta.APIVersion)
	}
}

func TestV1Validation(t *testing.T) {
	rec := do(t, newTestRouter(), http.MethodPost, "/api/v1/orders",
		`{"customer_name":"","amount_cents":1999}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestV1ListEnvelope(t *testing.T) {
	handler := newTestRouter()
	do(t, handler, http.MethodPost, "/api/v1/orders",
		`{"customer_name":"Ada","amount_cents":1999}`)

	rec := do(t, handler, http.MethodGet, "/api/v1/orders?q=Ada", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	var got struct {
		Orders []map[string]any `json:"orders"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Orders) != 1 {
		t.Fatalf("orders length = %d, want 1", len(got.Orders))
	}
}
