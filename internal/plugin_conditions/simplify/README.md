# conditions/simplify

Simplify condition.

## ❌ Incorrect code example

    package fixture

    func f(a bool) {
    	if a {
    		println("same")
    	} else {
    		println("same")
    	}
    }

## ✅ Correct code example

    package fixture

    func f(a bool) {
    	println("same")
    }
