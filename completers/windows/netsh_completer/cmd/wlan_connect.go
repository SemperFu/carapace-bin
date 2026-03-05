package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var wlan_connectCmd = &cobra.Command{
	Use:   "connect",
	Short: "Connects to a wireless network",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(wlan_connectCmd).Standalone()

	wlan_connectCmd.Flags().StringP("name", "n", "", "Name of the profile to connect with")
	wlan_connectCmd.Flags().String("ssid", "", "SSID of the wireless network")
	wlan_connectCmd.Flags().StringP("interface", "i", "", "Name of the wireless interface")

	wlanCmd.AddCommand(wlan_connectCmd)
}
