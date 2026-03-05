package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var new_detailsCmd = &cobra.Command{
	Use:   "details",
	Short: "Display template package details",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(new_detailsCmd).Standalone()

	new_detailsCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	new_detailsCmd.Flags().String("nuget-source", "", "Specifies a NuGet source to use")
	newCmd.AddCommand(new_detailsCmd)
}
