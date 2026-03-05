package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new entry in the store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(createCmd).Standalone()

	createCmd.Flags().String("d", "", "Description for the new entry")
	createCmd.Flags().String("application", "", "Application type for the entry")

	rootCmd.AddCommand(createCmd)

	carapace.Gen(createCmd).FlagCompletion(carapace.ActionMap{
		"application": carapace.ActionValues("osloader", "bootsector", "bootapp", "startup", "resume", "memdiag").Tag("application types"),
	})
}
