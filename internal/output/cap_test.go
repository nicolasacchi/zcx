package output

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestCapArrayHintNamesLimitFlag(t *testing.T) {
	t.Setenv("CLAUDECODE", "1")
	rows := "[" + strings.TrimSuffix(strings.Repeat("1,", 150), ",") + "]"

	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	out := CapArray([]byte(rows), 0)
	_ = w.Close()
	os.Stderr = old
	hint, _ := io.ReadAll(r)

	if got := strings.Count(string(out), "1"); got != 100 {
		t.Fatalf("rows returned = %d, want 100", got)
	}
	if !strings.Contains(string(hint), "--limit N") {
		t.Fatalf("hint must name the --limit flag: %q", hint)
	}
}
