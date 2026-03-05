package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var qsidtypeCmd = &cobra.Command{
	Use:   "qsidtype",
	Short: "Displays the service SID type of a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(qsidtypeCmd).Standalone()

	rootCmd.AddCommand(qsidtypeCmd)

	carapace.Gen(qsidtypeCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
