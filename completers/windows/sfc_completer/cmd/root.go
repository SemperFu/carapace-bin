package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "sfc",
	Short: "System File Checker",
	Long:  "https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().Bool("scannow", false, "Scans integrity of all protected system files and repairs files with problems")
	rootCmd.Flags().Bool("verifyonly", false, "Scans integrity of all protected system files without repair")
	rootCmd.Flags().String("scanfile", "", "Scans integrity of the specified file and repairs if problems are found")
	rootCmd.Flags().String("verifyfile", "", "Verifies the integrity of the specified file without repair")
	rootCmd.Flags().String("offbootdir", "", "Specifies the location of the offline boot directory")
	rootCmd.Flags().String("offwindir", "", "Specifies the location of the offline windows directory")
	rootCmd.Flags().String("offlogfile", "", "Specifies the path for the offline log file")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"scanfile":    carapace.ActionFiles(),
		"verifyfile":  carapace.ActionFiles(),
		"offbootdir":  carapace.ActionDirectories(),
		"offwindir":   carapace.ActionDirectories(),
		"offlogfile":  carapace.ActionFiles(),
	})
}
