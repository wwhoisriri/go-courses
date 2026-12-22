package http

import (
	"crypto/rand"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/wwhoisriri/go-courses/internal/logging"
	"github.com/wwhoisriri/go-courses/internal/requestid"
)

func (m requestMetrics) metricsMiddleware(route string, handler http.HandlerFunc) http.Handler {
	labels := prometheus.Labels{"route": route}

	timed := promhttp.InstrumentHandlerDuration(
		m.duration.MustCurryWith(labels),
		handler,
	)

	return promhttp.InstrumentHandlerCounter(
		m.requests.MustCurryWith(labels),
		timed,
	)
}

func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := rand.Text()
		ctx := requestid.WithID(r.Context(), id)

		logger := logging.RequestLogger(ctx)
		logger.Info("HTTP request received", "method", r.Method, "path", r.URL.Path)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
