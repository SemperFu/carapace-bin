package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var user_secrets_clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Delete all the application secrets",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(user_secrets_clearCmd).Standalone()

	userSecretsCmd.AddCommand(user_secrets_clearCmd)
}
