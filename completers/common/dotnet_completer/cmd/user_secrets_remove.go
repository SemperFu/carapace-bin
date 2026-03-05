package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var user_secrets_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an application secret",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(user_secrets_removeCmd).Standalone()

	userSecretsCmd.AddCommand(user_secrets_removeCmd)
}
