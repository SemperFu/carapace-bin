package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var tool_updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a .NET tool",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tool_updateCmd).Standalone()

	tool_updateCmd.Flags().BoolP("global", "g", false, "Update the tool in the global scope")
	tool_updateCmd.Flags().Bool("local", false, "Update the tool in the local scope")
	tool_updateCmd.Flags().String("tool-path", "", "The directory containing the tool to update")
	tool_updateCmd.Flags().String("version", "", "The version of the tool to update to")
	tool_updateCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	tool_updateCmd.Flags().String("tool-manifest", "", "Path to the manifest file")
	tool_updateCmd.Flags().String("add-source", "", "Add an additional NuGet package source")
	tool_updateCmd.Flags().StringP("framework", "f", "", "The target framework to update the tool for")
	tool_updateCmd.Flags().Bool("prerelease", false, "Include prerelease packages")
	tool_updateCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	tool_updateCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	tool_updateCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	tool_updateCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	tool_updateCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	toolCmd.AddCommand(tool_updateCmd)

	carapace.Gen(tool_updateCmd).FlagCompletion(carapace.ActionMap{
		"tool-path":     carapace.ActionDirectories(),
		"configfile":    carapace.ActionFiles(),
		"tool-manifest": carapace.ActionFiles(),
		"verbosity":     dotnet.ActionVerbosityLevels(),
	})
}
