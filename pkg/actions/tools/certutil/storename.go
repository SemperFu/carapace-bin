package certutil

import "github.com/carapace-sh/carapace"

// ActionStoreNames completes certificate store names
func ActionStoreNames() carapace.Action {
	return carapace.ActionValues(
		"My",
		"Root",
		"Trust",
		"CA",
		"AuthRoot",
		"TrustedPublisher",
		"Disallowed",
		"TrustedPeople",
	).Tag("store names")
}
