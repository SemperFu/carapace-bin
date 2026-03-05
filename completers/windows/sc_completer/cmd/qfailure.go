package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var qfailureCmd = &cobra.Command{
	Use:   "qfailure",
	Short: "Displays the failure actions of a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(qfailureCmd).Standalone()

	rootCmd.AddCommand(qfailureCmd)

	carapace.Gen(qfailureCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
