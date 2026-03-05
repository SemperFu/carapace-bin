package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var getregCmd = &cobra.Command{
	Use:   "getreg",
	Short: "Display registry values",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(getregCmd).Standalone()

	rootCmd.AddCommand(getregCmd)
}
