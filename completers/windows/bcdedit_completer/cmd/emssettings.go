package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var emssettingsCmd = &cobra.Command{
	Use:   "emssettings",
	Short: "Set the global Emergency Management Services settings",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(emssettingsCmd).Standalone()

	emssettingsCmd.Flags().String("port", "", "Serial port for EMS")
	emssettingsCmd.Flags().String("baudrate", "", "Baud rate for EMS")

	rootCmd.AddCommand(emssettingsCmd)
}
