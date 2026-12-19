package commands

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func exitCode(err error) int {
	var ee *ExitError
	if errors.As(err, &ee) {
		return ee.Code
	}
	var c interface{ ExitCode() int }
	if errors.As(err, &c) {
		return c.ExitCode()
	}
	if err != nil {
		return 1
	}
	return 0
}

func TestPromptVerbsFailFastWithoutAPICall(t *testing.T) {
	t.Setenv("ZCX_CHAT_ID", "40404")
	cases := [][]string{
		{"prompt", "get"},
		{"prompt", "pull", "-o", "out.txt"},
		{"prompt", "diff", "some.txt"},
		{"prompt", "push", "some.txt", "--base-sha", "abc", "--yes"},
		{"prompt", "restore", "backup.txt", "--base-sha", "abc", "--yes"},
	}
	for _, args := range cases {
		t.Run(args[1], func(t *testing.T) {
			cap, _, _, err := runZcx(t, nil, args...)
			if err == nil {
				t.Fatal("expected error")
			}
			if exitCode(err) != 6 {
				t.Fatalf("exit %d want 6 (%v)", exitCode(err), err)
			}
			if !strings.Contains(err.Error(), "removed") || !strings.Contains(err.Error(), "zcx rules") {
				t.Fatalf("message %q", err.Error())
			}
			if len(cap.Requests) != 0 {
				t.Fatalf("API called: %v", cap.Paths())
			}
		})
	}
}

func TestPromptVerbsHelpPrintsHelp(t *testing.T) {
	t.Setenv("ZCX_CHAT_ID", "40404")
	for _, verb := range []string{"get", "pull", "diff", "push", "restore"} {
		t.Run(verb, func(t *testing.T) {
			cap, stdout, stderr, err := runZcx(t, nil, "prompt", verb, "--help")
			if err != nil || exitCode(err) != 0 {
				t.Fatalf("--help must exit 0, got %v", err)
			}
			if !strings.Contains(stdout, "Usage:") || !strings.Contains(stdout, "zcx prompt "+verb) {
				t.Fatalf("no help text on stdout: %q", stdout)
			}
			if strings.Contains(stdout+stderr, "Error:") || strings.Contains(stdout+stderr, "\"ok\": false") {
				t.Fatalf("help printed the deprecation error: %q %q", stdout, stderr)
			}
			if len(cap.Requests) != 0 {
				t.Fatalf("API called: %v", cap.Paths())
			}
		})
	}
}

func TestPromptHistoryStillWorks(t *testing.T) {
	t.Setenv("ZCX_CHAT_ID", "40404")
	cap, stdout, _, err := runZcx(t, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, "prompt", "history", "--json")
	if err != nil || !gjson.Valid(stdout) {
		t.Fatalf("history: %v %q", err, stdout)
	}
	for _, r := range cap.Requests {
		if r.Method != http.MethodGet {
			t.Fatalf("non-GET request %s %s", r.Method, r.Path)
		}
	}
}

func TestExitCodeHelper(t *testing.T) {
	if exitCode(errors.New("x")) != 1 || exitCode(nil) != 0 {
		t.Fatal("exitCode")
	}
}
