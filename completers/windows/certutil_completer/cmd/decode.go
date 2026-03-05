package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var decodeCmd = &cobra.Command{
	Use:   "decode",
	Short: "Decode a Base64-encoded file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(decodeCmd).Standalone()

	rootCmd.AddCommand(decodeCmd)

	carapace.Gen(decodeCmd).PositionalCompletion(
		carapace.ActionFiles(),
		carapace.ActionFiles(),
	)
}
