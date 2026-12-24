# tape/remove-only

Remove "test.only".

## ❌ Incorrect code example

    package fixture

    import (
    	Test "github.com/coderaiser/go-tape"
    	"testing"
    )

    func TestFoo(t *testing.T) {
    	Test.Only(t, "remove-only: something", func(t *Test.T) {
    		t.Equal(1, 1)
    	})
    }

## ✅ Correct code example

    package fixture

    import (
    	Test "github.com/coderaiser/go-tape"
    	"testing"
    )

    func TestFoo(t *testing.T) {
    	Test(t, "remove-only: something", func(t *Test.T) {
    		t.Equal(1, 1)
    	})
    }
