package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var mirrorCmd = &cobra.Command{
	Use:   "mirror",
	Short: "Create a mirror of an entry in the store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mirrorCmd).Standalone()

	rootCmd.AddCommand(mirrorCmd)

	carapace.Gen(mirrorCmd).PositionalCompletion(
		carapace.ActionValues().Usage("identifier"),
	)
}
