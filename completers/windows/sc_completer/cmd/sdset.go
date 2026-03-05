package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var sdsetCmd = &cobra.Command{
	Use:   "sdset",
	Short: "Sets a service's security descriptor using Service Descriptor Definition Language",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(sdsetCmd).Standalone()

	rootCmd.AddCommand(sdsetCmd)

	carapace.Gen(sdsetCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
		carapace.ActionValues().Usage("security descriptor"),
	)
}
