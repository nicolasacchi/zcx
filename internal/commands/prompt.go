package commands

import (
	"os"

	"github.com/nicolasacchi/zcx/internal/client"
	"github.com/nicolasacchi/zcx/internal/output"
	"github.com/nicolasacchi/zcx/internal/timeparse"
	"github.com/spf13/cobra"
)

func init() {
	output.RegisterColumns("prompt.history", []output.ColumnDef{
		{Header: "BACKUP", Key: "name"},
		{Header: "TIME (Rome)", Key: "time_rome"},
		{Header: "SIZE", Key: "size"},
		{Header: "SHA256", Key: "sha256"},
	})
	Register(func(root *cobra.Command) { root.AddCommand(promptCmd()) })
}

// errPromptRemoved is returned, before any API call, by every prompt verb that
// used the master prompt endpoint the vendor removed (it answers 404 now). An
// agent's instructions are its rules.
func errPromptRemoved() error {
	return &client.APIError{
		Kind:   "deprecated_endpoint",
		Detail: "the vendor removed the master prompt endpoint (GET/PATCH /chats/:chat_id/prompt); an agent's instructions are its rules",
		Hint:   "use 'zcx rules list' to read them; 'zcx prompt history' still lists local backups",
	}
}

func promptCmd() *cobra.Command {
	c := &cobra.Command{Use: "prompt", Short: "Local prompt backups (the live prompt endpoint was removed by the vendor; see 'zcx rules')"}

	removed := func(use, short string) *cobra.Command {
		return &cobra.Command{
			Use:   use,
			Short: short + " (unavailable: endpoint removed, use 'zcx rules')",
			Long: short + ".\n\nUnavailable: the vendor removed the master prompt endpoint. Running this verb\n" +
				"exits 6 (deprecated_endpoint) without calling the API; read an agent's\n" +
				"instructions with 'zcx rules list'.",
			// Old invocations may carry flags that no longer exist; they must still
			// reach RunE and get the deprecation error. --help is handled by cobra
			// before RunE, so it prints help and exits 0.
			Args:               cobra.ArbitraryArgs,
			FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
			RunE:               func(cmd *cobra.Command, args []string) error { return errPromptRemoved() },
		}
	}
	get := removed("get", "Print the live master prompt")
	pull := removed("pull", "Save the live prompt to a file")
	diff := removed("diff FILE", "Diff the live prompt against FILE")
	push := removed("push FILE", "Replace the live prompt with FILE")
	restore := removed("restore BACKUP", "Write a local backup back as the live prompt")

	history := &cobra.Command{
		Use:   "history",
		Short: "List local prompt backups, newest first",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			e, err := getEnv(true, true)
			if err != nil {
				if offlineFlag {
					return err
				}
				if e, err = getEnv(true, false); err != nil {
					return err
				}
			}
			st, err := e.Store()
			if err != nil {
				return err
			}
			bs, err := st.ListPromptBackups()
			if err != nil {
				if os.IsNotExist(err) {
					bs = nil
				} else {
					return err
				}
			}
			rows := make([]map[string]any, 0, len(bs))
			for _, x := range bs {
				rows = append(rows, map[string]any{"name": x.Name, "path": x.Path, "time": x.Time,
					"time_rome": timeparse.FormatRomeSec(x.Time), "size": x.Size, "sha256": x.SHA256})
			}
			return printValue("prompt.history", rows)
		},
	}

	c.AddCommand(get, pull, diff, push, history, restore)
	return c
}
