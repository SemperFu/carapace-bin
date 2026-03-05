package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rpcCmd = &cobra.Command{
	Use:   "rpc",
	Short: "Changes to the RPC context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(rpcCmd).Standalone()

	rootCmd.AddCommand(rpcCmd)
}
