package apply_for_n_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_loops/apply_for_n"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("loops/apply-for-n", apply_for_n.Plugin{})

	edge(t, "loops/apply-for-n: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for i := 0; i > 3; i-- {
	}
}
`)
		t.End()
	})
}
