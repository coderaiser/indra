package indra_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"

	indra "coderaiser/indra"
)

const sliceSrc = "package p\n\nfunc F() {\n\tt.Equal(1, []int{1})\n}\n"

func project(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		os.WriteFile(path, []byte(content), 0644)
	}
	t.Chdir(dir)
	t.Setenv("CI", "")
	t.Setenv("INDRA_PROGRESS_BAR", "0")
	t.Setenv("INDRA_FORMATTER", "dump")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	return dir
}

func cli(args ...string) (int, string) {
	var buf bytes.Buffer
	err := indra.WithStderr(&buf, func() error {
		return indra.Indra(testRegistry, args, &buf)
	})
	return indra.Code(err), buf.String()
}

func read(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestCLIInvalidConfig(t *testing.T) {
	project(t, map[string]string{".indra.toml": "[rules\n", "a.go": "package p\n"})
	code, out := cli("a.go")

	Test(t, "cli: broken config exits with 12 and the line", func(t *T) {
		t.Ok(code == 12 && strings.Contains(out, ".indra.toml:2"))
		t.End()
	})
}

func TestCLIUnknownKey(t *testing.T) {
	project(t, map[string]string{".indra.toml": "\nprocessors = [\"go\"]\n", "a.go": "package p\n"})
	code, out := cli("a.go")

	Test(t, "cli: unknown key is rejected", func(t *T) {
		t.Ok(code == 12 && strings.Contains(out, ".indra.toml:2: unknown key"))
		t.End()
	})
}

func TestCLIBadValue(t *testing.T) {
	project(t, map[string]string{".indra.toml": "[match.\"*.go\"]\ntape = \"yes\"\n", "a.go": "package p\n"})
	code, _ := cli("a.go")

	Test(t, "cli: unknown rule value is rejected", func(t *T) {
		t.Equal(code, 12)
		t.End()
	})
}

func TestCLIParentConfig(t *testing.T) {
	dir := project(t, map[string]string{
		".indra.toml":   "[match]\n\"sub/*.go\" = { \"tape\" = \"on\" }\n",
		"sub/a.go":      sliceSrc,
		"sub/deep/b.go": "package p\n",
	})
	t.Chdir(filepath.Join(dir, "sub"))
	code, out := cli("a.go")

	Test(t, "cli: parent config is used and match sees the relative path", func(t *T) {
		t.Ok(code == 1 && strings.Contains(out, "tape/"))
		t.End()
	})
}

func TestCLIExitCodes(t *testing.T) {
	project(t, map[string]string{"a.go": "package p\n"})
	formatter, _ := cli("-f", "nope", "a.go")
	missing, _ := cli("nope.go")
	ruler, _ := cli("--fix", "--enable", "tape", "a.go")
	noFiles, _ := cli("--enable-all")
	value, _ := cli("a.go", "--fix-count")
	count, _ := cli("--fix-count", "x", "a.go")
	transform, _ := cli("--transform", "nope", "a.go")
	pattern, _ := cli("--transform", "func ( -> a()", "a.go")
	rulesdir, _ := cli("--rulesdir", "nope", "a.go")
	staged, _ := cli("--staged")

	Test(t, "cli: exit codes follow putout", func(t *T) {
		result := []int{formatter, missing, ruler, noFiles, value, count, transform, pattern, rulesdir, staged}
		expected := []int{5, 3, 10, 11, 7, 7, 7, 12, 12, 14}
		t.DeepEqual(result, expected)
		t.End()
	})
}

func TestCLIParserPlace(t *testing.T) {
	project(t, map[string]string{"a.go": "package p\n\nfunc (\n"})
	code, out := cli("-f", "json", "a.go")

	Test(t, "cli: a syntax error is a place of rule parser", func(t *T) {
		t.Ok(code == 1 && strings.Contains(out, `"rule": "parser"`))
		t.End()
	})
}

func TestCLIFlags(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc})
	help, usage := cli("--help")
	_, version := cli("-v")
	worker, _ := cli("--no-worker", "--worker", "--no-ci", "a_test.go")
	quiet, _ := cli("--no-config", "--no-cache", "--fresh", "--cache", "--ci", "--config", "a_test.go")
	none, out := cli("--plugins", "remove-unused-variables", "a_test.go")

	Test(t, "cli: help lists the new flags", func(t *T) {
		t.Ok(help == 0 && strings.Contains(usage, "--rulesdir") && version != "")
		t.End()
	})

	Test(t, "cli: worker flags are accepted", func(t *T) {
		t.Ok(worker == 1 && quiet == 1)
		t.End()
	})

	Test(t, "cli: plugins restricts rules", func(t *T) {
		t.Ok(none == 0 && out == "")
		t.End()
	})
}

