package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/certutil"
	"github.com/spf13/cobra"
)

var viewstoreCmd = &cobra.Command{
	Use:   "viewstore",
	Short: "Dump certificate store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(viewstoreCmd).Standalone()

	rootCmd.AddCommand(viewstoreCmd)

	carapace.Gen(viewstoreCmd).PositionalCompletion(
		certutil.ActionStoreNames(),
	)
}
