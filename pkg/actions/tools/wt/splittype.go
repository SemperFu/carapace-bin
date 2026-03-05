package wt

import "github.com/carapace-sh/carapace"

// ActionSplitTypes completes split types
//
//	auto
//	horizontal
func ActionSplitTypes() carapace.Action {
	return carapace.ActionValues("auto", "horizontal", "vertical")
}
