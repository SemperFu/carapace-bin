package sc

import "github.com/carapace-sh/carapace"

// ActionErrorControls completes error controls
//
//	normal
//	severe
//	critical
//	ignore
func ActionErrorControls() carapace.Action {
	return carapace.ActionValues(
		"normal",
		"severe",
		"critical",
		"ignore",
	).Tag("error controls")
}
