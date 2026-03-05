package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an entry from the store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(deleteCmd).Standalone()

	deleteCmd.Flags().Bool("cleanup", false, "Delete the entry and remove from display order")
	deleteCmd.Flags().Bool("nocleanup", false, "Delete the entry without removing from display order")

	rootCmd.AddCommand(deleteCmd)

	carapace.Gen(deleteCmd).PositionalCompletion(
		carapace.ActionValues().Usage("identifier"),
	)
}
