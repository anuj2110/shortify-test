package metrics

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"strings"

	"github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

// histograms, counters and other metrics that the application exposes.
var (
	// httpRequestDuration measures the time taken to process a request. Labels
	// allow aggregation by HTTP method, endpoint path and response status code.
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status_code"},
	)

	// httpRequestsTotal is a simple counter of requests that have been handled.
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests received",
		},
		[]string{"method", "endpoint", "status_code"},
	)

	// cache hits/misses should be incremented by the cache layer or service
	// logic so we can observe the effectiveness of the in‑memory (redis) cache.
	cacheHits = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "cache_hits_total",
		Help: "Total number of cache hits",
	})
	cacheMisses = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "cache_misses_total",
		Help: "Total number of cache misses",
	})

	// domain‑specific counters for URL operations
	shortURLCreated = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "short_url_created_total",
		Help: "Total number of short URLs created",
	})
	redirectsTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "redirects_total",
		Help: "Total number of redirects served",
	})

	// database and repository metrics
	dbQueryDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Duration of database queries in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"query"},
	)
	dbQueryErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_query_errors_total",
			Help: "Total number of database query errors",
		},
		[]string{"query", "error_type"},
	)

	// cache operation latency (get/set) so we can observe slow Redis calls
	cacheOpDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cache_operation_duration_seconds",
			Help:    "Duration of cache operations in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)

func NewPrometheusMetrics() *prometheus.Registry {
	reg := prometheus.NewRegistry()
	// register all our custom metrics along with standard collectors
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		httpRequestDuration,
		httpRequestsTotal,
		cacheHits,
		cacheMisses,
		shortURLCreated,
		redirectsTotal,
		dbQueryDuration,
		dbQueryErrorsTotal,
		cacheOpDuration,
	)
	return reg
}

// --- convenience helpers --------------------------------------------------

// ObserveHTTPRequest records the duration and increments the total counter for
// an HTTP request. Call this from middleware or handlers once the status code
// has been determined.
func ObserveHTTPRequest(method, endpoint, statusCode string, seconds float64) {
	httpRequestDuration.WithLabelValues(method, endpoint, statusCode).Observe(seconds)
	httpRequestsTotal.WithLabelValues(method, endpoint, statusCode).Inc()
}

// Cache metrics
func IncCacheHit() {
	cacheHits.Inc()
}

func IncCacheMiss() {
	cacheMisses.Inc()
}

// observe cache operation latency (get/set)
func ObserveCacheOp(operation string, seconds float64) {
	cacheOpDuration.WithLabelValues(operation).Observe(seconds)
}

// Domain specific metrics
func IncShortURLCreated() {
	shortURLCreated.Inc()
}

func IncRedirect() {
	redirectsTotal.Inc()
}

// database metrics helpers
func ObserveDBQuery(queryName string, seconds float64) {
	dbQueryDuration.WithLabelValues(queryName).Observe(seconds)
}

func ObserveDBQueryError(queryName string, err error) {
	dbQueryErrorsTotal.WithLabelValues(queryName, classifyDBError(err)).Inc()
}

func classifyDBError(err error) string {
	switch {
	case err == nil:
		return "unknown"
	case errors.Is(err, sql.ErrNoRows):
		return "not_found"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch string(pqErr.Code) {
		case "42501":
			return "permission"
		case "28P01":
			return "auth"
		case "53300":
			return "too_many_connections"
		case "57P03":
			return "unavailable"
		}

		switch pqErr.Code.Class().Name() {
		case "connection_exception":
			return "connection"
		case "integrity_constraint_violation":
			return "constraint"
		case "invalid_authorization_specification":
			return "auth"
		case "insufficient_resources":
			return "resource_exhausted"
		case "operator_intervention":
			return "canceled"
		}
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return "timeout"
		}
		return "connection"
	}

	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "too many connections"), strings.Contains(msg, "too many clients"):
		return "too_many_connections"
	case strings.Contains(msg, "permission denied"):
		return "permission"
	case strings.Contains(msg, "password authentication failed"), strings.Contains(msg, "authentication failed"):
		return "auth"
	case strings.Contains(msg, "connection refused"), strings.Contains(msg, "broken pipe"), strings.Contains(msg, "connection reset"):
		return "connection"
	case strings.Contains(msg, "timeout"):
		return "timeout"
	}

	return "other"
}
