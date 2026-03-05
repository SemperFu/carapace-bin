package certutil

import "github.com/carapace-sh/carapace"

// ActionHashAlgorithms completes hash algorithms
func ActionHashAlgorithms() carapace.Action {
	return carapace.ActionValues(
		"MD2",
		"MD4",
		"MD5",
		"SHA1",
		"SHA256",
		"SHA384",
		"SHA512",
	).Tag("hash algorithms")
}
