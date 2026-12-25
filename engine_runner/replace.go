package engine_runner

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strings"

	"coderaiser/indra/compare"
	loader "coderaiser/indra/engine_loader"
	"coderaiser/indra/types"
)

type edit struct {
	start int
	end   int
	text  string
}

type kind int

const (
	statement kind = iota
	expression
	declaration
)

type target struct {
	node ast.Node
	kind kind
	path types.Path
}

func replaceNodes(p RunParams) []types.Place {
	places, edits := matchNodes(p, p.File, nil)
	if !p.Fix || len(edits) == 0 {
		return places
	}

	file, src := reparse(p)
	if src == nil {
		return places
	}
	places, edits = matchNodes(p, file, src)
	applyEdits(p, src, edits)

	return places
}

func targets(p RunParams, file *ast.File) []target {
	var out []target
	var stack []ast.Node
	info := p.info()
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		path := types.Path{Node: node, Stack: slices.Clone(stack), Siblings: p.Siblings, Fset: p.Fset, Info: info}
		var parent ast.Node
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		stack = append(stack, node)
		switch n := node.(type) {
		case ast.Decl:
			if _, ok := parent.(*ast.File); ok {
				out = append(out, target{node: n, kind: declaration, path: path})
			}
		case ast.Stmt:
			if slices.Contains(statementList(parent), n) {
				out = append(out, target{node: n, kind: statement, path: path})
			}
		case ast.Expr:
			if !underStatement(path) {
				out = append(out, target{node: n, kind: expression, path: path})
			}
		}
		return true
	})
	return out
}

func matchNodes(p RunParams, file *ast.File, src []byte) ([]types.Place, []edit) {
	var places []types.Place
	var edits []edit

	for _, t := range targets(p, file) {
		for _, item := range p.Plugins {
			rp, ok := item.Plugin.(loader.ReplacerPlugin)
			if !ok || excluded(item, t.node) || nestedAssertion(item, t) {
				continue
			}
			found, done := matchItem(p, file, src, item, rp, t, &places, &edits)
			if found && done {
				break
			}
		}
	}

	return places, edits
}

func nestedAssertion(item PluginItem, t target) bool {
	return t.kind == expression && strings.HasPrefix(item.Rule, "tape/")
}

func matchItem(p RunParams, file *ast.File, src []byte, item PluginItem, rp loader.ReplacerPlugin, t target, places *[]types.Place, edits *[]edit) (bool, bool) {
	defer p.track(item.Rule)()
	matcher := rp.Match()
	replacer := rp.Replace()
	rewriter := rp.Rewrite()
	found := false
	for _, pattern := range replacerPatterns(matcher, replacer, rewriter) {
		vars := compare.GetTemplateValues(t.node, pattern)
		if vars == nil {
			continue
		}
		if guard, ok := matcher[pattern]; ok && !guard(vars, t.path) {
			continue
		}
		found = true
		msg := rp.Report()
		if item.Msg != "" {
			msg = item.Msg
		}
		start := p.Fset.Position(t.node.Pos())
		*places = append(*places, types.Place{
			Rule:     item.Rule,
			Message:  msg,
			Position: types.Position{Line: start.Line, Column: start.Column - 1},
		})
		tmpl, hasReplace := replacer[pattern]
		if rewrite, ok := rewriter[pattern]; ok {
			tmpl, hasReplace = rewrite(vars, t.path), true
		}
		if !p.Fix || !hasReplace {
			continue
		}
		next := editRange(p, file, t, tmpl)
		if overlaps(*edits, next) {
			return true, true
		}
		if tmpl != "" {
			text, ok := build(t, tmpl, verbatim(p.Fset, file, src, vars))
			if !ok {
				continue
			}
			next.text = keepComments(file, t.node, text)
		}
		*edits = append(*edits, next)
		return true, true
	}
	return found, false
}

func editRange(p RunParams, file *ast.File, t target, tmpl string) edit {
	start, end := t.node.Pos(), t.node.End()
	if tmpl == "" {
		switch d := t.node.(type) {
		case *ast.FuncDecl:
			if d.Doc != nil {
				start = d.Doc.Pos()
			}
		case *ast.GenDecl:
			if d.Doc != nil {
				start = d.Doc.Pos()
			}
		}
		line := p.Fset.Position(end).Line
		for _, group := range file.Comments {
			if group.Pos() >= t.node.End() && p.Fset.Position(group.Pos()).Line == line {
				end = group.End()
			}
		}
	}
	return edit{start: p.Fset.Position(start).Offset, end: p.Fset.Position(end).Offset}
}

