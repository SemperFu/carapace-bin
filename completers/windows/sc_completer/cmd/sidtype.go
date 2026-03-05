package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var sidtypeCmd = &cobra.Command{
	Use:   "sidtype",
	Short: "Sets the service SID type of a service",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(sidtypeCmd).Standalone()

	rootCmd.AddCommand(sidtypeCmd)

	carapace.Gen(sidtypeCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
		carapace.ActionValues("none", "unrestricted", "restricted"),
	)
}
