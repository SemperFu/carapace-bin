package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var tool_uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall a .NET tool",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tool_uninstallCmd).Standalone()

	tool_uninstallCmd.Flags().BoolP("global", "g", false, "Uninstall the tool from the global scope")
	tool_uninstallCmd.Flags().Bool("local", false, "Uninstall the tool from the local scope")
	tool_uninstallCmd.Flags().String("tool-path", "", "The directory containing the tool to uninstall")
	tool_uninstallCmd.Flags().String("tool-manifest", "", "Path to the manifest file")
	toolCmd.AddCommand(tool_uninstallCmd)

	carapace.Gen(tool_uninstallCmd).FlagCompletion(carapace.ActionMap{
		"tool-path":     carapace.ActionDirectories(),
		"tool-manifest": carapace.ActionFiles(),
	})
}
