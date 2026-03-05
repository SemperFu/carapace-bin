package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build a .NET project",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(buildCmd).Standalone()

	buildCmd.Flags().Bool("ucr", false, "Use the current runtime as the target runtime")
	buildCmd.Flags().Bool("use-current-runtime", false, "Use the current runtime as the target runtime")
	buildCmd.Flags().StringP("framework", "f", "", "The target framework to build for")
	buildCmd.Flags().StringP("configuration", "c", "", "The configuration to use for building the project")
	buildCmd.Flags().String("version-suffix", "", "Set the value of the $(VersionSuffix) property")
	buildCmd.Flags().Bool("no-restore", false, "Do not restore the project before building")
	buildCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	buildCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	buildCmd.Flags().StringP("output", "o", "", "The output directory to place built artifacts in")
	buildCmd.Flags().String("artifacts-path", "", "The artifacts path")
	buildCmd.Flags().Bool("no-incremental", false, "Do not use incremental building")
	buildCmd.Flags().Bool("no-dependencies", false, "Do not build project-to-project references")
	buildCmd.Flags().Bool("nologo", false, "Do not display the startup banner or the copyright message")
	buildCmd.Flags().Bool("no-logo", false, "Do not display the startup banner or the copyright message")
	buildCmd.Flags().Bool("sc", false, "Publish the .NET runtime with your application")
	buildCmd.Flags().Bool("self-contained", false, "Publish the .NET runtime with your application")
	buildCmd.Flags().Bool("no-self-contained", false, "Publish without the .NET runtime")
	buildCmd.Flags().StringP("runtime", "r", "", "The target runtime to build for")
	buildCmd.Flags().StringP("arch", "a", "", "The target architecture")
	buildCmd.Flags().String("os", "", "The target operating system")
	buildCmd.Flags().Bool("disable-build-servers", false, "Force the command to ignore any persistent build servers")
	rootCmd.AddCommand(buildCmd)

	carapace.Gen(buildCmd).FlagCompletion(carapace.ActionMap{
		"configuration":  dotnet.ActionConfigurations(),
		"verbosity":      dotnet.ActionVerbosityLevels(),
		"output":         carapace.ActionDirectories(),
		"artifacts-path": carapace.ActionDirectories(),
		"runtime":        dotnet.ActionRuntimeIdentifiers(),
		"arch":           dotnet.ActionArchitectures(),
		"os":             dotnet.ActionOperatingSystems(),
	})

	carapace.Gen(buildCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
