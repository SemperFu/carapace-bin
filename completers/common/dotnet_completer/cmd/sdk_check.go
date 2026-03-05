package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var sdk_checkCmd = &cobra.Command{
	Use:   "check",
	Short: "List the latest available version of the .NET SDK and .NET Runtime",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(sdk_checkCmd).Standalone()

	sdkCmd.AddCommand(sdk_checkCmd)
}
