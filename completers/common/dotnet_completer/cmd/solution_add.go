package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var solution_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add one or more projects to a solution file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(solution_addCmd).Standalone()

	solution_addCmd.Flags().Bool("in-root", false, "Place project in root of the solution")
	solution_addCmd.Flags().StringP("solution-folder", "s", "", "The destination solution folder path to add projects to")
	solutionCmd.AddCommand(solution_addCmd)

	carapace.Gen(solution_addCmd).FlagCompletion(carapace.ActionMap{
		"solution-folder": carapace.ActionDirectories(),
	})

	carapace.Gen(solution_addCmd).PositionalCompletion(
		carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
	)
}
