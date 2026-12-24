package variables

import (
	"coderaiser/indra/internal/plugin_variables/remove_useless"
	"coderaiser/indra/internal/plugin_variables/remove_useless_duplicates"
	"coderaiser/indra/internal/plugin_variables/remove_useless_rename"
	"coderaiser/indra/internal/plugin_variables/reuse_duplicate_init"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "remove-useless", Plugin: remove_useless.Plugin{}},
		{Name: "remove-useless-duplicates", Plugin: remove_useless_duplicates.Plugin{}},
		{Name: "reuse-duplicate-init", Plugin: reuse_duplicate_init.Plugin{}},
		{Name: "remove-useless-rename", Plugin: remove_useless_rename.Plugin{}},
	}
}
