package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var interface_ipv4Cmd = &cobra.Command{
	Use:   "ipv4",
	Short: "Changes to the interface IPv4 context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(interface_ipv4Cmd).Standalone()

	interfaceCmd.AddCommand(interface_ipv4Cmd)
}
