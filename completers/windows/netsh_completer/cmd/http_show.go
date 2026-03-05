package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var http_showCmd = &cobra.Command{
	Use:   "show",
	Short: "Displays information",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(http_showCmd).Standalone()

	httpCmd.AddCommand(http_showCmd)

	carapace.Gen(http_showCmd).PositionalCompletion(
		carapace.ActionValues("urlacl", "sslcert", "iplisten", "timeout", "cachestate", "servicestate"),
	)
}
