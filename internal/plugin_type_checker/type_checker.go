package type_checker

import (
	"coderaiser/indra/internal/plugin_type_checker/convert_to_create_type_checker"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "convert-to-create-type-checker", Plugin: convert_to_create_type_checker.Plugin{}},
	}
}
