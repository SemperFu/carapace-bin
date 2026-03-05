package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var buildServerCmd = &cobra.Command{
	Use:   "build-server",
	Short: "Interact with servers started by a build",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(buildServerCmd).Standalone()

	buildServerCmd.Flags().Bool("shutdown", false, "Shuts down build servers")
	rootCmd.AddCommand(buildServerCmd)
}
