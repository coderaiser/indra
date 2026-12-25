package ruler_test

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/ruler"
)

func write(t *testing.T, content string) string {
	path := filepath.Join(t.TempDir(), ".indra.toml")
	if content != "" {
		_ = os.WriteFile(path, []byte(content), 0o644)
	}
	return path
}

func read(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func TestSet(t *testing.T) {
	missing := write(t, "")
	_ = ruler.Set(missing, []string{"a"}, "off")
	other := write(t, "[match]\n")
	_ = ruler.Set(other, []string{"a"}, "on")
	existing := write(t, "[rules]\n\"a\" = \"on\"\nb = \"on\"\n\n[match]\n")
	_ = ruler.Set(existing, []string{"a", "c"}, "off")
	failed := ruler.Set(t.TempDir(), nil, "on")

	Test(t, "ruler: creates a section", func(t *T) {
		result := read(missing)
		t.Equal(result, "[rules]\n\"a\" = \"off\"\n")
		t.End()
	})

	Test(t, "ruler: appends a section", func(t *T) {
		result := read(other)
		t.Equal(result, "[match]\n\n[rules]\n\"a\" = \"on\"\n")
		t.End()
	})

	Test(t, "ruler: replaces and inserts", func(t *T) {
		result := read(existing)
		t.Equal(result, "[rules]\n\"a\" = \"off\"\nb = \"on\"\n\"c\" = \"off\"\n\n[match]\n")
		t.End()
	})

	Test(t, "ruler: cannot read a directory", func(t *T) {
		t.Ok(failed)
		t.End()
	})
}

func TestMatch(t *testing.T) {
	missing := ruler.Match(write(t, ""), "*.go")
	empty := ruler.Match(write(t, "[match]\n"), "*.go")
	path := write(t, "[rules]\n\"a\" = \"off\"\n")
	failed := ruler.Match(path, "*.go")

	Test(t, "ruler: match needs a file", func(t *T) {
		t.Ok(missing)
		t.End()
	})

	Test(t, "ruler: match needs rules", func(t *T) {
		t.Ok(empty)
		t.End()
	})

	Test(t, "ruler: match converts rules", func(t *T) {
		t.NotOk(failed)
		t.End()
	})
}
