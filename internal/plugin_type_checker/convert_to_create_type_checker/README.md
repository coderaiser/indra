# type-checker/convert-to-create-type-checker

A function that checks one node type is a type checker.

## ❌ Incorrect code example

    func isReturn(p Path) bool {
    	_, ok := p.Node.(*ast.ReturnStmt)
    	return ok
    }

## ✅ Correct code example

    var isReturn = CreateTypeChecker(Checks{{"+: -> ReturnStmt"}})
