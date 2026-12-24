package code

import (
	"coderaiser/indra/internal/plugin_code/merge_duplicate_functions"
	"coderaiser/indra/internal/plugin_code/remove_debugger"
	"coderaiser/indra/internal/plugin_code/remove_unreachable_code"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "remove-unreachable-code", Plugin: remove_unreachable_code.Plugin{}},
		{Name: "merge-duplicate-functions", Plugin: merge_duplicate_functions.Plugin{}},
		{Name: "remove-debugger", Plugin: remove_debugger.Plugin{}},
	}
}
