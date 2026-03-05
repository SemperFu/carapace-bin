package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var enumCmd = &cobra.Command{
	Use:   "enum",
	Short: "List entries in the store",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(enumCmd).Standalone()

	rootCmd.AddCommand(enumCmd)

	carapace.Gen(enumCmd).PositionalCompletion(
		carapace.ActionValues("firmware", "osloader", "bootmgr", "bootapp", "resume", "inherit", "all").Usage("type").Tag("entry types"),
	)
}
