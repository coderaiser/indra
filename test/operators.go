package test

import (
	loader "coderaiser/indra/engine_loader"

	tape "github.com/coderaiser/go-tape"
)

func (t *T) ReportCode(code, message string) {
	t.TB().Helper()
	t.report("reportCode", []byte(code), []string{message}, t.plugins, false)
}

func (t *T) NoReportCode(code string) {
	t.TB().Helper()
	t.report("noReportCode", []byte(code), nil, t.plugins, true)
}

func (t *T) ReportAll(name string, messages []string) {
	t.TB().Helper()
	t.report("reportAll", t.read(name), messages, t.plugins, true)
}

func (t *T) ReportWithOptions(name, message string, options map[string]any) {
	t.TB().Helper()
	t.report("reportWithOptions", t.read(name), []string{message}, t.withOptions(options), false)
}

func (t *T) NoReportWithOptions(name string, options map[string]any) {
	t.TB().Helper()
	t.report("noReportWithOptions", t.read(name), nil, t.withOptions(options), true)
}

func (t *T) NoReportAfterTransform(name string) {
	t.TB().Helper()
	if out, ok := t.fixed(t.read(name), t.plugins); ok {
		t.report("noReportAfterTransform", out, nil, t.plugins, true)
	}
}

func (t *T) TransformCode(code, expected string) {
	t.TB().Helper()
	t.equalFixed("transformCode", []byte(code), expected, t.plugins)
}

func (t *T) NoTransformCode(code string) {
	t.TB().Helper()
	t.equalFixed("noTransformCode", []byte(code), code, t.plugins)
}

func (t *T) TransformWithOptions(name string, options map[string]any) {
	t.TB().Helper()
	t.equalFixed("transformWithOptions", t.read(name), string(t.read(name+"-fix")), t.withOptions(options))
}

func (t *T) NoTransformWithOptions(name string, options map[string]any) {
	t.TB().Helper()
	src := t.read(name)
	t.equalFixed("noTransformWithOptions", src, string(src), t.withOptions(options))
}

func (t *T) withOptions(options map[string]any) []any {
	out := make([]any, len(t.plugins))
	for i, plugin := range t.plugins {
		arg, ok := plugin.(PluginArg)
		if !ok {
			out[i] = plugin
			continue
		}
		arg.Config = loader.Config{arg.Rule: {Enabled: true, Options: options}}
		out[i] = arg
	}
	return out
}

func (t *T) fixed(src []byte, plugins []any) ([]byte, bool) {
	t.TB().Helper()
	res, err := t.lint(src, true, plugins)
	if err != nil {
		t.fatal("parse error: %v", err)
		return nil, false
	}
	return res.Out, true
}

func (t *T) equalFixed(operator string, src []byte, expected string, plugins []any) {
	t.TB().Helper()
	if out, ok := t.fixed(src, plugins); ok {
		r := tape.BuiltinOperators.Equal(string(out), expected)
		t.reportCustom(r.Ok, operator, r.Output, r.Result, r.Expected)
	}
}

func (t *T) report(operator string, src []byte, expected []string, plugins []any, all bool) {
	t.TB().Helper()
	res, err := t.lint(src, false, plugins)
	if err != nil {
		t.fatal("%s: parse error: %v", operator, err)
		return
	}
	got := []string{}
	for _, place := range res.Places {
		got = append(got, place.Message)
	}
	if !all && len(got) > 1 {
		got = got[:1]
	}
	if expected == nil {
		expected = []string{}
	}
	r := tape.BuiltinOperators.DeepEqual(got, expected)
	t.reportCustom(r.Ok, operator, r.Output, r.Result, r.Expected)
}
