package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/certutil"
	"github.com/spf13/cobra"
)

var storeCmd = &cobra.Command{
	Use:   "store",
	Short: "Dump certificate store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(storeCmd).Standalone()

	rootCmd.AddCommand(storeCmd)

	carapace.Gen(storeCmd).PositionalCompletion(
		certutil.ActionStoreNames(),
	)
}
