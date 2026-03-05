package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_mainmodeCmd = &cobra.Command{
	Use:   "mainmode",
	Short: "Changes to the main mode context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_mainmodeCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_mainmodeCmd)
}
