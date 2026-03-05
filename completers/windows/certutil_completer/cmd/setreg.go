package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var setregCmd = &cobra.Command{
	Use:   "setreg",
	Short: "Set registry values",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(setregCmd).Standalone()

	rootCmd.AddCommand(setregCmd)
}
