package http

import (
	"crypto/rand"
	"net/http"

	"github.com/google/uuid"

	"github.com/irfanandriansyah1997/bang-backend/internal/infrastructure/logger"
)

const (
	headerRequestID = "X-Request-ID"
	maxRequestIDLen = 64
)

// RequestID gives every request an id. It reads X-Request-ID from the client
// (the web app and the Android app send one) or makes a new one, puts it in the
// context so every log line of this request carries it, and sends it back in the
// response header so someone reporting a problem can quote it.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(headerRequestID)
		if !validRequestID(id) {
			id = newRequestID()
		}

		w.Header().Set(headerRequestID, id)

		next.ServeHTTP(w, r.WithContext(logger.WithRequestID(r.Context(), id)))
	})
}

// newRequestID returns a UUID version 7: the first 48 bits are the time in milliseconds,
// so ids made later sort later (useful in Kibana), and the rest is random from crypto/rand.
// If that random source ever fails, fall back to rand.Text, which is also cryptographically random.
func newRequestID() string {
	id, err := uuid.NewV7()

	if err != nil {
		return rand.Text()
	}

	return id.String()
}

// validRequestID accepts letters, digits, "-" and "_" up to 64 characters.
// The value comes from outside and ends up in our logs and in a response header,
// so anything else is replaced instead of trusted.
func validRequestID(id string) bool {
	if id == "" || len(id) > maxRequestIDLen {
		return false
	}

	for _, c := range id {
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := (c >= '0' && c <= '9')

		if !isLetter && !isDigit && c != '-' && c != '_' {
			return false
		}
	}

	return true
}
