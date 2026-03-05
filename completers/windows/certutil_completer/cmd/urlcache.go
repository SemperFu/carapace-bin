package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var urlcacheCmd = &cobra.Command{
	Use:   "urlcache",
	Short: "Display or delete URL cache entries",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(urlcacheCmd).Standalone()

	rootCmd.AddCommand(urlcacheCmd)

	carapace.Gen(urlcacheCmd).PositionalCompletion(
		carapace.ActionValues("*"),
	)
}
