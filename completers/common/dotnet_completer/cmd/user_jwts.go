package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var userJwtsCmd = &cobra.Command{
	Use:   "user-jwts",
	Short: "Manage JSON Web Tokens in development",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(userJwtsCmd).Standalone()

	userJwtsCmd.Flags().String("project", "", "The path of the project to operate on")
	rootCmd.AddCommand(userJwtsCmd)

	carapace.Gen(userJwtsCmd).FlagCompletion(carapace.ActionMap{
		"project": carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
	})
}
