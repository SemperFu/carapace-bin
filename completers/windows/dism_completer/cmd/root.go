package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "dism",
	Short: "Deployment Image Servicing and Management",
	Long:  "https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/dism-image-management-command-line-options-s14",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	// Target flags
	rootCmd.Flags().Bool("Online", false, "Target the running operating system")
	rootCmd.Flags().String("Image", "", "Path to the root directory of an offline Windows image")

	// Image information
	rootCmd.Flags().Bool("Get-MountedImageInfo", false, "Displays information about mounted WIM and VHD images")
	rootCmd.Flags().Bool("Get-ImageInfo", false, "Displays information about images in a WIM or VHD file")

	// Image mount/unmount
	rootCmd.Flags().Bool("Mount-Image", false, "Mounts an image from a WIM or VHD file")
	rootCmd.Flags().Bool("Unmount-Image", false, "Unmounts a mounted WIM or VHD image")
	rootCmd.Flags().Bool("Remount-Image", false, "Recovers an orphaned image mount directory")
	rootCmd.Flags().Bool("Commit-Image", false, "Applies changes made to a mounted image")
	rootCmd.Flags().Bool("Discard", false, "Discards changes when unmounting an image")

	// Image capture/export/apply
	rootCmd.Flags().Bool("Capture-Image", false, "Captures an image of a drive to a new WIM file")
	rootCmd.Flags().Bool("Export-Image", false, "Exports a copy of an image to another file")
	rootCmd.Flags().Bool("Apply-Image", false, "Applies an image")

	// Cleanup
	rootCmd.Flags().Bool("Cleanup-Image", false, "Performs cleanup or recovery operations on the image")

	// Package operations
	rootCmd.Flags().Bool("Get-Packages", false, "Displays information about all packages in the image")
	rootCmd.Flags().Bool("Add-Package", false, "Adds packages to the image")
	rootCmd.Flags().Bool("Remove-Package", false, "Removes packages from the image")
	rootCmd.Flags().String("PackagePath", "", "Path to a cabinet file or a folder")

	// Feature operations
	rootCmd.Flags().Bool("Get-Features", false, "Displays information about all features in a package")
	rootCmd.Flags().Bool("Enable-Feature", false, "Enables a specific feature in the image")
	rootCmd.Flags().Bool("Disable-Feature", false, "Disables a specific feature in the image")
	rootCmd.Flags().String("FeatureName", "", "Name of the feature to enable or disable")

	// Capability operations
	rootCmd.Flags().Bool("Get-Capabilities", false, "Displays capabilities in the image")
	rootCmd.Flags().Bool("Add-Capability", false, "Adds a capability to the image")
	rootCmd.Flags().Bool("Remove-Capability", false, "Removes a capability from the image")
	rootCmd.Flags().String("CapabilityName", "", "Name of the capability")

	// Health operations
	rootCmd.Flags().Bool("RestoreHealth", false, "Scans the image for component store corruption and repairs it")
	rootCmd.Flags().Bool("ScanHealth", false, "Scans the image for component store corruption")
	rootCmd.Flags().Bool("CheckHealth", false, "Checks whether the image has been flagged as corrupted")
	rootCmd.Flags().String("Source", "", "Location of the files to use for the repair")
	rootCmd.Flags().Bool("LimitAccess", false, "Prevents DISM from contacting Windows Update")

	// Image file options
	rootCmd.Flags().String("ImageFile", "", "Path to WIM or VHD file")
	rootCmd.Flags().String("Index", "", "Index number of the image")
	rootCmd.Flags().String("Name", "", "Name of the image")
	rootCmd.Flags().String("Description", "", "Description of the image")
	rootCmd.Flags().Bool("WIMBoot", false, "Enables WIMBoot configuration")

	// General options
	rootCmd.Flags().Bool("Quiet", false, "Suppresses all output except error messages")
	rootCmd.Flags().Bool("NoRestart", false, "Suppresses automatic reboots and reboot prompts")
	rootCmd.Flags().String("LogPath", "", "Path to the log file")
	rootCmd.Flags().String("LogLevel", "", "Output level for the log (1-4)")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"Image":       carapace.ActionDirectories(),
		"PackagePath": carapace.ActionFiles(),
		"ImageFile":   carapace.ActionFiles(),
		"LogPath":     carapace.ActionFiles(),
		"LogLevel":    carapace.ActionValues("1", "2", "3", "4"),
	})
}
