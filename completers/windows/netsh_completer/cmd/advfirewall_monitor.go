package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_monitorCmd = &cobra.Command{
	Use:   "monitor",
	Short: "Changes to the monitoring context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_monitorCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_monitorCmd)
}
