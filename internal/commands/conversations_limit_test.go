package commands

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

// pagedConversations serves total synthetic conversations, 50 per page unless
// per_page says otherwise.
func pagedConversations(total int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		page, per := 1, 50
		if n, err := strconv.Atoi(q.Get("page")); err == nil {
			page = n
		}
		if n, err := strconv.Atoi(q.Get("per_page")); err == nil {
			per = n
		}
		rows := []map[string]any{}
		for i := (page - 1) * per; i < min(page*per, total); i++ {
			rows = append(rows, map[string]any{"id": i + 1, "channel": "chat", "created_at": "2026-01-15T10:00:00Z"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"conversations": rows,
			"pagination": map[string]any{"page": page, "per_page": per, "total_count": total, "has_next_page": page*per < total}})
	}
}

func TestConversationsListLimits(t *testing.T) {
	t.Setenv("ZCX_CHAT_ID", "40404")
	for _, agent := range []string{"", "1"} {
		t.Setenv("CLAUDECODE", agent)
		for _, tc := range []struct {
			flags string
			rows  int64
			note  string
		}{
			{"", 50, "showing 50 of 230 conversations"},
			{"--quiet", 50, ""},
			{"--limit 0", 230, ""},
			{"--all", 230, ""},
			{"--limit 120", 120, "showing 120 of 230 conversations; raise --limit"},
			{"--all --limit 120", 120, "showing 120 of 230 conversations; raise --limit"},
			{"--limit 200", 200, "showing 200 of 230 conversations"}, // cut at a page end
			{"--limit 210", 210, "showing 210 of 230 conversations"}, // cut on the last page
			{"--limit 120 --quiet", 120, ""},
			{"--limit 230", 230, ""},
			{"--limit 500", 230, ""},
		} {
			args := append([]string{"conversations", "list"}, strings.Fields(tc.flags)...)
			reqs, out, stderr, err := runZcx(t, pagedConversations(230), args...)
			if err != nil {
				t.Fatalf("%q: %v", tc.flags, err)
			}
			if tc.flags == "--limit 200" && len(reqs.Requests) != 2 {
				t.Errorf("%q: %d requests, want 2", tc.flags, len(reqs.Requests))
			}
			if got := gjson.Get(out, "#").Int(); got != tc.rows {
				t.Errorf("agent=%q %q: %d rows, want %d", agent, tc.flags, got, tc.rows)
			}
			if tc.note == "" && stderr != "" || !strings.Contains(stderr, tc.note) {
				t.Errorf("agent=%q %q: stderr = %q, want %q", agent, tc.flags, stderr, tc.note)
			}
		}
	}
	// The whole list fits on one page: nothing to report.
	if _, _, stderr, err := runZcx(t, pagedConversations(3), "conversations", "list"); err != nil || stderr != "" {
		t.Errorf("err = %v, stderr = %q", err, stderr)
	}
}
