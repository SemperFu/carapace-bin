package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var package_searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for NuGet packages",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(package_searchCmd).Standalone()

	package_searchCmd.Flags().Bool("prerelease", false, "Include prerelease packages")
	package_searchCmd.Flags().String("source", "", "The NuGet source to use")
	package_searchCmd.Flags().Bool("exact-match", false, "Search using exact match")
	package_searchCmd.Flags().String("take", "", "The number of results to return")
	package_searchCmd.Flags().String("skip", "", "The number of results to skip")
	package_searchCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	package_searchCmd.Flags().String("configfile", "", "The NuGet configuration file to apply")
	package_searchCmd.Flags().String("format", "", "Output format")
	packageCmd.AddCommand(package_searchCmd)

	carapace.Gen(package_searchCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
		"format":     carapace.ActionValues("console", "json"),
	})
}
