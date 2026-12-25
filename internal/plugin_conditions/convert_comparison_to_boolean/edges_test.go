package convert_comparison_to_boolean_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/convert_comparison_to_boolean"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("conditions/convert-comparison-to-boolean", convert_comparison_to_boolean.Plugin{})

	edge(t, "conditions/convert-comparison-to-boolean: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	var a, b int
	_ = a == b
}
`)
		t.End()
	})

	edge(t, "conditions/convert-comparison-to-boolean: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func f() {
	_ = x == true
}
`)
		t.End()
	})

	edge(t, "conditions/convert-comparison-to-boolean: report: edge 1", func(t *T) {
		t.ReportCode(`package p

func f() {
	var a bool
	_ = true == a
}
`, "convert comparison to boolean")
		t.End()
	})
}
