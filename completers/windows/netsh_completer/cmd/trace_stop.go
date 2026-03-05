package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var trace_stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stops tracing",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(trace_stopCmd).Standalone()

	traceCmd.AddCommand(trace_stopCmd)
}
