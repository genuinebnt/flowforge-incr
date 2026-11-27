package api

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// Walking every page must return every item once, for any page size.
func TestCutWalksEveryItemOnce(t *testing.T) {
	all := strings.Split("a b c d e f g", " ")
	for limit := 1; limit <= 8; limit++ {
		var seen []string
		p := page{limit: limit}
		for {
			start, _ := slices.BinarySearch(all, p.after+"\x00")
			rows := all[start:min(len(all), start+limit+1)]
			items, next := cut(rows, limit, func(s string) string { return s })
			seen = append(seen, items...)
			if next == "" {
				break
			}
			got, err := readPage(httptest.NewRequest("GET", "/?cursor="+next, nil))
			if err != nil {
				t.Fatal(err)
			}
			p.after = got.after
		}
		if !slices.Equal(seen, all) {
			t.Fatalf("limit %d: %v", limit, seen)
		}
	}
}

func TestReadPageRejectsNonsense(t *testing.T) {
	for _, query := range []string{"limit=0", "limit=-1", "limit=201", "limit=x", "cursor=!!!"} {
		if _, err := readPage(httptest.NewRequest("GET", "/?"+query, nil)); err == nil {
			t.Errorf("%s was accepted", query)
		}
	}
}
