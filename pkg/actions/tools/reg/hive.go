package reg

import "github.com/carapace-sh/carapace"

// ActionHives completes registry hives
//
//	HKLM
//	HKCU
//	HKCR
//	HKU
//	HKCC
func ActionHives() carapace.Action {
	return carapace.ActionValues(
		"HKLM",
		"HKCU",
		"HKCR",
		"HKU",
		"HKCC",
	).Tag("registry hives")
}
