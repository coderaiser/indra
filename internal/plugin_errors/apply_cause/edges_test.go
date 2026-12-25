package apply_cause_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_errors/apply_cause"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("errors/apply-cause", apply_cause.Plugin{})

	edge(t, "errors/apply-cause: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	fmt.Println("a")
}
`)
		t.End()
	})

	edge(t, "errors/apply-cause: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

import "fmt"

func f(err error) error {
	return fmt.Errorf("a: %d", err)
}
`)
		t.End()
	})
}
