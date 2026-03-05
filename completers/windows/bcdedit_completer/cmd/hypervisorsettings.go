package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var hypervisorsettingsCmd = &cobra.Command{
	Use:   "hypervisorsettings",
	Short: "Set the hypervisor debugger settings",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(hypervisorsettingsCmd).Standalone()

	hypervisorsettingsCmd.Flags().String("hypervisordbgtype", "", "Hypervisor debugger type")
	hypervisorsettingsCmd.Flags().String("hypervisordbgport", "", "Hypervisor debug port")

	rootCmd.AddCommand(hypervisorsettingsCmd)

	carapace.Gen(hypervisorsettingsCmd).FlagCompletion(carapace.ActionMap{
		"hypervisordbgtype": carapace.ActionValues("serial", "1394", "net").Tag("debugger types"),
	})
}
