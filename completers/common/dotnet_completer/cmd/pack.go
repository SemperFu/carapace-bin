package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var packCmd = &cobra.Command{
	Use:   "pack",
	Short: "Create a NuGet package",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(packCmd).Standalone()

	packCmd.Flags().Bool("ucr", false, "Use the current runtime as the target runtime")
	packCmd.Flags().Bool("use-current-runtime", false, "Use the current runtime as the target runtime")
	packCmd.Flags().StringP("output", "o", "", "The output directory to place built packages in")
	packCmd.Flags().String("artifacts-path", "", "The artifacts path")
	packCmd.Flags().Bool("no-build", false, "Do not build the project before packing")
	packCmd.Flags().Bool("include-symbols", false, "Include packages with symbols")
	packCmd.Flags().Bool("include-source", false, "Include PDBs and source files")
	packCmd.Flags().Bool("sc", false, "Publish the .NET runtime with your application")
	packCmd.Flags().Bool("self-contained", false, "Publish the .NET runtime with your application")
	packCmd.Flags().Bool("no-self-contained", false, "Publish without the .NET runtime")
	packCmd.Flags().StringP("runtime", "r", "", "The target runtime to pack for")
	packCmd.Flags().StringP("arch", "a", "", "The target architecture")
	packCmd.Flags().String("os", "", "The target operating system")
	packCmd.Flags().StringP("configuration", "c", "", "The configuration to use for packing")
	packCmd.Flags().StringP("framework", "f", "", "The target framework to pack for")
	packCmd.Flags().String("version-suffix", "", "Set the value of the $(VersionSuffix) property")
	packCmd.Flags().Bool("no-restore", false, "Do not restore the project before building")
	packCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	packCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	packCmd.Flags().Bool("disable-build-servers", false, "Force the command to ignore any persistent build servers")
	packCmd.Flags().Bool("nologo", false, "Do not display the startup banner or the copyright message")
	packCmd.Flags().Bool("serviceable", false, "Set the serviceable flag in the package")
	rootCmd.AddCommand(packCmd)

	carapace.Gen(packCmd).FlagCompletion(carapace.ActionMap{
		"output":         carapace.ActionDirectories(),
		"artifacts-path": carapace.ActionDirectories(),
		"runtime":        dotnet.ActionRuntimeIdentifiers(),
		"arch":           dotnet.ActionArchitectures(),
		"os":             dotnet.ActionOperatingSystems(),
		"configuration":  dotnet.ActionConfigurations(),
		"verbosity":      dotnet.ActionVerbosityLevels(),
	})

	carapace.Gen(packCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
