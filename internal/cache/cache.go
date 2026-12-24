package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"

	"coderaiser/indra/types"
)

type Cache struct {
	path    string
	entries map[string][]types.Place
	used    map[string][]types.Place
}

func Key(parts ...string) string {
	hash := sha256.New()
	for _, part := range parts {
		sum := sha256.Sum256([]byte(part))
		hash.Write(sum[:])
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func Open(path string, fresh bool) *Cache {
	c := &Cache{path: path, entries: map[string][]types.Place{}, used: map[string][]types.Place{}}
	if data, err := os.ReadFile(path); err == nil && !fresh {
		_ = json.Unmarshal(data, &c.entries)
	}
	return c
}

func (c *Cache) Get(key string) ([]types.Place, bool) {
	if c == nil {
		return nil, false
	}
	places, ok := c.entries[key]
	if ok {
		c.used[key] = places
	}
	return places, ok
}

func (c *Cache) Set(key string, places []types.Place) {
	if c != nil {
		c.used[key] = places
	}
}

func (c *Cache) Save() error {
	if c == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0755); err != nil {
		return err
	}
	data, _ := json.Marshal(c.used)
	return os.WriteFile(c.path, data, 0644)
}
