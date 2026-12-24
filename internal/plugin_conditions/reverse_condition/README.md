# conditions/reverse-condition

Reverse condition.

## ❌ Incorrect code example

    package fixture

    func f(a, b int) bool {
    	return !(a > b)
    }

## ✅ Correct code example

    package fixture

    func f(a, b int) bool {
    	return a <= b
    }
