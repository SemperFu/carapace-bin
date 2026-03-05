package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_setCmd = &cobra.Command{
	Use:   "set",
	Short: "Sets properties in the firewall profiles",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_setCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_setCmd)
}
