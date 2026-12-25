package remove_useless_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_returns/remove_useless"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("return/remove-useless", remove_useless.Plugin{})

	edge(t, "return/remove-useless: report: edge 1", func(t *T) {
		t.ReportCode(`package p

func f() {
	_ = func() {
		return
	}
}
`, "remove useless return")
		t.End()
	})
}
