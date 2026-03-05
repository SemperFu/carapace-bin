package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var bootCmd = &cobra.Command{
	Use:   "boot",
	Short: "Indicates whether the last boot should be saved as the last-known-good boot configuration",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(bootCmd).Standalone()

	rootCmd.AddCommand(bootCmd)

	carapace.Gen(bootCmd).PositionalCompletion(
		carapace.ActionValues("ok", "bad"),
	)
}
