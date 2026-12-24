package processor_go

import (
	"os"
	"testing"

	loader "coderaiser/indra/engine_loader"
	runner "coderaiser/indra/engine_runner"
	remove_unused_variables "coderaiser/indra/internal/plugin_remove_unused_variables"

	. "github.com/coderaiser/go-tape"
)

func unusedOpts() Options {
	kinds := loader.Load([]loader.PluginFuncs{{Name: "remove-unused-variables", Plugin: remove_unused_variables.Plugin{}}}, loader.Config{})
	return Opt([]runner.PluginItem{{Rule: kinds[0].Name(), Plugin: kinds[0]}}, true)
}

func fixNextTo(t *testing.T, src, sibling string) string {
	dir := t.TempDir()
	path := write(t, dir, "a.go", src)
	write(t, dir, "b.go", sibling)
	write(t, dir, "c.txt", "helper limit")
	ProcessFile(path, unusedOpts())
	out, _ := os.ReadFile(path)
	return string(out)
}

func TestProcessFileSiblings(outer *testing.T) {
	Test(outer, "processor-go: remove-unused-variables: func used by sibling", func(t *T) {
		src := "package p\n\nfunc helper() {}\n"
		result := fixNextTo(outer, src, "package p\n\nfunc F() { helper() }\n")

		t.Equal(result, src)
		t.End()
	})

	Test(outer, "processor-go: remove-unused-variables: const used by sibling", func(t *T) {
		src := "package p\n\nconst limit = 1\n"
		result := fixNextTo(outer, src, "package p\n\nvar X = limit\n")

		t.Equal(result, src)
		t.End()
	})

	Test(outer, "processor-go: remove-unused-variables: unused by every file", func(t *T) {
		result := fixNextTo(outer, "package p\n\nfunc helper() {}\n", "package p\n")

		t.Equal(result, "package p\n")
		t.End()
	})

	Test(outer, "processor-go: remove-unused-variables: unreadable sibling", func(t *T) {
		dir := outer.TempDir()
		path := write(outer, dir, "a.go", "package p\n\nfunc helper() {}\n")
		os.Mkdir(dir+"/d.go", 0755)
		ProcessFile(path, unusedOpts())
		out, _ := os.ReadFile(path)

		result := string(out)

		t.Equal(result, "package p\n")
		t.End()
	})
}
