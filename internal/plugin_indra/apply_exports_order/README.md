# indra/apply-exports-order

Apply exports order.

## ❌ Incorrect code example

    package fixture

    import . "coderaiser/indra/types"

    var unused = 1

    func helper() {}

    func Traverse() Traverser {
    	return Traverser{}
    }

    func Extra() {}

    func Report(_ Path) string { return "reorder" }

    func Fix(_ Path, _ map[string]any) {}

## ✅ Correct code example

    package fixture

    import . "coderaiser/indra/types"

    var unused = 1

    func helper() {}

    func Report(_ Path) string { return "reorder" }

    func Fix(_ Path, _ map[string]any) {}
    func Traverse() Traverser {
    	return Traverser{}
    }

    func Extra() {}
