package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var user_secrets_listCmd = &cobra.Command{
	Use:   "list",
	Short: "Lists all the application secrets",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(user_secrets_listCmd).Standalone()

	user_secrets_listCmd.Flags().Bool("json", false, "Show the secrets in JSON format")
	userSecretsCmd.AddCommand(user_secrets_listCmd)
}
