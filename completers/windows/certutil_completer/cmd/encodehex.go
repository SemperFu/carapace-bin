package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var encodehexCmd = &cobra.Command{
	Use:   "encodehex",
	Short: "Encode a file to hexadecimal",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(encodehexCmd).Standalone()

	rootCmd.AddCommand(encodehexCmd)

	carapace.Gen(encodehexCmd).PositionalCompletion(
		carapace.ActionFiles(),
		carapace.ActionFiles(),
	)
}
