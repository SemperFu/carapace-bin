package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var encodeCmd = &cobra.Command{
	Use:   "encode",
	Short: "Encode a file to Base64",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(encodeCmd).Standalone()

	rootCmd.AddCommand(encodeCmd)

	carapace.Gen(encodeCmd).PositionalCompletion(
		carapace.ActionFiles(),
		carapace.ActionFiles(),
	)
}
