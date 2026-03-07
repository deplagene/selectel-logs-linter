package main

import (
	"github.com/deplagene/selectel-logs-linter/analyzers/english"
	"github.com/deplagene/selectel-logs-linter/analyzers/firstletter"
	"golang.org/x/tools/go/analysis/multichecker"
)

func main() {
	multichecker.Main(
		firstletter.Analyzer,
		english.Analyzer,
	)
}
