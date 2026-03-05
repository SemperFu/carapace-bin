package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var installcertCmd = &cobra.Command{
	Use:   "installcert",
	Short: "Install a certification authority certificate",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(installcertCmd).Standalone()

	rootCmd.AddCommand(installcertCmd)

	carapace.Gen(installcertCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)
}
