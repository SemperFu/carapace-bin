package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var vstestCmd = &cobra.Command{
	Use:   "vstest",
	Short: "Run Microsoft Test Engine (VSTest) commands",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(vstestCmd).Standalone()

	vstestCmd.Flags().String("tests", "", "Run tests with names that match the provided values")
	vstestCmd.Flags().String("testadapterpath", "", "Use custom test adapters from a given path")
	vstestCmd.Flags().String("platform", "", "Target platform architecture for test execution")
	vstestCmd.Flags().String("framework", "", "Target .NET Framework version for test execution")
	vstestCmd.Flags().String("logger", "", "Specify a logger for test results")
	vstestCmd.Flags().Bool("parallel", false, "Run tests in parallel")
	vstestCmd.Flags().String("testcasefilter", "", "Run tests that match the given expression")
	rootCmd.AddCommand(vstestCmd)

	carapace.Gen(vstestCmd).FlagCompletion(carapace.ActionMap{
		"testadapterpath": carapace.ActionDirectories(),
		"platform":        carapace.ActionValues("x86", "x64", "ARM"),
	})

	carapace.Gen(vstestCmd).PositionalCompletion(
		carapace.ActionFiles(".dll"),
	)
}
