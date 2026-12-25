package types_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/types"
)

func TestStores(t *testing.T) {
	Test(t, "stores: keeps a value", func(t *T) {
		stores := types.NewStores()
		stores.Store("a", 1)
		result, _ := stores.Get("a")
		t.Equal(result, any(1))
		t.End()
	})

	Test(t, "stores: pushes to a list", func(t *T) {
		stores := types.NewStores()
		stores.Push("a", 1)
		result := stores.List("a")
		expected := []any{1}
		t.DeepEqual(result, expected)
		t.End()
	})

	Test(t, "stores: keeps lists of a group in order", func(t *T) {
		stores := types.NewStores()
		stores.Uplist("group", "b", 1)
		stores.Uplist("group", "a", 2)
		stores.Uplist("group", "b", 3, 4)
		result := []any{stores.Keys("group"), stores.Entry("group", "b")}
		expected := []any{[]string{"b", "a"}, []any{1, 3, 4}}
		t.DeepEqual(result, expected)
		t.End()
	})

	Test(t, "stores: keeps paths", func(t *T) {
		stores := types.NewStores()
		stores.PushPath("a", types.Path{})
		result := len(stores.Paths("a"))
		t.Equal(result, 1)
		t.End()
	})
}
