package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var saveCmd = &cobra.Command{
	Use:   "save",
	Short: "Saves a copy of specified subkeys, entries, and values of the registry in a specified file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(saveCmd).Standalone()

	saveCmd.Flags().BoolP("yes", "y", false, "Overwrites without prompting for confirmation")

	rootCmd.AddCommand(saveCmd)

	carapace.Gen(saveCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
		carapace.ActionFiles().Usage("FileName"),
	)
}
