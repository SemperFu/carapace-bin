package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var trace_correlateCmd = &cobra.Command{
	Use:   "correlate",
	Short: "Correlates trace events with relevant system information",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(trace_correlateCmd).Standalone()

	traceCmd.AddCommand(trace_correlateCmd)
}
