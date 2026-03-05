package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var new_uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall a template package",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(new_uninstallCmd).Standalone()

	newCmd.AddCommand(new_uninstallCmd)
}
