package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/certutil"
	"github.com/spf13/cobra"
)

var addstoreCmd = &cobra.Command{
	Use:   "addstore",
	Short: "Add a certificate to a store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(addstoreCmd).Standalone()

	rootCmd.AddCommand(addstoreCmd)

	carapace.Gen(addstoreCmd).PositionalCompletion(
		certutil.ActionStoreNames(),
		carapace.ActionFiles(),
	)
}
