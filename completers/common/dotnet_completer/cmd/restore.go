package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore dependencies specified in a .NET project",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(restoreCmd).Standalone()

	restoreCmd.Flags().StringP("source", "s", "", "The NuGet package source to use for the restore")
	restoreCmd.Flags().String("packages", "", "The directory to restore packages to")
	restoreCmd.Flags().Bool("ucr", false, "Use the current runtime as the target runtime")
	restoreCmd.Flags().Bool("use-current-runtime", false, "Use the current runtime as the target runtime")
	restoreCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	restoreCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	restoreCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	restoreCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	restoreCmd.Flags().Bool("force", false, "Force all dependencies to be resolved")
	restoreCmd.Flags().StringP("runtime", "r", "", "The target runtime to restore packages for")
	restoreCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	restoreCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	restoreCmd.Flags().Bool("disable-build-servers", false, "Force the command to ignore any persistent build servers")
	restoreCmd.Flags().Bool("force-evaluate", false, "Force restore to re-evaluate all dependencies")
	rootCmd.AddCommand(restoreCmd)

	carapace.Gen(restoreCmd).FlagCompletion(carapace.ActionMap{
		"packages":  carapace.ActionDirectories(),
		"configfile": carapace.ActionFiles(),
		"runtime":   dotnet.ActionRuntimeIdentifiers(),
		"verbosity": dotnet.ActionVerbosityLevels(),
	})

	carapace.Gen(restoreCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
