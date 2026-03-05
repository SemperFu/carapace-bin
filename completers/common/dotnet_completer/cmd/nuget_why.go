package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_whyCmd = &cobra.Command{
	Use:   "why",
	Short: "Show the dependency graph for a package",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_whyCmd).Standalone()

	nuget_whyCmd.Flags().StringP("framework", "f", "", "The target framework")
	nugetCmd.AddCommand(nuget_whyCmd)

	carapace.Gen(nuget_whyCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
