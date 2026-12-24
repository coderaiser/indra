# tape/remove-default-messages

Avoid passing default messages to operators.

## ❌ Incorrect code example

    package fixture

    import "testing"

    func TestFoo(t *testing.T) {
    	t.Ok(cond, "should be truthy")
    	t.NotOk(other, "should be falsy")
    	t.Equal(a, b, "should equal")
    	t.DeepEqual(c, d, "should deep equal")
    	t.End()
    }

## ✅ Correct code example

    package fixture

    import "testing"

    func TestFoo(t *testing.T) {
    	t.Ok(cond)
    	t.NotOk(other)
    	t.Equal(a, b)
    	t.DeepEqual(c, d)
    	t.End()
    }
