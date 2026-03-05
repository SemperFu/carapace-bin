package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Build and run a .NET project output",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(runCmd).Standalone()

	runCmd.Flags().StringP("configuration", "c", "", "The configuration to use for running the project")
	runCmd.Flags().StringP("framework", "f", "", "The target framework to run for")
	runCmd.Flags().String("project", "", "The path to the project file to run")
	runCmd.Flags().String("file", "", "The path to the file to run")
	runCmd.Flags().String("launch-profile", "", "The name of the launch profile to use")
	runCmd.Flags().String("lp", "", "The name of the launch profile to use")
	runCmd.Flags().Bool("no-launch-profile", false, "Do not use a launch profile")
	runCmd.Flags().Bool("no-build", false, "Do not build the project before running")
	runCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	runCmd.Flags().Bool("no-restore", false, "Do not restore the project before building")
	runCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	runCmd.Flags().Bool("sc", false, "Publish the .NET runtime with your application")
	runCmd.Flags().Bool("self-contained", false, "Publish the .NET runtime with your application")
	runCmd.Flags().Bool("no-self-contained", false, "Publish without the .NET runtime")
	runCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	runCmd.Flags().StringP("runtime", "r", "", "The target runtime to run for")
	runCmd.Flags().StringP("arch", "a", "", "The target architecture")
	runCmd.Flags().String("os", "", "The target operating system")
	runCmd.Flags().Bool("disable-build-servers", false, "Force the command to ignore any persistent build servers")
	runCmd.Flags().String("artifacts-path", "", "The artifacts path")
	runCmd.Flags().StringP("environment", "e", "", "The name of the environment to use")
	rootCmd.AddCommand(runCmd)

	carapace.Gen(runCmd).FlagCompletion(carapace.ActionMap{
		"configuration":  dotnet.ActionConfigurations(),
		"project":        carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
		"file":           carapace.ActionFiles(),
		"verbosity":      dotnet.ActionVerbosityLevels(),
		"runtime":        dotnet.ActionRuntimeIdentifiers(),
		"arch":           dotnet.ActionArchitectures(),
		"os":             dotnet.ActionOperatingSystems(),
		"artifacts-path": carapace.ActionDirectories(),
	})
}
