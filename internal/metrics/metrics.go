package metrics

import (
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

// Prometheus metrics. Keep labels low-cardinality: route templates and api_version, not raw URLs.
type Metrics struct {
	requests      *prometheus.CounterVec
	duration      *prometheus.HistogramVec
	ordersCreated *prometheus.CounterVec
	buildInfo     *prometheus.GaugeVec
	poolGauges    []prometheus.Collector
}

func New(pool *pgxpool.Pool) *Metrics {
	m := &Metrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests handled by the API.",
		}, []string{"method", "route", "status", "api_version"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "route", "api_version"}),
		ordersCreated: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "orders_created_total",
			Help: "Number of orders created, by API version.",
		}, []string{"api_version"}),
		buildInfo: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "build_info",
			Help: "Build information; always 1.",
		}, []string{"version", "commit"}),
	}

	if pool != nil {
		m.poolGauges = append(m.poolGauges,
			prometheus.NewGaugeFunc(prometheus.GaugeOpts{
				Name: "db_pool_open_connections",
				Help: "Total connections currently held by the pool.",
			}, func() float64 { return float64(pool.Stat().TotalConns()) }),
			prometheus.NewGaugeFunc(prometheus.GaugeOpts{
				Name: "db_pool_in_use",
				Help: "Connections currently acquired from the pool.",
			}, func() float64 { return float64(pool.Stat().AcquiredConns()) }),
			prometheus.NewGaugeFunc(prometheus.GaugeOpts{
				Name: "db_pool_max_connections",
				Help: "Maximum connections configured for the pool.",
			}, func() float64 { return float64(pool.Stat().MaxConns()) }),
		)
	}

	return m
}

func (m *Metrics) Collectors() []prometheus.Collector {
	out := []prometheus.Collector{m.requests, m.duration, m.ordersCreated, m.buildInfo}
	return append(out, m.poolGauges...)
}

func (m *Metrics) SetBuildInfo(version, commit string) {
	m.buildInfo.WithLabelValues(version, commit).Set(1)
}

func (m *Metrics) Observe(apiVersion, method, route string, status int, d time.Duration) {
	m.requests.WithLabelValues(method, route, strconv.Itoa(status), apiVersion).Inc()
	m.duration.WithLabelValues(method, route, apiVersion).Observe(d.Seconds())
}

func (m *Metrics) OrderCreated(apiVersion string) {
	m.ordersCreated.WithLabelValues(apiVersion).Inc()
}
