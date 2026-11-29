package http

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
)

// Recover stops a panic in a handler from killing the request with no answer.
// It logs the panic with its stack (once, through the error mapper) and sends the
// client a normal 500 error body. Without it, the connection is just dropped.
func Recover(rs *Responder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				value := recover()
				if value == nil {
					return
				}

				// http.ErrAbortHandler is how a handler says "drop this connection on purpose".
				// Pass it on instead of answering.
				if err, ok := value.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(value)
				}

				rs.Error(w, r, fmt.Errorf("panic: %v\n%s", value, debug.Stack()))
			}()

			next.ServeHTTP(w, r)
		})
	}
}
