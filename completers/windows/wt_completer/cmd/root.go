package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wt",
	Short: "Windows Terminal",
	Long:  "https://github.com/microsoft/terminal",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().BoolP("help", "h", false, "Show help information")
	rootCmd.Flags().Bool("version", false, "Display the version of the tool")
	rootCmd.Flags().BoolP("maximized", "M", false, "Launch maximized")
	rootCmd.Flags().BoolP("fullscreen", "F", false, "Launch fullscreen")
	rootCmd.Flags().BoolP("focus", "f", false, "Launch in focus mode")
	rootCmd.Flags().StringP("window", "w", "", "Target window (0, -1, new, last)")
	rootCmd.Flags().String("pos", "", "Position as x,y")
	rootCmd.Flags().String("size", "", "Size as columns,rows")
	rootCmd.Flags().StringP("title", "t", "", "Tab title")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"window": carapace.ActionValues("0", "-1", "new", "last"),
	})
}
