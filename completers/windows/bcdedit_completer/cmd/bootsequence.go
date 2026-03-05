package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var bootsequenceCmd = &cobra.Command{
	Use:   "bootsequence",
	Short: "Set the one-time boot sequence for the boot manager",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(bootsequenceCmd).Standalone()

	bootsequenceCmd.Flags().Bool("addfirst", false, "Add identifier to the beginning of the boot sequence")
	bootsequenceCmd.Flags().Bool("addlast", false, "Add identifier to the end of the boot sequence")
	bootsequenceCmd.Flags().Bool("remove", false, "Remove identifier from the boot sequence")

	rootCmd.AddCommand(bootsequenceCmd)

	carapace.Gen(bootsequenceCmd).PositionalAnyCompletion(
		carapace.ActionValues().Usage("identifiers"),
	)
}
