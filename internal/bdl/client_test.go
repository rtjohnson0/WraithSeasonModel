package bdl

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPaginationProgressCountsReceivedRows(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "private-test-key" {
			t.Error("missing authentication")
		}
		if r.URL.Query().Get("cursor") == "next" {
			fmt.Fprint(w, `{"data":[{"id":3}],"meta":{"next_cursor":null}}`)
		} else {
			fmt.Fprint(w, `{"data":[{"id":1},{"id":2}],"meta":{"next_cursor":"next"}}`)
		}
	}))
	defer server.Close()
	c := New("private-test-key")
	c.BaseURL, c.Sleep = server.URL, 0
	var messages []string
	c.Logf = func(format string, args ...any) { messages = append(messages, fmt.Sprintf(format, args...)) }
	rows := 0
	err := c.Paginate("/stats", url.Values{"secret": {"private-query"}}, func(json.RawMessage) error { rows++; return nil })
	if err != nil {
		t.Fatal(err)
	}
	logs := strings.Join(messages, "\n")
	if rows != 3 || !strings.Contains(logs, "page 2 received, 1 rows on page, 3 rows total") {
		t.Fatalf("incorrect progress: rows=%d logs=%s", rows, logs)
	}
	if strings.Contains(logs, "private-test-key") || strings.Contains(logs, "private-query") {
		t.Fatal("progress exposed credentials or query values")
	}
}

func TestRetryAfterHonorsProviderWait(t *testing.T) {
	now := time.Date(2026, 12, 23, 19, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		header string
		want   time.Duration
	}{
		{"60", 60 * time.Second}, {"180", 180 * time.Second},
		{now.Add(75 * time.Second).Format(http.TimeFormat), 75 * time.Second},
		{"garbage", 2 * time.Second}, {"0", 2 * time.Second},
		{now.Add(-time.Minute).Format(http.TimeFormat), 2 * time.Second},
	} {
		if got := retryDelay(tc.header, now, 2*time.Second); got != tc.want {
			t.Errorf("Retry-After %q = %s; want %s", tc.header, got, tc.want)
		}
	}
}
