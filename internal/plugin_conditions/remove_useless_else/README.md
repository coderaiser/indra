# conditions/remove-useless-else

Remove useless else.

## ❌ Incorrect code example

    package fixture

    func f(x int) string {
    	if x > 0 {
    		return "positive"
    	} else {
    		return "non-positive"
    	}
    }

## ✅ Correct code example

    package fixture

    func f(x int) string {
    	if x > 0 {
    		return "positive"
    	}
    	return "non-positive"
    }
