package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var fsiCmd = &cobra.Command{
	Use:   "fsi",
	Short: "Start F# Interactive / execute F# scripts",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(fsiCmd).Standalone()

	fsiCmd.Flags().Bool("use", false, "Use a specified file on startup")
	fsiCmd.Flags().Bool("exec", false, "Exit fsi after loading the files or running the script")
	fsiCmd.Flags().Bool("gui", false, "Enable GUI")
	fsiCmd.Flags().Bool("quiet", false, "Suppress fsi writing to stdout")
	rootCmd.AddCommand(fsiCmd)

	carapace.Gen(fsiCmd).PositionalCompletion(
		carapace.ActionFiles(".fsx", ".fs"),
	)
}
