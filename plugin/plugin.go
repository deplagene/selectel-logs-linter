package plugin

import (
	"github.com/deplagene/selectel-logs-linter/analyzers/english"
	"github.com/deplagene/selectel-logs-linter/analyzers/firstletter"
	"github.com/deplagene/selectel-logs-linter/analyzers/sensitivedata"
	"github.com/deplagene/selectel-logs-linter/analyzers/specialchars"
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

type SelectelPlugin struct{}

func (p *SelectelPlugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{
		firstletter.Analyzer,
		english.Analyzer,
		specialchars.Analyzer,
		sensitivedata.Analyzer,
	}, nil
}

func (p *SelectelPlugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

func New(settings any) (register.LinterPlugin, error) {
	return &SelectelPlugin{}, nil
}

func init() {
	register.Plugin("selectellogs", New)
}