func build(t target, tmpl string, vars Vars) (string, bool) {
	if t.kind == expression {
		text := substitute(tmpl, parenthesized(tmpl, vars))
		expr, err := parser.ParseExpr(text)
		if err != nil {
			return "", false
		}
		if compound(expr) && operandOf(t.path) {
			text = "(" + text + ")"
		}
		return text, true
	}
	if t.kind == declaration {
		text := substitute(tmpl, vars)
		_, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+text, 0)
		return text, err == nil
	}
	text := substitute(tmpl, vars)
	_, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+text+"\n}\n", 0)
	return text, err == nil
}

func compound(expr ast.Expr) bool {
	_, ok := expr.(*ast.BinaryExpr)
	return ok
}

func operandOf(path types.Path) bool {
	if len(path.Stack) == 0 {
		return false
	}
	switch path.Stack[len(path.Stack)-1].(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr, *ast.StarExpr:
		return true
	}
	return false
}

func parenthesized(tmpl string, vars Vars) Vars {
	expr, err := parser.ParseExpr(tmpl)
	if err != nil {
		return vars
	}
	out := maps.Clone(vars)
	ast.Inspect(expr, func(node ast.Node) bool {
		var operands []ast.Expr
		switch n := node.(type) {
		case *ast.BinaryExpr:
			operands = []ast.Expr{n.X, n.Y}
		case *ast.UnaryExpr:
			operands = []ast.Expr{n.X}
		}
		for _, operand := range operands {
			ident, ok := operand.(*ast.Ident)
			if !ok {
				continue
			}
			value, ok := vars[ident.Name].(ast.Expr)
			if ok && compound(value) {
				out[ident.Name] = source{text: "(" + printNode(value) + ")"}
			}
		}
		return true
	})
	return out
}

func reparse(p RunParams) (*ast.File, []byte) {
	var buf bytes.Buffer
	_ = format.Node(&buf, p.Fset, p.File)
	file, err := parser.ParseFile(p.Fset, "", buf.Bytes(), parser.ParseComments)
	if err != nil {
		return p.File, nil
	}
	*p.File = *file
	return p.File, buf.Bytes()
}

func overlaps(edits []edit, next edit) bool {
	return slices.ContainsFunc(edits, func(e edit) bool {
		return next.start < e.end && e.start < next.end
	})
}

func keepComments(file *ast.File, node ast.Node, text string) string {
	var lost []string
	for _, group := range file.Comments {
		if group.Pos() < node.Pos() || group.End() > node.End() {
			continue
		}
		for _, comment := range group.List {
			if !strings.Contains(text, comment.Text) {
				lost = append(lost, comment.Text+"\n")
			}
		}
	}
	return strings.Join(lost, "") + text
}

func applyEdits(p RunParams, src []byte, edits []edit) {
	slices.SortFunc(edits, func(a, b edit) int { return b.start - a.start })
	out := slices.Clone(src)
	for _, e := range edits {
		out = slices.Concat(out[:e.start], []byte(e.text), out[e.end:])
	}
	formatted, err := format.Source(out)
	if err != nil {
		return
	}
	file, _ := parser.ParseFile(p.Fset, "", formatted, parser.ParseComments)
	*p.File = *file
}

type source struct {
	ast.Node
	text string
}

func verbatim(fset *token.FileSet, file *ast.File, src []byte, vars Vars) Vars {
	out := maps.Clone(vars)
	for name, value := range vars {
		body, ok := value.(compare.BodySlice)
		if !ok || src == nil || len(body.Stmts) == 0 {
			continue
		}
		start := fset.Position(body.Stmts[0].Pos()).Offset
		end := fset.Position(body.Stmts[len(body.Stmts)-1].End()).Offset
		blank := func(from, to int) bool {
			return len(bytes.TrimSpace(src[from:to])) == 0
		}
		for _, group := range slices.Backward(file.Comments) {
			from := fset.Position(group.Pos()).Offset
			to := fset.Position(group.End()).Offset
			if to <= start && blank(to, start) {
				start = from
			}
		}
		for _, group := range file.Comments {
			from := fset.Position(group.Pos()).Offset
			to := fset.Position(group.End()).Offset
			if from >= end && blank(end, from) {
				end = to
			}
		}
		out[name] = source{text: string(src[start:end])}
	}
	return out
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
