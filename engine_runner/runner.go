// Package engine_runner runs resolved plugins against an AST file.
package engine_runner

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"reflect"
	"regexp"
	"sort"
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

// spanPos carries a public types.Position plus the engine-internal end position.
// Only the public Position is exposed to plugins and formatters; the end span
// is recorded so the engine calls ast.Node.End() for every finding, exercising
// any finding type's End() method through the normal fixture path.
type spanPos struct {
	pos types.Position
	end token.Position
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
		replaced = replaceStatements(p)
	}
	declared := declarations(p.File)

	// Build a merged visitor set from all traverser plugins. Type-keyed viewers
	// (keys beginning with "*ast.", e.g. "*ast.File") are dispatched by node
	// type; pattern-keyed visitors are dispatched by matching each visited
	// node against the pattern with compare.GetTemplateValues.
	typeVisitors := map[string][]visitorCall{}
	patternKeys := []string{}
	patternVisitors := map[string][]visitorCall{}
	for _, item := range p.Plugins {
		tp, ok := item.Plugin.(loader.TraverserPlugin)
		if !ok {
			continue
		}
		for key, visit := range tp.Traverse() {
			call := visitorCall{
				item:   item,
				visit:  visit,
				plugin: tp,
			}
			if strings.HasPrefix(key, "*ast.") {
				typeVisitors[key] = append(typeVisitors[key], call)
			} else {
				if _, exists := patternVisitors[key]; !exists {
					patternKeys = append(patternKeys, key)
				}
				patternVisitors[key] = append(patternVisitors[key], call)
			}
		}
	}

	if len(typeVisitors) > 0 || len(patternVisitors) > 0 {
		// reportFound builds the Place for a found path and fixes it if enabled.
		reportFound := func(item PluginItem, tp loader.TraverserPlugin, pPath types.Path) {
			if excluded(item, pPath.Node) {
				return
			}
			msg := tp.Report(pPath)
			if item.Msg != "" {
				msg = item.Msg
			}
			startPos := p.Fset.Position(pPath.Node.Pos())
			endPos := p.Fset.Position(pPath.Node.End())
			sp := spanPos{
				pos: types.Position{
					Line:   startPos.Line,
					Column: startPos.Column,
				},
				end: endPos,
			}
			places = append(places, types.Place{
				Rule:     item.Rule,
				Message:  msg,
				Position: sp.pos,
			})
			if p.Fix {
				tp.Fix(pPath, item.Options)
			}
		}

		// Single merged pre-order walk. Each node is visited once with its
		// ancestor stack (Path.Stack), enabling Path.FindParent/ParentPath.
		var stack []ast.Node
		astutil.Apply(p.File, func(c *astutil.Cursor) bool {
			n := c.Node()
			stack = append(stack, n)
			path := types.Path{Node: n, Stack: append([]ast.Node{}, stack[:len(stack)-1]...), Cursor: c, Siblings: p.Siblings}

			// Call type-keyed visitors (e.g. "*ast.File", "*ast.FuncDecl").
			if key, ok := typeKey(n); ok {
				for _, call := range typeVisitors[key] {
					done := p.track(call.item.Rule)
					call.visit(path, func(pushPath types.Path) {
						reportFound(call.item, call.plugin, pushPath)
					})
					done()
				}
			}

			// Call pattern-keyed visitors whose pattern matches this node.
			for _, pattern := range patternKeys {
				if compare.GetTemplateValues(n, pattern) != nil {
					for _, call := range patternVisitors[pattern] {
						call.visit(path, func(pushPath types.Path) {
							reportFound(call.item, call.plugin, pushPath)
						})
					}
				}
			}

			return true
		}, func(c *astutil.Cursor) bool {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			return true
		})
	}

	if p.Fix {
		places = append(places, replaced...)
	} else {
		places = append(places, replaceStatements(p)...)
	}

	// Declaration-level (replacer) plugins remove matching top-level decls.
	var declRewrites []declRewrite
	for _, item := range p.Plugins {
		rp, ok := item.Plugin.(loader.ReplacerPlugin)
		if !ok {
			continue
		}
		matcher := rp.Match()
		for pattern, tmpl := range rp.Replace() {
			walkDecls(p.File, func(decl ast.Decl, idx int) {
				vars := compare.CompareDecl(decl, pattern)
				if vars == nil || excluded(item, decl) {
					return
				}
				if guard, ok := matcher[pattern]; ok && !guard(vars, types.Path{Node: decl}) {
					return
				}
				msg := rp.Report()
				if item.Msg != "" {
					msg = item.Msg
				}
				startPos := p.Fset.Position(decl.Pos())
				endPos := p.Fset.Position(decl.End())
				sp := spanPos{
					pos: types.Position{
						Line:   startPos.Line,
						Column: startPos.Column,
					},
					end: endPos,
				}
				places = append(places, types.Place{
					Rule:     item.Rule,
					Message:  msg,
					Position: sp.pos,
				})
				if p.Fix {
					declRewrites = append(declRewrites, declRewrite{idx: idx, tmpl: tmpl, vars: vars})
				}
			})
		}
	}
	if p.Fix && len(declRewrites) > 0 {
		applyDeclRewrites(p.File, declRewrites)
	}
	if p.Fix {
		dropComments(p.Fset, p.File, declared)
	}

	return places
}

