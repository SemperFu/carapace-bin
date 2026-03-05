package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/sc"
	"github.com/spf13/cobra"
)

var queryexCmd = &cobra.Command{
	Use:   "queryex",
	Short: "Obtains and displays extended information about the specified service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(queryexCmd).Standalone()

	queryexCmd.Flags().String("type", "", "Specifies the type of services or drivers to enumerate")
	queryexCmd.Flags().String("state", "", "Specifies the started state of the service")
	queryexCmd.Flags().String("bufsize", "", "Specifies the size of the enumeration buffer")
	queryexCmd.Flags().String("ri", "", "Specifies the resume index")
	queryexCmd.Flags().String("group", "", "Specifies the service group to enumerate")

	rootCmd.AddCommand(queryexCmd)

	carapace.Gen(queryexCmd).FlagCompletion(carapace.ActionMap{
		"type":  carapace.ActionValues("driver", "service", "all", "interact"),
		"state": sc.ActionStates(),
	})

	carapace.Gen(queryexCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
