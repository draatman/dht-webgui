package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestIntQueryBounds(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		query string
		want  int
	}{
		{"", 500},
		{"?limit=8", 8},
		{"?limit=-1", 500},
		{"?limit=10001", 10000},
		{"?limit=9999999999999999999999999", 500},
	} {
		t.Run(tt.query, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/"+tt.query, nil)
			if got := intQuery(c, "limit", 500); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseNonNegativeRejectsOverflow(t *testing.T) {
	for _, s := range []string{"-1", "+1", "12a", "99999999999999999999999999999999"} {
		if _, err := parseNonNegative(s); err == nil {
			t.Errorf("parseNonNegative(%q) accepted invalid input", s)
		}
	}
	if n, err := parseNonNegative("42"); err != nil || n != 42 {
		t.Fatalf("parseNonNegative(42) = %d, %v", n, err)
	}
}

func TestListTorrentsRejectsInvalidOffset(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, offset := range []string{"-1", "12a", "99999999999999999999999999999999"} {
		t.Run(offset, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodGet, "/?offset="+offset, nil)
			(&handlers{}).listTorrents(c)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestTorrentKeywordIncludesTrackerScrapes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?q=example", nil)
	where, args := torrentFilters(c)
	if !strings.Contains(strings.Join(where, " "), "tracker_scrapes") ||
		!strings.Contains(strings.Join(where, " "), "tr.url ilike ?") || len(args) != 5 {
		t.Fatalf("tracker URL search missing: %v, %v", where, args)
	}
}
