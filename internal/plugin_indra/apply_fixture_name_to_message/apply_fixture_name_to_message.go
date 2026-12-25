package apply_fixture_name_to_message

import (
	"go/ast"
	"slices"
	"strings"

	"coderaiser/indra/internal/plugin_indra/testcall"
	. "coderaiser/indra/types"
)

var fixtures = []string{"report", "transform", "comparePlaces"}

var names = append([]string{
	"transform with options",
	"report with options",
	"no transform with options",
	"no report",
	"no transform",
	"no report after transform",
	"no report with options",
}, fixtures...)

func Report(_ Path) string { return "Apply 'fixture' name to 'message'" }

func Fix(p Path, _ map[string]any) {
	test, _ := testcall.Parse(p.Stack[len(p.Stack)-1])
	testcall.SetText(test.Message, expected(ruleName(p.Stack[0]), test))
}

func Traverse() Traverser {
	return Traverser{
		"*ast.CallExpr": func(p Path, push func(Path)) {
			test, ok := testcall.Parse(p.Node)
			if ok && expected(ruleName(p.Stack[0]), test) != testcall.Text(test.Message) {
				testcall.Push(p, push, test)
			}
		},
	}
}

func ruleName(root ast.Node) string {
	result := ""
	Path{Node: root}.Traverse(map[string]func(Path){
		"*ast.ValueSpec": func(p Path) {
			spec := p.Node.(*ast.ValueSpec)
			for i, name := range spec.Names {
				if name.Name != "Test" || i >= len(spec.Values) {
					continue
				}
				call, ok := spec.Values[i].(*ast.CallExpr)
				if !ok || len(call.Args) < 1 {
					continue
				}
				fn, ok := call.Fun.(*ast.Ident)
				if !ok || fn.Name != "CreateTest" {
					continue
				}
				if lit, ok := call.Args[0].(*ast.BasicLit); ok {
					result = testcall.Text(lit)
				}
			}
		},
	})
	return result
}

func expected(rule string, test testcall.Test) string {
	message := testcall.Text(test.Message)
	if message == "" {
		return message
	}
	message = withFixture(message, fixtureName(test))
	if rule != "" && !strings.HasPrefix(message, rule+": ") {
		return rule + ": " + message
	}
	return message
}

func fixtureName(test testcall.Test) string {
	for _, call := range test.Calls() {
		if len(call.Args) == 0 {
			continue
		}
		if lit, ok := call.Args[0].(*ast.BasicLit); ok {
			return testcall.Text(lit)
		}
	}
	return ""
}

func withFixture(message, name string) string {
	if name == "" || slices.Contains(fixtures, name) || strings.Contains(name, ")") {
		return message
	}
	if strings.HasSuffix(message, ": "+name) || strings.Contains(message, ": "+name+": ") {
		return message
	}
	values := strings.Split(message, ":")
	if !slices.Contains(names, strings.TrimSpace(values[len(values)-1])) {
		values = values[:len(values)-1]
	}
	if len(values) == 0 {
		return name
	}
	return strings.Join(values, ":") + ": " + name
}

type Plugin struct{}

func (Plugin) Report(p Path) string            { return Report(p) }
func (Plugin) Fix(p Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() Traverser             { return Traverse() }
