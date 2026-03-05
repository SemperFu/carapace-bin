package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var tool_restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore .NET tools defined in the local tool manifest",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tool_restoreCmd).Standalone()

	tool_restoreCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	tool_restoreCmd.Flags().String("add-source", "", "Add an additional NuGet package source")
	tool_restoreCmd.Flags().String("tool-manifest", "", "Path to the manifest file")
	tool_restoreCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	tool_restoreCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	tool_restoreCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	tool_restoreCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	toolCmd.AddCommand(tool_restoreCmd)

	carapace.Gen(tool_restoreCmd).FlagCompletion(carapace.ActionMap{
		"configfile":    carapace.ActionFiles(),
		"tool-manifest": carapace.ActionFiles(),
	})
}
