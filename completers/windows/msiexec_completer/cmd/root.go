package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "msiexec",
	Short: "Windows Installer",
	Long:  "https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/msiexec",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().String("i", "", "Install a package")
	rootCmd.Flags().String("x", "", "Uninstall a package")
	rootCmd.Flags().String("a", "", "Administrative install")
	rootCmd.Flags().String("j", "", "Advertise product")
	rootCmd.Flags().String("f", "", "Repair an installation")
	rootCmd.Flags().String("p", "", "Apply a patch")
	rootCmd.Flags().String("q", "", "Set user interface level")
	rootCmd.Flags().String("l", "", "Logging options")
	rootCmd.Flags().String("log", "", "Log file path")
	rootCmd.Flags().String("n", "", "Product code")
	rootCmd.Flags().String("package", "", "Package path")
	rootCmd.Flags().Bool("passive", false, "Unattended mode")
	rootCmd.Flags().Bool("quiet", false, "Quiet mode")
	rootCmd.Flags().Bool("norestart", false, "Suppress restart")
	rootCmd.Flags().Bool("forcerestart", false, "Force restart after install")
	rootCmd.Flags().Bool("promptrestart", false, "Prompt before restart")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"i":       carapace.ActionFiles(".msi"),
		"a":       carapace.ActionFiles(".msi"),
		"p":       carapace.ActionFiles(".msp"),
		"log":     carapace.ActionFiles(),
		"package": carapace.ActionFiles(".msi"),
		"j":       carapace.ActionValues("u", "m").Tag("advertise targets"),
		"f":       carapace.ActionValues("p", "o", "e", "d", "c", "a", "u", "m", "s", "v").Tag("repair options"),
		"q":       carapace.ActionValues("n", "b", "r", "f").Tag("UI levels"),
	})
}
