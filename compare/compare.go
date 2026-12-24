package compare

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"sync"
)

// Vars holds bound pattern holes keyed by hole name.
type Vars = map[string]ast.Node

// ArgSlice is a sentinel node so a CallExpr arg list fits in Vars.
type ArgSlice struct {
	Args []ast.Expr
}

func (ArgSlice) Pos() token.Pos { return token.NoPos }
func (ArgSlice) End() token.Pos { return token.NoPos }

// BodySlice is a sentinel node so a FuncLit body stmt list fits in Vars.
type BodySlice struct {
	Stmts []ast.Stmt
}

func (BodySlice) Pos() token.Pos { return token.NoPos }
func (BodySlice) End() token.Pos { return token.NoPos }

func GetTemplateValues(node ast.Node, pattern string) Vars {
	forms := compiled(pattern)
	var pat ast.Node
	switch node.(type) {
	case ast.Expr:
		pat = forms.expr
	case ast.Decl:
		pat = forms.decl
	default:
		pat = forms.stmt
	}
	if pat == nil {
		return nil
	}
	vars := make(Vars)
	if !matchNode(pat, node, vars) {
		return nil
	}
	return vars
}

type forms struct {
	stmt ast.Node
	expr ast.Node
	decl ast.Node
}

var cache sync.Map

func compiled(pattern string) forms {
	if value, ok := cache.Load(pattern); ok {
		return value.(forms)
	}
	parsed := forms{stmt: parsePattern(pattern), decl: parseDeclPattern(pattern)}
	if expr, err := parser.ParseExpr(pattern); err == nil {
		parsed.expr = expr
	}
	value, _ := cache.LoadOrStore(pattern, parsed)
	return value.(forms)
}

func parsePattern(s string) ast.Node {
	file, err := parser.ParseFile(token.NewFileSet(), "pattern.go", "package p; func _() { "+s+" }", 0)
	if err != nil {
		return nil
	}
	list := file.Decls[0].(*ast.FuncDecl).Body.List
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

// matchNode checks pat against real, while recording hole bindings in vars.
func matchNode(pat ast.Node, real ast.Node, vars Vars) bool {
	if pat == nil {
		return real == nil
	}

	if handled, ok := matchSpecial(pat, real, vars); handled {
		return ok
	}

	// __ discard hole: match any node, do not store.
	if ident, ok := pat.(*ast.Ident); ok && ident.Name == "__" {
		return true
	}

	if ident, ok := pat.(*ast.Ident); ok && ident.Name == "__identifier" {
		_, isIdent := real.(*ast.Ident)
		return isIdent && bind(ident.Name, real, vars)
	}

	if ident, ok := pat.(*ast.Ident); ok && ident.Name == "__bool" {
		value, isIdent := real.(*ast.Ident)
		return isIdent && (value.Name == "true" || value.Name == "false") && bind(ident.Name, real, vars)
	}
	if ident, ok := pat.(*ast.Ident); ok && strings.HasPrefix(ident.Name, "__") && ident.Name != "__" {
		// __array only matches a CompositeLit whose type is an ArrayType.
		if ident.Name == "__array" {
			lit, ok := real.(*ast.CompositeLit)
			if !ok {
				return false
			}
			if _, ok := lit.Type.(*ast.ArrayType); !ok {
				return false
			}
			return bind("__array", real, vars)
		}
		// __struct only matches a CompositeLit whose type is a named struct
		// (identifier or qualified selector).
		if ident.Name == "__struct" {
			lit, ok := real.(*ast.CompositeLit)
			if !ok {
				return false
			}
			if lit.Type == nil {
				return false
			}
			switch lit.Type.(type) {
			case *ast.Ident, *ast.SelectorExpr:
				return bind("__struct", real, vars)
			}
			return false
		}
		return bind(ident.Name, real, vars)
	}

	if real == nil {
		return false
	}

	// For BlockStmt patterns (function bodies) the sentinel is handled above;
	// otherwise require matching block structure normally.

	if reflect.TypeOf(pat) != reflect.TypeOf(real) {
		return false
	}

	// idents: matches require equal names (holes are handled above; types
	// already align after the reflect.TypeOf check, so this assertion always
	// succeeds).
	if patIdent, ok := pat.(*ast.Ident); ok {
		realIdent := real.(*ast.Ident)
		return patIdent.Name == realIdent.Name
	}

	return matchChildren(pat, real, vars)
}

// bind records a binding, enforcing that linked holes match the same source.
func bind(name string, real ast.Node, vars Vars) bool {
	if existing, ok := vars[name]; ok {
		return printed(existing) == printed(real)
	}
	vars[name] = real
	return true
}

// printed returns the canonical go/format output for a node.
func printed(n ast.Node) string {
	switch v := n.(type) {
	case nil:
		return ""
	case ArgSlice:
		parts := make([]string, len(v.Args))
		for i, arg := range v.Args {
			parts[i] = printed(arg)
		}
		return strings.Join(parts, ", ")
	case BodySlice:
		parts := make([]string, len(v.Stmts))
		for i, stmt := range v.Stmts {
			parts[i] = printed(stmt)
		}
		return strings.Join(parts, "\n")
	}
	var buf bytes.Buffer
	_ = format.Node(&buf, token.NewFileSet(), n)
	return buf.String()
}

// matchChildren walks the exported struct fields of pat and real via
// reflect and recursively matches each non-position field.
func matchChildren(pat ast.Node, real ast.Node, vars Vars) bool {
	rp := reflect.ValueOf(pat)
	rr := reflect.ValueOf(real)

	if rp.Kind() != reflect.Pointer || rp.Elem().Kind() != reflect.Struct {
		return true
	}
	if rr.Kind() != reflect.Pointer || rr.Elem().Kind() != reflect.Struct {
		return false
	}

	p := rp.Elem()
	r := rr.Elem()
	pt := p.Type()

	for i := 0; i < p.NumField(); i++ {
		pf := p.Field(i)
		rf := r.Field(i)
		ft := pt.Field(i).Type

		// skip token.Pos bookkeeping fields.
		if ft == reflect.TypeOf(token.NoPos) {
			continue
		}

		// skip comment fields — comments don't affect pattern matching.
		if ft == reflect.TypeOf(&ast.CommentGroup{}) {
			continue
		}

		if !matchField(pt.Field(i).Name, pf, rf, vars) {
			return false
		}
	}

	return true
}

// matchField matches a single struct field pair (pattern vs real).
func matchField(name string, pf, rf reflect.Value, vars Vars) bool {
	switch pf.Kind() {
	case reflect.Slice:
		if pf.IsNil() {
			return rf.IsNil()
		}
		return matchSliceLike(pf, rf, vars)
	case reflect.Pointer:
		if pf.IsNil() {
			return rf.IsNil()
		}
		if rf.IsNil() {
			return false
		}
		return matchNode(pf.Interface().(ast.Node), rf.Interface().(ast.Node), vars)
	case reflect.Interface:
		if pf.IsNil() {
			return rf.IsNil()
		}
		if rf.IsNil() {
			return false
		}
		on, okP := pf.Interface().(ast.Node)
		rn, okR := rf.Interface().(ast.Node)
		if !okP || !okR {
			return pf.Interface() == rf.Interface()
		}
		return matchNode(on, rn, vars)
	default:
		return pf.Interface() == rf.Interface()
	}
}

func matchSpecial(pat, real ast.Node, vars Vars) (bool, bool) {
	switch p := pat.(type) {
	case *ast.BasicLit:
		name := strings.Trim(p.Value, `"`)
		if p.Kind != token.STRING || !strings.HasPrefix(name, "__") {
			return false, false
		}
		lit, ok := real.(*ast.BasicLit)
		return true, ok && lit.Kind == token.STRING && bind(name, lit, vars)
	case *ast.ExprStmt:
		if ident, ok := p.X.(*ast.Ident); ok && ident.Name == "__nop" {
			_, empty := real.(*ast.EmptyStmt)
			return true, empty
		}
	case *ast.GenDecl:
		if name, ok := importHole(p); ok {
			decl, ok := real.(*ast.GenDecl)
			if !ok || decl.Tok != token.IMPORT {
				return true, false
			}
			vars[name] = decl
			return true, true
		}
	}
	return false, false
}

func importHole(decl *ast.GenDecl) (string, bool) {
	if decl.Tok != token.IMPORT || len(decl.Specs) != 1 {
		return "", false
	}
	spec := decl.Specs[0].(*ast.ImportSpec)
	name := strings.Trim(spec.Path.Value, `"`)
	return name, name == "__imports"
}

func restName(element any) (string, bool) {
	switch e := element.(type) {
	case *ast.Ident:
		return e.Name, strings.HasPrefix(e.Name, "__args")
	case *ast.ExprStmt:
		expr := e.X
		if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) == 0 {
			expr = call.Fun
		}
		ident, ok := expr.(*ast.Ident)
		if !ok {
			return "", false
		}
		return ident.Name, strings.HasPrefix(ident.Name, "__body") || strings.HasPrefix(ident.Name, "__args")
	}
	return "", false
}

