package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"coderaiser/indra/internal/config"

	. "github.com/coderaiser/go-tape"
)

func load(files map[string]string) (config.Config, error) {
	dir, _ := os.MkdirTemp("", "indra")
	defer os.RemoveAll(dir)
	for name, content := range files {
		path := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		os.WriteFile(path, []byte(content), 0644)
	}
	return config.Load(filepath.Join(dir, "sub"))
}

func TestInherit(t *testing.T) {
	cfg, _ := load(map[string]string{
		".indra.toml":     "[rules]\na = \"off\"\nb = [\"on\", {}]\nc = [\"off\", {}]\n",
		"sub/.indra.toml": "[match.\"*.go\"]\nd = [\"on\", {}]\n",
	})
	_, broken := load(map[string]string{".indra.toml": "[rules\n", "sub/.indra.toml": "[rules]\n"})

	Test(t, "config: a child keeps the rules of the parent", func(t *T) {
		t.Ok(cfg.Rules["a"] == "off" && cfg.Rules["c"] == "off")
		t.End()
	})

	Test(t, "config: a list is turned into options", func(t *T) {
		_, rule := cfg.Rules["b"].(map[string]any)
		_, match := cfg.Match["*.go"]["d"].(map[string]any)
		t.Ok(rule && match)
		t.End()
	})

	Test(t, "config: a broken parent is reported", func(t *T) {
		t.Ok(broken)
		t.End()
	})
}
