# conditions/remove-boolean

Remove boolean.

## ❌ Incorrect code example

    package fixture

    func f(x bool) bool {
    	return x == true
    }

## ✅ Correct code example

    package fixture

    func f(x bool) bool {
    	return x
    }
