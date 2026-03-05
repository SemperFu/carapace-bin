package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var storeCmd = &cobra.Command{
	Use:   "store",
	Short: "Specify the BCD store to use",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(storeCmd).Standalone()

	rootCmd.AddCommand(storeCmd)

	carapace.Gen(storeCmd).PositionalCompletion(
		carapace.ActionFiles().Usage("store file"),
	)
}
