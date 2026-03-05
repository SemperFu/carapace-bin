package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var flagsCmd = &cobra.Command{
	Use:   "flags",
	Short: "Returns the flags on a registry key",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(flagsCmd).Standalone()

	flagsCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	flagsCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(flagsCmd)

	carapace.Gen(flagsCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
	)

	carapace.Gen(flagsCmd).PositionalAnyCompletion(
		carapace.ActionValues("DONT_VIRTUALIZE", "DONT_SILENT_FAIL", "RECURSE_FLAG"),
	)
}
