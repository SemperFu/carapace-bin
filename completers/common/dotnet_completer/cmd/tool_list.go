package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var tool_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List .NET tools installed",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tool_listCmd).Standalone()

	tool_listCmd.Flags().BoolP("global", "g", false, "List tools installed globally")
	tool_listCmd.Flags().Bool("local", false, "List tools installed locally")
	tool_listCmd.Flags().String("tool-path", "", "The directory containing the tools to list")
	tool_listCmd.Flags().String("tool-manifest", "", "Path to the manifest file")
	toolCmd.AddCommand(tool_listCmd)

	carapace.Gen(tool_listCmd).FlagCompletion(carapace.ActionMap{
		"tool-path":     carapace.ActionDirectories(),
		"tool-manifest": carapace.ActionFiles(),
	})
}
