package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var trace_startCmd = &cobra.Command{
	Use:   "start",
	Short: "Starts tracing",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(trace_startCmd).Standalone()

	trace_startCmd.Flags().String("capture", "", "Specifies whether packet capture is enabled")
	trace_startCmd.Flags().String("persistent", "", "Specifies whether the tracing session continues across reboots")
	trace_startCmd.Flags().String("maxSize", "", "Specifies the maximum size of the trace file in MB")
	trace_startCmd.Flags().String("fileMode", "", "Specifies the file logging mode")
	trace_startCmd.Flags().String("traceFile", "", "Specifies the output trace file location")
	trace_startCmd.Flags().String("report", "", "Specifies whether a report is generated")

	traceCmd.AddCommand(trace_startCmd)

	carapace.Gen(trace_startCmd).FlagCompletion(carapace.ActionMap{
		"capture":    carapace.ActionValues("yes", "no"),
		"persistent": carapace.ActionValues("yes", "no"),
		"fileMode":   carapace.ActionValues("single", "circular"),
		"traceFile":  carapace.ActionFiles(),
		"report":     carapace.ActionValues("yes", "no"),
	})
}
