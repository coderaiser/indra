package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"coderaiser/indra/internal/config"

	. "github.com/coderaiser/go-tape"
)

func failure(t *testing.T, content string) string {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, config.Name), []byte(content), 0o644)
	_, err := config.Load(dir)
	if err == nil {
		return ""
	}
	return strings.TrimPrefix(err.Error(), filepath.Join(dir, config.Name))
}

func TestLoadErrors(t *testing.T) {
	mismatch := failure(t, "plugins = 1\n")
	unknown := failure(t, "a = 1\n\n[nope]\nb = 1\n")
	rule := failure(t, "[rules]\na = 1\n")
	matched := failure(t, "[match.\"*.go\"]\na = \"yes\"\n")

	Test(t, "config: a wrong type", func(t *T) {
		t.Match(mismatch, "plugins")
		t.End()
	})

	Test(t, "config: an unknown key", func(t *T) {
		t.Match(unknown, "unknown key")
		t.End()
	})

	Test(t, "config: a wrong rule value", func(t *T) {
		t.Match(rule, `rule "a" must be`)
		t.End()
	})

	Test(t, "config: a wrong match value", func(t *T) {
		t.Match(matched, `rule "a" must be`)
		t.End()
	})
}

func TestOverrideRulesByPath(t *testing.T) {
	match := config.MatchConfig{"a/*.go": {"x": "off"}}
	result := len(match.OverrideRules("a/b.go"))

	Test(t, "config: a pattern with a slash matches the path", func(t *T) {
		t.Equal(result, 1)
		t.End()
	})
}

func TestFindWithoutDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	_ = os.Mkdir(dir, 0o755)
	t.Chdir(dir)
	_ = os.Remove(dir)
	_, result := config.Find(".")

	Test(t, "config: a removed directory has no config", func(t *T) {
		t.NotOk(result)
		t.End()
	})
}

func TestBareAndAdd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ci.toml")
	_ = os.WriteFile(path, []byte("plugins = [\"tape\"]\n"), 0o644)
	bare := config.Bare()
	added, _ := config.Add(bare, path)
	_, failed := config.Add(bare, filepath.Join(dir, "missing.toml"))

	Test(t, "config: bare has no rules", func(t *T) {
		t.Ok(bare.Rules == nil && bare.Match == nil)
		t.End()
	})

	Test(t, "config: add merges a file", func(t *T) {
		t.DeepEqual(added.Plugins, []string{"tape"})
		t.End()
	})

	Test(t, "config: add reports a missing file", func(t *T) {
		t.Ok(failed)
		t.End()
	})
}
