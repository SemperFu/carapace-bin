package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var solution_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects in a solution file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(solution_listCmd).Standalone()

	solutionCmd.AddCommand(solution_listCmd)
}
