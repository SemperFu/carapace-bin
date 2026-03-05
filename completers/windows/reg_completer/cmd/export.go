package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Copies the specified subkeys, entries, and values to a file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(exportCmd).Standalone()

	exportCmd.Flags().BoolP("yes", "y", false, "Overwrites without prompting for confirmation")
	exportCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	exportCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(exportCmd)

	carapace.Gen(exportCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
		carapace.ActionFiles().Usage("FileName"),
	)
}
