package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var workload_installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install one or more workloads",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workload_installCmd).Standalone()

	workload_installCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	workload_installCmd.Flags().String("add-source", "", "Add an additional NuGet package source")
	workload_installCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	workload_installCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	workload_installCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	workload_installCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	workload_installCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	workload_installCmd.Flags().String("skip-manifest-update", "", "Skip updating the workload manifests")
	workload_installCmd.Flags().String("temp-dir", "", "Specify the temporary directory")
	workload_installCmd.Flags().Bool("include-previews", false, "Include preview workloads")
	workloadCmd.AddCommand(workload_installCmd)

	carapace.Gen(workload_installCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
		"verbosity":  dotnet.ActionVerbosityLevels(),
		"temp-dir":   carapace.ActionDirectories(),
	})
}
