package dotnet

import "github.com/carapace-sh/carapace"

// ActionRollForwardPolicies completes roll-forward policies
//
//	LatestPatch
//	Minor
//	LatestMinor
//	Major
//	LatestMajor
//	Disable
func ActionRollForwardPolicies() carapace.Action {
	return carapace.ActionValues(
		"LatestPatch",
		"Minor",
		"LatestMinor",
		"Major",
		"LatestMajor",
		"Disable",
	).Tag("roll-forward policies")
}
