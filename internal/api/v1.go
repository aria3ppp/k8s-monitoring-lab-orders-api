package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"lab.local/orders-api/internal/store"
)

type createV1Request struct {
	CustomerName string `json:"customer_name"`
	AmountCents  int64  `json:"amount_cents"`
	Currency     string `json:"currency"`
}

type orderV1 struct {
	ID           string    `json:"id"`
	CustomerName string    `json:"customer_name"`
	AmountCents  int64     `json:"amount_cents"`
	Currency     string    `json:"currency"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type listV1Response struct {
	Orders []orderV1 `json:"orders"`
}

func (d Deps) v1Create(w http.ResponseWriter, r *http.Request) {
	d.setV1Deprecation(w)

	var req createV1Request
	if err := decodeJSON(w, r, &req); err != nil {
		d.v1Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	customer, amount, currency, err := normalizeV1(req)
	if err != nil {
		d.v1Error(w, http.StatusBadRequest, err.Error())
		return
	}

	o, err := d.Store.CreateV1(r.Context(), customer, amount, currency)
	if err != nil {
		d.logError(r, "create order v1", err)
		d.v1Error(w, http.StatusInternalServerError, "could not create order")
		return
	}

	if d.Metrics != nil {
		d.Metrics.OrderCreated("v1")
	}
	writeJSON(w, http.StatusCreated, toV1(o))
}

func (d Deps) v1List(w http.ResponseWriter, r *http.Request) {
	d.setV1Deprecation(w)

	orders, err := d.Store.ListV1(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")), parseLimit(r))
	if err != nil {
		d.logError(r, "list orders v1", err)
		d.v1Error(w, http.StatusInternalServerError, "could not list orders")
		return
	}

	out := make([]orderV1, 0, len(orders))
	for _, o := range orders {
		out = append(out, toV1(o))
	}
	writeJSON(w, http.StatusOK, listV1Response{Orders: out})
}

func normalizeV1(req createV1Request) (string, int64, string, error) {
	name := strings.TrimSpace(req.CustomerName)
	if name == "" {
		return "", 0, "", errors.New("customer_name is required")
	}
	if req.AmountCents <= 0 {
		return "", 0, "", errors.New("amount_cents must be greater than zero")
	}
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "USD"
	}
	if len(currency) != 3 {
		return "", 0, "", errors.New("currency must be a three-letter code")
	}
	return name, req.AmountCents, currency, nil
}

func toV1(o store.Order) orderV1 {
	return orderV1{
		ID:           o.ID.String(),
		CustomerName: o.CustomerName,
		AmountCents:  o.AmountCents,
		Currency:     o.Currency,
		Status:       o.Status,
		CreatedAt:    o.CreatedAt,
	}
}

func (d Deps) setV1Deprecation(w http.ResponseWriter) {
	if !v2Enabled(d.Version) {
		return
	}
	w.Header().Set("Deprecation", "true")
	w.Header().Set("Sunset", "Wed, 31 Dec 2026 23:59:59 GMT")
	w.Header().Set("Link", `</api/v2/orders>; rel="successor-version"`)
}

func (d Deps) v1Error(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (d Deps) logError(r *http.Request, op string, err error) {
	if d.Logger != nil {
		d.Logger.Error(op, "err", err, "request_id", requestID(r.Context()))
	}
}
