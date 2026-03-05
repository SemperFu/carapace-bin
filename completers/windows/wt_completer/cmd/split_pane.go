package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/wt"
	"github.com/spf13/cobra"
)

var splitPaneCmd = &cobra.Command{
	Use:   "split-pane",
	Short: "Split the current pane",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(splitPaneCmd).Standalone()

	splitPaneCmd.Flags().BoolP("horizontal", "H", false, "Split horizontally")
	splitPaneCmd.Flags().BoolP("vertical", "V", false, "Split vertically")
	splitPaneCmd.Flags().StringP("profile", "p", "", "Profile name")
	splitPaneCmd.Flags().StringP("startingDirectory", "d", "", "Starting directory")
	splitPaneCmd.Flags().String("title", "", "Tab title")
	splitPaneCmd.Flags().String("tabColor", "", "Tab color as hex")
	splitPaneCmd.Flags().String("colorScheme", "", "Color scheme name")
	splitPaneCmd.Flags().StringP("size", "s", "", "Size of the new pane")
	splitPaneCmd.Flags().BoolP("duplicate", "D", false, "Duplicate the current pane")
	splitPaneCmd.Flags().Bool("suppressApplicationTitle", false, "Suppress application title")
	rootCmd.AddCommand(splitPaneCmd)

	carapace.Gen(splitPaneCmd).FlagCompletion(carapace.ActionMap{
		"size":              wt.ActionSizes(),
		"startingDirectory": carapace.ActionDirectories(),
	})
}
