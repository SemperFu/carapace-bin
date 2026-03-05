package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var exportpfxCmd = &cobra.Command{
	Use:   "exportpfx",
	Short: "Export certificate and private key to a PFX file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(exportpfxCmd).Standalone()

	rootCmd.AddCommand(exportpfxCmd)

	carapace.Gen(exportpfxCmd).PositionalCompletion(
		carapace.ActionFiles(),
		carapace.ActionFiles(),
	)
}