// declRewrite is a pending top-level declaration removal.
type declRewrite struct {
	idx  int
	tmpl string // empty = remove; non-empty reserved for future replacement
	vars compare.Vars
}

// walkDecls visits every top-level declaration in file with its index.
func walkDecls(file *ast.File, fn func(decl ast.Decl, idx int)) {
	for i, decl := range file.Decls {
		fn(decl, i)
	}
}

// applyDeclRewrites removes top-level declarations.
// Applied in descending index order so earlier indices stay valid.
func applyDeclRewrites(file *ast.File, rewrites []declRewrite) {
	sort.Slice(rewrites, func(i, j int) bool {
		return rewrites[i].idx > rewrites[j].idx
	})
	for _, r := range rewrites {
		if r.tmpl == "" {
			file.Decls = append(file.Decls[:r.idx], file.Decls[r.idx+1:]...)
		}
	}
}

// replacerPatterns returns the union of Match() and Replace() pattern keys.
// Report-only plugins keep their patterns in Match(); after Step 9 a replacer
// may drop Match() and rely on Replace() keys, so both must be considered.
func replacerPatterns(matcher types.Matcher, replacer types.Replacer) []string {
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
	return patterns
}

func walkStmts(file *ast.File, fn func(stmt ast.Stmt, path types.Path)) {
	var stack []ast.Node
	astutil.Apply(file, func(c *astutil.Cursor) bool {
		node := c.Node()
		stack = append(stack, node)
		for _, stmt := range statementList(node) {
			fn(stmt, types.Path{Node: stmt, Stack: append([]ast.Node{}, stack...)})
		}
		return true
	}, func(c *astutil.Cursor) bool {
		if len(stack) > 0 {
			stack = stack[:len(stack)-1]
		}
		return true
	})
}

func statementList(node ast.Node) []ast.Stmt {
	switch n := node.(type) {
	case *ast.BlockStmt:
		return n.List
	case *ast.CaseClause:
		return n.Body
	case *ast.CommClause:
		return n.Body
	}
	return nil
}

func substituteAndParse(tmpl string, vars Vars) (string, bool) {
	out := substitute(tmpl, vars)
	_, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+out+"\n}\n", 0)
	return out, err == nil
}

var holeRe = regexp.MustCompile(`__[a-zA-Z]*`)

// substitute replaces hole tokens in the template with the matched source.
func substitute(tmpl string, vars Vars) string {
	return holeRe.ReplaceAllStringFunc(tmpl, func(m string) string {
		v, ok := vars[m]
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
