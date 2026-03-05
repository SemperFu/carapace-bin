package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Deletes a package from a NuGet source",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_deleteCmd).Standalone()

	nuget_deleteCmd.Flags().StringP("source", "s", "", "Specifies the server URL")
	nuget_deleteCmd.Flags().BoolP("non-interactive", "n", false, "Do not prompt for user input")
	nuget_deleteCmd.Flags().StringP("api-key", "k", "", "The API key for the server")
	nuget_deleteCmd.Flags().Bool("force-english-output", false, "Forces the application to run using English")
	nugetCmd.AddCommand(nuget_deleteCmd)
}
