package remove_useless_continue_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_loops/remove_useless_continue"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("loops/remove-useless-continue", remove_useless_continue.Plugin{})

	edge(t, "loops/remove-useless-continue: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for {
	}
}
`)
		t.End()
	})
}
