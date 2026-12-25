package checker

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func IsCall(node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}
	name := rules.Print(call.Fun)
	return name == "CreateTypeChecker" || name == "operator.CreateTypeChecker"
}

func Value(node ast.Node) (string, bool) {
	lit, ok := node.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, _ := strconv.Unquote(lit.Value)
	return value, true
}

func isArgument(p types.Path) bool {
	parent, ok := p.ParentPath()
	if !ok || !IsCall(parent.Node) {
		return false
	}
	return slices.Contains(parent.Node.(*ast.CallExpr).Args, p.Node.(ast.Expr))
}

func Set(node ast.Node, value string) {
	lit := node.(*ast.BasicLit)
	lit.Value = strconv.Quote(value)
}

func Find(changed func(string) bool) types.Traverser {
	return types.Traverser{"*ast.BasicLit": func(p types.Path, push func(types.Path)) {
		value, ok := Value(p.Node)
		if ok && isArgument(p) && changed(value) {
			push(p)
		}
	}}
}

func IsType(name string) bool {
	return slices.Contains(nodeTypes, name)
}

var nodeTypes = strings.Fields(`
	ArrayType AssignStmt BadDecl BadExpr BadStmt BasicLit BinaryExpr BlockStmt BranchStmt
	CallExpr CaseClause ChanType CommClause Comment CommentGroup CompositeLit DeclStmt DeferStmt
	Ellipsis EmptyStmt ExprStmt Field FieldList File ForStmt FuncDecl FuncLit FuncType GenDecl GoStmt
	Ident IfStmt ImportSpec IncDecStmt IndexExpr IndexListExpr InterfaceType KeyValueExpr LabeledStmt
	MapType Package ParenExpr RangeStmt ReturnStmt SelectStmt SelectorExpr SendStmt SliceExpr StarExpr
	StructType SwitchStmt TypeAssertExpr TypeSpec TypeSwitchStmt UnaryExpr ValueSpec
`)
