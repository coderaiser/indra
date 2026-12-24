package test_test

import (
	"strings"
	"testing"

	indratest "coderaiser/indra/test"
	"coderaiser/indra/types"
)

func fakeLint(src []byte, fix bool, plugins []any) (types.LintResult, error) {
	res := types.LintResult{Out: src}
	arg := plugins[0].(indratest.PluginArg)
	word := "bad"
	if custom, ok := arg.Config[arg.Rule].Options["word"].(string); ok {
		word = custom
	}
	if strings.Contains(string(src), word) {
		res.Places = []types.Place{{Message: "found"}}
		if fix {
			res.Out = []byte(strings.ReplaceAll(string(src), word, "good"))
		}
	}
	return res, nil
}

var Operators = indratest.CreateTest(fakeLint)("fake", nil)

var options = map[string]any{"word": "odd"}

func TestOperators(t *testing.T) {
	Operators(t, "test: report code", func(t *indratest.T) {
		t.ReportCode("bad", "found")
		t.End()
	})

	Operators(t, "test: no report code", func(t *indratest.T) {
		t.NoReportCode("fine")
		t.End()
	})

	Operators(t, "test: transform code", func(t *indratest.T) {
		t.TransformCode("bad", "good")
		t.End()
	})

	Operators(t, "test: no transform code", func(t *indratest.T) {
		t.NoTransformCode("fine")
		t.End()
	})

	Operators(t, "test: all messages of a fixture", func(t *indratest.T) {
		t.ReportAll("word", []string{"found"})
		t.End()
	})

	Operators(t, "test: no report after transform", func(t *indratest.T) {
		t.NoReportAfterTransform("word")
		t.End()
	})

	Operators(t, "test: report with options", func(t *indratest.T) {
		t.ReportWithOptions("odd", "found", options)
		t.End()
	})

	Operators(t, "test: no report with options", func(t *indratest.T) {
		t.NoReportWithOptions("word", options)
		t.End()
	})

	Operators(t, "test: transform with options", func(t *indratest.T) {
		t.TransformWithOptions("odd", options)
		t.End()
	})

	Operators(t, "test: no transform with options", func(t *indratest.T) {
		t.NoTransformWithOptions("word", options)
		t.End()
	})
}
