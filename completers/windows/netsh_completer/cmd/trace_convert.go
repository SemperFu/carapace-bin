package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var trace_convertCmd = &cobra.Command{
	Use:   "convert",
	Short: "Converts a trace file to an HTML report",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(trace_convertCmd).Standalone()

	trace_convertCmd.Flags().String("input", "", "Input ETL trace file")
	trace_convertCmd.Flags().String("output", "", "Output file")

	traceCmd.AddCommand(trace_convertCmd)

	carapace.Gen(trace_convertCmd).FlagCompletion(carapace.ActionMap{
		"input":  carapace.ActionFiles(),
		"output": carapace.ActionFiles(),
	})
}
