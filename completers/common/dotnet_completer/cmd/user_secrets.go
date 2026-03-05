package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var userSecretsCmd = &cobra.Command{
	Use:   "user-secrets",
	Short: "Manage user secrets",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(userSecretsCmd).Standalone()

	userSecretsCmd.PersistentFlags().String("project", "", "The path of the project to operate on")
	userSecretsCmd.PersistentFlags().StringP("id", "i", "", "The user secret ID to use")
	userSecretsCmd.PersistentFlags().StringP("configuration", "c", "", "The project configuration to use")
	rootCmd.AddCommand(userSecretsCmd)

	carapace.Gen(userSecretsCmd).FlagCompletion(carapace.ActionMap{
		"project": carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
	})
}
