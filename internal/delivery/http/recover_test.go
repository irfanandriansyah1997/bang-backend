package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecover_PanicBecomes500WithTheErrorShape(t *testing.T) {
	rs, logs := newTestResponder()
	handler := Recover(rs)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("index out of range")
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, get("/"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}

	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error.Code != "internal_error" {
		t.Errorf("body = %s, want the internal_error shape (err: %v)", rec.Body.String(), err)
	}

	if strings.Contains(rec.Body.String(), "index out of range") {
		t.Errorf("response leaks the panic message: %s", rec.Body.String())
	}

	// The panic and its stack go to the log, once.
	if got := strings.Count(logs.String(), "request failed"); got != 1 || !strings.Contains(logs.String(), "index out of range") {
		t.Errorf("want one log line with the panic, got %d: %s", got, logs.String())
	}
}

func TestRecover_NoPanicLeavesTheResponseAlone(t *testing.T) {
	rs, logs := newTestResponder()
	handler := Recover(rs)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, get("/"))

	if rec.Code != http.StatusTeapot || logs.Len() != 0 {
		t.Errorf("status = %d, log = %q, want 418 and no log", rec.Code, logs.String())
	}
}

func TestRecover_LetsErrAbortHandlerThrough(t *testing.T) {
	rs, _ := newTestResponder()
	handler := Recover(rs)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	defer func() {
		got := recover()

		if err, ok := got.(error); !ok || !errors.Is(err, http.ErrAbortHandler) {
			t.Errorf("recovered %v, want http.ErrAbortHandler to pass through", got)
		}
	}()

	handler.ServeHTTP(httptest.NewRecorder(), get("/"))
}
