package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var newTabCmd = &cobra.Command{
	Use:   "new-tab",
	Short: "Open a new tab",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(newTabCmd).Standalone()

	newTabCmd.Flags().StringP("profile", "p", "", "Profile name")
	newTabCmd.Flags().StringP("startingDirectory", "d", "", "Starting directory")
	newTabCmd.Flags().String("title", "", "Tab title")
	newTabCmd.Flags().String("tabColor", "", "Tab color as hex")
	newTabCmd.Flags().String("colorScheme", "", "Color scheme name")
	newTabCmd.Flags().Bool("suppressApplicationTitle", false, "Suppress application title")
	newTabCmd.Flags().Bool("appendCommandLine", false, "Append command line")
	rootCmd.AddCommand(newTabCmd)

	carapace.Gen(newTabCmd).FlagCompletion(carapace.ActionMap{
		"startingDirectory": carapace.ActionDirectories(),
	})

	carapace.Gen(newTabCmd).PositionalAnyCompletion(
		carapace.ActionValues(),
	)
}
