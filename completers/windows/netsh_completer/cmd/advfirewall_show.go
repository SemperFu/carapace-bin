package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_showCmd = &cobra.Command{
	Use:   "show",
	Short: "Displays properties for the firewall profiles",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_showCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_showCmd)
}
