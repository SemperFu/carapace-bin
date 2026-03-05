package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Restore the state of the system store from a file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(importCmd).Standalone()

	importCmd.Flags().Bool("clean", false, "Delete all existing entries before import")

	rootCmd.AddCommand(importCmd)

	carapace.Gen(importCmd).PositionalCompletion(
		carapace.ActionFiles().Usage("filename"),
	)
}
