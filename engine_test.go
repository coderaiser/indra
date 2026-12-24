package indra_test

import (
	"go/ast"
	"strconv"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"

	indra "coderaiser/indra"
	"coderaiser/indra/compare"
	engine_loader "coderaiser/indra/engine_loader"
	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

func lint(plugin any, src string) (string, []types.Place) {
	registry := []engine_loader.PluginFuncs{{Name: "x", Plugin: plugin}}
	out, places, _ := indra.Lint(registry, []byte(src), true)
	return string(out), places
}

type replaces struct {
	replace types.Replacer
}

func (replaces) Report() string            { return "replace" }
func (r replaces) Replace() types.Replacer { return r.replace }

type rewrites struct{}

func (rewrites) Report() string { return "rewrite" }
func (rewrites) Rewrite() types.Rewriter {
	return types.Rewriter{"double(__a)": func(vars types.Vars, _ types.Path) string {
		lit := vars["__a"].(*ast.BasicLit)
		n, _ := strconv.Atoi(lit.Value)
		return strconv.Itoa(n * 2)
	}}
}

type includes struct{}

func (includes) Report(types.Path) string           { return "no goroutine" }
func (includes) Include() []string                  { return []string{"*ast.GoStmt"} }
func (includes) Filter(types.Path) bool             { return true }
func (includes) Fix(p types.Path, _ map[string]any) { p.Delete() }

type declares struct{}

func (declares) Report(name string) string { return "declare " + name }
func (declares) Declare() types.Declarations {
	return types.Declarations{"fmt": `import "fmt"`, "helper": "func helper() {}"}
}

type stores struct{}

func (stores) Report(types.Path) string       { return "duplicate" }
func (stores) Fix(types.Path, map[string]any) {}
func (stores) TraverseStores(s *types.Stores) (types.Traverser, types.Traverser) {
	enter := types.Traverser{"*ast.BasicLit": func(p types.Path, _ func(types.Path)) {
		value := p.Node.(*ast.BasicLit).Value
		s.Uplist("values", value, p)
		s.PushPath("all", p)
		s.Push("list", value)
		s.Store("last", value)
	}}
	exit := types.Traverser{"*ast.File": func(_ types.Path, push func(types.Path)) {
		_, ok := s.Get("last")
		if !ok || len(s.List("list")) != len(s.Paths("all")) {
			return
		}
		for _, key := range s.Keys("values") {
			if found := s.Entry("values", key); len(found) > 1 {
				push(found[1].(types.Path))
			}
		}
	}}
	return enter, exit
}

type exits struct{}

func (exits) Report(types.Path) string       { return "exit" }
func (exits) Fix(types.Path, map[string]any) {}
func (exits) Traverse() types.Traverser      { return types.Traverser{} }
func (exits) Exit() types.Traverser {
	return types.Traverser{"*ast.File": func(p types.Path, push func(types.Path)) { push(p) }}
}

type scopes struct{}

func (scopes) Report(types.Path) string       { return "unused" }
func (scopes) Fix(types.Path, map[string]any) {}
func (scopes) Traverse() types.Traverser {
	return types.Traverser{"*ast.AssignStmt": func(p types.Path, push func(types.Path)) {
		ident := p.Node.(*ast.AssignStmt).Lhs[0].(*ast.Ident)
		if !operator.IsUsed(p, ident) && operator.GetType(p, ident) == nil {
			push(p)
		}
		if len(operator.References(p, ident)) == 2 {
			push(p)
		}
	}}
}

func TestEngineExpressions(t *testing.T) {
	out, _ := lint(replaces{types.Replacer{"__a == true": "__a"}}, "package p\n\nfunc f(a, b bool) {\n\tif (a || b) == true && b == true {\n\t}\n}\n")
	parens, _ := lint(replaces{types.Replacer{"not(__a)": "!__a"}}, "package p\n\nvar x = not(a && b)\n")
	wrapped, _ := lint(replaces{types.Replacer{"and(__a, __b)": "__a && __b"}}, "package p\n\nvar x = !and(a, b)\n")

	Test(t, "engine: a pattern can be an expression", func(t *T) {
		t.Ok(strings.Contains(out, "if (a || b) && b {"))
		t.End()
	})

	Test(t, "engine: operands keep precedence", func(t *T) {
		t.Ok(strings.Contains(parens, "!(a && b)") && strings.Contains(wrapped, "!(a && b)"))
		t.End()
	})
}

func TestEngineDeclarations(t *testing.T) {
	out, places := lint(replaces{types.Replacer{"func old() { __body }": "func renamed() {\n__body\n}"}}, "package p\n\n// doc\nfunc old() {\n\ta()\n}\n")
	removed, _ := lint(replaces{types.Replacer{"func old() {}": ""}}, "package p\n\n// doc\nfunc old() {} // tail\n\nvar x = 1\n")

	Test(t, "engine: a declaration can be replaced", func(t *T) {
		t.Ok(len(places) == 0 && strings.Contains(out, "// doc\nfunc renamed() {\n\ta()\n}"))
		t.End()
	})

	Test(t, "engine: a removed declaration takes its comments", func(t *T) {
		t.Equal(removed, "package p\n\nvar x = 1\n")
		t.End()
	})
}

func TestEngineRewrite(t *testing.T) {
	out, _ := lint(rewrites{}, "package p\n\nvar x = double(21)\n")

	Test(t, "engine: a replacement can be a function", func(t *T) {
		t.Ok(strings.Contains(out, "var x = 42"))
		t.End()
	})
}

func TestEngineIncluder(t *testing.T) {
	out, _ := lint(includes{}, "package p\n\nfunc f() {\n\tgo a()\n}\n")

	Test(t, "engine: includer", func(t *T) {
		t.NotOk(strings.Contains(out, "go a()"))
		t.End()
	})
}

func TestEngineDeclarator(t *testing.T) {
	out, _ := lint(declares{}, "package p\n\nfunc f() {\n\tfmt.Println(helper())\n}\n")

	Test(t, "engine: declarator adds what is missing", func(t *T) {
		t.Ok(strings.Contains(out, `import "fmt"`) && strings.Contains(out, "func helper() {"))
		t.End()
	})
}

func TestEngineStoresAndExit(t *testing.T) {
	_, places := indraLintOnly(stores{}, "package p\n\nvar a, b, c = 1, 1, 2\n")
	_, exit := indraLintOnly(exits{}, "package p\n")

	Test(t, "engine: stores are read on exit", func(t *T) {
		result := len(places)
		t.Equal(result, 1)
		t.End()
	})

	Test(t, "engine: exit visitor", func(t *T) {
		result := len(exit)
		t.Equal(result, 1)
		t.End()
	})
}

func indraLintOnly(plugin any, src string) ([]byte, []types.Place) {
	registry := []engine_loader.PluginFuncs{{Name: "x", Plugin: plugin}}
	out, places, _ := indra.Lint(registry, []byte(src), false)
	return out, places
}

func TestEngineScope(t *testing.T) {
	_, places := indraLintOnly(scopes{}, "package p\n\nfunc f() {\n\ta := 1\n\tg(a, a)\n}\n")

	Test(t, "engine: references of a binding", func(t *T) {
		result := len(places)
		t.Equal(result, 1)
		t.End()
	})
}

func matches(src, pattern string) bool {
	_, places := indraLintOnly(replaces{types.Replacer{pattern: ""}}, "package p\n\nfunc f() {\n\t"+src+"\n}\n")
	return len(places) > 0
}

func TestEngineHoles(t *testing.T) {
	cases := [][2]string{
		{`a("x")`, `a("__a")`},
		{`a(b)`, `a(__identifier)`},
		{`a(true)`, `a(__bool)`},
		{`a(1, 2, 3)`, `a(1, __args)`},
		{`a(1, 2, 3)`, `a(__args, 3)`},
		{`if x { a(); b(); c() }`, `if x { a(); __body }`},
	}
	missed := 0
	for _, c := range cases {
		if !matches(c[0], c[1]) {
			missed++
		}
	}
	wrong := matches("a(1)", `a("__a")`) || matches("a(1)", "a(__identifier)") || matches("a(1)", "a(__bool)") || matches("a()", "a(1, __args)")
	imports := compare.CompareDecl(parseDecl(`import "fmt"`), `import "__imports"`)
	nop := compare.GetTemplateValues(&ast.EmptyStmt{}, "__nop")

	Test(t, "engine: template variables match", func(t *T) {
		result := missed
		t.NotOk(result)
		t.End()
	})

	Test(t, "engine: template variables reject other nodes", func(t *T) {
		t.NotOk(wrong)
		t.End()
	})

	Test(t, "engine: imports and nop", func(t *T) {
		t.Ok(imports != nil && nop != nil)
		t.End()
	})
}

func TestEngineExclude(t *testing.T) {
	registry := []engine_loader.PluginFuncs{{Name: "x", Plugin: replaces{types.Replacer{"a(__a)": "b(__a)"}}}}
	project(t, map[string]string{
		".indra.toml": "[rules.x]\nexclude = [\"a(1)\"]\n",
		"a.go":        "package p\n\nfunc f() {\n\ta(1)\n\ta(2)\n}\n",
	})
	indra.Indra(registry, []string{"--fix", "a.go"}, &strings.Builder{})
	out := read("a.go")

	Test(t, "engine: exclude accepts patterns", func(t *T) {
		t.Ok(strings.Contains(out, "a(1)") && strings.Contains(out, "b(2)"))
		t.End()
	})
}
