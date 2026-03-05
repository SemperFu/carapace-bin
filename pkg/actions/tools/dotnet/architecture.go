package dotnet

import "github.com/carapace-sh/carapace"

// ActionArchitectures completes target architectures
//
//	x64
//	x86
//	arm64
//	arm
func ActionArchitectures() carapace.Action {
	return carapace.ActionValues(
		"x64",
		"x86",
		"arm64",
		"arm",
	).Tag("architectures")
}
