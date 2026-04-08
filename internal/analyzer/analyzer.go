package analyzer

import (
	"github.com/8aveLiY/loglint/internal/logcall"
	"github.com/8aveLiY/loglint/internal/rules"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
)

// Analyzer - точка входа для go/analysis и golangci-lint
var Analyzer = &analysis.Analyzer{
	Name:     "loglint",
	Doc:      "checks log messages for style and security issues",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	activeRules := []rules.Rule{
		rules.LowercaseRule{},
		rules.EnglishRule{},
		rules.SpecCharsRule{},
		rules.SensitiveRule{},
	}

	for _, file := range pass.Files {
		calls := logcall.Extract(file)

		for _, call := range calls {
			for _, rule := range activeRules {
				if diag, ok := rule.Check(call); ok {
					pass.Report(diag)
				}
			}
		}
	}

	return nil, nil
}
