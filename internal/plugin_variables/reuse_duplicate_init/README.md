# variables/reuse-duplicate-init

The same field read twice can reuse the first variable.

## ❌ Incorrect code example

    func f(o T) {
    	a := o.x.y
    	b := o.x.y
    	g(a, b)
    }

## ✅ Correct code example

    func f(o T) {
    	a := o.x.y
    	b := a
    	g(a, b)
    }
