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

func replaceStatements(p RunParams) []types.Place {
	places, edits := matchStatements(p, p.File, nil)
	if !p.Fix || len(edits) == 0 {
		return places
	}

	file, src := reparse(p)
	if src == nil {
		return places
	}
	places, edits = matchStatements(p, file, src)
	applyEdits(p, src, edits)

	return places
}

func matchStatements(p RunParams, file *ast.File, src []byte) ([]types.Place, []edit) {
	var places []types.Place
	var edits []edit

	walkStmts(file, func(stmt ast.Stmt, path types.Path) {
		for _, item := range p.Plugins {
			rp, ok := item.Plugin.(loader.ReplacerPlugin)
			if !ok || excluded(item, stmt) {
				continue
			}
			matcher := rp.Match()
			replacer := rp.Replace()
			for _, pattern := range replacerPatterns(matcher, replacer) {
				vars := compare.GetTemplateValues(stmt, pattern)
				if vars == nil {
					continue
				}
				if guard, ok := matcher[pattern]; ok && !guard(vars, path) {
					continue
				}
				defer p.track(item.Rule)()
				msg := rp.Report()
				if item.Msg != "" {
					msg = item.Msg
				}
				start := p.Fset.Position(stmt.Pos())
				places = append(places, types.Place{
					Rule:     item.Rule,
					Message:  msg,
					Position: types.Position{Line: start.Line, Column: start.Column},
				})
				tmpl, hasReplace := replacer[pattern]
				if !p.Fix || !hasReplace {
					continue
				}
				next := edit{start: start.Offset, end: p.Fset.Position(stmt.End()).Offset}
				if overlaps(edits, next) {
					return
				}
				text, ok := substituteAndParse(tmpl, verbatim(p.Fset, file, src, vars))
				if !ok {
					continue
				}
				next.text = keepComments(p.Fset, file, stmt, text)
				edits = append(edits, next)
				return
			}
		}
	})

	return places, edits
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

func keepComments(fset *token.FileSet, file *ast.File, stmt ast.Stmt, text string) string {
	var lost []string
	for _, group := range file.Comments {
		if group.Pos() < stmt.Pos() || group.End() > stmt.End() {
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
	body, ok := vars["__body"].(compare.BodySlice)
	if !ok || src == nil || len(body.Stmts) == 0 {
		return vars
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
	out := maps.Clone(vars)
	out["__body"] = source{text: string(src[start:end])}
	return out
}
