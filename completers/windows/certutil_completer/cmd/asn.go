package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var asnCmd = &cobra.Command{
	Use:   "asn",
	Short: "Parse and display ASN.1 file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(asnCmd).Standalone()

	rootCmd.AddCommand(asnCmd)

	carapace.Gen(asnCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)
}