func TestCLITransformAndRulesdir(t *testing.T) {
	project(t, map[string]string{
		"a.go":               "package p\n\nfunc F() {\n\tfoo(1)\n\tbar(2)\n\tbaz(3)\n}\n",
		"rules/use-qux.toml": "report = \"use qux\"\nexclude = [\"baz(__a)\"]\n\n[replace]\n\"bar(__a)\" = \"qux(__a)\"\n\"baz(__a)\" = \"qux(__a)\"\n",
		"bad/broken.toml":    "report = \"x\"\n",
		"unknown/other.toml": "other = 1\n",
		"syntax/broken.toml": "report\n",
	})
	code, _ := cli("--fix", "--rulesdir", "rules", "--transform", "foo(__a) -> zed(__a)", "--plugins", "use-qux", "a.go")
	out := read("a.go")
	bad, _ := cli("--rulesdir", "bad", "a.go")
	unknown, _ := cli("--rulesdir", "unknown", "a.go")
	syntax, _ := cli("--rulesdir", "syntax", "a.go")

	Test(t, "cli: transform and rulesdir rewrite code", func(t *T) {
		t.Ok(code == 0 && strings.Contains(out, "zed(1)") && strings.Contains(out, "qux(2)") && strings.Contains(out, "baz(3)"))
		t.End()
	})

	Test(t, "cli: broken rule files are rejected", func(t *T) {
		t.Ok(bad == 12 && unknown == 12 && syntax == 12)
		t.End()
	})
}

func TestCLIRuler(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc, ".indra.toml": "[rules]\n\"tape\" = \"on\"\n\n[progress]\nminCount = 1\n"})
	cli("--disable", "tape")
	disabled := read(".indra.toml")
	cli("--enable", "conditions")
	enabled := read(".indra.toml")
	cli("--match", "*_x.go")
	matched := read(".indra.toml")
	again, _ := cli("--match", "*_x.go")

	Test(t, "cli: disable replaces the rule line", func(t *T) {
		t.Ok(strings.Contains(disabled, "\"tape\" = \"off\""))
		t.End()
	})

	Test(t, "cli: enable adds a rule to the rules section", func(t *T) {
		t.Ok(strings.Index(enabled, "conditions") < strings.Index(enabled, "[progress]"))
		t.End()
	})

	Test(t, "cli: match moves rules", func(t *T) {
		t.Ok(strings.Contains(matched, "[match.\"*_x.go\"]") && again == 12)
		t.End()
	})
}

func TestCLIRulerAll(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc})
	cli("--disable-all", "a_test.go")
	disabled := read(".indra.toml")
	code, _ := cli("a_test.go")
	cli("--enable-all", "a_test.go")
	missing, _ := cli("--match", "x")
	os.Remove(".indra.toml")
	absent, _ := cli("--match", "x")

	Test(t, "cli: disable-all turns reporting rules off", func(t *T) {
		t.Ok(strings.Contains(disabled, "= \"off\"") && code == 0)
		t.End()
	})

	Test(t, "cli: match without config fails", func(t *T) {
		t.Ok(absent == 12 && missing == 0)
		t.End()
	})
}

func TestCLICache(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc})
	t.Setenv("INDRA_DEBUG", "1")
	t.Setenv("INDRA_TIME", "1")
	first, _ := cli("a_test.go")
	second, out := cli("a_test.go")
	fixed, _ := cli("--fix", "a_test.go")

	Test(t, "cli: cached places are reported again", func(t *T) {
		t.Ok(first == 1 && second == 1 && strings.Contains(out, "tape/"))
		t.End()
	})

	Test(t, "cli: fix ignores cached places", func(t *T) {
		t.Ok(fixed == 0 && strings.Contains(read("a_test.go"), "DeepEqual"))
		t.End()
	})
}

func TestCLIStaged(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc, "b.txt": "x"})
	exec.Command("git", "init", "-q").Run()
	exec.Command("git", "add", "a_test.go", "b.txt").Run()
	code, _ := cli("--staged", "--fix")
	staged, _ := exec.Command("git", "show", ":a_test.go").Output()

	Test(t, "cli: staged files are fixed and staged again", func(t *T) {
		t.Ok(code == 0 && strings.Contains(string(staged), "DeepEqual"))
		t.End()
	})
}

func TestCLIInteractive(t *testing.T) {
	project(t, map[string]string{"a.go": "package p\n"})
	chosen := indra.WithInput("2\n", func() int {
		code, _ := cli("--interactive", "a.go")
		return code
	})
	canceled := indra.WithInput("\n", func() int {
		code, _ := cli("--interactive", "a.go")
		return code
	})

	Test(t, "cli: interactive chooses a formatter", func(t *T) {
		t.Ok(chosen == 0 && canceled == 15)
		t.End()
	})
}

func TestCLIUnhandled(t *testing.T) {
	err := indra.ExitError{Code: 13, Err: errors.New("boom")}

	Test(t, "cli: an exit error keeps its code and cause", func(t *T) {
		t.Ok(indra.Code(err) == 13 && err.Error() == "boom" && errors.Unwrap(err) != nil)
		t.End()
	})
}
