package dotnet

import "github.com/carapace-sh/carapace"

// ActionConfigurations completes build configurations
//
//	Debug
//	Release
func ActionConfigurations() carapace.Action {
	return carapace.ActionValues(
		"Debug",
		"Release",
	).Tag("configurations")
}
