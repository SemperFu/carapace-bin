package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var solution_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove one or more projects from a solution file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(solution_removeCmd).Standalone()

	solutionCmd.AddCommand(solution_removeCmd)

	carapace.Gen(solution_removeCmd).PositionalCompletion(
		carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
	)
}
