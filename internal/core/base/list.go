package base

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/gin-gonic/gin"
)

// Page is how every list is answered (ATL-225): its items, and in next the cursor of the following page, or "" when
// this is the last one. The following page is asked for with ?cursor=<next>.
type Page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"`
}

// List answers a list. items may be nil; it is sent as [].
func List[T any](c *gin.Context, items []T, next string) {
	if items == nil {
		items = []T{}
	}
	c.JSON(200, Page[T]{Items: items, Next: next})
}

// Paging is the query of a list that pages.
type Paging struct {
	Cursor string `json:"cursor,omitempty" doc:"The next of the page before, to read on."`
}

// CursorParam is the query parameter that asks for the next page.
const CursorParam = "cursor"

// Cursor packs the sort keys of the last item shown into an opaque cursor.
func Cursor(keys ...string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strings.Join(keys, "\x1f")))
}

// ReadCursor gives the sort keys in ?cursor=, or nil for the first page. A cursor that is not one of ours, or has
// another number of keys, answers 400 and gives ok=false.
func ReadCursor(c *gin.Context, keys int) (parts []string, ok bool) {
	raw := c.Query(CursorParam)
	if raw == "" {
		return nil, true
	}
	text, err := base64.RawURLEncoding.DecodeString(raw)
	parts = strings.Split(string(text), "\x1f")
	if err != nil || len(parts) != keys {
		Problem(c, BadRequest, "That page link is not valid any more. Reload and try again.")
		return nil, false
	}
	return parts, true
}

// NumberCursor reads a cursor that is one number, such as the id of the last row shown.
func NumberCursor(c *gin.Context) (*int64, bool) {
	parts, ok := ReadCursor(c, 1)
	if !ok || parts == nil {
		return nil, ok
	}
	n, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		Problem(c, BadRequest, "That page link is not valid any more. Reload and try again.")
		return nil, false
	}
	return &n, true
}

// NextNumber is the cursor after the row with this number, when the page was full.
func NextNumber(full bool, n int64) string {
	if !full {
		return ""
	}
	return Cursor(strconv.FormatInt(n, 10))
}

// TimeCursor reads a cursor of a time and an id, for lists newest first.
func TimeCursor(c *gin.Context) (pgtype.Timestamptz, pgtype.UUID, bool) {
	var at pgtype.Timestamptz
	var id pgtype.UUID
	parts, ok := ReadCursor(c, 2)
	if !ok || parts == nil {
		return at, id, ok
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil || id.Scan(parts[1]) != nil {
		Problem(c, BadRequest, "That page link is not valid any more. Reload and try again.")
		return at, id, false
	}
	return pgtype.Timestamptz{Time: t, Valid: true}, id, true
}

// NextTime is the cursor after the row with this time and id, when the page was full.
func NextTime(full bool, at pgtype.Timestamptz, id uuid.UUID) string {
	if !full {
		return ""
	}
	return Cursor(at.Time.UTC().Format(time.RFC3339Nano), id.String())
}

// Created answers 201 with what was made, and where it can be read from now on. Without a body it answers no body,
// as the route then declares, rather than a JSON null.
func Created(c *gin.Context, location string, body any) {
	c.Header("Location", location)
	if body == nil {
		c.Status(201)
		return
	}
	c.JSON(201, body)
}

// UTC is a time from the database that cannot be null, in UTC as every answer gives times.
func UTC(at pgtype.Timestamptz) time.Time {
	return at.Time.UTC()
}
