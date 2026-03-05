package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var qprivilegesCmd = &cobra.Command{
	Use:   "qprivileges",
	Short: "Displays the privileges of a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(qprivilegesCmd).Standalone()

	rootCmd.AddCommand(qprivilegesCmd)

	carapace.Gen(qprivilegesCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
