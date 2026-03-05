package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var advfirewall_importCmd = &cobra.Command{
	Use:   "import",
	Short: "Imports a policy file into the current policy store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(advfirewall_importCmd).Standalone()

	advfirewallCmd.AddCommand(advfirewall_importCmd)

	carapace.Gen(advfirewall_importCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)
}
