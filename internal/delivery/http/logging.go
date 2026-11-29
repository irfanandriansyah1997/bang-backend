package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/irfanandriansyah1997/bang-backend/internal/infrastructure/logger"
)

type statusRecorder struct {
	http.ResponseWriter

	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the real writer underneath (for Flush and similar).
func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

// RequestLog writes one log line per request, after it is done: method, path, route,
// status, and how long it took. The request id and the client come from the context.
//
// It must sit right around the router and pass the SAME *http.Request on: the router
// fills in r.Pattern (the route, like "GET /api/v1/things/{id}") on the request it
// receives, and this middleware reads it back after the handler is done.
func RequestLog(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK} // 200 unless the handler says otherwise

			next.ServeHTTP(rec, r)

			log.Info(r.Context(), "http request",
				logger.SDC{
					"method": r.Method,
					"path":   r.URL.Path,
					"route":  routeOf(r),
					"status": strconv.Itoa(rec.status),
				},
				logger.Payload{"duration_ms": time.Since(start).Milliseconds()},
			)
		})
	}
}

// routeOf returns the route without the method: "GET /things/{id}" becomes "/things/{id}".
// Many different paths share one route, which is what you want to group by in Kibana.
func routeOf(r *http.Request) string {
	if r.Pattern == "" {
		return "unmatched" // no route matched: a 404 or 405 made by the router
	}

	if _, route, found := strings.Cut(r.Pattern, " "); found {
		return route
	}

	return r.Pattern
}
