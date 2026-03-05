package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var workload_repairCmd = &cobra.Command{
	Use:   "repair",
	Short: "Repair workloads installations",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workload_repairCmd).Standalone()

	workload_repairCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	workload_repairCmd.Flags().String("add-source", "", "Add an additional NuGet package source")
	workload_repairCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	workload_repairCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	workload_repairCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	workload_repairCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	workload_repairCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	workloadCmd.AddCommand(workload_repairCmd)

	carapace.Gen(workload_repairCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
		"verbosity":  dotnet.ActionVerbosityLevels(),
	})
}
