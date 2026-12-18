package commands

import (
	"github.com/nicolasacchi/zcx/internal/client"
	"github.com/nicolasacchi/zcx/internal/output"
	"github.com/spf13/cobra"
)

func init() {
	output.RegisterColumns("rules.list", []output.ColumnDef{
		{Header: "ID", Key: "id"},
		{Header: "NAME", Key: "name"},
		{Header: "ACTIVE", Key: "active"},
		{Header: "KIND", Key: "kind"},
		{Header: "CHANNELS", Key: "channels"},
		{Header: "UPDATED", Key: "updated_at"},
	})
	Register(func(root *cobra.Command) { root.AddCommand(newRulesCmd()) })
}

func newRulesCmd() *cobra.Command {
	c := &cobra.Command{Use: "rules", Short: "Rules: the agent's instructions (read only)"}
	c.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List rules (JSON includes the instructions)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			e, err := getEnv(true, false)
			if err != nil {
				return err
			}
			rl, err := e.Client.ListRules(ctx(), e.ChatID)
			if err != nil {
				return err
			}
			if rl.Rules == nil {
				rl.Rules = []client.Rule{}
			}
			if isJSONMode() {
				return printValue("", rl)
			}
			progressf("active instructions %d/%d characters", rl.ActiveInstructionsLength, rl.RulesMaxLength)
			return printValue("rules.list", rl.Rules)
		},
	})
	return c
}
