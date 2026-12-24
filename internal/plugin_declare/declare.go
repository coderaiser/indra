package declare

import (
	"coderaiser/indra/internal/plugin_declare/add_missing_import"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "add-missing-import", Plugin: add_missing_import.Plugin{}},
	}
}
