package http

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/irfanandriansyah1997/bang-backend/internal/domain"
)

const (
	defaultLimit = 15
	maxLimit     = 20
)

// Cursor is a position in a list that is sorted by (created_at, id).
// The client never reads it: it only sends back the opaque text from the last response.
type Cursor struct {
	CreatedAt time.Time
	ID        int64
}

// EncodeCursor turns a Cursor into the opaque text that goes into ?cursor=.
// The time is stored as microseconds, which is what PostgreSQL keeps for timestamptz.
func EncodeCursor(c Cursor) string {
	raw := fmt.Sprintf("%d|%d", c.CreatedAt.UnixMicro(), c.ID)

	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor is the reverse of EncodeCursor. Text that was not made by EncodeCursor
// gives a validation error, which the error mapper turns into a 422.
func DecodeCursor(text string) (Cursor, error) {
	invalid := &domain.ValidationError{Message: "cursor is not valid"}

	raw, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return Cursor{}, invalid
	}

	micros, id, found := strings.Cut(string(raw), "|")
	if !found {
		return Cursor{}, invalid
	}

	createdAt, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return Cursor{}, invalid
	}

	itemID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return Cursor{}, invalid
	}

	return Cursor{CreatedAt: time.UnixMicro(createdAt).UTC(), ID: itemID}, nil
}

// PageParams is what a list endpoint reads from ?limit=&cursor=.
type PageParams struct {
	Limit int
	After *Cursor
}

// ParsePageParams reads ?limit= (default 15, from 1 to 20) and ?cursor= from a query string.
func ParsePageParams(query url.Values) (PageParams, error) {
	params := PageParams{Limit: defaultLimit}

	if text := query.Get("limit"); text != "" {
		limit, err := strconv.Atoi(text)

		if err != nil || limit < 1 || limit > maxLimit {
			return PageParams{}, &domain.ValidationError{Message: fmt.Sprintf("limit must be a number from 1 to %d", maxLimit)}
		}

		params.Limit = limit
	}

	if text := query.Get("cursor"); text != "" {
		cursor, err := DecodeCursor(text)
		if err != nil {
			return PageParams{}, err
		}

		params.After = &cursor
	}

	return params, nil
}

// Page is the response of every list endpoint: { "data": [...], "next_cursor": "...", "prev_cursor": "..." }.
// A cursor that does not exist is null, for example next_cursor on the last page.
type Page[T any] struct {
	Data       []T     `json:"data"`
	NextCursor *string `json:"next_cursor"`
	PrevCursor *string `json:"prev_cursor"`
}

// NewPage builds a Page. next and prev may be nil.
func NewPage[T any](data []T, next, prev *Cursor) Page[T] {
	if data == nil {
		data = []T{}
	}

	return Page[T]{Data: data, NextCursor: encodeOptional(next), PrevCursor: encodeOptional(prev)}
}

func encodeOptional(c *Cursor) *string {
	if c == nil {
		return nil
	}

	text := EncodeCursor(*c)

	return &text
}
