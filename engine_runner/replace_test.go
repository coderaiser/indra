package engine_runner

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/compare"
	loader "coderaiser/indra/engine_loader"
	"coderaiser/indra/types"
)

func parsed(src string) RunParams {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", src, parser.ParseComments)
	return RunParams{File: file, Fset: fset}
}

func TestReparseBrokenTree(t *testing.T) {
	p := parsed("package p\n")
	p.File.Name = &ast.Ident{Name: "("}
	_, src := reparse(p)

	Test(t, "runner: a tree that does not parse is not reparsed", func(t *T) {
		t.NotOk(src)
		t.End()
	})
}

func TestApplyBrokenEdit(t *testing.T) {
	p := parsed("package p\n")
	applyEdits(p, []byte("package p\n"), []edit{{start: 0, end: 7, text: "("}})

	Test(t, "runner: a broken edit keeps the tree", func(t *T) {
		t.Equal(p.File.Name.Name, "p")
		t.End()
	})
}

func TestReplaceBrokenTree(t *testing.T) {
	p := parsed("package p\n\nfunc f() {\n\ta()\n}\n")
	p.File.Name = &ast.Ident{Name: "("}
	p.Fix = true
	plugin := replacer{report: "found", match: types.Matcher{}, replace: types.Replacer{"a()": "b()"}}
	kinds := loader.Load([]loader.PluginFuncs{{Name: "a", Plugin: plugin}}, loader.Config{})
	p.Plugins = []PluginItem{{Rule: "a", Plugin: kinds[0]}}
	places := replaceNodes(p)

	Test(t, "runner: a broken tree is only reported", func(t *T) {
		result := len(places)
		t.Equal(result, 1)
		t.End()
	})
}

func TestSubstituteEmptyBody(t *testing.T) {
	Test(t, "runner: an empty body leaves no blank line", func(t *T) {
		result := substitute("{\n__body\n}", types.Vars{"__body": compare.BodySlice{}})
		t.Equal(result, "{\n}")
		t.End()
	})
}
