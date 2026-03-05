package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var new_updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update installed template packages",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(new_updateCmd).Standalone()

	new_updateCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	new_updateCmd.Flags().String("nuget-source", "", "Specifies a NuGet source to use")
	newCmd.AddCommand(new_updateCmd)
}
