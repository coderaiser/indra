package rules

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"reflect"
)

func Print(node ast.Node) string {
	var buf bytes.Buffer
	_ = format.Node(&buf, token.NewFileSet(), node)
	return buf.String()
}

func Same(a, b ast.Node) bool {
	return Print(a) == Print(b)
}

func Pure(expr ast.Expr) bool {
	pure := true
	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CallExpr, *ast.FuncLit:
			pure = false
		case *ast.UnaryExpr:
			pure = pure && n.Op != token.ARROW
		}
		return pure
	})
	return pure
}

func List(node ast.Node) []ast.Stmt {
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

func SetList(node ast.Node, list []ast.Stmt) {
	switch n := node.(type) {
	case *ast.BlockStmt:
		n.List = list
	case *ast.CaseClause:
		n.Body = list
	case *ast.CommClause:
		n.Body = list
	}
}

func Writes(node ast.Node, name string) bool {
	found := false
	is := func(expr ast.Expr) bool {
		ident, ok := expr.(*ast.Ident)
		return ok && ident.Name == name
	}
	ast.Inspect(node, func(child ast.Node) bool {
		switch n := child.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				found = found || is(lhs)
			}
		case *ast.IncDecStmt:
			found = found || is(n.X)
		case *ast.UnaryExpr:
			found = found || n.Op == token.AND && is(n.X)
		case *ast.RangeStmt:
			found = found || is(n.Key) || is(n.Value)
		}
		return !found
	})
	return found
}

func Uses(node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		ident, ok := child.(*ast.Ident)
		found = found || ok && ident.Name == name
		return !found
	})
	return found
}

func Declares(list []ast.Stmt) bool {
	for _, stmt := range list {
		switch s := stmt.(type) {
		case *ast.DeclStmt:
			return true
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				return true
			}
		}
	}
	return false
}

func HasContinue(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		branch, ok := child.(*ast.BranchStmt)
		found = found || ok && branch.Tok == token.CONTINUE
		return !found
	})
	return found
}

func Bool(expr ast.Expr) (bool, bool) {
	ident, ok := expr.(*ast.Ident)
	if !ok || ident.Name != "true" && ident.Name != "false" {
		return false, false
	}
	return ident.Name == "true", true
}

func Not(expr ast.Expr) ast.Expr {
	switch e := expr.(type) {
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			return e.X
		}
	case *ast.Ident, *ast.SelectorExpr, *ast.CallExpr, *ast.IndexExpr, *ast.ParenExpr:
		return &ast.UnaryExpr{Op: token.NOT, X: expr}
	}
	return &ast.UnaryExpr{Op: token.NOT, X: &ast.ParenExpr{X: expr}}
}

func Move(node ast.Node, pos token.Pos) {
	ast.Inspect(node, func(child ast.Node) bool {
		if child == nil {
			return false
		}
		value := reflect.ValueOf(child).Elem()
		for i := range value.NumField() {
			field := value.Field(i)
			if field.Type() == reflect.TypeOf(token.NoPos) && field.Int() != 0 {
				field.SetInt(int64(pos))
			}
		}
		return true
	})
}
