package remove_useless_duplicates_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_variables/remove_useless_duplicates"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("variables/remove-useless-duplicates", remove_useless_duplicates.Plugin{})

	edge(t, "variables/remove-useless-duplicates: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	a = 1
	b := 2
}
`)
		t.End()
	})
}
