# indra/apply-insert-after

Plugins use the operators, not the methods of a path.

## ❌ Incorrect code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	path.InsertAfter(node)
    }

## ✅ Correct code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	InsertAfter(path, node)
    }
