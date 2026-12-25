package compare

import (
	"go/parser"
	"go/token"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func matches(t *testing.T, src, pattern string) bool {
	return GetTemplateValues(parseStmt(t, src), pattern) != nil
}

func TestForms(t *testing.T) {
	expr, _ := parser.ParseExpr("a")
	file, _ := parser.ParseFile(token.NewFileSet(), "", "package p\nimport \"a\"\nvar a = 1\n", 0)
	results := []bool{
		GetTemplateValues(expr, "a := 1") != nil,
		GetTemplateValues(file.Decls[1], "a()") != nil,
		Valid("a()"),
		Valid("("),
		matches(t, "a()", ""),
		matches(t, "a", "__identifier"),
		matches(t, "true", "__bool"),
		matches(t, `f("a")`, `f("__a")`),
		matches(t, "f(1)", `f("__a")`),
		matches(t, ";", "__nop"),
		GetTemplateValues(file.Decls[0], `import "__imports"`) != nil,
		GetTemplateValues(file.Decls[1], `import "__imports"`) != nil,
		GetTemplateValues(file.Decls[0], `import "a"`) != nil,
		matches(t, "f(1)", "f(1, __args, 2)"),
		matches(t, "f(3, 4, 2)", "f(1, __args, 2)"),
		matches(t, "f()", "f(1, __args, 2)"),
		GetTemplateValues(file.Decls[1], "var a = 1") != nil,
	}
	printed := GetTemplateValues(parseStmt(t, "f(1, 2)"), "f(__args)")
	bound := matches(t, "g(f(1, 2), f(1, 2))", "g(f(__args), f(__args))")
	bodies := matches(t, "g(func() { a() }, func() { a() })", "g(func() { __body }, func() { __body })")

	Test(t, "compare: forms", func(t *T) {
		expected := []bool{false, false, true, false, false, true, true, true, false, true, true, false, true, false, false, false, true}
		t.DeepEqual(results, expected)
		t.End()
	})

	Test(t, "compare: repeated holes", func(t *T) {
		t.Ok(printed != nil && bound && bodies)
		t.End()
	})
}
