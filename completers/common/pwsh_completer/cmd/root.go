package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/pwsh"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pwsh",
	Short: "PowerShell",
	Long:  "https://github.com/PowerShell/PowerShell",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().Bool("Version", false, "display version")
	rootCmd.Flags().BoolP("Help", "h", false, "show help")
	rootCmd.Flags().Bool("NoLogo", false, "hide banner")
	rootCmd.Flags().Bool("NoExit", false, "don't exit after running commands")
	rootCmd.Flags().Bool("NonInteractive", false, "no interactive prompt")
	rootCmd.Flags().Bool("NoProfile", false, "don't load profile")
	rootCmd.Flags().Bool("NoProfileLoadTime", false, "hide profile load time")
	rootCmd.Flags().String("OutputFormat", "", "output format")
	rootCmd.Flags().String("InputFormat", "", "input format")
	rootCmd.Flags().String("ExecutionPolicy", "", "execution policy")
	rootCmd.Flags().String("WorkingDirectory", "", "working directory")
	rootCmd.Flags().String("ConfigurationFile", "", "configuration file")
	rootCmd.Flags().StringP("File", "f", "", "script file")
	rootCmd.Flags().StringP("Command", "c", "", "command to execute")
	rootCmd.Flags().String("EncodedCommand", "", "base64 encoded command")
	rootCmd.Flags().String("ConfigurationName", "", "configuration name")
	rootCmd.Flags().String("CustomPipeName", "", "custom pipe name")
	rootCmd.Flags().BoolP("Login", "l", false, "login shell")
	rootCmd.Flags().Bool("SSHServerMode", false, "ssh server mode")
	rootCmd.Flags().BoolP("Interactive", "i", false, "interactive mode")
	rootCmd.Flags().String("WindowStyle", "", "window style (Windows only)")
	rootCmd.Flags().String("SettingsFile", "", "settings file")
	rootCmd.Flags().Bool("Stable", false, "stable")
	rootCmd.Flags().Bool("Preview", false, "preview")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"OutputFormat":    carapace.ActionValues("Text", "XML"),
		"InputFormat":     carapace.ActionValues("Text", "XML"),
		"ExecutionPolicy": pwsh.ActionExecutionPolicies(),
		"WorkingDirectory": carapace.ActionDirectories(),
		"ConfigurationFile": carapace.ActionFiles(),
		"File":            carapace.ActionFiles(),
		"WindowStyle":     carapace.ActionValues("Normal", "Minimized", "Maximized", "Hidden"),
		"SettingsFile":    carapace.ActionFiles(),
	})
}
