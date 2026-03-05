package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var copyCmd = &cobra.Command{
	Use:   "copy",
	Short: "Copies a registry entry to a specified location on the local or remote computer",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(copyCmd).Standalone()

	copyCmd.Flags().BoolP("subkeys", "s", false, "Copies all subkeys and entries")
	copyCmd.Flags().BoolP("force", "f", false, "Copies without prompting for confirmation")
	copyCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	copyCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(copyCmd)

	carapace.Gen(copyCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName1"),
		reg.ActionHives().Usage("KeyName2"),
	)
}
