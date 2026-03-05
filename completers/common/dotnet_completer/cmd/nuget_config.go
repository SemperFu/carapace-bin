package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_configCmd = &cobra.Command{
	Use:   "config",
	Short: "Gets or sets NuGet configuration values",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_configCmd).Standalone()

	nuget_configCmd.Flags().String("set", "", "Set a configuration value")
	nuget_configCmd.Flags().String("unset", "", "Remove a configuration value")
	nuget_configCmd.Flags().Bool("show", false, "Show all configuration values")
	nugetCmd.AddCommand(nuget_configCmd)
}
