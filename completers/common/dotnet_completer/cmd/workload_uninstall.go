package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var workload_uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall one or more workloads",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workload_uninstallCmd).Standalone()

	workload_uninstallCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	workloadCmd.AddCommand(workload_uninstallCmd)

	carapace.Gen(workload_uninstallCmd).FlagCompletion(carapace.ActionMap{
		"verbosity": dotnet.ActionVerbosityLevels(),
	})
}
