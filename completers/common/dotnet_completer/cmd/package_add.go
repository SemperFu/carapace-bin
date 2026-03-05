package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var package_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a NuGet package reference to a project",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(package_addCmd).Standalone()

	package_addCmd.Flags().StringP("framework", "f", "", "Add the reference only for a specific framework")
	package_addCmd.Flags().Bool("no-restore", false, "Do not restore the project after adding the package")
	package_addCmd.Flags().StringP("source", "s", "", "The NuGet package source to use")
	package_addCmd.Flags().String("package-directory", "", "The directory to restore packages to")
	package_addCmd.Flags().BoolP("interactive", "n", false, "Allows the command to stop and wait for user input")
	package_addCmd.Flags().StringP("version", "v", "", "Version of the package to add")
	package_addCmd.Flags().Bool("prerelease", false, "Include prerelease packages")
	packageCmd.AddCommand(package_addCmd)

	carapace.Gen(package_addCmd).FlagCompletion(carapace.ActionMap{
		"package-directory": carapace.ActionDirectories(),
	})
}
