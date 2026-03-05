package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_consecCmd = &cobra.Command{
	Use:   "consec",
	Short: "Changes to the connection security rule context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_consecCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_consecCmd)
}
