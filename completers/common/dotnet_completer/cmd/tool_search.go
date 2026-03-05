package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var tool_searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search NuGet.org for .NET tools",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tool_searchCmd).Standalone()

	tool_searchCmd.Flags().Bool("detail", false, "Show detail results of the query")
	tool_searchCmd.Flags().String("skip", "", "The number of results to skip")
	tool_searchCmd.Flags().String("take", "", "The number of results to return")
	tool_searchCmd.Flags().Bool("prerelease", false, "Include prerelease packages")
	toolCmd.AddCommand(tool_searchCmd)
}
