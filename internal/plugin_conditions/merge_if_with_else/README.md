# conditions/merge-if-with-else

Merge if with else.

## ❌ Incorrect code example

    package fixture

    func f(a, b bool) {
    	if a {
    		println("same")
    	} else if b {
    		println("same")
    	}
    }

## ✅ Correct code example

    package fixture

    func f(a, b bool) {
    	if a || b {
    		println("same")
    	}
    }
