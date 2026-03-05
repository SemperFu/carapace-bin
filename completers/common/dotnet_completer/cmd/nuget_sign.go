package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var nuget_signCmd = &cobra.Command{
	Use:   "sign",
	Short: "Sign a NuGet package",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(nuget_signCmd).Standalone()

	nuget_signCmd.Flags().String("certificate-path", "", "The file path to the certificate")
	nuget_signCmd.Flags().String("certificate-fingerprint", "", "SHA-1 fingerprint of the certificate")
	nuget_signCmd.Flags().StringP("output", "o", "", "The directory for the signed package")
	nuget_signCmd.Flags().String("timestamper", "", "URL to an RFC 3161 timestamping server")
	nuget_signCmd.Flags().StringP("verbosity", "v", "", "Set the verbosity level")
	nugetCmd.AddCommand(nuget_signCmd)

	carapace.Gen(nuget_signCmd).FlagCompletion(carapace.ActionMap{
		"certificate-path": carapace.ActionFiles(),
		"output":           carapace.ActionDirectories(),
	})

	carapace.Gen(nuget_signCmd).PositionalCompletion(
		carapace.ActionFiles(".nupkg"),
	)
}
