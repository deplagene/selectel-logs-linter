package firstletter_test

import (
	"log/slog"
	"testing"

	"github.com/deplagene/selectel-logs-linter/analyzers/firstletter"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testdata := analysistest.TestData()
	slog.Error("failed to connect to database")
	analysistest.Run(t, testdata, firstletter.Analyzer, "a")
}
