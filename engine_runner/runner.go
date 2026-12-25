// Package engine_runner runs resolved plugins against an AST file.
package engine_runner

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/importer"
	"go/token"
	gotypes "go/types"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/ast/astutil"

	"coderaiser/indra/compare"
	loader "coderaiser/indra/engine_loader"
	"coderaiser/indra/types"
)

// Vars is an alias for the shared hole-bindings type.
type Vars = types.Vars

// PluginItem is a resolved, enabled plugin ready to run.
type PluginItem struct {
	Rule    string
	Plugin  loader.PluginKind
	Msg     string // overrides Plugin.Report() if non-empty
	Options map[string]any
}

// RunParams are the inputs to RunPlugins.
type RunParams struct {
	File     *ast.File
	Fset     *token.FileSet
	Fix      bool
	FixCount int // 0 defaults to 2
	Plugins  []PluginItem
	Siblings func() map[string]bool
	Track    func(rule string) func()
	Package  func(*token.FileSet) []*ast.File
}

func (p RunParams) info() func() *gotypes.Info {
	var info *gotypes.Info
	return func() *gotypes.Info {
		if info != nil {
			return info
		}
		info = &gotypes.Info{
			Types:      map[ast.Expr]gotypes.TypeAndValue{},
			Defs:       map[*ast.Ident]gotypes.Object{},
			Uses:       map[*ast.Ident]gotypes.Object{},
			Implicits:  map[ast.Node]gotypes.Object{},
			Selections: map[*ast.SelectorExpr]*gotypes.Selection{},
		}
		files := []*ast.File{p.File}
		if p.Package != nil {
			files = append(files, p.Package(p.Fset)...)
		}
		checker := gotypes.Config{Importer: importer.ForCompiler(p.Fset, "source", nil), Error: func(error) {}}
		_, _ = checker.Check(p.File.Name.Name, p.Fset, files, info)
		return info
	}
}

// defaultFixCount is the convergence cap used when the caller leaves FixCount
// unset. Rules compose across passes (e.g. an Equal-with-array is first
// upgraded to DeepEqual, then its array is extracted), so the cap must exceed
// the number of chained transforms to let the fix loop reach a stable state.
const defaultFixCount = 10

// RunPlugins runs all plugins against File.
// Loops up to FixCount times while fix=true and places remain.
func RunPlugins(p RunParams) []types.Place {
	if p.FixCount == 0 {
		p.FixCount = defaultFixCount
	}
	var places []types.Place
	for i := 0; i < p.FixCount; i++ {
		places = runOnce(p)
		if !p.Fix || len(places) == 0 {
			return places
		}
	}
	return places
}

// visitorCall bundles a traverser plugin item with its visitor function.
type visitorCall struct {
	item   PluginItem
	visit  types.FindFn
	plugin loader.TraverserPlugin
}

func (p RunParams) track(rule string) func() {
	if p.Track == nil {
		return func() {}
	}
	return p.Track(rule)
}

// typeKey returns the reflect.Type string for an AST node (e.g. "*ast.File").
func typeKey(n ast.Node) (string, bool) {
	if n == nil {
		return "", false
	}
	return "*" + reflect.TypeOf(n).Elem().String(), true
}

// runOnce runs every plugin once against the file and applies fixes.
func runOnce(p RunParams) []types.Place {
	var places []types.Place

	var replaced []types.Place
	if p.Fix {
		replaced = replaceNodes(p)
	}
	declared := declarations(p.File)
	lines := tokenLines(p.Fset, p.File)

	stores := types.NewStores()
	enter, exit := collectVisitors(p, stores)

	if len(enter.types) > 0 || len(enter.patterns) > 0 || len(exit.types) > 0 || len(exit.patterns) > 0 {
		reportFound := func(item PluginItem, tp loader.TraverserPlugin, pPath types.Path) {
			if excluded(item, pPath.Node) {
				return
			}
			msg := tp.Report(pPath)
			if item.Msg != "" {
				msg = item.Msg
			}
			start := p.Fset.Position(pPath.Node.Pos())
			places = append(places, types.Place{
				Rule:     item.Rule,
				Message:  msg,
				Position: types.Position{Line: start.Line, Column: start.Column - 1},
			})
			if p.Fix {
				tp.Fix(pPath, item.Options)
			}
		}

		info := p.info()
		var stack []ast.Node
		pathOf := func(c *astutil.Cursor) types.Path {
			return types.Path{
				Node:     c.Node(),
				Stack:    append([]ast.Node{}, stack[:len(stack)-1]...),
				Cursor:   c,
				Siblings: p.Siblings,
				Fset:     p.Fset,
				Info:     info,
			}
		}
		dispatch := func(set visitorSet, path types.Path) {
			call := func(calls []visitorCall) {
				for _, v := range calls {
					done := p.track(v.item.Rule)
					v.visit(path, func(pushed types.Path) {
						reportFound(v.item, v.plugin, pushed)
					})
					done()
				}
			}
			if key, ok := typeKey(path.Node); ok {
				call(set.types[key])
			}
			if underStatement(path) {
				return
			}
			for _, pattern := range set.order {
				if compare.GetTemplateValues(path.Node, pattern) != nil {
					call(set.patterns[pattern])
				}
			}
		}
		astutil.Apply(p.File, func(c *astutil.Cursor) bool {
			stack = append(stack, c.Node())
			if c.Node() != nil {
				dispatch(enter, pathOf(c))
			}
			return true
		}, func(c *astutil.Cursor) bool {
			if c.Node() != nil {
				dispatch(exit, pathOf(c))
			}
			stack = stack[:len(stack)-1]
			return true
		})
	}

	if p.Fix {
		places = append(places, replaced...)
		dropComments(p.Fset, p.File, declared)
		collapse(p.Fset, p.File, lines)
	} else {
		places = append(places, replaceNodes(p)...)
	}

	return places
}

