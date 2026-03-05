package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Writes saved subkeys and entries back to the registry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(restoreCmd).Standalone()

	rootCmd.AddCommand(restoreCmd)

	carapace.Gen(restoreCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
		carapace.ActionFiles().Usage("FileName"),
	)
}
