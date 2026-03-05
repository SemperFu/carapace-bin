package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var tool_installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install a .NET tool",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tool_installCmd).Standalone()

	tool_installCmd.Flags().BoolP("global", "g", false, "Install the tool globally")
	tool_installCmd.Flags().Bool("local", false, "Install the tool locally")
	tool_installCmd.Flags().String("tool-path", "", "The directory where the tool will be installed")
	tool_installCmd.Flags().String("version", "", "The version of the tool to install")
	tool_installCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	tool_installCmd.Flags().String("tool-manifest", "", "Path to the manifest file")
	tool_installCmd.Flags().String("add-source", "", "Add an additional NuGet package source")
	tool_installCmd.Flags().StringP("framework", "f", "", "The target framework to install the tool for")
	tool_installCmd.Flags().Bool("prerelease", false, "Include prerelease packages")
	tool_installCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	tool_installCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	tool_installCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	tool_installCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	tool_installCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	tool_installCmd.Flags().StringP("arch", "a", "", "The target architecture")
	toolCmd.AddCommand(tool_installCmd)

	carapace.Gen(tool_installCmd).FlagCompletion(carapace.ActionMap{
		"tool-path":     carapace.ActionDirectories(),
		"configfile":    carapace.ActionFiles(),
		"tool-manifest": carapace.ActionFiles(),
		"verbosity":     dotnet.ActionVerbosityLevels(),
		"arch":          dotnet.ActionArchitectures(),
	})
}
