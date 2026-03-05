package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var deletevalueCmd = &cobra.Command{
	Use:   "deletevalue",
	Short: "Delete an element from a store entry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(deletevalueCmd).Standalone()

	rootCmd.AddCommand(deletevalueCmd)

	carapace.Gen(deletevalueCmd).PositionalCompletion(
		carapace.ActionValues().Usage("identifier"),
		carapace.ActionValues().Usage("datatype"),
	)
}
