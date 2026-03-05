package certutil

import "github.com/carapace-sh/carapace"

// ActionEncodings completes certificate encodings
func ActionEncodings() carapace.Action {
	return carapace.ActionValues(
		"DER",
		"Base64",
		"PEM",
		"PKCS7",
	).Tag("encodings")
}
