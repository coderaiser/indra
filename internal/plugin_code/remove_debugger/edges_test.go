package remove_debugger_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_code/remove_debugger"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("code/remove-debugger", remove_debugger.Plugin{})

	edge(t, "code/remove-debugger: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for ; ; println() {
	}
	<-c
}
`)
		t.End()
	})
}
