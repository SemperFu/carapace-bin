package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var querylockCmd = &cobra.Command{
	Use:   "querylock",
	Short: "Queries and displays the lock status for the Service Control Manager database",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(querylockCmd).Standalone()

	rootCmd.AddCommand(querylockCmd)
}
