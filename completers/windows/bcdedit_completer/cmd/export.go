package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export the contents of the system store to a file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(exportCmd).Standalone()

	rootCmd.AddCommand(exportCmd)

	carapace.Gen(exportCmd).PositionalCompletion(
		carapace.ActionFiles().Usage("filename"),
	)
}
