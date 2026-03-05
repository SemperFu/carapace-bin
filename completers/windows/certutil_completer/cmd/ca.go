package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var caCmd = &cobra.Command{
	Use:   "ca",
	Short: "Display certification authority information",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(caCmd).Standalone()

	rootCmd.AddCommand(caCmd)
}
