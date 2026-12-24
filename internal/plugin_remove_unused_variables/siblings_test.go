package remove_unused_variables

import (
	"testing"

	loader "coderaiser/indra/engine_loader"
	processor "coderaiser/indra/engine_processor"
	runner "coderaiser/indra/engine_runner"

	. "github.com/coderaiser/go-tape"
)

func TestRemoveUnusedSiblings(t *testing.T) {
	Test(t, "remove-unused-variables: siblings: func used by another file", func(t *T) {
		kinds := loader.Load([]loader.PluginFuncs{{Name: "unused", Plugin: Plugin{}}}, loader.Config{})
		result, _ := processor.Process(processor.Params{
			Src:      []byte("package p\n\nfunc helper() {}\n"),
			Plugins:  []runner.PluginItem{{Rule: "unused", Plugin: kinds[0]}},
			Siblings: func() map[string]bool { return map[string]bool{"helper": true} },
		})

		count := len(result.Places)
		t.NotOk(count)

		t.End()
	})
}
