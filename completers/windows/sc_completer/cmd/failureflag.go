package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var failureflagCmd = &cobra.Command{
	Use:   "failureflag",
	Short: "Sets the failure actions flag of a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(failureflagCmd).Standalone()

	rootCmd.AddCommand(failureflagCmd)

	carapace.Gen(failureflagCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
