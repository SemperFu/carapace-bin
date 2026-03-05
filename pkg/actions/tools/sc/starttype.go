package sc

import "github.com/carapace-sh/carapace"

// ActionStartTypes completes start types
//
//	boot
//	system
//	auto
//	demand
//	disabled
//	delayed-auto
func ActionStartTypes() carapace.Action {
	return carapace.ActionValues(
		"boot",
		"system",
		"auto",
		"demand",
		"disabled",
		"delayed-auto",
	).Tag("start types")
}
