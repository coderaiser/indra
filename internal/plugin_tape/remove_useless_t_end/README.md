# tape/remove-useless-t-end

Avoid useless "t.end()".

## ❌ Incorrect code example

    package fixture

    import (
    	"testing"

    	. "coderaiser/indra/internal/test"
    )

    var Test = CreateTest("remove-useless-t-end", nil)

    func f(t *testing.T) {
    	Test(t, "two ends", func(t *T) {
    		t.Equal(1, 1)
    		t.End()
    		t.End()
    	})
    }

## ✅ Correct code example

    package fixture

    import (
    	"testing"

    	. "coderaiser/indra/internal/test"
    )

    var Test = CreateTest("remove-useless-t-end", nil)

    func f(t *testing.T) {
    	Test(t, "two ends", func(t *T) {
    		t.Equal(1, 1)
    		t.End()
    	})
    }
