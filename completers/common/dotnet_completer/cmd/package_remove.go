package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var package_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a NuGet package reference from a project",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(package_removeCmd).Standalone()

	package_removeCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	packageCmd.AddCommand(package_removeCmd)
}
