package dotnet

import "github.com/carapace-sh/carapace"

// ActionRuntimeIdentifiers completes common runtime identifiers
//
//	win-x64
//	linux-x64
//	osx-x64
func ActionRuntimeIdentifiers() carapace.Action {
	return carapace.ActionValues(
		"win-x64",
		"win-x86",
		"win-arm64",
		"linux-x64",
		"linux-arm64",
		"linux-musl-x64",
		"linux-musl-arm64",
		"osx-x64",
		"osx-arm64",
	).Tag("runtime identifiers")
}
