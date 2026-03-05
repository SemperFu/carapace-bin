package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pauseCmd = &cobra.Command{
	Use:   "pause",
	Short: "Sends a PAUSE control request to a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pauseCmd).Standalone()

	rootCmd.AddCommand(pauseCmd)

	carapace.Gen(pauseCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
