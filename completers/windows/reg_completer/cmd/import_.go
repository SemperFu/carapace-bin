package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Copies a file that contains exported registry subkeys, entries, and values into the local computer's registry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(importCmd).Standalone()

	importCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	importCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(importCmd)

	carapace.Gen(importCmd).PositionalCompletion(
		carapace.ActionFiles().Usage("FileName"),
	)
}
