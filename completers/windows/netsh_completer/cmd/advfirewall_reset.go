package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_resetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Restores the advfirewall policy to the default policy",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_resetCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_resetCmd)
}
