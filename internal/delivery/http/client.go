package http

import (
	"net/http"

	"github.com/irfanandriansyah1997/bang-backend/internal/infrastructure/logger"
)

const headerClient = "X-Client"

// Client reads X-Client ("web" or "android" or "ios") and adds it to the searchable log fields
// of this request, so in Kibana you can filter every line by client.
// Any other value, or none, becomes "unknown".
func Client(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client := r.Header.Get(headerClient)
		if client != "web" && client != "android" && client != "ios" {
			client = "unknown"
		}

		ctx := logger.WithSDC(r.Context(), logger.SDC{"client": client})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
