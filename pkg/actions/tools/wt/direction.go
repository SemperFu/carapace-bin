package wt

import "github.com/carapace-sh/carapace"

// ActionDirections completes directions
//
//	left
//	right
func ActionDirections() carapace.Action {
	return carapace.ActionValues("left", "right", "up", "down")
}
