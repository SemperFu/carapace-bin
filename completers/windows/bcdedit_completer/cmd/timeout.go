package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var timeoutCmd = &cobra.Command{
	Use:   "timeout",
	Short: "Set the boot manager timeout value",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(timeoutCmd).Standalone()

	rootCmd.AddCommand(timeoutCmd)

	carapace.Gen(timeoutCmd).PositionalCompletion(
		carapace.ActionValues().Usage("seconds"),
	)
}
