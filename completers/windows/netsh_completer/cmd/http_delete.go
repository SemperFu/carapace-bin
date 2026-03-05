package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var http_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Deletes a configuration entry from a table",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(http_deleteCmd).Standalone()

	httpCmd.AddCommand(http_deleteCmd)

	carapace.Gen(http_deleteCmd).PositionalCompletion(
		carapace.ActionValues("urlacl", "sslcert", "iplisten", "timeout", "cache"),
	)
}
