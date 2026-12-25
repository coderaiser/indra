package replace_test_message

import (
	"fmt"
	"regexp"
	"strings"

	"coderaiser/indra/internal/plugin_indra/testcall"
	. "coderaiser/indra/types"
)

type verb struct {
	correct   string
	incorrect *regexp.Regexp
}

func newVerb(correct, incorrect string) verb {
	return verb{": " + correct, regexp.MustCompile(": " + incorrect)}
}

var verbs = map[string]verb{
	"Report":                 newVerb("report", `(no report after transform|no report|transform|no transform)`),
	"NoReport":               newVerb("no report", `(no report (after transform|with options)|report|(transform|no transform)(\swith options)?)`),
	"NoReportAfterTransform": newVerb("no report after transform", `(report|transform|no transform|no report)`),
	"NoReportWithOptions":    newVerb("no report with options", `(no report after transform(\swith options)?|report|transform|no transform|no report)`),
	"Transform":              newVerb("transform", `(transform with options|no report after transform|no transform|report|no report)`),
	"NoTransform":            newVerb("no transform", `(no report after transform|transform|report|no report)`),
	"TransformWithOptions":   newVerb("transform with options", `(no report after transform|no report|report|no transform|transform)(\swith options)?`),
	"NoTransformWithOptions": newVerb("no transform with options", `(no report after transform|transform(\swith options)?|no transform|report|no report)`),
}

func (v verb) apply(message string) string {
	_, after, found := strings.Cut(message, v.correct)
	if found && !strings.HasPrefix(after, " ") {
		return message
	}
	match := v.incorrect.FindStringIndex(message)
	if match == nil {
		return message
	}
	return message[:match[0]] + v.correct + message[match[1]:]
}

func expected(test testcall.Test) (string, string) {
	message := testcall.Text(test.Message)
	method := ""
	for _, call := range test.Calls() {
		name := testcall.Method(call)
		v, ok := verbs[name]
		if !ok {
			continue
		}
		next := v.apply(message)
		if next != message && method == "" {
			method = name
		}
		message = next
	}
	return message, method
}

func Report(p Path) string {
	test, _ := testcall.Parse(p.Stack[len(p.Stack)-1])
	_, method := expected(test)
	return fmt.Sprintf("Use '%s' in test message when using 't.%s()'", verbs[method].correct, method)
}

func Fix(p Path, _ map[string]any) {
	test, _ := testcall.Parse(p.Stack[len(p.Stack)-1])
	message, _ := expected(test)
	testcall.SetText(test.Message, message)
}

func Traverse() Traverser {
	return Traverser{
		"*ast.CallExpr": func(p Path, push func(Path)) {
			test, ok := testcall.Parse(p.Node)
			if !ok {
				return
			}
			if _, method := expected(test); method != "" {
				testcall.Push(p, push, test)
			}
		},
	}
}

type Plugin struct{}

func (Plugin) Report(p Path) string            { return Report(p) }
func (Plugin) Fix(p Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() Traverser             { return Traverse() }
