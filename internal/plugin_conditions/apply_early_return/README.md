# conditions/apply-early-return

Apply early return.

## ❌ Incorrect code example

    package fixture

    func f(x int) {
    	if x > 0 {
    		println("positive")
    	} else {
    		println("non-positive")
    	}
    }

## ✅ Correct code example

    package fixture

    func f(x int) {
    	if x > 0 {
    		println("positive")
    		return
    	}
    	println("non-positive")
    }
