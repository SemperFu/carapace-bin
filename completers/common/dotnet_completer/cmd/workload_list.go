package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var workload_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List workloads available",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workload_listCmd).Standalone()

	workload_listCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	workloadCmd.AddCommand(workload_listCmd)

	carapace.Gen(workload_listCmd).FlagCompletion(carapace.ActionMap{
		"verbosity": dotnet.ActionVerbosityLevels(),
	})
}