func matchSliceLike(pf, rf reflect.Value, vars Vars) bool {
	for i := 0; i < pf.Len(); i++ {
		if name, ok := restName(pf.Index(i).Interface()); ok {
			return matchRest(name, i, pf, rf, vars)
		}
	}

	if pf.Len() != rf.Len() {
		return false
	}

	return matchRange(pf, rf, 0, 0, pf.Len(), vars)
}

func matchRange(pf, rf reflect.Value, from, to, count int, vars Vars) bool {
	for i := 0; i < count; i++ {
		pattern, real := pf.Index(from+i), rf.Index(to+i)
		if pattern.Kind() == reflect.Pointer || pattern.Kind() == reflect.Interface {
			if !matchNode(pattern.Interface().(ast.Node), real.Interface().(ast.Node), vars) {
				return false
			}
		} else if pattern.Interface() != real.Interface() {
			return false
		}
	}

	return true
}

func matchRest(name string, at int, pf, rf reflect.Value, vars Vars) bool {
	after := pf.Len() - at - 1
	end := rf.Len() - after
	if end < at {
		return false
	}
	if !matchRange(pf, rf, 0, 0, at, vars) || !matchRange(pf, rf, at+1, end, after, vars) {
		return false
	}
	var args []ast.Expr
	var stmts []ast.Stmt
	for i := at; i < end; i++ {
		switch element := rf.Index(i).Interface().(type) {
		case ast.Expr:
			args = append(args, element)
		case ast.Stmt:
			stmts = append(stmts, element)
		}
	}
	if strings.HasPrefix(name, "__body") {
		return bind(name, BodySlice{Stmts: stmts}, vars)
	}
	return bind(name, ArgSlice{Args: args}, vars)
}
