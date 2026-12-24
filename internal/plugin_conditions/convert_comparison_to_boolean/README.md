# conditions/convert-comparison-to-boolean

A boolean does not need a comparison with `true` or `false`.

## ❌ Incorrect code example

    func f(a, b bool) {
    	if a == true && b == false {
    	}
    }

## ✅ Correct code example

    func f(a, b bool) {
    	if a && !b {
    	}
    }
