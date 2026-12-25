package config_test

import (
	"testing"

	"github.com/BurntSushi/toml"

	"coderaiser/indra/internal/config"

	. "github.com/coderaiser/go-tape"
)

func decode(data string) (config.Config, error) {
	var cfg config.Config
	_, err := toml.Decode(data, &cfg)
	return cfg, err
}

func TestIgnoreList(t *testing.T) {
	list, _ := decode("ignore = [\"a.go\"]\n")
	table, _ := decode("[ignore]\npatterns = [\"b.go\"]\n")
	_, number := decode("ignore = 1\n")
	_, item := decode("ignore = [1]\n")
	_, key := decode("[ignore]\nother = []\n")

	Test(t, "config: ignore is a list or a table of patterns", func(t *T) {
		result := append(list.Ignore.Patterns, table.Ignore.Patterns...)
		expected := []string{"a.go", "b.go"}
		t.DeepEqual(result, expected)
		t.End()
	})

	Test(t, "config: ignore rejects other values", func(t *T) {
		t.Ok(number != nil && item != nil && key != nil)
		t.End()
	})
}
