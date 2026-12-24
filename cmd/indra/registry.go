package main

import (
	engine_loader "coderaiser/indra/engine_loader"
	plugin_code "coderaiser/indra/internal/plugin_code"
	plugin_conditions "coderaiser/indra/internal/plugin_conditions"
	plugin_declare "coderaiser/indra/internal/plugin_declare"
	plugin_errors "coderaiser/indra/internal/plugin_errors"
	plugin_indra "coderaiser/indra/internal/plugin_indra"
	plugin_loops "coderaiser/indra/internal/plugin_loops"
	plugin_math "coderaiser/indra/internal/plugin_math"
	remove_unused_variables "coderaiser/indra/internal/plugin_remove_unused_variables"
	plugin_returns "coderaiser/indra/internal/plugin_returns"
	plugin_tape "coderaiser/indra/internal/plugin_tape"
	plugin_type_checker "coderaiser/indra/internal/plugin_type_checker"
	plugin_variables "coderaiser/indra/internal/plugin_variables"
)

// Registry is the single source of truth for all top-level plugins.
// Sub-plugins are owned by their group's Rules() func — not listed here.
// Adding a new standalone plugin: one line here.
// Adding a new sub-plugin: one entry in its group's Rules() + Plugin{} struct.
var Registry = []engine_loader.PluginFuncs{
	{Name: "tape", Rules: plugin_tape.Rules()},
	{Name: "indra", Rules: plugin_indra.Rules()},
	{Name: "conditions", Rules: plugin_conditions.Rules()},
	{Name: "remove-unused-variables", Plugin: remove_unused_variables.Plugin{}},
	{Name: "variables", Rules: plugin_variables.Rules()},
	{Name: "return", Rules: plugin_returns.Rules()},
	{Name: "loops", Rules: plugin_loops.Rules()},
	{Name: "code", Rules: plugin_code.Rules()},
	{Name: "math", Rules: plugin_math.Rules()},
	{Name: "errors", Rules: plugin_errors.Rules()},
	{Name: "type-checker", Rules: plugin_type_checker.Rules()},
	{Name: "declare", Rules: plugin_declare.Rules()},
}
