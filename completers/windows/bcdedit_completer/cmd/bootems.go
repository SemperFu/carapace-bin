package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var bootemsCmd = &cobra.Command{
	Use:   "bootems",
	Short: "Enable or disable Emergency Management Services for a boot entry",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(bootemsCmd).Standalone()

	rootCmd.AddCommand(bootemsCmd)

	carapace.Gen(bootemsCmd).PositionalCompletion(
		carapace.ActionValues().Usage("identifier"),
		carapace.ActionValues("on", "off").Usage("state").Tag("EMS states"),
	)
}
