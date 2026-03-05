package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var catdbCmd = &cobra.Command{
	Use:   "catdb",
	Short: "Display catalog database",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(catdbCmd).Standalone()

	rootCmd.AddCommand(catdbCmd)

	carapace.Gen(catdbCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)
}
