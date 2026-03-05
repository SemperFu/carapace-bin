package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "bcdedit",
	Short: "Boot Configuration Data Editor",
	Long:  "https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/bcdedit",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().String("store", "", "Specifies the BCD store file")
	rootCmd.Flags().Bool("v", false, "Verbose mode")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"store": carapace.ActionFiles(),
	})
}
