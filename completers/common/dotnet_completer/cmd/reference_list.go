package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var reference_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List project-to-project references",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reference_listCmd).Standalone()

	referenceCmd.AddCommand(reference_listCmd)

	carapace.Gen(reference_listCmd).PositionalCompletion(
		carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
	)
}
