package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var interface_ipv6Cmd = &cobra.Command{
	Use:   "ipv6",
	Short: "Changes to the interface IPv6 context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(interface_ipv6Cmd).Standalone()

	interfaceCmd.AddCommand(interface_ipv6Cmd)
}
