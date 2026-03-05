package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_localsCmd = &cobra.Command{
	Use:   "locals",
	Short: "Clears or lists local NuGet resources",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_localsCmd).Standalone()

	nuget_localsCmd.Flags().Bool("clear", false, "Clear the selected local resource or cache")
	nuget_localsCmd.Flags().BoolP("list", "l", false, "List the selected local resource or cache")
	nuget_localsCmd.Flags().Bool("force-english-output", false, "Forces the application to run using English")
	nugetCmd.AddCommand(nuget_localsCmd)

	carapace.Gen(nuget_localsCmd).PositionalCompletion(
		carapace.ActionValues("all", "http-cache", "global-packages", "temp", "plugins-cache"),
	)
}
