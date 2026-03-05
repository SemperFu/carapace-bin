package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var new_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Instantiate a template with given short name",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(new_createCmd).Standalone()

	new_createCmd.Flags().StringP("name", "n", "", "The name for the output")
	new_createCmd.Flags().StringP("output", "o", "", "Location to place the generated output")
	new_createCmd.Flags().Bool("dry-run", false, "Displays a summary of what would happen")
	new_createCmd.Flags().Bool("force", false, "Forces content to be generated")
	newCmd.AddCommand(new_createCmd)

	carapace.Gen(new_createCmd).FlagCompletion(carapace.ActionMap{
		"output": carapace.ActionDirectories(),
	})
}
