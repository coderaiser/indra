package cache_test

import (
	"os"
	"path/filepath"
	"testing"

	"coderaiser/indra/internal/cache"
	"coderaiser/indra/types"

	. "github.com/coderaiser/go-tape"
)

func TestCache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a", "cache.json")
	key := cache.Key("a", "b")
	first := cache.Open(path, false)
	first.Set(key, []types.Place{{Rule: "r"}})
	saved := first.Save()
	places, ok := cache.Open(path, false).Get(key)
	_, fresh := cache.Open(path, true).Get(key)

	var none *cache.Cache
	none.Set(key, nil)
	_, found := none.Get(key)
	skipped := none.Save()

	_ = os.WriteFile(filepath.Join(dir, "file"), nil, 0o644)
	failed := cache.Open(filepath.Join(dir, "file", "cache.json"), false).Save()

	Test(t, "cache: keeps places", func(t *T) {
		t.Ok(saved == nil && ok && len(places) == 1 && !fresh)
		t.End()
	})

	Test(t, "cache: without a cache", func(t *T) {
		t.Ok(!found && skipped == nil)
		t.End()
	})

	Test(t, "cache: cannot save", func(t *T) {
		t.Ok(failed)
		t.End()
	})
}
