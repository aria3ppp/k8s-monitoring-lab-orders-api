package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"lab.local/orders-api/internal/store"
)

type createV2Request struct {
	Customer struct {
		Name string `json:"name"`
	} `json:"customer"`
	Amount struct {
		Cents    int64  `json:"cents"`
		Currency string `json:"currency"`
	} `json:"amount"`
}

type customerV2 struct {
	Name string `json:"name"`
}

type amountV2 struct {
	Cents    int64  `json:"cents"`
	Currency string `json:"currency"`
}

type orderV2 struct {
	ID        string     `json:"id"`
	Customer  customerV2 `json:"customer"`
	Amount    amountV2   `json:"amount"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
}

type metaV2 struct {
	APIVersion string `json:"api_version"`
	RequestID  string `json:"request_id"`
}

type envelopeV2 struct {
	Data any    `json:"data"`
	Meta metaV2 `json:"meta"`
}

func (d Deps) v2Create(w http.ResponseWriter, r *http.Request) {
	var req createV2Request
	if err := decodeJSON(w, r, &req); err != nil {
		d.v2Error(w, r, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}

	customer, amount, currency, err := normalizeV2(req)
	if err != nil {
		d.v2Error(w, r, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	o, err := d.Store.CreateV2(r.Context(), customer, amount, currency)
	if err != nil {
		d.logError(r, "create order v2", err)
		d.v2Error(w, r, http.StatusInternalServerError, "internal_error", "could not create order")
		return
	}

	if d.Metrics != nil {
		d.Metrics.OrderCreated("v2")
	}
	writeJSON(w, http.StatusCreated, envelopeV2{
		Data: toV2(o),
		Meta: metaV2{APIVersion: "v2", RequestID: requestID(r.Context())},
	})
}

func (d Deps) v2List(w http.ResponseWriter, r *http.Request) {
	orders, err := d.Store.ListV2(r.Context(), strings.TrimSpace(r.URL.Query().Get("search")), parseLimit(r))
	if err != nil {
		d.logError(r, "list orders v2", err)
		d.v2Error(w, r, http.StatusInternalServerError, "internal_error", "could not list orders")
		return
	}

	out := make([]orderV2, 0, len(orders))
	for _, o := range orders {
		out = append(out, toV2(o))
	}
	writeJSON(w, http.StatusOK, envelopeV2{
		Data: out,
		Meta: metaV2{APIVersion: "v2", RequestID: requestID(r.Context())},
	})
}

func normalizeV2(req createV2Request) (string, int64, string, error) {
	name := strings.TrimSpace(req.Customer.Name)
	if name == "" {
		return "", 0, "", errors.New("customer.name is required")
	}
	if req.Amount.Cents <= 0 {
		return "", 0, "", errors.New("amount.cents must be greater than zero")
	}
	currency := strings.ToUpper(strings.TrimSpace(req.Amount.Currency))
	if currency == "" {
		currency = "USD"
	}
	if len(currency) != 3 {
		return "", 0, "", errors.New("amount.currency must be a three-letter code")
	}
	return name, req.Amount.Cents, currency, nil
}

func toV2(o store.Order) orderV2 {
	return orderV2{
		ID:        o.ID.String(),
		Customer:  customerV2{Name: o.CustomerName},
		Amount:    amountV2{Cents: o.AmountCents, Currency: o.Currency},
		Status:    o.Status,
		CreatedAt: o.CreatedAt,
	}
}

func (d Deps) v2Error(w http.ResponseWriter, r *http.Request, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": msg},
		"meta":  metaV2{APIVersion: "v2", RequestID: requestID(r.Context())},
	})
}
