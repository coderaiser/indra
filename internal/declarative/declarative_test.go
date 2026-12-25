package declarative_test

import (
	"os"
	"path/filepath"
	"testing"

	"coderaiser/indra/internal/declarative"

	. "github.com/coderaiser/go-tape"
)

func load(t *testing.T, content string) (int, error) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.toml"), []byte(content), 0o644)
	plugins, err := declarative.Load([]string{dir})
	return len(plugins), err
}

func TestLoad(t *testing.T) {
	count, _ := load(t, "report = \"r\"\n[replace]\n\"a()\" = \"b()\"\n")
	_, broken := load(t, "report = ")
	_, unknown := load(t, "nope = 1\n")
	_, empty := load(t, "")
	_, missing := declarative.Load([]string{filepath.Join(t.TempDir(), "no")})
	plugin := declarative.New("report", map[string]string{"a": "b"})

	Test(t, "declarative: loads a rule", func(t *T) {
		t.Equal(count, 1)
		t.End()
	})

	Test(t, "declarative: rejects bad files", func(t *T) {
		t.Ok(broken != nil && unknown != nil && empty != nil && missing != nil)
		t.End()
	})

	Test(t, "declarative: a plugin", func(t *T) {
		result := []any{plugin.Report(), len(plugin.Replace()), len(plugin.Exclude())}
		expected := []any{"report", 1, 0}
		t.DeepEqual(result, expected)
		t.End()
	})
}
