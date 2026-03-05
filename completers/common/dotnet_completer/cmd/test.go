package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Run unit tests using the test runner",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(testCmd).Standalone()

	testCmd.Flags().StringP("settings", "s", "", "The settings file to use when running tests")
	testCmd.Flags().BoolP("list-tests", "t", false, "List the discovered tests")
	testCmd.Flags().StringP("environment", "e", "", "Sets the value of an environment variable")
	testCmd.Flags().String("filter", "", "An expression to filter tests")
	testCmd.Flags().String("test-adapter-path", "", "Use custom test adapters from a given path")
	testCmd.Flags().StringP("logger", "l", "", "The logger to use for test results")
	testCmd.Flags().StringP("output", "o", "", "The output directory to place built artifacts in")
	testCmd.Flags().String("artifacts-path", "", "The artifacts path")
	testCmd.Flags().StringP("diag", "d", "", "Enable diagnostic mode")
	testCmd.Flags().Bool("no-build", false, "Do not build the project before testing")
	testCmd.Flags().Bool("no-restore", false, "Do not restore the project before building")
	testCmd.Flags().StringP("configuration", "c", "", "The configuration to use for running tests")
	testCmd.Flags().String("collect", "", "Enable data collector for the test run")
	testCmd.Flags().StringP("framework", "f", "", "The target framework to run tests for")
	testCmd.Flags().StringP("runtime", "r", "", "The target runtime to test for")
	testCmd.Flags().Bool("blame", false, "Run tests in blame mode")
	testCmd.Flags().Bool("blame-crash", false, "Run tests in blame mode and collect crash dumps")
	testCmd.Flags().Bool("blame-hang", false, "Run tests in blame mode and collect hang dumps")
	testCmd.Flags().String("blame-hang-timeout", "", "Per-test timeout for blame hang mode")
	testCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	testCmd.Flags().StringP("arch", "a", "", "The target architecture")
	testCmd.Flags().String("os", "", "The target operating system")
	testCmd.Flags().Bool("disable-build-servers", false, "Force the command to ignore any persistent build servers")
	rootCmd.AddCommand(testCmd)

	carapace.Gen(testCmd).FlagCompletion(carapace.ActionMap{
		"settings":          carapace.ActionFiles(".runsettings"),
		"test-adapter-path": carapace.ActionDirectories(),
		"output":            carapace.ActionDirectories(),
		"artifacts-path":    carapace.ActionDirectories(),
		"diag":              carapace.ActionFiles(),
		"configuration":     dotnet.ActionConfigurations(),
		"runtime":           dotnet.ActionRuntimeIdentifiers(),
		"verbosity":         dotnet.ActionVerbosityLevels(),
		"arch":              dotnet.ActionArchitectures(),
		"os":                dotnet.ActionOperatingSystems(),
	})

	carapace.Gen(testCmd).PositionalCompletion(
		carapace.ActionFiles(".sln", ".csproj", ".fsproj", ".vbproj"),
	)
}
