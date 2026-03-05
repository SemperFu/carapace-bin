package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var trace_diagnoseCmd = &cobra.Command{
	Use:   "diagnose",
	Short: "Diagnoses a trace file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(trace_diagnoseCmd).Standalone()

	traceCmd.AddCommand(trace_diagnoseCmd)
}
