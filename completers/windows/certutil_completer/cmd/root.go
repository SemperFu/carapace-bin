package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "certutil",
	Short: "Certificate utility",
	Long:  "https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/certutil",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.PersistentFlags().BoolP("f", "f", false, "Force overwrite")
	rootCmd.PersistentFlags().BoolP("v", "v", false, "Verbose")
	rootCmd.PersistentFlags().String("config", "", "CA config string")
	rootCmd.PersistentFlags().Bool("gmt", false, "Display times as GMT")
	rootCmd.PersistentFlags().Bool("seconds", false, "Display times with seconds")
	rootCmd.PersistentFlags().Bool("silent", false, "Silent mode")
	rootCmd.PersistentFlags().Bool("user", false, "Use user certificate store")
}
