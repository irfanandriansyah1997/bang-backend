package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestServer wires the middleware in the order the router will use:
// RequestID → Client → RequestLog → Recover → router.
func newTestServer(t *testing.T) (handler http.Handler, readLines func() []map[string]any) {
	t.Helper()

	log, logs := newTestLogger()
	rs := NewResponder(log)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/things/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("GET /api/v1/boom", func(http.ResponseWriter, *http.Request) {
		panic("something broke")
	})

	mux.HandleFunc("GET /api/v1/silent", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("no WriteHeader call: the status is 200"))
	})

	handler = RequestID(Client(RequestLog(log)(Recover(rs)(mux))))

	readLines = func() []map[string]any {
		var out []map[string]any

		for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
			var entry map[string]any
			if err := json.Unmarshal([]byte(line), &entry); err != nil {
				t.Fatalf("log line is not JSON: %v: %s", err, line)
			}

			out = append(out, entry)
		}

		return out
	}

	return handler, readLines
}

func TestRequestLog_OneLinePerRequest(t *testing.T) {
	handler, readLines := newTestServer(t)

	req := get("/api/v1/things/7")
	req.Header.Set("X-Request-ID", "b7f2")
	req.Header.Set("X-Client", "android")
	handler.ServeHTTP(httptest.NewRecorder(), req)

	got := readLines()
	if len(got) != 1 {
		t.Fatalf("got %d log lines, want 1: %v", len(got), got)
	}

	line := got[0]
	sdc, _ := line["sdc"].(map[string]any)

	want := map[string]string{
		"method": "GET",
		"path":   "/api/v1/things/7",
		"route":  "/api/v1/things/{id}",
		"status": "200",
		"client": "android",
	}
	for key, value := range want {
		if sdc[key] != value {
			t.Errorf("sdc.%s = %v, want %s", key, sdc[key], value)
		}
	}

	if line["x_request_id"] != "b7f2" || line["message"] != "http request" {
		t.Errorf("line = %v, want x_request_id b7f2 and message \"http request\"", line)
	}

	payload, _ := line["payload"].(map[string]any)
	if _, ok := payload["duration_ms"]; !ok {
		t.Errorf("payload has no duration_ms: %v", payload)
	}
}

func TestRequestLog_StatusAndRoute(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus string
		wantRoute  string
	}{
		{name: "handler never calls WriteHeader", path: "/api/v1/silent", wantStatus: "200", wantRoute: "/api/v1/silent"},
		{name: "no route matches", path: "/nope", wantStatus: "404", wantRoute: "unmatched"},
		{name: "panic becomes 500", path: "/api/v1/boom", wantStatus: "500", wantRoute: "/api/v1/boom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, readLines := newTestServer(t)

			handler.ServeHTTP(httptest.NewRecorder(), get(tt.path))

			all := readLines()
			last := all[len(all)-1] // the request line is written last
			sdc, _ := last["sdc"].(map[string]any)

			if sdc["status"] != tt.wantStatus || sdc["route"] != tt.wantRoute {
				t.Errorf("status = %v, route = %v, want %s and %s", sdc["status"], sdc["route"], tt.wantStatus, tt.wantRoute)
			}
		})
	}
}
