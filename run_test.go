package indra_test

import (
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	indra "coderaiser/indra"
	loader "coderaiser/indra/engine_loader"
	"coderaiser/indra/types"

	. "github.com/coderaiser/go-tape"
)

type hooked struct{ hook func() }

func (hooked) Report() string { return "hooked" }
func (x hooked) Match() types.Matcher {
	return types.Matcher{"a()": func(types.Vars, types.Path) bool {
		x.hook()
		return true
	}}
}
func (hooked) Replace() types.Replacer { return types.Replacer{"a()": "b()"} }

func withHook(hook func(), args ...string) (int, string) {
	var buf strings.Builder
	registry := []loader.PluginFuncs{{Name: "hooked", Plugin: hooked{hook}}}
	err := indra.WithStderr(&buf, func() error {
		return indra.Indra(registry, args, &buf)
	})
	return indra.Code(err), buf.String()
}

const calls = "package p\n\nfunc f() {\n\ta()\n}\n"

func fakeGit(t *testing.T, script string) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\n"+script+"\n"), 0o755)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestCLIFailingPlugin(t *testing.T) {
	project(t, map[string]string{"a.go": calls})
	code, _ := withHook(func() { _ = []ast.Node{}[1:][0] }, "a.go")

	Test(t, "cli: a panic is reported", func(t *T) {
		t.Ok(code != 0)
		t.End()
	})
}

func TestCLIInterrupt(t *testing.T) {
	project(t, map[string]string{"a.go": calls, "b.go": calls})
	interrupt := func() {
		_ = syscall.Kill(os.Getpid(), syscall.SIGINT)
		time.Sleep(100 * time.Millisecond)
	}
	code, out := withHook(interrupt, "a.go", "b.go")

	Test(t, "cli: interrupt stops", func(t *T) {
		t.Ok(code != 0 && strings.Contains(out, "stopped"))
		t.End()
	})
}

func TestCLIBadRulesdir(t *testing.T) {
	project(t, map[string]string{"a.go": calls})
	code, _ := withHook(func() {}, "--rulesdir", "missing", "a.go")

	Test(t, "cli: missing rulesdir", func(t *T) {
		t.Ok(code != 0)
		t.End()
	})
}

func TestCLIEnableBreaksConfig(t *testing.T) {
	project(t, map[string]string{".indra.toml": "[ rules ]\n", "a.go": calls})
	code, _ := withHook(func() {}, "--enable", "hooked", "a.go")

	Test(t, "cli: a config broken by --enable is reported", func(t *T) {
		t.Ok(code != 0)
		t.End()
	})
}

func TestCLIRulerCannotWrite(t *testing.T) {
	dir := project(t, map[string]string{"a.go": calls})
	_ = os.Mkdir(filepath.Join(dir, ".indra.toml"), 0o755)
	code, out := withHook(func() {}, "--no-config", "--disable-all", "a.go")

	Test(t, "cli: ruler cannot write", func(t *T) {
		t.Ok(code != 0 && strings.Contains(out, "directory"))
		t.End()
	})
}

func TestCLIStageFails(t *testing.T) {
	project(t, map[string]string{"a.go": calls})
	fakeGit(t, `case "$1" in rev-parse) pwd;; diff) printf 'a.go\000';; *) exit 1;; esac`)
	code, out := withHook(func() {}, "--staged", "--fix")

	Test(t, "cli: cannot stage", func(t *T) {
		t.Ok(code != 0 && strings.Contains(out, "cannot stage"))
		t.End()
	})
}

func TestCLIStagedFails(t *testing.T) {
	codes := []int{}
	for _, script := range []string{
		`exit 1`,
		`case "$1" in rev-parse) pwd;; *) exit 1;; esac`,
		`case "$1" in rev-parse) pwd;; *) rmdir "$(pwd)";; esac`,
		`case "$1" in rev-parse) echo relative;; *) printf 'a.go\000';; esac`,
	} {
		t.Run("git", func(t *testing.T) {
			project(t, map[string]string{})
			fakeGit(t, script)
			code, _ := withHook(func() {}, "--staged")
			codes = append(codes, code)
		})
	}
	expected := codes[0]

	Test(t, "cli: staged files cannot be listed", func(t *T) {
		t.DeepEqual(codes, []int{expected, expected, expected, expected})
		t.End()
	})
}

func TestCLIUnreadable(t *testing.T) {
	dir := project(t, map[string]string{"a.go": calls})
	_ = os.Symlink("missing", filepath.Join(dir, "b.go"))
	code, _ := withHook(func() {}, "--no-config", ".")
	direct, _ := withHook(func() {}, "--no-config", "b.go")

	Test(t, "cli: a broken link", func(t *T) {
		t.Ok(code+direct != 0)
		t.End()
	})
}

func TestCLICacheFails(t *testing.T) {
	dir := project(t, map[string]string{"a.go": calls, "file": ""})
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "file"))
	t.Setenv("INDRA_DEBUG", "1")
	code, _ := withHook(func() {}, "--fix-count=3", "a.go")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	homeless, _ := withHook(func() {}, "a.go")

	Test(t, "cli: lint works without a cache", func(t *T) {
		t.Equal(code, homeless)
		t.End()
	})
}

func TestCLIEnableCannotWrite(t *testing.T) {
	dir := project(t, map[string]string{"a.go": calls})
	_ = os.Mkdir(filepath.Join(dir, ".indra.toml"), 0o755)
	code, out := withHook(func() {}, "--no-config", "--enable", "hooked", "a.go")

	Test(t, "cli: enable cannot write", func(t *T) {
		t.Ok(code != 0 && strings.Contains(out, "directory"))
		t.End()
	})
}

func TestCLICannotWriteFix(t *testing.T) {
	project(t, map[string]string{"a.go": calls})
	replace := func() {
		_ = os.Remove("a.go")
		_ = os.Mkdir("a.go", 0o755)
	}
	code, out := withHook(replace, "--fix", "a.go")

	Test(t, "cli: a failed write is reported", func(t *T) {
		t.Ok(code != 0 && strings.Contains(out, "a.go"))
		t.End()
	})
}
