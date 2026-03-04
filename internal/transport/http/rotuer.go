package transport_http

import (
	"net/http"
	"shortify/internal/app"
	"shortify/internal/infra/logger"
	"shortify/internal/metrics"
	"shortify/internal/transport/http/handlers"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func SetupHandlers(dependencies *app.Dependencies) *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		logger.Logger.Info("/health route invoked")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	r.Use(prometheusMiddleware)
	r.Handle("/metrics", promhttp.HandlerFor(dependencies.PrometheusRegistry, promhttp.HandlerOpts{}))
	r.Handle("/{shortcode}", handlers.GetOriginalURLHandler(dependencies.URLService)).Methods(http.MethodGet)

	//* Add handlers here
	handlers.SetupURLHandlers(r, dependencies.URLService)
	return r
}

type instrumentedResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *instrumentedResponseWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func prometheusMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &instrumentedResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(rw, r)

		endpoint := r.URL.Path
		if route := mux.CurrentRoute(r); route != nil {
			if template, err := route.GetPathTemplate(); err == nil {
				endpoint = template
			}
		}

		if endpoint == "/metrics" {
			return
		}

		metrics.ObserveHTTPRequest(r.Method, endpoint, strconv.Itoa(rw.statusCode), time.Since(start).Seconds())
	})
}
