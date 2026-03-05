package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var wlan_setCmd = &cobra.Command{
	Use:   "set",
	Short: "Sets wireless network configuration",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(wlan_setCmd).Standalone()

	wlanCmd.AddCommand(wlan_setCmd)

	carapace.Gen(wlan_setCmd).PositionalCompletion(
		carapace.ActionValues("profileorder", "autoconfig", "blockednetworks"),
	)
}
