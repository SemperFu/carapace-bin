package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/certutil"
	"github.com/spf13/cobra"
)

var delstoreCmd = &cobra.Command{
	Use:   "delstore",
	Short: "Delete a certificate from a store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(delstoreCmd).Standalone()

	rootCmd.AddCommand(delstoreCmd)

	carapace.Gen(delstoreCmd).PositionalCompletion(
		certutil.ActionStoreNames(),
	)
}
