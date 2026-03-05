package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var reference_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a project-to-project reference",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reference_addCmd).Standalone()

	reference_addCmd.Flags().StringP("framework", "f", "", "Add the reference only for a specific framework")
	reference_addCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	referenceCmd.AddCommand(reference_addCmd)

	carapace.Gen(reference_addCmd).PositionalCompletion(
		carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
	)
}
