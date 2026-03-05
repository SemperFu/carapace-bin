package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var user_secrets_setCmd = &cobra.Command{
	Use:   "set",
	Short: "Set an application secret",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(user_secrets_setCmd).Standalone()

	userSecretsCmd.AddCommand(user_secrets_setCmd)
}
