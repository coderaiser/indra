package engine_runner

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	loader "coderaiser/indra/engine_loader"
	"coderaiser/indra/types"

	. "github.com/coderaiser/go-tape"
)

type rewriting struct {
	replace types.Replacer
	rewrite types.Rewriter
	match   types.Matcher
}

func (rewriting) Report() string            { return "found" }
func (x rewriting) Match() types.Matcher    { return x.match }
func (x rewriting) Replace() types.Replacer { return x.replace }
func (x rewriting) Rewrite() types.Rewriter { return x.rewrite }
func (rewriting) Exclude() []string         { return []string{"*ast.ParenExpr", "never()"} }

func fixed(src string, plugin any) string {
	p := parsed(src)
	p.Fix = true
	p.Plugins = items([]loader.PluginFuncs{{Name: "r", Plugin: plugin}})
	RunPlugins(p)
	_, out := reparse(p)
	return string(out)
}

func fix(src, from, to string) string {
	return fixed(src, rewriting{replace: types.Replacer{from: to}})
}

func TestReplaceShapes(t *testing.T) {
	Test(t, "runner: keeps precedence of an operand", func(t *T) {
		result := fix("package p\n\nvar x = twice(a+b) * 2\n", "twice(__a)", "__a * 2")
		t.Equal(result, "package p\n\nvar x = ((a + b) * 2) * 2\n")
		t.End()
	})

	Test(t, "runner: a lone expression needs no parentheses", func(t *T) {
		result := fix("package p\n\n// keep\nvar x = add(1, 2)\n", "add(__a, __b)", "__a + __b")
		t.Equal(result, "package p\n\n// keep\nvar x = 1 + 2\n")
		t.End()
	})

	Test(t, "runner: keeps precedence of a unary operand", func(t *T) {
		result := fix("package p\n\nvar x = no(a == b)\n", "no(__a)", "!__a")
		t.Equal(result, "package p\n\nvar x = !(a == b)\n")
		t.End()
	})

	Test(t, "runner: a broken expression template changes nothing", func(t *T) {
		result := fix("package p\n\nvar x = a(1)\n", "a(__a)", "__a +")
		t.Equal(result, "package p\n\nvar x = a(1)\n")
		t.End()
	})

	Test(t, "runner: removes a function with its doc and line comment", func(t *T) {
		result := fix("package p\n\n// doc\nfunc a() {} // line\n\nvar x = 1\n", "func a() {}", "")
		t.Equal(result, "package p\n\nvar x = 1\n")
		t.End()
	})

	Test(t, "runner: removes a declaration with its doc", func(t *T) {
		result := fix("package p\n\n// doc\nvar a = 1\n\nvar x = 1\n", "var a = 1", "")
		t.Equal(result, "package p\n\nvar x = 1\n")
		t.End()
	})

	Test(t, "runner: replaces a declaration", func(t *T) {
		result := fix("package p\n\nvar a = 1\n", "var a = 1", "const a = 1")
		t.Equal(result, "package p\n\nconst a = 1\n")
		t.End()
	})

	Test(t, "runner: keeps comments of a replaced node", func(t *T) {
		result := fix("package p\n\nfunc f() {\n\ta(\n\t\t1, // one\n\t)\n}\n", "a(__a)", "b(__a)")
		t.Match(result, "// one")
		t.End()
	})

	Test(t, "runner: keeps comments around a body", func(t *T) {
		src := "package p\n\nfunc f() {\n\tif a {\n\t\t// before\n\t\tb() // after\n\t}\n}\n"
		result := fix(src, "if a { __body }", "for a { __body }")
		t.Match(result, "// before\n\t\tb() // after")
		t.End()
	})

	Test(t, "runner: a case body is a statement list", func(t *T) {
		src := "package p\n\nfunc f() {\n\tswitch {\n\tcase a:\n\t\tb()\n\t}\n\tselect {\n\tcase <-c:\n\t\tb()\n\t}\n}\n"
		result := fix(src, "b()", "d()")
		t.Equal(strings.Count(result, "d()"), 2)
		t.End()
	})

	Test(t, "runner: a rewriter builds the template", func(t *T) {
		plugin := rewriting{rewrite: types.Rewriter{"a()": func(types.Vars, types.Path) string { return "b()" }}}
		result := fixed("package p\n\nvar x = a()\n", plugin)
		t.Equal(result, "package p\n\nvar x = b()\n")
		t.End()
	})

	Test(t, "runner: overlapping matches wait for the next pass", func(t *T) {
		result := fix("package p\n\nvar x = a(a(1))\n", "a(__a)", "__a")
		t.Equal(result, "package p\n\nvar x = 1\n")
		t.End()
	})

	Test(t, "runner: excluded nodes are skipped", func(t *T) {
		plugin := rewriting{replace: types.Replacer{"__a + 1": "__a"}}
		result := fixed("package p\n\nvar x = (a + 1)\n", plugin)
		t.Equal(result, "package p\n\nvar x = (a)\n")
		t.End()
	})
}

