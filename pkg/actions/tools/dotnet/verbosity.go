package dotnet

import "github.com/carapace-sh/carapace"

// ActionVerbosityLevels completes verbosity levels
//
//	quiet
//	minimal
//	normal
//	detailed
//	diagnostic
func ActionVerbosityLevels() carapace.Action {
	return carapace.ActionValues(
		"quiet",
		"minimal",
		"normal",
		"detailed",
		"diagnostic",
	).Tag("verbosity levels")
}
