package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var httpCmd = &cobra.Command{
	Use:   "http",
	Short: "Changes to the HTTP context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(httpCmd).Standalone()

	rootCmd.AddCommand(httpCmd)
}
