package sc

import "github.com/carapace-sh/carapace"

// ActionStates completes states
//
//	active
//	inactive
//	all
func ActionStates() carapace.Action {
	return carapace.ActionValues(
		"active",
		"inactive",
		"all",
	).Tag("states")
}
