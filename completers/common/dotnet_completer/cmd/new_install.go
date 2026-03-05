package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var new_installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install a template package",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(new_installCmd).Standalone()

	new_installCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	new_installCmd.Flags().String("nuget-source", "", "Specifies a NuGet source to use")
	new_installCmd.Flags().Bool("force", false, "Forces content to be generated")
	newCmd.AddCommand(new_installCmd)
}
