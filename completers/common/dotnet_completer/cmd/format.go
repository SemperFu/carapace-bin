package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var formatCmd = &cobra.Command{
	Use:   "format",
	Short: "Apply style preferences to a project or solution",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(formatCmd).Standalone()

	formatCmd.Flags().String("diagnostics", "", "A space-separated list of diagnostic IDs to use as a filter")
	formatCmd.Flags().String("severity", "", "The severity of diagnostics to fix")
	formatCmd.Flags().Bool("no-restore", false, "Do not restore the project before formatting")
	formatCmd.Flags().String("include", "", "A list of relative file or folder paths to include in formatting")
	formatCmd.Flags().String("exclude", "", "A list of relative file or folder paths to exclude from formatting")
	formatCmd.Flags().String("report", "", "Produces a format report json file in the given directory")
	formatCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	formatCmd.Flags().String("binarylog", "", "Log all project or solution load information to a binary log file")
	rootCmd.AddCommand(formatCmd)

	carapace.Gen(formatCmd).FlagCompletion(carapace.ActionMap{
		"severity":  carapace.ActionValues("info", "warning", "error"),
		"report":    carapace.ActionFiles(),
		"verbosity": dotnet.ActionVerbosityLevels(),
		"binarylog": carapace.ActionFiles(),
	})

	carapace.Gen(formatCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
