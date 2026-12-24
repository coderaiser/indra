# conditions/evaluate

A comparison of two literals has a known result.

## ❌ Incorrect code example

    func f() {
    	if 1 > 2 {
    	}
    }

## ✅ Correct code example

    func f() {
    	if false {
    	}
    }
