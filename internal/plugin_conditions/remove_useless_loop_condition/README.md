# conditions/remove-useless-loop-condition

`for true` is `for`.

## ❌ Incorrect code example

    func f() {
    	for true {
    		a()
    	}
    }

## ✅ Correct code example

    func f() {
    	for {
    		a()
    	}
    }
