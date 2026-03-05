package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var failureCmd = &cobra.Command{
	Use:   "failure",
	Short: "Specifies the action to take upon failure of a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(failureCmd).Standalone()

	failureCmd.Flags().String("reset", "", "Specifies the length of the period with no failures (in seconds)")
	failureCmd.Flags().String("reboot", "", "Specifies the broadcast message upon failure")
	failureCmd.Flags().String("command", "", "Specifies the command line to run upon failure")
	failureCmd.Flags().String("actions", "", "Specifies the failure actions and delay times")

	rootCmd.AddCommand(failureCmd)

	carapace.Gen(failureCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
