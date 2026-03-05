package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push a package to a NuGet source",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_pushCmd).Standalone()

	nuget_pushCmd.Flags().StringP("source", "s", "", "Specifies the server URL")
	nuget_pushCmd.Flags().String("symbol-source", "", "Specifies the symbol server URL")
	nuget_pushCmd.Flags().StringP("api-key", "k", "", "The API key for the server")
	nuget_pushCmd.Flags().String("symbol-api-key", "", "The API key for the symbol server")
	nuget_pushCmd.Flags().StringP("timeout", "t", "", "Timeout for pushing to a server in seconds")
	nuget_pushCmd.Flags().BoolP("disable-buffering", "d", false, "Disable buffering when pushing to an HTTP(S) server")
	nuget_pushCmd.Flags().BoolP("no-symbols", "n", false, "Do not push symbols")
	nuget_pushCmd.Flags().Bool("force-english-output", false, "Forces the application to run using English")
	nuget_pushCmd.Flags().Bool("skip-duplicate", false, "Skip duplicate packages")
	nugetCmd.AddCommand(nuget_pushCmd)

	carapace.Gen(nuget_pushCmd).PositionalCompletion(
		carapace.ActionFiles(".nupkg"),
	)
}
