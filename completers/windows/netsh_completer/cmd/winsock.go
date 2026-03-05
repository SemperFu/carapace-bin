package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var winsockCmd = &cobra.Command{
	Use:   "winsock",
	Short: "Changes to the Winsock context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(winsockCmd).Standalone()

	rootCmd.AddCommand(winsockCmd)
}
