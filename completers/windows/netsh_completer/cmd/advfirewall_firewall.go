package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_firewallCmd = &cobra.Command{
	Use:   "firewall",
	Short: "Changes to the firewall rule context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_firewallCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_firewallCmd)
}
