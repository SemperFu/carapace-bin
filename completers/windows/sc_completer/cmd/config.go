package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/sc"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Modifies the value of a service's entries in the registry and in the Service Control Manager database",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(configCmd).Standalone()

	configCmd.Flags().String("type", "", "Specifies the service type")
	configCmd.Flags().String("start", "", "Specifies the start type for the service")
	configCmd.Flags().String("error", "", "Specifies the error control")
	configCmd.Flags().String("binpath", "", "Specifies a path to the service binary file")
	configCmd.Flags().String("group", "", "Specifies the group")
	configCmd.Flags().String("tag", "", "Specifies the tag")
	configCmd.Flags().String("depend", "", "Specifies the dependencies")
	configCmd.Flags().String("obj", "", "Specifies the account name")
	configCmd.Flags().String("displayname", "", "Specifies the display name")
	configCmd.Flags().String("password", "", "Specifies the password")

	rootCmd.AddCommand(configCmd)

	carapace.Gen(configCmd).FlagCompletion(carapace.ActionMap{
		"type":  sc.ActionServiceTypes(),
		"start": sc.ActionStartTypes(),
		"error": sc.ActionErrorControls(),
	})

	carapace.Gen(configCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
