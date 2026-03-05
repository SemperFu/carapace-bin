package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var copyCmd = &cobra.Command{
	Use:   "copy",
	Short: "Make a copy of an entry in the store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(copyCmd).Standalone()

	copyCmd.Flags().String("d", "", "Description for the new entry")

	rootCmd.AddCommand(copyCmd)

	carapace.Gen(copyCmd).PositionalCompletion(
		carapace.ActionValues().Usage("identifier"),
	)
}
