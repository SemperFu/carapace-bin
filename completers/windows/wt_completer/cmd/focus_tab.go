package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var focusTabCmd = &cobra.Command{
	Use:   "focus-tab",
	Short: "Focus a tab",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(focusTabCmd).Standalone()

	focusTabCmd.Flags().StringP("target", "t", "", "Tab index")
	rootCmd.AddCommand(focusTabCmd)
}
