package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var dspublishCmd = &cobra.Command{
	Use:   "dspublish",
	Short: "Publish a certificate or CRL to Active Directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(dspublishCmd).Standalone()

	rootCmd.AddCommand(dspublishCmd)

	carapace.Gen(dspublishCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)
}
