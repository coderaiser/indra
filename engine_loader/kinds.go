package engine_loader

import (
	"go/ast"
	"path"
	"reflect"
	"slices"
	"strconv"

	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

type visit = func(*types.Stores) (types.Traverser, types.Traverser)

func traverserPlugin(v reflect.Value, rule string, exclude []string, build visit) TraverserPlugin {
	return TraverserPlugin{
		rule:     rule,
		report:   mustMethod[types.ReportFn](v, "Report"),
		traverse: func() types.Traverser { enter, _ := build(types.NewStores()); return enter },
		fix:      mustMethod[types.FixFn](v, "Fix"),
		exclude:  exclude,
		visitors: build,
	}
}

func visitors(v reflect.Value) visit {
	if build, ok := method[visit](v, "TraverseStores"); ok {
		return build
	}
	traverse := mustMethod[func() types.Traverser](v, "Traverse")
	return func(*types.Stores) (types.Traverser, types.Traverser) {
		exit := types.Traverser{}
		if own, ok := method[func() types.Traverser](v, "Exit"); ok {
			exit = own()
		}
		return traverse(), exit
	}
}

func includer(v reflect.Value, include func() []string) visit {
	filter, filtered := method[func(types.Path) bool](v, "Filter")
	return func(*types.Stores) (types.Traverser, types.Traverser) {
		enter := types.Traverser{}
		for _, key := range include() {
			enter[key] = func(p types.Path, push func(types.Path)) {
				if !filtered || filter(p) {
					push(p)
				}
			}
		}
		return enter, types.Traverser{}
	}
}

func declarator(v reflect.Value, rule string, exclude []string, declare func() types.Declarations) TraverserPlugin {
	report := mustMethod[func(string) string](v, "Report")
	enter := types.Traverser{
		"*ast.File": func(p types.Path, push func(types.Path)) {
			file := p.Node.(*ast.File)
			for _, ident := range missing(file, p, declare()) {
				found := p
				found.Node = ident
				found.Stack = []ast.Node{file}
				push(found)
			}
		},
	}
	build := func(*types.Stores) (types.Traverser, types.Traverser) { return enter, types.Traverser{} }
	return TraverserPlugin{
		rule:     rule,
		exclude:  exclude,
		report:   func(p types.Path) string { return report(p.Node.(*ast.Ident).Name) },
		traverse: func() types.Traverser { return enter },
		visitors: build,
		fix: func(p types.Path, _ map[string]any) {
			operator.Declare(p, declare()[p.Node.(*ast.Ident).Name])
		},
	}
}

func missing(file *ast.File, p types.Path, declarations types.Declarations) []*ast.Ident {
	bound := map[string]bool{}
	for _, spec := range file.Imports {
		value, _ := strconv.Unquote(spec.Path.Value)
		name := path.Base(value)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		bound[name] = true
	}
	for _, name := range topLevel(file) {
		bound[name] = true
	}
	if p.Siblings != nil {
		for name := range p.Siblings() {
			bound[name] = true
		}
	}
	var out []*ast.Ident
	for _, ident := range file.Unresolved {
		known := slices.ContainsFunc(out, func(o *ast.Ident) bool { return o.Name == ident.Name })
		if _, ok := declarations[ident.Name]; ok && !bound[ident.Name] && !known {
			out = append(out, ident)
		}
	}
	return out
}

func topLevel(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			names = append(names, d.Name.Name)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ValueSpec:
					for _, ident := range s.Names {
						names = append(names, ident.Name)
					}
				case *ast.TypeSpec:
					names = append(names, s.Name.Name)
				}
			}
		}
	}
	return names
}
