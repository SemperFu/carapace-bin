package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "icacls",
	Short: "Integrity Control Access Control Lists",
	Long:  "https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/icacls",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().String("grant", "", "Grant permissions (user:perm)")
	rootCmd.Flags().String("deny", "", "Deny permissions (user:perm)")
	rootCmd.Flags().String("remove", "", "Remove permissions for user")
	rootCmd.Flags().Bool("reset", false, "Reset ACLs to inherited permissions")
	rootCmd.Flags().String("setintegritylevel", "", "Set integrity level")
	rootCmd.Flags().String("save", "", "Save ACLs to file")
	rootCmd.Flags().String("restore", "", "Restore ACLs from file")
	rootCmd.Flags().String("setowner", "", "Set owner of matching items")
	rootCmd.Flags().String("inheritance", "", "Set inheritance mode")
	rootCmd.Flags().Bool("T", false, "Traverse subdirectories")
	rootCmd.Flags().Bool("C", false, "Continue on errors")
	rootCmd.Flags().Bool("L", false, "Operate on symbolic links")
	rootCmd.Flags().Bool("Q", false, "Suppress success messages")
	rootCmd.Flags().String("substituteif", "", "SID substitution")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"setintegritylevel": carapace.ActionValues("L", "M", "H").Tag("integrity levels"),
		"save":             carapace.ActionFiles(),
		"restore":          carapace.ActionFiles(),
		"inheritance":      carapace.ActionValues("e", "d", "r").Tag("inheritance modes"),
	})

	carapace.Gen(rootCmd).PositionalCompletion(
		carapace.ActionFiles().Usage("file or directory path"),
	)
}
