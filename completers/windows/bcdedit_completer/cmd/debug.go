package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var debugCmd = &cobra.Command{
	Use:   "debug",
	Short: "Enable or disable the kernel debugger for a boot entry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(debugCmd).Standalone()

	rootCmd.AddCommand(debugCmd)

	carapace.Gen(debugCmd).PositionalCompletion(
		carapace.ActionValues().Usage("identifier"),
		carapace.ActionValues("on", "off").Usage("state").Tag("debug states"),
	)
}
