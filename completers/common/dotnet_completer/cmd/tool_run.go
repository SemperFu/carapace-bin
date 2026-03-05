package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var tool_runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a .NET tool",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tool_runCmd).Standalone()

	toolCmd.AddCommand(tool_runCmd)
}
