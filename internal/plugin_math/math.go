package math

import (
	"coderaiser/indra/internal/plugin_math/apply_compound_assignment"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "apply-compound-assignment", Plugin: apply_compound_assignment.Plugin{}},
	}
}
