package add_missing_import_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_declare/add_missing_import"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("declare/add-missing-import", add_missing_import.Plugin{})

func TestAddMissingImport(t *testing.T) {
	Test(t, "declare/add-missing-import: report: add-missing-import", func(t *T) {
		t.Report("add-missing-import", "add missing import")
		t.End()
	})

	Test(t, "declare/add-missing-import: transform: add-missing-import", func(t *T) {
		t.Transform("add-missing-import")
		t.End()
	})

	Test(t, "declare/add-missing-import: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
