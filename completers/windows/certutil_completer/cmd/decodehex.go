package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var decodehexCmd = &cobra.Command{
	Use:   "decodehex",
	Short: "Decode a hexadecimal-encoded file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(decodehexCmd).Standalone()

	rootCmd.AddCommand(decodehexCmd)

	carapace.Gen(decodehexCmd).PositionalCompletion(
		carapace.ActionFiles(),
		carapace.ActionFiles(),
	)
}
