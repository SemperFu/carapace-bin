package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var movePaneCmd = &cobra.Command{
	Use:   "move-pane",
	Short: "Move a pane to another tab",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(movePaneCmd).Standalone()

	movePaneCmd.Flags().StringP("tab", "t", "", "Target tab index")
	rootCmd.AddCommand(movePaneCmd)
}
