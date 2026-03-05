package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_enableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable a NuGet source",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_enableCmd).Standalone()

	nuget_enableCmd.Flags().String("configfile", "", "The NuGet configuration file to apply")
	nugetCmd.AddCommand(nuget_enableCmd)

	carapace.Gen(nuget_enableCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
	})
}
