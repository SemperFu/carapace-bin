package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var workload_restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore workloads required by a project",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workload_restoreCmd).Standalone()

	workload_restoreCmd.Flags().String("configfile", "", "The NuGet configuration file to use")
	workload_restoreCmd.Flags().String("add-source", "", "Add an additional NuGet package source")
	workload_restoreCmd.Flags().Bool("disable-parallel", false, "Prevent restoring multiple projects in parallel")
	workload_restoreCmd.Flags().Bool("ignore-failed-sources", false, "Treat package source failures as warnings")
	workload_restoreCmd.Flags().Bool("no-cache", false, "Do not cache HTTP requests")
	workload_restoreCmd.Flags().Bool("interactive", false, "Allows the command to stop and wait for user input")
	workload_restoreCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	workloadCmd.AddCommand(workload_restoreCmd)

	carapace.Gen(workload_restoreCmd).FlagCompletion(carapace.ActionMap{
		"configfile": carapace.ActionFiles(),
		"verbosity":  dotnet.ActionVerbosityLevels(),
	})
}
