package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var dbgsettingsCmd = &cobra.Command{
	Use:   "dbgsettings",
	Short: "Set the global debugger settings",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(dbgsettingsCmd).Standalone()

	dbgsettingsCmd.Flags().String("debugport", "", "Debug port number")
	dbgsettingsCmd.Flags().String("baudrate", "", "Baud rate for serial debugging")
	dbgsettingsCmd.Flags().String("channel", "", "Channel for 1394 debugging")
	dbgsettingsCmd.Flags().String("targetname", "", "Target name for USB debugging")
	dbgsettingsCmd.Flags().String("hostip", "", "Host IP for network debugging")
	dbgsettingsCmd.Flags().String("port", "", "Port for network debugging")
	dbgsettingsCmd.Flags().String("key", "", "Encryption key for network debugging")

	rootCmd.AddCommand(dbgsettingsCmd)

	carapace.Gen(dbgsettingsCmd).PositionalCompletion(
		carapace.ActionValues("serial", "1394", "usb", "net", "local").Usage("debugger type").Tag("debugger types"),
	)
}
