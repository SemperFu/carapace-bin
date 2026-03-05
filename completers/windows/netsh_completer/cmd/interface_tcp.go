package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var interface_tcpCmd = &cobra.Command{
	Use:   "tcp",
	Short: "Changes to the interface TCP context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(interface_tcpCmd).Standalone()

	interfaceCmd.AddCommand(interface_tcpCmd)
}
