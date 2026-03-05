package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var publishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish a .NET project for deployment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(publishCmd).Standalone()

	publishCmd.Flags().Bool("ucr", false, "Use the current runtime as the target runtime")
	publishCmd.Flags().Bool("use-current-runtime", false, "Use the current runtime as the target runtime")
	publishCmd.Flags().StringP("output", "o", "", "The output directory to place the published artifacts in")
	publishCmd.Flags().String("artifacts-path", "", "The artifacts path")
	publishCmd.Flags().String("manifest", "", "The path to a target manifest file")
	publishCmd.Flags().Bool("no-build", false, "Do not build the project before publishing")
	publishCmd.Flags().Bool("sc", false, "Publish the .NET runtime with your application")
	publishCmd.Flags().Bool("self-contained", false, "Publish the .NET runtime with your application")
	publishCmd.Flags().Bool("no-self-contained", false, "Publish without the .NET runtime")
	publishCmd.Flags().StringP("runtime", "r", "", "The target runtime to publish for")
	publishCmd.Flags().StringP("arch", "a", "", "The target architecture")
	publishCmd.Flags().String("os", "", "The target operating system")
	publishCmd.Flags().StringP("configuration", "c", "", "The configuration to publish for")
	publishCmd.Flags().StringP("framework", "f", "", "The target framework to publish for")
	publishCmd.Flags().String("version-suffix", "", "Set the value of the $(VersionSuffix) property")
	publishCmd.Flags().Bool("no-restore", false, "Do not restore the project before building")
	publishCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	publishCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	publishCmd.Flags().Bool("disable-build-servers", false, "Force the command to ignore any persistent build servers")
	publishCmd.Flags().Bool("nologo", false, "Do not display the startup banner or the copyright message")
	publishCmd.Flags().Bool("no-logo", false, "Do not display the startup banner or the copyright message")
	rootCmd.AddCommand(publishCmd)

	carapace.Gen(publishCmd).FlagCompletion(carapace.ActionMap{
		"output":         carapace.ActionDirectories(),
		"artifacts-path": carapace.ActionDirectories(),
		"manifest":       carapace.ActionFiles(),
		"runtime":        dotnet.ActionRuntimeIdentifiers(),
		"arch":           dotnet.ActionArchitectures(),
		"os":             dotnet.ActionOperatingSystems(),
		"configuration":  dotnet.ActionConfigurations(),
		"verbosity":      dotnet.ActionVerbosityLevels(),
	})

	carapace.Gen(publishCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
