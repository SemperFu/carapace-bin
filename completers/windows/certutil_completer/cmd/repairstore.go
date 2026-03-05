package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/certutil"
	"github.com/spf13/cobra"
)

var repairstoreCmd = &cobra.Command{
	Use:   "repairstore",
	Short: "Repair key association in a certificate store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repairstoreCmd).Standalone()

	rootCmd.AddCommand(repairstoreCmd)

	carapace.Gen(repairstoreCmd).PositionalCompletion(
		certutil.ActionStoreNames(),
	)
}
