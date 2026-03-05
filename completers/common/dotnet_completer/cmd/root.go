package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "dotnet",
	Short: ".NET CLI",
	Long:  "https://learn.microsoft.com/en-us/dotnet/core/tools/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.PersistentFlags().BoolP("diagnostics", "d", false, "Enable diagnostic output")
	rootCmd.PersistentFlags().BoolP("help", "h", false, "Show command line help")
	rootCmd.Flags().Bool("info", false, "Display .NET information")
	rootCmd.Flags().Bool("list-runtimes", false, "Display the installed runtimes")
	rootCmd.Flags().Bool("list-sdks", false, "Display the installed SDKs")
	rootCmd.Flags().BoolP("version", "v", false, "Display .NET SDK version in use")

	rootCmd.PersistentFlags().String("additionalprobingpath", "", "Path containing probing policy and assemblies to probe")
	rootCmd.PersistentFlags().String("additional-deps", "", "Path to additional deps.json file")
	rootCmd.PersistentFlags().String("depsfile", "", "Path to deps.json file")
	rootCmd.PersistentFlags().String("fx-version", "", "Version of the installed Shared Framework to use")
	rootCmd.PersistentFlags().String("roll-forward", "", "Roll forward to framework version")
	rootCmd.PersistentFlags().String("runtimeconfig", "", "Path to runtimeconfig.json file")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"additional-deps": carapace.ActionFiles(".json"),
		"depsfile":        carapace.ActionFiles(".json"),
		"roll-forward":    dotnet.ActionRollForwardPolicies(),
		"runtimeconfig":   carapace.ActionFiles(".json"),
	})
}