func TestValidate(t *testing.T) {
	check := func(plugin any) error {
		return Validate(items([]loader.PluginFuncs{{Name: "r", Plugin: plugin}}))
	}
	valid := check(rewriting{replace: types.Replacer{"a()": "b()", "c()": ""}})
	template := check(rewriting{replace: types.Replacer{"a()": "("}})
	pattern := check(rewriting{replace: types.Replacer{"(": ""}})
	foreign := check(foreigner{})
	traversed := Validate(items([]loader.PluginFuncs{traverserFuncs("t", "("), traverserFuncs("u", "*ast.File")}))

	Test(t, "runner: validate accepts patterns", func(t *T) {
		t.NotOk(valid)
		t.End()
	})

	Test(t, "runner: validate rejects a template", func(t *T) {
		result := template.Error()
		t.Equal(result, `r: cannot parse replacement "("`)
		t.End()
	})

	Test(t, "runner: validate rejects a pattern", func(t *T) {
		result := pattern.Error()
		t.Equal(result, `r: cannot parse pattern "("`)
		t.End()
	})

	Test(t, "runner: validate skips foreign plugins", func(t *T) {
		t.NotOk(foreign)
		t.End()
	})

	Test(t, "runner: validate checks traverser patterns", func(t *T) {
		t.Ok(traversed)
		t.End()
	})
}

type foreigner struct{ rewriting }

func (foreigner) Processor() {}

func TestExcluded(t *testing.T) {
	result := excluded(PluginItem{}, &ast.File{})

	Test(t, "runner: an item without a plugin excludes nothing", func(t *T) {
		t.NotOk(result)
		t.End()
	})
}

func TestInfoAndTrack(t *testing.T) {
	p := parsed("package p\n\nvar a = 1\n")
	p.Package = func(fset *token.FileSet) []*ast.File {
		other, _ := parser.ParseFile(fset, "other.go", "package p\n\nvar b = a\n\nvar c int = \"x\"\n", 0)
		return []*ast.File{other}
	}
	info := p.info()
	first := info()
	same := first == info()
	tracked := 0
	p.Track = func(string) func() {
		return func() { tracked++ }
	}
	p.track("a")()

	Test(t, "runner: info is computed once", func(t *T) {
		t.Ok(same)
		t.End()
	})

	Test(t, "runner: track is called", func(t *T) {
		t.Equal(tracked, 1)
		t.End()
	})
}

func TestCollapseWithoutFile(t *testing.T) {
	p := parsed("package p\n")
	collapse(token.NewFileSet(), p.File, map[int]bool{})

	Test(t, "runner: collapse needs a token file", func(t *T) {
		result := p.File.Name.Name
		t.Equal(result, "p")
		t.End()
	})
}

func TestExcludedByTraverser(t *testing.T) {
	plugin := traverserFuncs("u", "*ast.Ident")
	found := plugin.Plugin.(traverser)
	p := parsed("package p\n\nvar a = 1\n")
	p.Plugins = items([]loader.PluginFuncs{{Name: "u", Plugin: excluding{found}}})
	places := RunPlugins(p)

	Test(t, "runner: a traverser skips excluded nodes", func(t *T) {
		result := len(places)
		t.Equal(result, 0)
		t.End()
	})
}

type excluding struct{ traverser }

func (excluding) Exclude() []string { return []string{"Ident"} }
