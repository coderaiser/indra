# conditions/remove-constant

A branch of a constant condition is always or never executed.

## ❌ Incorrect code example

    func f() {
    	if true {
    		a()
    	}
    	if false {
    		b()
    	}
    }

## ✅ Correct code example

    func f() {
    	a()
    }
