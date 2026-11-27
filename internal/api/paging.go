package api

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
)

// Pagination is by cursor ("what comes after this item"), not by page number.
// With page numbers, a row inserted while someone is paging shifts everything,
// so items get skipped or repeated. A cursor stays put, and the database can
// seek to it through an index instead of counting past earlier rows.

const (
	defaultPageSize = 50
	maxPageSize     = 200
)

// requestError is a mistake in the request itself, outside any workflow.
type requestError struct{ reason string }

func (e *requestError) Error() string { return e.reason }

func badRequest(format string, args ...any) error {
	return &requestError{fmt.Sprintf(format, args...)}
}

type page struct {
	after string // the last key of the previous page, or ""
	limit int
}

func readPage(r *http.Request) (page, error) {
	p := page{limit: defaultPageSize}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxPageSize {
			return p, badRequest("limit must be a number from 1 to %d", maxPageSize)
		}
		p.limit = n
	}
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		key, err := base64.RawURLEncoding.DecodeString(raw)
		if err != nil {
			return p, badRequest("invalid cursor")
		}
		p.after = string(key)
	}
	return p, nil
}

// cut trims a result that was fetched with limit+1 rows. The extra row only
// proves that another page exists, so no empty last page is ever offered.
func cut[T any](items []T, limit int, key func(T) string) ([]T, string) {
	if len(items) <= limit {
		return items, ""
	}
	items = items[:limit]
	return items, base64.RawURLEncoding.EncodeToString([]byte(key(items[limit-1])))
}
