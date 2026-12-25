package engine_loader

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"coderaiser/indra/types"

	. "github.com/coderaiser/go-tape"
)

type declaring struct{}

func (declaring) Report(name string) string { return "declare " + name }
func (declaring) Declare() types.Declarations {
	return types.Declarations{
		"fmt":  `import "fmt"`,
		"a":    "var a = 1",
		"b":    "var b = 1",
		"C":    "const C = 1",
		"T":    "type T int",
		"f":    "func f() {}",
		"used": "var used = 1",
	}
}

type including struct{}

func (including) Report(types.Path) string       { return "i" }
func (including) Include() []string              { return []string{"*ast.Ident"} }
func (including) Filter(p types.Path) bool       { return p.Node.(*ast.Ident).Name == "a" }
func (including) Fix(types.Path, map[string]any) {}

type staged struct{}

func (staged) Report(types.Path) string       { return "s" }
func (staged) Fix(types.Path, map[string]any) {}
func (staged) TraverseStores(*types.Stores) (types.Traverser, types.Traverser) {
	return types.Traverser{}, types.Traverser{}
}
func (staged) Exit() types.Traverser { return types.Traverser{} }
func (staged) Exclude() []string     { return []string{"x"} }

type exiting struct{}

func (exiting) Report(types.Path) string       { return "e" }
func (exiting) Fix(types.Path, map[string]any) {}
func (exiting) Traverse() types.Traverser      { return types.Traverser{} }
func (exiting) Exit() types.Traverser          { return types.Traverser{"*ast.File": fileVisitor} }

type rewriter struct{}

func (rewriter) Report() string          { return "w" }
func (rewriter) Rewrite() types.Rewriter { return types.Rewriter{"a": nil} }

func traversing(plugin any) TraverserPlugin {
	return resolve(plugin, "r", "r", nil).(TraverserPlugin)
}

func TestDeclarator(t *testing.T) {
	src := `package p

import (
	other "os"
	"strings"
)

var used, x = 1, 2

const y = 1

type Z int

func g() {
	fmt.Println(a, a, b, C, T(1), used, other.Args, strings.ToUpper)
	f()
}
`
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", src, 0)
	plugin := traversing(declaring{})
	found := []types.Path{}
	path := types.Path{Node: file, Fset: fset, Siblings: func() map[string]bool {
		return map[string]bool{"b": true}
	}}
	plugin.Traverse()["*ast.File"](path, func(p types.Path) {
		found = append(found, p)
	})
	enter, exit := plugin.Visitors(types.NewStores())
	reports := []string{}
	for _, p := range found {
		reports = append(reports, plugin.Report(p))
		plugin.Fix(p, nil)
	}

	Test(t, "loader: declare finds missing names", func(t *T) {
		expected := []string{"declare fmt", "declare a", "declare C", "declare T", "declare f"}
		t.DeepEqual(reports, expected)
		t.End()
	})

	Test(t, "loader: declare has no exit", func(t *T) {
		result := []int{len(enter), len(exit)}
		expected := []int{1, 0}
		t.DeepEqual(result, expected)
		t.End()
	})
}

func TestIncluder(t *testing.T) {
	plugin := traversing(including{})
	pushed := 0
	for _, name := range []string{"a", "b"} {
		path := types.Path{Node: ast.NewIdent(name)}
		plugin.Traverse()["*ast.Ident"](path, func(types.Path) { pushed++ })
	}

	Test(t, "loader: include filters", func(t *T) {
		t.Equal(pushed, 1)
		t.End()
	})
}

func TestVisitors(t *testing.T) {
	stores := types.NewStores()
	_, stagedExit := traversing(staged{}).Visitors(stores)
	_, exit := traversing(exiting{}).Visitors(stores)
	excluded := traversing(staged{}).Exclude()
	rp := resolve(rewriter{}, "w", "w", nil).(ReplacerPlugin)
	rewrites := []int{len(rp.Rewrite()), len(rp.Replace()), len(rp.Exclude())}
	plain := resolve(testReplacer{}, "a", "a", nil).(ReplacerPlugin)
	none := len(plain.Rewrite())
	foreign := plain.Foreign()

	Test(t, "loader: traverse stores", func(t *T) {
		result := len(stagedExit)
		t.Equal(result, 0)
		t.End()
	})

	Test(t, "loader: exit visitors", func(t *T) {
		result := len(exit)
		t.Equal(result, 1)
		t.End()
	})

	Test(t, "loader: exclude of a plugin", func(t *T) {
		expected := []string{"x"}
		t.DeepEqual(excluded, expected)
		t.End()
	})

	Test(t, "loader: a rewriter is a replacer", func(t *T) {
		expected := []int{1, 0, 0}
		t.DeepEqual(rewrites, expected)
		t.End()
	})

	Test(t, "loader: a replacer without rewrite", func(t *T) {
		result := none == 0 && !foreign
		t.Ok(result)
		t.End()
	})
}
