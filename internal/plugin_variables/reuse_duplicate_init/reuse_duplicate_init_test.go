package reuse_duplicate_init_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_variables/reuse_duplicate_init"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("variables/reuse-duplicate-init", reuse_duplicate_init.Plugin{})

func TestReuseDuplicateInit(t *testing.T) {
	Test(t, "variables/reuse-duplicate-init: report: reuse-duplicate-init", func(t *T) {
		t.Report("reuse-duplicate-init", "reuse the variable with the same value")
		t.End()
	})

	Test(t, "variables/reuse-duplicate-init: transform: reuse-duplicate-init", func(t *T) {
		t.Transform("reuse-duplicate-init")
		t.End()
	})

	Test(t, "variables/reuse-duplicate-init: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
