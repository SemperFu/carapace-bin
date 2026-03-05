package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/dotnet"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Start a file watcher that runs a command when files change",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(watchCmd).Standalone()

	watchCmd.Flags().String("project", "", "The project to watch")
	watchCmd.Flags().Bool("quiet", false, "Suppress all output to console except warnings and errors")
	watchCmd.Flags().Bool("verbose", false, "Show verbose output")
	watchCmd.Flags().Bool("list", false, "List all discovered files without starting the watcher")
	watchCmd.Flags().Bool("no-hot-reload", false, "Suppress hot reload for supported apps")
	watchCmd.Flags().Bool("non-interactive", false, "Runs dotnet-watch in non-interactive mode")
	watchCmd.Flags().StringP("verbosity", "v", "", "Set the MSBuild verbosity level")
	rootCmd.AddCommand(watchCmd)

	carapace.Gen(watchCmd).FlagCompletion(carapace.ActionMap{
		"project":   carapace.ActionFiles(".csproj", ".fsproj", ".vbproj"),
		"verbosity": dotnet.ActionVerbosityLevels(),
	})
}
