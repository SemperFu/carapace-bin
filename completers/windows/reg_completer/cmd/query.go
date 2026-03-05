package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/reg"
	"github.com/spf13/cobra"
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Returns a list of the next tier of subkeys and entries",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(queryCmd).Standalone()

	queryCmd.Flags().StringP("value", "v", "", "Specifies the registry value name to query")
	queryCmd.Flags().BoolP("value-empty", "e", false, "Queries the default value")
	queryCmd.Flags().BoolP("subkeys", "s", false, "Queries all subkeys and values recursively")
	queryCmd.Flags().StringP("find", "f", "", "Specifies the data or pattern to search for")
	queryCmd.Flags().BoolP("keys", "k", false, "Specifies to search in key names only")
	queryCmd.Flags().BoolP("data", "d", false, "Specifies to search in data only")
	queryCmd.Flags().BoolP("case", "c", false, "Specifies that the query is case sensitive")
	queryCmd.Flags().Bool("exact", false, "Specifies to return only exact matches")
	queryCmd.Flags().StringP("type", "t", "", "Specifies the registry type to search")
	queryCmd.Flags().BoolP("zero", "z", false, "Includes the numeric equivalent for the type in the search results")
	queryCmd.Flags().String("se", "", "Specifies the separator")
	queryCmd.Flags().Bool("reg:32", false, "Specifies the key should be accessed using the 32-bit registry view")
	queryCmd.Flags().Bool("reg:64", false, "Specifies the key should be accessed using the 64-bit registry view")

	rootCmd.AddCommand(queryCmd)

	carapace.Gen(queryCmd).FlagCompletion(carapace.ActionMap{
		"type": reg.ActionTypes(),
	})

	carapace.Gen(queryCmd).PositionalCompletion(
		reg.ActionHives().Usage("KeyName"),
	)
}
