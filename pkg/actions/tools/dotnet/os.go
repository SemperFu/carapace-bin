package dotnet

import "github.com/carapace-sh/carapace"

// ActionOperatingSystems completes target operating systems
//
//	win
//	linux
//	osx
func ActionOperatingSystems() carapace.Action {
	return carapace.ActionValues(
		"win",
		"linux",
		"osx",
	).Tag("operating systems")
}
