# variables/remove-useless-rename

An import renamed to its own path does not need the name.

## ❌ Incorrect code example

    import fmt "fmt"

    func f() {
    	fmt.Println()
    }

## ✅ Correct code example

    import "fmt"

    func f() {
    	fmt.Println()
    }
