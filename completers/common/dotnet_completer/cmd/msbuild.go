package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var msbuildCmd = &cobra.Command{
	Use:   "msbuild",
	Short: "Run Microsoft Build Engine (MSBuild) commands",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(msbuildCmd).Standalone()

	msbuildCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	rootCmd.AddCommand(msbuildCmd)

	carapace.Gen(msbuildCmd).FlagCompletion(carapace.ActionMap{
		"verbosity": dotnet.ActionVerbosityLevels(),
	})
}
