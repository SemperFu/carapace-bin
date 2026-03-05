package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var unloadCmd = &cobra.Command{
	Use:   "unload",
	Short: "Removes a section of the registry that was loaded using the reg load operation",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(unloadCmd).Standalone()

	rootCmd.AddCommand(unloadCmd)

	carapace.Gen(unloadCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
	)
}
