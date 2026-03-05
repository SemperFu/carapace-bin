package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var workload_updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update installed workloads",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workload_updateCmd).Standalone()

	workload_updateCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	workload_updateCmd.Flags().String("add-source", "", "Add an additional NuGet package source")
	workload_updateCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	workload_updateCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	workload_updateCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	workload_updateCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	workload_updateCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	workload_updateCmd.Flags().Bool("include-previews", false, "Include preview workloads")
	workload_updateCmd.Flags().String("temp-dir", "", "Specify the temporary directory")
	workloadCmd.AddCommand(workload_updateCmd)

	carapace.Gen(workload_updateCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
		"verbosity":  dotnet.ActionVerbosityLevels(),
		"temp-dir":   carapace.ActionDirectories(),
	})
}
