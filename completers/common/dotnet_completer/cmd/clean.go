package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean build outputs of a .NET project",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(cleanCmd).Standalone()

	cleanCmd.Flags().StringP("output", "o", "", "The directory containing the build artifacts to clean")
	cleanCmd.Flags().String("artifacts-path", "", "The artifacts path")
	cleanCmd.Flags().StringP("framework", "f", "", "The target framework to clean for")
	cleanCmd.Flags().StringP("runtime", "r", "", "The target runtime to clean for")
	cleanCmd.Flags().StringP("configuration", "c", "", "The configuration to clean for")
	cleanCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	cleanCmd.Flags().Bool("nologo", false, "Do not display the startup banner or the copyright message")
	cleanCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	rootCmd.AddCommand(cleanCmd)

	carapace.Gen(cleanCmd).FlagCompletion(carapace.ActionMap{
		"output":         carapace.ActionDirectories(),
		"artifacts-path": carapace.ActionDirectories(),
		"runtime":        dotnet.ActionRuntimeIdentifiers(),
		"configuration":  dotnet.ActionConfigurations(),
		"verbosity":      dotnet.ActionVerbosityLevels(),
	})

	carapace.Gen(cleanCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
