package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var new_searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for templates on NuGet.org",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(new_searchCmd).Standalone()

	new_searchCmd.Flags().String("columns", "", "Columns to display in the output")
	new_searchCmd.Flags().Bool("columns-all", false, "Display all columns in the output")
	newCmd.AddCommand(new_searchCmd)
}
