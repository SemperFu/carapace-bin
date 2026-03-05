package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Deletes a subkey or entries from the registry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(deleteCmd).Standalone()

	deleteCmd.Flags().StringP("value", "v", "", "Specifies the name of the entry to delete")
	deleteCmd.Flags().BoolP("value-empty", "e", false, "Deletes the default value")
	deleteCmd.Flags().Bool("va", false, "Deletes all entries under the specified subkey")
	deleteCmd.Flags().BoolP("force", "f", false, "Deletes without prompting for confirmation")
	deleteCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	deleteCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(deleteCmd)

	carapace.Gen(deleteCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
	)
}
