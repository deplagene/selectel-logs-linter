package english_test

import (
	"testing"

	"github.com/deplagene/selectel-logs-linter/analyzers/english"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, english.Analyzer, "a")
}
