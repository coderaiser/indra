package remove_same_values_condition_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/remove_same_values_condition"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("conditions/remove-same-values-condition", remove_same_values_condition.Plugin{})

	edge(t, "conditions/remove-same-values-condition: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	if ok {
		a = b
	}
}
`)
		t.End()
	})

	edge(t, "conditions/remove-same-values-condition: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func f() {
	if a != b {
		c()
	}
}
`)
		t.End()
	})

	edge(t, "conditions/remove-same-values-condition: no report: edge 3", func(t *T) {
		t.NoReportCode(`package p

func f() {
	if a[0] != b {
		a[0] = b
	}
}
`)
		t.End()
	})
}
