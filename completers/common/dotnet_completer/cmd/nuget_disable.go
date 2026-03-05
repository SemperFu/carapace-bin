package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_disableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable a NuGet source",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_disableCmd).Standalone()

	nuget_disableCmd.Flags().String("configfile", "", "The NuGet configuration file to apply")
	nugetCmd.AddCommand(nuget_disableCmd)

	carapace.Gen(nuget_disableCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
	})
}
