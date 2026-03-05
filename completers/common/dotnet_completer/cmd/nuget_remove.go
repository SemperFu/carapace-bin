package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a NuGet source",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_removeCmd).Standalone()

	nuget_removeCmd.Flags().String("configfile", "", "The NuGet configuration file to apply")
	nugetCmd.AddCommand(nuget_removeCmd)

	carapace.Gen(nuget_removeCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
	})
}
