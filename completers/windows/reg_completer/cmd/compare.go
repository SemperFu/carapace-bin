package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Compares specified registry subkeys or entries",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(compareCmd).Standalone()

	compareCmd.Flags().StringP("value", "v", "", "Specifies the name of the value to compare")
	compareCmd.Flags().BoolP("value-empty", "e", false, "Specifies the default value")
	compareCmd.Flags().BoolP("subkeys", "s", false, "Compares all subkeys and entries")
	compareCmd.Flags().Bool("oa", false, "Specifies that all differences and matches are displayed")
	compareCmd.Flags().Bool("od", false, "Specifies that only differences are displayed")
	compareCmd.Flags().Bool("os", false, "Specifies that only matches are displayed")
	compareCmd.Flags().Bool("on", false, "Specifies that nothing is displayed")
	compareCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	compareCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(compareCmd)

	carapace.Gen(compareCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName1"),
		reg.ActionHives().Usage("KeyName2"),
	)
}
