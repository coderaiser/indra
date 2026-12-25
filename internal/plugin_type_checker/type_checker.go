package type_checker

import (
	"coderaiser/indra/internal/plugin_type_checker/add_missing_arrow"
	"coderaiser/indra/internal/plugin_type_checker/add_missing_colon"
	"coderaiser/indra/internal/plugin_type_checker/add_missing_spaces"
	"coderaiser/indra/internal/plugin_type_checker/apply"
	"coderaiser/indra/internal/plugin_type_checker/check_if_success_possible"
	"coderaiser/indra/internal/plugin_type_checker/check_type_passed"
	"coderaiser/indra/internal/plugin_type_checker/convert_arrow_to_checker"
	"coderaiser/indra/internal/plugin_type_checker/convert_to_create_type_checker"
	"coderaiser/indra/internal/plugin_type_checker/merge_tuples"
	"coderaiser/indra/internal/plugin_type_checker/remove_trailing_spaces"
	"coderaiser/indra/internal/plugin_type_checker/remove_useless_arrow"
	"coderaiser/indra/internal/plugin_type_checker/remove_useless_colon"
	"coderaiser/indra/internal/plugin_type_checker/remove_useless_not"
	"coderaiser/indra/internal/plugin_type_checker/remove_useless_path"
	"coderaiser/indra/internal/plugin_type_checker/remove_useless_spaces"
	"coderaiser/indra/internal/plugin_type_checker/remove_useless_success"
	"coderaiser/indra/internal/plugin_type_checker/reverse_comparison"
	"coderaiser/indra/types"
)

func Rules() []types.Rule {
	return []types.Rule{
		{Name: "convert-to-create-type-checker", Plugin: convert_to_create_type_checker.Plugin{}},
		{Name: "add-missing-arrow", Plugin: add_missing_arrow.Plugin{}},
		{Name: "add-missing-colon", Plugin: add_missing_colon.Plugin{}},
		{Name: "add-missing-spaces", Plugin: add_missing_spaces.Plugin{}},
		{Name: "check-if-success-possible", Plugin: check_if_success_possible.Plugin{}},
		{Name: "check-type-passed", Plugin: check_type_passed.Plugin{}},
		{Name: "remove-trailing-spaces", Plugin: remove_trailing_spaces.Plugin{}},
		{Name: "remove-useless-arrow", Plugin: remove_useless_arrow.Plugin{}},
		{Name: "remove-useless-not", Plugin: remove_useless_not.Plugin{}},
		{Name: "remove-useless-path", Plugin: remove_useless_path.Plugin{}},
		{Name: "remove-useless-spaces", Plugin: remove_useless_spaces.Plugin{}},
		{Name: "remove-useless-success", Plugin: remove_useless_success.Plugin{}},
		{Name: "merge-tuples", Plugin: merge_tuples.Plugin{}},
		{Name: "reverse-comparison", Plugin: reverse_comparison.Plugin{}},
		{Name: "remove-useless-colon", Plugin: remove_useless_colon.Plugin{}},
		{Name: "convert-arrow-to-checker", Plugin: convert_arrow_to_checker.Plugin{}},
		{Name: "apply", Plugin: apply.Plugin{}},
	}
}
