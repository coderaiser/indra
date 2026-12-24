# conditions/merge-if-statements

Merge if statements.

## ❌ Incorrect code example

    package fixture

    func f(a, b bool) {
    	if a {
    		if b {
    			println("both")
    		}
    	}
    }

## ✅ Correct code example

    package fixture

    func f(a, b bool) {
    	if a && b {
    		println("both")
    	}
    }