type visitorSet struct {
	types    map[string][]visitorCall
	patterns map[string][]visitorCall
	order    []string
}

func (s *visitorSet) add(traverser types.Traverser, item PluginItem, plugin loader.TraverserPlugin) {
	for key, visit := range traverser {
		call := visitorCall{item: item, visit: visit, plugin: plugin}
		if strings.HasPrefix(key, "*ast.") {
			s.types[key] = append(s.types[key], call)
			continue
		}
		if _, ok := s.patterns[key]; !ok {
			s.order = append(s.order, key)
		}
		s.patterns[key] = append(s.patterns[key], call)
	}
}

func collectVisitors(p RunParams, stores *types.Stores) (visitorSet, visitorSet) {
	enter := visitorSet{types: map[string][]visitorCall{}, patterns: map[string][]visitorCall{}}
	exit := visitorSet{types: map[string][]visitorCall{}, patterns: map[string][]visitorCall{}}
	for _, item := range p.Plugins {
		plugin, ok := item.Plugin.(loader.TraverserPlugin)
		if !ok {
			continue
		}
		in, out := plugin.Visitors(stores)
		enter.add(in, item, plugin)
		exit.add(out, item, plugin)
	}
	return enter, exit
}

func underStatement(path types.Path) bool {
	if _, ok := path.Node.(ast.Expr); !ok || len(path.Stack) == 0 {
		return false
	}
	_, ok := path.Stack[len(path.Stack)-1].(*ast.ExprStmt)
	return ok
}

// replacerPatterns returns the union of Match() and Replace() pattern keys.
// Report-only plugins keep their patterns in Match(); after Step 9 a replacer
// may drop Match() and rely on Replace() keys, so both must be considered.
func replacerPatterns(matcher types.Matcher, replacer types.Replacer, rewriter types.Rewriter) []string {
	seen := make(map[string]bool, len(matcher)+len(replacer))
	patterns := make([]string, 0, len(matcher)+len(replacer))
	for p := range matcher {
		patterns = append(patterns, p)
		seen[p] = true
	}
	for p := range replacer {
		if seen[p] {
			continue
		}
		patterns = append(patterns, p)
		seen[p] = true
	}
	for p := range rewriter {
		if !seen[p] {
			patterns = append(patterns, p)
		}
	}
	slices.Sort(patterns)
	return patterns
}

var holeRe = regexp.MustCompile(`"__[a-zA-Z0-9_]*"|__[a-zA-Z0-9_]*`)

// substitute replaces hole tokens in the template with the matched source.
func substitute(tmpl string, vars Vars) string {
	for name, v := range vars {
		if body, ok := v.(compare.BodySlice); ok && len(body.Stmts) == 0 {
			tmpl = strings.ReplaceAll(tmpl, name+"\n", "")
		}
	}
	return holeRe.ReplaceAllStringFunc(tmpl, func(m string) string {
		v, ok := vars[strings.Trim(m, `"`)]
		if !ok {
			return m
		}
		return render(v)
	})
}

// render prints a bound node back to source text, special-casing the slice
// sentinels ArgSlice and BodySlice.
func render(v ast.Node) string {
	switch sv := v.(type) {
	case source:
		return sv.text
	case compare.ArgSlice:
		var parts []string
		for _, e := range sv.Args {
			parts = append(parts, printNode(e))
		}
		return strings.Join(parts, ", ")
	case compare.BodySlice:
		var parts []string
		for _, s := range sv.Stmts {
			parts = append(parts, printNode(s))
		}
		return strings.Join(parts, "\n")
	default:
		return printNode(v)
	}
}

// printNode renders a node as source.
func printNode(n ast.Node) string {
	if n == nil {
		return ""
	}
	var buf bytes.Buffer
	_ = format.Node(&buf, token.NewFileSet(), n)
	return buf.String()
}
