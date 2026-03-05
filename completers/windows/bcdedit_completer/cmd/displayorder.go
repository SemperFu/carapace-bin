package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var displayorderCmd = &cobra.Command{
	Use:   "displayorder",
	Short: "Set the display order for the boot manager",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(displayorderCmd).Standalone()

	displayorderCmd.Flags().Bool("addfirst", false, "Add identifier to the beginning of the display order")
	displayorderCmd.Flags().Bool("addlast", false, "Add identifier to the end of the display order")
	displayorderCmd.Flags().Bool("remove", false, "Remove identifier from the display order")

	rootCmd.AddCommand(displayorderCmd)

	carapace.Gen(displayorderCmd).PositionalAnyCompletion(
		carapace.ActionValues().Usage("identifiers"),
	)
}
