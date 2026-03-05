package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var wlan_showCmd = &cobra.Command{
	Use:   "show",
	Short: "Displays wireless network information",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(wlan_showCmd).Standalone()

	wlanCmd.AddCommand(wlan_showCmd)

	carapace.Gen(wlan_showCmd).PositionalCompletion(
		carapace.ActionValues("profiles", "networks", "interfaces", "drivers", "all"),
	)
}
