package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var http_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Adds a configuration entry to a table",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(http_addCmd).Standalone()

	httpCmd.AddCommand(http_addCmd)

	carapace.Gen(http_addCmd).PositionalCompletion(
		carapace.ActionValues("urlacl", "sslcert", "iplisten", "timeout"),
	)
}
