package indra_test

import (
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestCLINoConfig(t *testing.T) {
	project(t, map[string]string{"a.go": calls})
	code, _ := withHook(func() {}, "--no-config", "a.go")
	named, _ := withHook(func() {}, "--no-config", "--plugins", "hooked", "a.go")
	_, out := withHook(func() {}, "--no-config", "--fix", "-t", "a() -> c()", "a.go")
	fixed := read("a.go")

	Test(t, "cli: --no-config runs no rules", func(t *T) {
		t.Equal(code, 0)
		t.End()
	})

	Test(t, "cli: --no-config runs the named plugins", func(t *T) {
		t.Equal(named, 1)
		t.End()
	})

	Test(t, "cli: --no-config runs a transform", func(t *T) {
		t.Ok(out == "" && strings.Contains(fixed, "c()"))
		t.End()
	})
}

func TestCLIConfigFile(t *testing.T) {
	project(t, map[string]string{"a.go": calls, "ci.toml": "plugins = [\"hooked\"]\n", "bad.toml": "a = 1\n"})
	t.Setenv("INDRA_CONFIG_FILE", "ci.toml")
	added, _ := withHook(func() {}, "--no-config", "a.go")
	t.Setenv("INDRA_CONFIG_FILE", "bad.toml")
	bad, _ := withHook(func() {}, "a.go")

	Test(t, "cli: INDRA_CONFIG_FILE adds a config", func(t *T) {
		t.Equal(added, 1)
		t.End()
	})

	Test(t, "cli: a broken INDRA_CONFIG_FILE is reported", func(t *T) {
		t.Equal(bad, 12)
		t.End()
	})
}
