package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var devCertsCmd = &cobra.Command{
	Use:   "dev-certs",
	Short: "Create and manage development certificates",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(devCertsCmd).Standalone()

	devCertsCmd.Flags().Bool("https", false, "Create/manage HTTPS development certificates")
	devCertsCmd.Flags().Bool("trust", false, "Trust the certificate")
	devCertsCmd.Flags().Bool("clean", false, "Remove all HTTPS development certificates")
	devCertsCmd.Flags().Bool("check", false, "Check for the existence of the certificate")
	devCertsCmd.Flags().StringP("export-path", "e", "", "Export the certificate to a file")
	devCertsCmd.Flags().StringP("password", "p", "", "Password to use when exporting the certificate")
	devCertsCmd.Flags().String("format", "", "Export format (PFX or PEM)")
	rootCmd.AddCommand(devCertsCmd)

	carapace.Gen(devCertsCmd).FlagCompletion(carapace.ActionMap{
		"export-path": carapace.ActionFiles(),
		"format":      carapace.ActionValues("PFX", "PEM"),
	})
}
