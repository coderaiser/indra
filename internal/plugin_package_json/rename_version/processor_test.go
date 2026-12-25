package rename_version_test

import (
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_package_json/rename_version"
)

func TestProcessor(t *testing.T) {
	result := rename_version.Plugin{}.Processor()

	tape.Test(t, "package-json/rename-version: processor", func(t *tape.T) {
		t.Equal(result, "json")
		t.End()
	})
}
