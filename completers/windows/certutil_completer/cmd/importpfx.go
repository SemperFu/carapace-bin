package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var importpfxCmd = &cobra.Command{
	Use:   "importpfx",
	Short: "Import certificate and private key from a PFX file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(importpfxCmd).Standalone()

	rootCmd.AddCommand(importpfxCmd)

	carapace.Gen(importpfxCmd).PositionalCompletion(
		carapace.ActionFiles(),
		carapace.ActionFiles(),
	)
}
