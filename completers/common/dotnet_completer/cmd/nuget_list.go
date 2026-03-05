package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List NuGet sources",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_listCmd).Standalone()

	nuget_listCmd.Flags().String("format", "", "Output format (detailed or short)")
	nuget_listCmd.Flags().String("configfile", "", "The NuGet configuration file to apply")
	nugetCmd.AddCommand(nuget_listCmd)

	carapace.Gen(nuget_listCmd).FlagCompletion(carapace.ActionMap{
		"format":     carapace.ActionValues("detailed", "short"),
		"configfile": carapace.ActionFiles(),
	})
}
