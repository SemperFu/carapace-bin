package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var workload_searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for available workloads",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workload_searchCmd).Standalone()

	workload_searchCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	workloadCmd.AddCommand(workload_searchCmd)

	carapace.Gen(workload_searchCmd).FlagCompletion(carapace.ActionMap{
		"verbosity": dotnet.ActionVerbosityLevels(),
	})
}
