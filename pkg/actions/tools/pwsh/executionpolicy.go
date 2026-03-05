package pwsh

import "github.com/carapace-sh/carapace"

// ActionExecutionPolicies completes PowerShell execution policies
//
//	AllSigned
//	Bypass
func ActionExecutionPolicies() carapace.Action {
	return carapace.ActionValues(
		"AllSigned",
		"Bypass",
		"Default",
		"RemoteSigned",
		"Restricted",
		"Undefined",
		"Unrestricted",
	)
}
