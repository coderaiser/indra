package processor_go

import (
	"go/token"
	"os"
	"path/filepath"
	"testing"

	loader "coderaiser/indra/engine_loader"
	runner "coderaiser/indra/engine_runner"
	"coderaiser/indra/types"

	. "github.com/coderaiser/go-tape"
)

type looking struct{ look func(types.Path) }

func (looking) Report(types.Path) string       { return "l" }
func (looking) Fix(types.Path, map[string]any) {}
func (x looking) Traverse() types.Traverser {
	return types.Traverser{"*ast.File": func(p types.Path, _ func(types.Path)) { x.look(p) }}
}

func TestSiblingClosures(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"a.go":     "package p\n\nvar a = b\n",
		"b.go":     "package p\n\nvar b = 1\n",
		"c.go":     "package q\n",
		"d.go":     "package",
		"e.txt.go": "",
	} {
		_ = os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
	}
	seen := false
	typed := false
	plugin := looking{func(p types.Path) {
		seen = p.Siblings()["b"]
		typed = p.Info() != nil
	}}
	kinds := loader.Load([]loader.PluginFuncs{{Name: "l", Plugin: plugin}}, loader.Config{})
	opts := Opt([]runner.PluginItem{{Rule: "l", Plugin: kinds[0]}}, false).
		WithFixCount(1).
		WithTrack(func(string) func() { return func() {} })
	_, _ = ProcessFile(filepath.Join(dir, "a.go"), opts)
	files := len(siblingFiles(filepath.Join(dir, "a.go"), token.NewFileSet()))
	broken := siblingFiles(filepath.Join(dir, "d.go"), token.NewFileSet())

	Test(t, "processor: siblings are visible", func(t *T) {
		t.Ok(seen && typed)
		t.End()
	})

	Test(t, "processor: siblings of the same package", func(t *T) {
		t.Equal(files, 1)
		t.End()
	})

	Test(t, "processor: a broken file has no siblings", func(t *T) {
		t.NotOk(broken)
		t.End()
	})
}
