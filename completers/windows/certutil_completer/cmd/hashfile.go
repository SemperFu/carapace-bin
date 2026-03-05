package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/certutil"
	"github.com/spf13/cobra"
)

var hashfileCmd = &cobra.Command{
	Use:   "hashfile",
	Short: "Compute and display a hash over a file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(hashfileCmd).Standalone()

	rootCmd.AddCommand(hashfileCmd)

	carapace.Gen(hashfileCmd).PositionalCompletion(
		carapace.ActionFiles(),
		certutil.ActionHashAlgorithms(),
	)
}
