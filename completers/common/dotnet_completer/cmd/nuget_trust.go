package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_trustCmd = &cobra.Command{
	Use:   "trust",
	Short: "Manage the list of trusted signers",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_trustCmd).Standalone()

	nuget_trustCmd.Flags().String("configfile", "", "The NuGet configuration file to apply")
	nugetCmd.AddCommand(nuget_trustCmd)

	carapace.Gen(nuget_trustCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
	})
}
