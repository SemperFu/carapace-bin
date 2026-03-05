package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var sdshowCmd = &cobra.Command{
	Use:   "sdshow",
	Short: "Displays a service's security descriptor using Service Descriptor Definition Language",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(sdshowCmd).Standalone()

	rootCmd.AddCommand(sdshowCmd)

	carapace.Gen(sdshowCmd).PositionalCompletion(
		carapace.ActionValues().Usage("service name"),
	)
}
