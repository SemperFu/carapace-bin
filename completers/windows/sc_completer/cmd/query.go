package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/sc"
	"github.com/spf13/cobra"
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Obtains and displays information about the specified service, driver, type of service, or type of driver",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(queryCmd).Standalone()

	queryCmd.Flags().String("type", "", "Specifies the type of services or drivers to enumerate")
	queryCmd.Flags().String("state", "", "Specifies the started state of the service")
	queryCmd.Flags().String("bufsize", "", "Specifies the size of the enumeration buffer")
	queryCmd.Flags().String("ri", "", "Specifies the resume index")
	queryCmd.Flags().String("group", "", "Specifies the service group to enumerate")

	rootCmd.AddCommand(queryCmd)

	carapace.Gen(queryCmd).FlagCompletion(carapace.ActionMap{
		"type":  carapace.ActionValues("driver", "service", "all", "interact"),
		"state": sc.ActionStates(),
	})

	carapace.Gen(queryCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
