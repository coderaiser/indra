package remove_unreachable_code_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_code/remove_unreachable_code"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("code/remove-unreachable-code", remove_unreachable_code.Plugin{})

	edge(t, "code/remove-unreachable-code: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	a := 1
	<-c
	a.b()
	f(a)
}
`)
		t.End()
	})

	edge(t, "code/remove-unreachable-code: report: edge 1", func(t *T) {
		t.ReportCode(`package p

func f() {
	panic(a)
	b()
}
`, "remove unreachable code")
		t.End()
	})
}
