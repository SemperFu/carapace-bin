package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a NuGet package to the local package folder",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_addCmd).Standalone()

	nuget_addCmd.Flags().StringP("source", "s", "", "Specifies the NuGet package source")
	nugetCmd.AddCommand(nuget_addCmd)

	carapace.Gen(nuget_addCmd).FlagCompletion(carapace.ActionMap{
		"source": carapace.ActionDirectories(),
	})
}
