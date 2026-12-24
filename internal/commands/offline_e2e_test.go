package commands

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/tidwall/gjson"
)

// offlineCmds lists every leaf command: true when it needs the API and must
// fail under --offline. A new command must be added here.
var offlineCmds = map[string]struct {
	args     []string
	needsAPI bool
}{
	"audit":              {needsAPI: true},
	"chats list":         {needsAPI: true},
	"conversations get":  {args: []string{"123456"}, needsAPI: true},
	"conversations list": {needsAPI: true},
	"rules list":         {needsAPI: true},
	"sync":               {needsAPI: true},
	"tools get":          {args: []string{"7"}, needsAPI: true},
	"tools list":         {needsAPI: true},
	"users list":         {needsAPI: true},
	"variables list":     {needsAPI: true},
	"config doctor":      {},
	"config show":        {},
	"escalations":        {},
	"export transcripts": {},
	"prompt diff":        {args: []string{"f"}},
	"prompt get":         {},
	"prompt history":     {},
	"prompt pull":        {},
	"prompt push":        {args: []string{"f"}},
	"prompt restore":     {args: []string{"b"}},
	"stats":              {},
	"version":            {},
}

func TestOfflineSendsNoRequest(t *testing.T) {
	var walk func(c *cobra.Command, prefix []string)
	walk = func(c *cobra.Command, prefix []string) {
		for _, sub := range c.Commands() {
			if sub.Name() == "help" || sub.Name() == "completion" {
				continue
			}
			path := append(append([]string{}, prefix...), sub.Name())
			if sub.HasSubCommands() {
				walk(sub, path)
				continue
			}
			name := strings.Join(path, " ")
			t.Run(name, func(t *testing.T) {
				want, ok := offlineCmds[name]
				if !ok {
					t.Fatal("not listed in offlineCmds")
				}
				// With and without a chat id: detecting it would need the API.
				for _, chat := range []string{"40404", ""} {
					args := append(append([]string{}, path...), want.args...)
					cap, _, _, err := runZcx(t, nil, append(args, "--offline", "--chat="+chat)...)
					if got := cap.Paths(); len(got) != 0 {
						t.Errorf("chat %q: requests sent: %v", chat, got)
					}
					if want.needsAPI && (err == nil || !strings.Contains(err.Error(), "drop --offline")) {
						t.Errorf("chat %q: err = %v, want the offline error", chat, err)
					}
				}
			})
		}
	}
	walk(Root(), nil)
}

func TestConfigDoctorOffline(t *testing.T) {
	_, out, _, err := runZcx(t, nil, "config", "doctor", "--offline", "--chat", "40404")
	if err != nil {
		t.Fatal(err)
	}
	if !gjson.Get(out, "ok").Bool() || gjson.Get(out, "api.skipped").String() != "--offline" {
		t.Errorf("%s", out)
	}
}
