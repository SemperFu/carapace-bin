package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a NuGet source",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_updateCmd).Standalone()

	nuget_updateCmd.Flags().StringP("source", "s", "", "Path to the package source")
	nuget_updateCmd.Flags().StringP("username", "u", "", "Username to be used when connecting to the source")
	nuget_updateCmd.Flags().StringP("password", "p", "", "Password to be used when connecting to the source")
	nuget_updateCmd.Flags().Bool("store-password-in-clear-text", false, "Enables storing portable package source credentials")
	nuget_updateCmd.Flags().String("valid-authentication-types", "", "Comma-separated list of valid authentication types")
	nuget_updateCmd.Flags().String("configfile", "", "The NuGet configuration file to apply")
	nugetCmd.AddCommand(nuget_updateCmd)

	carapace.Gen(nuget_updateCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
	})
}
