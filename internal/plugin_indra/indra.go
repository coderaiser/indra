package plugin_indra

import (
	"coderaiser/indra/internal/plugin_indra/apply_compare"
	"coderaiser/indra/internal/plugin_indra/apply_exports_order"
	"coderaiser/indra/internal/plugin_indra/apply_fixture_name_to_message"
	"coderaiser/indra/internal/plugin_indra/apply_insert_after"
	"coderaiser/indra/internal/plugin_indra/apply_insert_before"
	"coderaiser/indra/internal/plugin_indra/apply_remove"
	"coderaiser/indra/internal/plugin_indra/apply_replace_with"
	"coderaiser/indra/internal/plugin_indra/convert_for_to_create"
	"coderaiser/indra/internal/plugin_indra/convert_inspect_to_traverse"
	"coderaiser/indra/internal/plugin_indra/remove_useless_match"
	"coderaiser/indra/internal/plugin_indra/replace_test_message"
	"coderaiser/indra/types"
)

// Rules returns the indra meta-rules. Enable via .indra.toml: "indra" = "on".
func Rules() []types.Rule {
	return []types.Rule{
		{Name: "remove-useless-match", Plugin: remove_useless_match.Plugin{}},
		{Name: "apply-exports-order", Plugin: apply_exports_order.Plugin{}},
		{Name: "convert-for-to-create-test", Plugin: convert_for_to_create.Plugin{}},
		{Name: "replace-test-message", Plugin: replace_test_message.Plugin{}},
		{Name: "apply-fixture-name-to-message", Plugin: apply_fixture_name_to_message.Plugin{}},
		{Name: "convert-inspect-to-traverse", Plugin: convert_inspect_to_traverse.Plugin{}},
		{Name: "apply-compare", Plugin: apply_compare.Plugin{}},
		{Name: "apply-insert-before", Plugin: apply_insert_before.Plugin{}},
		{Name: "apply-insert-after", Plugin: apply_insert_after.Plugin{}},
		{Name: "apply-remove", Plugin: apply_remove.Plugin{}},
		{Name: "apply-replace-with", Plugin: apply_replace_with.Plugin{}},
	}
}
