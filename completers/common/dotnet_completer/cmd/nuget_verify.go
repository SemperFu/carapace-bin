package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify a signed NuGet package",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_verifyCmd).Standalone()

	nuget_verifyCmd.Flags().Bool("all", false, "Verify all signatures on the package")
	nuget_verifyCmd.Flags().String("certificate-fingerprint", "", "Verify that the signer certificate matches")
	nuget_verifyCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	nugetCmd.AddCommand(nuget_verifyCmd)

	carapace.Gen(nuget_verifyCmd).PositionalCompletion(
		carapace.ActionFiles(".nupkg"),
	)
}
