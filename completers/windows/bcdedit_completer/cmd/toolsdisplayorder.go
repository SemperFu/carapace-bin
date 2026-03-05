package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var toolsdisplayorderCmd = &cobra.Command{
	Use:   "toolsdisplayorder",
	Short: "Set the tools display order for the boot manager",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(toolsdisplayorderCmd).Standalone()

	toolsdisplayorderCmd.Flags().Bool("addfirst", false, "Add identifier to the beginning of the tools display order")
	toolsdisplayorderCmd.Flags().Bool("addlast", false, "Add identifier to the end of the tools display order")
	toolsdisplayorderCmd.Flags().Bool("remove", false, "Remove identifier from the tools display order")

	rootCmd.AddCommand(toolsdisplayorderCmd)

	carapace.Gen(toolsdisplayorderCmd).PositionalAnyCompletion(
		carapace.ActionValues().Usage("identifiers"),
	)
}
