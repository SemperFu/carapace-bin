package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var dsdelCmd = &cobra.Command{
	Use:   "dsdel",
	Short: "Delete a certificate or CRL from Active Directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(dsdelCmd).Standalone()

	rootCmd.AddCommand(dsdelCmd)
}
