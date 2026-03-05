package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/sc"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Creates a subkey and entries for a service in the registry and in the Service Control Manager database",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(createCmd).Standalone()

	createCmd.Flags().String("type", "", "Specifies the service type")
	createCmd.Flags().String("start", "", "Specifies the start type for the service")
	createCmd.Flags().String("error", "", "Specifies the error control")
	createCmd.Flags().String("binpath", "", "Specifies a path to the service binary file")
	createCmd.Flags().String("group", "", "Specifies the group")
	createCmd.Flags().String("tag", "", "Specifies the tag")
	createCmd.Flags().String("depend", "", "Specifies the dependencies")
	createCmd.Flags().String("obj", "", "Specifies the account name")
	createCmd.Flags().String("displayname", "", "Specifies the display name")
	createCmd.Flags().String("password", "", "Specifies the password")

	rootCmd.AddCommand(createCmd)

	carapace.Gen(createCmd).FlagCompletion(carapace.ActionMap{
		"type":    sc.ActionServiceTypes(),
		"start":   sc.ActionStartTypes(),
		"error":   sc.ActionErrorControls(),
		"binpath": carapace.ActionFiles(),
	})

	carapace.Gen(createCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
