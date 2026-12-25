package replace_test_message_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_indra/replace_test_message"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("replace-test-message", replace_test_message.Plugin{})

func TestReplaceTestMessage(t *testing.T) {
	Test(t, "replace-test-message: report: report", func(t *T) {
		t.Report("report", "Use ': report' in test message when using 't.Report()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: report", func(t *T) {
		t.Transform("report")
		t.End()
	})

	Test(t, "replace-test-message: report: no-report", func(t *T) {
		t.Report("no-report", "Use ': no report' in test message when using 't.NoReport()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: no-report", func(t *T) {
		t.Transform("no-report")
		t.End()
	})

	Test(t, "replace-test-message: report: no-report-after-transform", func(t *T) {
		t.Report("no-report-after-transform", "Use ': no report after transform' in test message when using 't.NoReportAfterTransform()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: no-report-after-transform", func(t *T) {
		t.Transform("no-report-after-transform")
		t.End()
	})

	Test(t, "replace-test-message: report: no-report-with-options", func(t *T) {
		t.Report("no-report-with-options", "Use ': no report with options' in test message when using 't.NoReportWithOptions()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: no-report-with-options", func(t *T) {
		t.Transform("no-report-with-options")
		t.End()
	})

	Test(t, "replace-test-message: report: transform", func(t *T) {
		t.Report("transform", "Use ': transform' in test message when using 't.Transform()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: transform", func(t *T) {
		t.Transform("transform")
		t.End()
	})

	Test(t, "replace-test-message: report: no-transform", func(t *T) {
		t.Report("no-transform", "Use ': no transform' in test message when using 't.NoTransform()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: no-transform", func(t *T) {
		t.Transform("no-transform")
		t.End()
	})

	Test(t, "replace-test-message: report: transform-with-options", func(t *T) {
		t.Report("transform-with-options", "Use ': transform with options' in test message when using 't.TransformWithOptions()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: transform-with-options", func(t *T) {
		t.Transform("transform-with-options")
		t.End()
	})

	Test(t, "replace-test-message: report: no-transform-with-options", func(t *T) {
		t.Report("no-transform-with-options", "Use ': no transform with options' in test message when using 't.NoTransformWithOptions()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: no-transform-with-options", func(t *T) {
		t.Transform("no-transform-with-options")
		t.End()
	})

	Test(t, "replace-test-message: report: backtick", func(t *T) {
		t.Report("backtick", "Use ': transform' in test message when using 't.Transform()'")
		t.End()
	})

	Test(t, "replace-test-message: transform: backtick", func(t *T) {
		t.Transform("backtick")
		t.End()
	})

	Test(t, "replace-test-message: no report: correct", func(t *T) {
		t.NoReport("correct")
		t.End()
	})

	Test(t, "replace-test-message: no report: unknown-verb", func(t *T) {
		t.NoReport("unknown-verb")
		t.End()
	})

	Test(t, "replace-test-message: no report: other-method", func(t *T) {
		t.NoReport("other-method")
		t.End()
	})

	Test(t, "replace-test-message: no report: no-literal", func(t *T) {
		t.NoReport("no-literal")
		t.End()
	})

	Test(t, "replace-test-message: no report: compare-places", func(t *T) {
		t.NoReport("compare-places")
		t.End()
	})
}
