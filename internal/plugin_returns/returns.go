package returns

import (
	"coderaiser/indra/internal/plugin_returns/apply_early"
	"coderaiser/indra/internal/plugin_returns/remove_useless"
	"coderaiser/indra/internal/plugin_returns/simplify_boolean"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "simplify-boolean", Plugin: simplify_boolean.Plugin{}},
		{Name: "remove-useless", Plugin: remove_useless.Plugin{}},
		{Name: "apply-early", Plugin: apply_early.Plugin{}},
	}
}
