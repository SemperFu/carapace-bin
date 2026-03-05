package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var http_flushCmd = &cobra.Command{
	Use:   "flush",
	Short: "Flushes internal data",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(http_flushCmd).Standalone()

	httpCmd.AddCommand(http_flushCmd)

	carapace.Gen(http_flushCmd).PositionalCompletion(
		carapace.ActionValues("logbuffer"),
	)
}
