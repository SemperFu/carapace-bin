package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var qprotectionCmd = &cobra.Command{
	Use:   "qprotection",
	Short: "Displays the protection level of a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(qprotectionCmd).Standalone()

	rootCmd.AddCommand(qprotectionCmd)

	carapace.Gen(qprotectionCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
