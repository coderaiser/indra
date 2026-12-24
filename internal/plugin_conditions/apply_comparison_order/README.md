# conditions/apply-comparison-order

A constant belongs on the right side of a comparison.

## ❌ Incorrect code example

    func f(a int, err error) {
    	if nil != err || 1 < a {
    	}
    }

## ✅ Correct code example

    func f(a int, err error) {
    	if err != nil || a > 1 {
    	}
    }
