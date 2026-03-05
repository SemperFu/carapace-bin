package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var reference_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a project-to-project reference",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reference_removeCmd).Standalone()

	reference_removeCmd.Flags().StringP("framework", "f", "", "Remove the reference only for a specific framework")
	referenceCmd.AddCommand(reference_removeCmd)

	carapace.Gen(reference_removeCmd).PositionalCompletion(
		carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
	)
}
