package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "netsh",
	Short: "Network Shell",
	Long:  "https://learn.microsoft.com/en-us/windows-server/networking/technologies/netsh/netsh",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringP("a", "a", "", "alias file")
	rootCmd.Flags().StringP("c", "c", "", "context")
	rootCmd.Flags().StringP("r", "r", "", "remote machine")
	rootCmd.Flags().StringP("u", "u", "", "username")
	rootCmd.Flags().StringP("p", "p", "", "password")
	rootCmd.Flags().StringP("f", "f", "", "script file")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"a": carapace.ActionFiles(),
		"f": carapace.ActionFiles(),
	})
}
