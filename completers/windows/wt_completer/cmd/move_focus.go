package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/wt"
	"github.com/spf13/cobra"
)

var moveFocusCmd = &cobra.Command{
	Use:   "move-focus",
	Short: "Move focus between panes",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(moveFocusCmd).Standalone()

	moveFocusCmd.Flags().StringP("direction", "d", "", "Direction to move focus")
	rootCmd.AddCommand(moveFocusCmd)

	carapace.Gen(moveFocusCmd).FlagCompletion(carapace.ActionMap{
		"direction": wt.ActionDirections(),
	})
}
