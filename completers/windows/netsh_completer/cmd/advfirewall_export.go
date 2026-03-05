package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Exports the current policy to a file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_exportCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_exportCmd)

	carapace.Gen(advfirewall_exportCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)
}
