package specialchars_test

import (
	"testing"

	"github.com/deplagene/selectel-logs-linter/analyzers/specialchars"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, specialchars.Analyzer, "a")
}
