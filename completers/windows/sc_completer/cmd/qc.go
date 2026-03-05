package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var qcCmd = &cobra.Command{
	Use:   "qc",
	Short: "Queries the configuration information for a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(qcCmd).Standalone()

	rootCmd.AddCommand(qcCmd)

	carapace.Gen(qcCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
