package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var interface_portproxyCmd = &cobra.Command{
	Use:   "portproxy",
	Short: "Changes to the interface portproxy context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(interface_portproxyCmd).Standalone()

	interfaceCmd.AddCommand(interface_portproxyCmd)
}
