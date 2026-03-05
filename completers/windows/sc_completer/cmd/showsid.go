package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var showsidCmd = &cobra.Command{
	Use:   "showsid",
	Short: "Displays the service SID string corresponding to an arbitrary name",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(showsidCmd).Standalone()

	rootCmd.AddCommand(showsidCmd)

	carapace.Gen(showsidCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
