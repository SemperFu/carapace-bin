package reg

import "github.com/carapace-sh/carapace"

// ActionTypes completes registry value types
//
//	REG_SZ
//	REG_MULTI_SZ
//	REG_EXPAND_SZ
//	REG_DWORD
//	REG_QWORD
//	REG_BINARY
//	REG_NONE
func ActionTypes() carapace.Action {
	return carapace.ActionValues(
		"REG_SZ",
		"REG_MULTI_SZ",
		"REG_EXPAND_SZ",
		"REG_DWORD",
		"REG_QWORD",
		"REG_BINARY",
		"REG_NONE",
	).Tag("registry types")
}
