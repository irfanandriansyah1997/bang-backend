package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/irfanandriansyah1997/bang-backend/internal/infrastructure/logger"
)

// serve runs the request through middleware and returns the id the handler saw in its context.
func serve(t *testing.T, mw func(http.Handler) http.Handler, req *http.Request) (seenID string, rec *httptest.ResponseRecorder) {
	t.Helper()

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = logger.RequestID(r.Context())

		w.WriteHeader(http.StatusNoContent)
	}))

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return seenID, rec
}

func TestRequestID_KeepsTheIDFromTheClient(t *testing.T) {
	req := get("/")
	req.Header.Set("X-Request-ID", "b7f2-web_01")

	seen, rec := serve(t, RequestID, req)

	if seen != "b7f2-web_01" {
		t.Errorf("id in context = %q, want b7f2-web_01", seen)
	}

	if got := rec.Header().Get("X-Request-ID"); got != "b7f2-web_01" {
		t.Errorf("X-Request-ID in response = %q, want b7f2-web_01", got)
	}
}

func TestRequestID_KeepsAnIDOf64Characters(t *testing.T) {
	id := strings.Repeat("a123-uyg", 8)

	req := get("/")
	req.Header.Set("X-Request-ID", id)

	seen, _ := serve(t, RequestID, req)

	if seen != id {
		t.Errorf("id in context = %q, want the 64-character id to be kept", seen)
	}
}

func TestRequestID_CreatesOneWhenMissing(t *testing.T) {
	seen, rec := serve(t, RequestID, get("/"))

	if seen == "" {
		t.Fatal("no id was created")
	}

	parsed, err := uuid.Parse(seen)
	if err != nil {
		t.Fatalf("created id %q is not a UUID: %v", seen, err)
	}

	if parsed.Version() != 7 {
		t.Errorf("version = %d, want 7 (time-ordered)", parsed.Version())
	}

	if got := rec.Header().Get("X-Request-ID"); got != seen {
		t.Errorf("response header = %q, context = %q, want the same", got, seen)
	}

	again, _ := serve(t, RequestID, get("/"))
	if again == seen {
		t.Errorf("two requests got the same id %q", seen)
	}
}

func TestRequestID_ReplacesValuesWeDoNotTrust(t *testing.T) {
	tests := []struct {
		name string
		id   string
	}{
		{name: "too long", id: strings.Repeat("a", 65)},
		{name: "has a space", id: "abc def"},
		{name: "has markup", id: "<script>alert(1)</script>"},
		{name: "has a newline", id: "abc\ndef"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := get("/")
			req.Header["X-Request-Id"] = []string{tt.id} // set directly: Header.Set would not accept a newline

			seen, rec := serve(t, RequestID, req)

			if seen == tt.id || seen == "" {
				t.Errorf("id = %q, want a new one instead of %q", seen, tt.id)
			}

			if got := rec.Header().Get("X-Request-ID"); got != seen {
				t.Errorf("response header = %q, want %q", got, seen)
			}
		})
	}
}

func TestClient_GoesToTheLogLines(t *testing.T) {
	tests := []struct {
		header string
		want   string
	}{
		{header: "web", want: `"sdc":{"client":"web"}`},
		{header: "android", want: `"sdc":{"client":"android"}`},
		{header: "ios", want: `"sdc":{"client":"ios"}`},
		{header: "desktop", want: `"sdc":{"client":"unknown"}`},
		{header: "", want: `"sdc":{"client":"unknown"}`},
	}

	for _, tt := range tests {
		t.Run("X-Client="+tt.header, func(t *testing.T) {
			log, logs := newTestLogger()
			handler := Client(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				log.Info(r.Context(), "inside the handler")
			}))

			req := get("/")
			if tt.header != "" {
				req.Header.Set("X-Client", tt.header)
			}

			handler.ServeHTTP(httptest.NewRecorder(), req)

			if !strings.Contains(logs.String(), tt.want) {
				t.Errorf("log line = %s, want it to contain %s", logs.String(), tt.want)
			}
		})
	}
}

func TestNewRequestID_LaterIdsSortLater(t *testing.T) {
	first := newRequestID()
	time.Sleep(2 * time.Millisecond) // UUID v7 has millisecond precision
	second := newRequestID()

	if first >= second {
		t.Errorf("ids are not time-ordered: %q then %q", first, second)
	}
}
