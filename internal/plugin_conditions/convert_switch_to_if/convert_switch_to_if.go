package convert_switch_to_if

import (
	"go/ast"
	"go/token"
	"reflect"

	"golang.org/x/tools/go/ast/astutil"

	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

func Report(_ Path) string { return "use 'if' instead of 'switch'" }

// Fix replaces the switch with a chain of if tag == val { ... } statements.
// The shared sw.Tag node is reused as X in every generated BinaryExpr.
func Fix(p Path, _ map[string]any) {
	sw := p.Node.(*ast.SwitchStmt)
	for _, clause := range sw.Body.List {
		cc := clause.(*ast.CaseClause)
		InsertBefore(p, &ast.IfStmt{
			Cond: &ast.BinaryExpr{
				X:  sw.Tag,
				Op: token.EQL,
				Y:  cc.List[0],
			},
			Body: &ast.BlockStmt{List: removeBreaks(cc.Body)},
		})
	}
	Remove(p)
	// Normalize the enclosing block's source positions so go/printer flows the
	// new ifs and the trailing statements contiguously instead of "catching up"
	// to the stale positions left behind by the removed switch.
	if block := switchBlock(p); block != nil {
		stripPositions(block)
	}
}

func Traverse() Traverser {
	return Traverser{
		"*ast.SwitchStmt": func(p Path, push func(Path)) {
			if isConvertible(p) {
				push(p)
			}
		},
	}
}

// isConvertible reports whether the switch can become a chain of ifs: a
// tag-based switch (no Init) where every non-default case has exactly one
// value and contains a return (and no fallthrough).
var hasPlainTag = CreateTypeChecker(Checks{
	{"-: node.Tag -> -"},
	{"-: node.Init -> +"},
	{"-: parentPath -> LabeledStmt"},
	{"+: -> SwitchStmt"},
})

var isReceive = CreateTypeChecker(Checks{{"+: node.Op -> <-"}})

func hasSideEffects(p Path) bool {
	found := false
	p.Traverse(map[string]func(Path){
		"*ast.CallExpr": func(cp Path) {
			found = true
			cp.Stop()
		},
		"*ast.UnaryExpr": func(up Path) {
			found = found || isReceive(up)
		},
	})
	return found
}

func isConvertible(p Path) bool {
	sw := p.Node.(*ast.SwitchStmt)
	if !hasPlainTag(p) || hasSideEffects(Path{Node: sw.Tag}) {
		return false
	}
	for _, clause := range sw.Body.List {
		cc := clause.(*ast.CaseClause)
		if cc.List == nil || len(cc.List) != 1 {
			return false
		}
		caseBodyPath := Path{Node: &ast.BlockStmt{List: cc.Body}, Stack: p.Stack}
		if hasFallthrough(caseBodyPath) || hasInnerBreak(caseBodyPath, cc.Body) || !hasReturn(caseBodyPath) {
			return false
		}
	}
	return true
}

// switchBlock returns the *ast.BlockStmt that directly contains the switch, or
// nil when the switch's parent is not a block (e.g. a switch nested directly
// inside another switch's case body). Every switch reached by the engine has a
// parent, so the parent lookup always succeeds.
func switchBlock(p Path) *ast.BlockStmt {
	parent, _ := p.ParentPath()
	block, ok := parent.Node.(*ast.BlockStmt)
	if !ok {
		return nil
	}
	return block
}

// stripPositions zeroes every token.Pos field in the sub-tree rooted at root.
// Generated nodes that reuse original AST nodes would otherwise carry stale
// source positions that make go/printer insert spurious line breaks.
func stripPositions(root ast.Node) {
	posType := reflect.TypeOf(token.Pos(0))
	astutil.Apply(root, func(c *astutil.Cursor) bool {
		if c.Node() == nil {
			return true
		}
		v := reflect.ValueOf(c.Node()).Elem()
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).Type() == posType {
				v.Field(i).SetInt(0)
			}
		}
		return true
	}, nil)
}

// hasReturn reports whether the sub-tree rooted at p contains a ReturnStmt.
func hasReturn(p Path) bool {
	found := false
	p.Traverse(map[string]func(Path){
		"*ast.ReturnStmt": func(cp Path) {
			found = true
			cp.Stop()
		},
	})
	return found
}

var isFallthrough = CreateTypeChecker(Checks{
	{"+: node.Tok -> fallthrough"},
})

// hasFallthrough reports whether the sub-tree rooted at p contains a
// fallthrough BranchStmt.
func hasFallthrough(p Path) bool {
	found := false
	p.Traverse(map[string]func(Path){
		"*ast.BranchStmt": func(bp Path) {
			if isFallthrough(bp) {
				found = true
				bp.Stop()
			}
		},
	})
	return found
}

var isUnlabeledBreak = CreateTypeChecker(Checks{
	{"-: node.Label -> +"},
	{"+: node.Tok -> break"},
})

func hasInnerBreak(p Path, body []ast.Stmt) bool {
	found := false
	skip := func(sp Path) { sp.Skip() }
	p.Traverse(map[string]func(Path){
		"*ast.ForStmt":        skip,
		"*ast.RangeStmt":      skip,
		"*ast.SwitchStmt":     skip,
		"*ast.TypeSwitchStmt": skip,
		"*ast.SelectStmt":     skip,
		"*ast.FuncLit":        skip,
		"*ast.BranchStmt": func(bp Path) {
			if isUnlabeledBreak(bp) && bp.Node != body[len(body)-1] {
				found = true
				bp.Stop()
			}
		},
	})
	return found
}

var isBreak = CreateTypeChecker(Checks{
	{"+: node.Tok -> break"},
})

// removeBreaks drops break statements from a case body. A break at the end of a
// case body is meaningless once the switch becomes an if.
func removeBreaks(stmts []ast.Stmt) []ast.Stmt {
	out := make([]ast.Stmt, 0, len(stmts))
	for _, s := range stmts {
		if isBreak(Path{Node: s}) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// Plugin wraps the rule for the registry: an AST-walking plugin.
type Plugin struct{}

func (Plugin) Report(p Path) string            { return Report(p) }
func (Plugin) Fix(p Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() Traverser             { return Traverse() }
