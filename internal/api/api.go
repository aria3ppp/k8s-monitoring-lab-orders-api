package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"lab.local/orders-api/internal/metrics"
	"lab.local/orders-api/internal/store"
)

type Store interface {
	Ping(context.Context) error
	CreateV1(context.Context, string, int64, string) (store.Order, error)
	CreateV2(context.Context, string, int64, string) (store.Order, error)
	ListV1(context.Context, string, int) ([]store.Order, error)
	ListV2(context.Context, string, int) ([]store.Order, error)
}

type Deps struct {
	Store   Store
	Metrics *metrics.Metrics
	Ready   *Readiness
	Version string
	Commit  string
	Logger  *slog.Logger
}

type Readiness struct {
	ready atomic.Bool
}

func NewReadiness() *Readiness {
	r := &Readiness{}
	r.ready.Store(true)
	return r
}

func (r *Readiness) Set(v bool)  { r.ready.Store(v) }
func (r *Readiness) Ready() bool { return r.ready.Load() }

type ctxKey int

const ctxKeyRequestID ctxKey = iota

func requestID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKeyRequestID).(string)
	return id
}

func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", d.health)
	mux.HandleFunc("GET /readyz", d.readyz)

	mux.Handle("POST /api/v1/orders", d.instrument("v1", "/api/v1/orders", http.HandlerFunc(d.v1Create)))
	mux.Handle("GET /api/v1/orders", d.instrument("v1", "/api/v1/orders", http.HandlerFunc(d.v1List)))

	// v2 routes only exist in 2.x+ images. A v1.x image serves only /api/v1.
	if v2Enabled(d.Version) {
		mux.Handle("POST /api/v2/orders", d.instrument("v2", "/api/v2/orders", http.HandlerFunc(d.v2Create)))
		mux.Handle("GET /api/v2/orders", d.instrument("v2", "/api/v2/orders", http.HandlerFunc(d.v2List)))
	}

	return d.withRequestID(mux)
}

func v2Enabled(version string) bool {
	major, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	n, err := strconv.Atoi(major)
	return err == nil && n >= 2
}

func (d Deps) withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyRequestID, id)))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (d Deps) instrument(apiVersion, route string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		elapsed := time.Since(start)

		if d.Metrics != nil {
			d.Metrics.Observe(apiVersion, r.Method, route, rec.status, elapsed)
		}
		if d.Logger != nil {
			d.Logger.Info("request",
				"method", r.Method,
				"route", route,
				"status", rec.status,
				"duration_ms", elapsed.Milliseconds(),
				"request_id", requestID(r.Context()),
				"api_version", apiVersion,
			)
		}
	})
}

func (d Deps) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d Deps) readyz(w http.ResponseWriter, r *http.Request) {
	if d.Ready != nil && !d.Ready.Ready() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "shutting_down"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := d.Store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "database_unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(dst)
}

func parseLimit(r *http.Request) int {
	const def, max = 50, 200
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}
