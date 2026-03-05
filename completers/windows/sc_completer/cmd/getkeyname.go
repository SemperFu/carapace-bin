package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var getkeynameCmd = &cobra.Command{
	Use:   "getkeyname",
	Short: "Gets the key name associated with a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(getkeynameCmd).Standalone()

	rootCmd.AddCommand(getkeynameCmd)

	carapace.Gen(getkeynameCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
