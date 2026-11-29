package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/irfanandriansyah1997/bang-backend/internal/domain"
)

func TestCursor_RoundTrip(t *testing.T) {
	createdAt := time.Date(2026, 11, 22, 10, 30, 15, 123456000, time.UTC) // microseconds survive

	got, err := DecodeCursor(EncodeCursor(Cursor{CreatedAt: createdAt, ID: 42}))
	if err != nil {
		t.Fatalf("DecodeCursor() error: %v", err)
	}

	if !got.CreatedAt.Equal(createdAt) || got.ID != 42 {
		t.Errorf("got %+v, want created_at %v and id 42", got, createdAt)
	}
}

func TestCursor_IsOpaque(t *testing.T) {
	text := EncodeCursor(Cursor{CreatedAt: time.Unix(1763807415, 0), ID: 42})

	// Safe to put in a URL without escaping, and nothing a client could read or edit by hand.
	if strings.ContainsAny(text, "+/=|") {
		t.Errorf("cursor %q has characters that need URL escaping", text)
	}
}

func TestDecodeCursor_Invalid(t *testing.T) {
	notBase64 := "!!!"
	noSeparator := base64.RawURLEncoding.EncodeToString([]byte("12345"))
	badTime := base64.RawURLEncoding.EncodeToString([]byte("abc|42"))
	badID := base64.RawURLEncoding.EncodeToString([]byte("1763807415000000|x"))

	for name, text := range map[string]string{
		"not base64":     notBase64,
		"no separator":   noSeparator,
		"time is no int": badTime,
		"id is no int":   badID,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := DecodeCursor(text)

			var validation *domain.ValidationError
			if !errors.As(err, &validation) {
				t.Errorf("error = %v, want a *domain.ValidationError", err)
			}
		})
	}
}

func TestParsePageParams(t *testing.T) {
	valid := EncodeCursor(Cursor{CreatedAt: time.UnixMicro(1763807415000000), ID: 7})

	tests := []struct {
		name      string
		query     string
		wantLimit int
		wantAfter bool
		wantErr   bool
	}{
		{name: "defaults", query: "", wantLimit: 15},
		{name: "custom limit", query: "limit=8", wantLimit: 8},
		{name: "max limit", query: "limit=20", wantLimit: 20},
		{name: "with cursor", query: "limit=10&cursor=" + valid, wantLimit: 10, wantAfter: true},
		{name: "limit too big", query: "limit=21", wantErr: true},
		{name: "limit zero", query: "limit=0", wantErr: true},
		{name: "limit negative", query: "limit=-3", wantErr: true},
		{name: "limit not a number", query: "limit=many", wantErr: true},
		{name: "bad cursor", query: "cursor=%21%21%21", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatalf("test query: %v", err)
			}

			got, err := ParsePageParams(values)

			if tt.wantErr {
				var validation *domain.ValidationError
				if !errors.As(err, &validation) {
					t.Fatalf("error = %v, want a *domain.ValidationError", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.Limit != tt.wantLimit || (got.After != nil) != tt.wantAfter {
				t.Errorf("got %+v, want limit %d and after set = %v", got, tt.wantLimit, tt.wantAfter)
			}
		})
	}
}

func TestNewPage_JSONShape(t *testing.T) {
	next := &Cursor{CreatedAt: time.UnixMicro(1763807415000000), ID: 7}

	tests := []struct {
		name string
		page Page[string]
		want string
	}{
		{
			name: "no items and no cursors",
			page: NewPage[string](nil, nil, nil),
			want: `{"data":[],"next_cursor":null,"prev_cursor":null}`,
		},
		{
			name: "items with a next cursor",
			page: NewPage([]string{"a", "b"}, next, nil),
			want: `{"data":["a","b"],"next_cursor":"` + EncodeCursor(*next) + `","prev_cursor":null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.page)
			if err != nil {
				t.Fatalf("Marshal() error: %v", err)
			}

			if string(got) != tt.want {
				t.Errorf("json = %s, want %s", got, tt.want)
			}
		})
	}
}
