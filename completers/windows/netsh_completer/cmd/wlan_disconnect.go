package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var wlan_disconnectCmd = &cobra.Command{
	Use:   "disconnect",
	Short: "Disconnects from a wireless network",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(wlan_disconnectCmd).Standalone()

	wlan_disconnectCmd.Flags().StringP("interface", "i", "", "Name of the wireless interface")

	wlanCmd.AddCommand(wlan_disconnectCmd)
}
