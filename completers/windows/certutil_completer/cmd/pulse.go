package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pulseCmd = &cobra.Command{
	Use:   "pulse",
	Short: "Pulse autoenrollment events",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pulseCmd).Standalone()

	rootCmd.AddCommand(pulseCmd)
}
