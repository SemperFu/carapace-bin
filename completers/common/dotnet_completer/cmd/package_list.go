package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var package_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List package references for a project",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(package_listCmd).Standalone()

	package_listCmd.Flags().StringP("framework", "f", "", "List packages for a specific framework")
	package_listCmd.Flags().Bool("include-transitive", false, "Include transitive packages")
	package_listCmd.Flags().Bool("outdated", false, "List packages that have newer versions available")
	package_listCmd.Flags().Bool("deprecated", false, "List packages that have been deprecated")
	package_listCmd.Flags().Bool("vulnerable", false, "List packages that have known vulnerabilities")
	package_listCmd.Flags().StringP("source", "s", "", "The NuGet source to use")
	package_listCmd.Flags().Bool("include-prerelease", false, "Include prerelease packages")
	package_listCmd.Flags().Bool("highest-patch", false, "Consider only versions with a matching major and minor version")
	package_listCmd.Flags().Bool("highest-minor", false, "Consider only versions with a matching major version")
	package_listCmd.Flags().String("config", "", "Path to the NuGet.Config file to use")
	package_listCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	package_listCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	package_listCmd.Flags().String("format", "", "Output format")
	package_listCmd.Flags().String("output-version", "", "Version of the output format")
	packageCmd.AddCommand(package_listCmd)

	carapace.Gen(package_listCmd).FlagCompletion(carapace.ActionMap{
		"config":    carapace.ActionFiles(),
		"verbosity": dotnet.ActionVerbosityLevels(),
		"format":    carapace.ActionValues("console", "json"),
	})

	carapace.Gen(package_listCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
