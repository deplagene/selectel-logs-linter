package main

import (
	"github.com/deplagene/selectel-logs-linter/analyzers/firstletter"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(firstletter.Analyzer)
}
