package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var solutionCmd = &cobra.Command{
	Use:   "solution",
	Short: "Commands for managing a .NET solution file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(solutionCmd).Standalone()

	rootCmd.AddCommand(solutionCmd)
}
