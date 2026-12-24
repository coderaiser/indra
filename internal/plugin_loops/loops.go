package loops

import (
	"coderaiser/indra/internal/plugin_loops/apply_for_n"
	"coderaiser/indra/internal/plugin_loops/convert_for_length_to_range"
	"coderaiser/indra/internal/plugin_loops/convert_from_while"
	"coderaiser/indra/internal/plugin_loops/remove_useless_continue"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "convert-for-length-to-range", Plugin: convert_for_length_to_range.Plugin{}},
		{Name: "apply-for-n", Plugin: apply_for_n.Plugin{}},
		{Name: "convert-from-while", Plugin: convert_from_while.Plugin{}},
		{Name: "remove-useless-continue", Plugin: remove_useless_continue.Plugin{}},
	}
}
