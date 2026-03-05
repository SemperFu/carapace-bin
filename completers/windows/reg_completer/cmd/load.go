package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var loadCmd = &cobra.Command{
	Use:   "load",
	Short: "Writes saved subkeys and entries into a different subkey in the registry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(loadCmd).Standalone()

	rootCmd.AddCommand(loadCmd)

	carapace.Gen(loadCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
		carapace.ActionFiles().Usage("FileName"),
	)
}
