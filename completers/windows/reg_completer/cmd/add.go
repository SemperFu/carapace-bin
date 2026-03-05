package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Adds a new subkey or entry to the registry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(addCmd).Standalone()

	addCmd.Flags().StringP("value", "v", "", "Specifies the name of the registry entry to add")
	addCmd.Flags().BoolP("value-empty", "e", false, "Specifies the default value")
	addCmd.Flags().StringP("type", "t", "", "Specifies the type for the registry entry")
	addCmd.Flags().StringP("separator", "s", "", "Specifies the separator character")
	addCmd.Flags().StringP("data", "d", "", "Specifies the data for the new registry entry")
	addCmd.Flags().BoolP("force", "f", false, "Adds the registry entry without prompting for confirmation")
	addCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	addCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(addCmd)

	carapace.Gen(addCmd).FlagCompletion(carapace.ActionMap{
		"type": reg.ActionTypes(),
	})

	carapace.Gen(addCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
	)
}
