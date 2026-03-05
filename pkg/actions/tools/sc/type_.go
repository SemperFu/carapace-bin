package sc

import "github.com/carapace-sh/carapace"

// ActionServiceTypes completes service types
//
//	own
//	share
//	interact
//	kernel
//	filesys
//	rec
func ActionServiceTypes() carapace.Action {
	return carapace.ActionValues(
		"own",
		"share",
		"interact",
		"kernel",
		"filesys",
		"rec",
	).Tag("service types")
}
