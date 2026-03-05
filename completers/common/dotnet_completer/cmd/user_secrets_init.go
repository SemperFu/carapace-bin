package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var user_secrets_initCmd = &cobra.Command{
	Use:   "init",
	Short: "Set a user secrets ID to enable secret storage",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(user_secrets_initCmd).Standalone()

	userSecretsCmd.AddCommand(user_secrets_initCmd)
}
