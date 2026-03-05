package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var controlCmd = &cobra.Command{
	Use:   "control",
	Short: "Sends a control to a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(controlCmd).Standalone()

	rootCmd.AddCommand(controlCmd)

	carapace.Gen(controlCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
		carapace.ActionValues().Usage("control code"),
	)
}
