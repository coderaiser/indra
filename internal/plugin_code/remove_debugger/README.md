# code/remove-debugger

`println`, `print` and `spew.Dump` are debugging leftovers.

## ❌ Incorrect code example

    func f(a int) {
    	println(a)
    	g()
    }

## ✅ Correct code example

    func f(a int) {
    	g()
    }
