package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var new_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed templates",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(new_listCmd).Standalone()

	new_listCmd.Flags().String("columns", "", "Columns to display in the output")
	new_listCmd.Flags().Bool("columns-all", false, "Display all columns in the output")
	newCmd.AddCommand(new_listCmd)
}
