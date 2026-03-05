package wt

import "github.com/carapace-sh/carapace"

// ActionSizes completes common split sizes
//
//	0.5
//	0.25
func ActionSizes() carapace.Action {
	return carapace.ActionValues("0.5", "0.25", "0.75", "0.33", "0.67")
}
