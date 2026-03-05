package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var emsCmd = &cobra.Command{
	Use:   "ems",
	Short: "Enable or disable Emergency Management Services for a boot entry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(emsCmd).Standalone()

	rootCmd.AddCommand(emsCmd)

	carapace.Gen(emsCmd).PositionalCompletion(
		carapace.ActionValues().Usage("identifier"),
		carapace.ActionValues("on", "off").Usage("state").Tag("EMS states"),
	)
}
