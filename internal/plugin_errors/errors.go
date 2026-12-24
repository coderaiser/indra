package errors

import (
	"coderaiser/indra/internal/plugin_errors/apply_cause"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "apply-cause", Plugin: apply_cause.Plugin{}},
	}
}
