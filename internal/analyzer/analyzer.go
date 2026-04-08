package analyzer

import (
	"github.com/8aveLiY/loglint/internal/config"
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
	// Загружаем конфиг - если файла нет, используем дефолт
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	// Собираем активные правила на основе конфига
	var activeRules []rules.Rule

	if cfg.Rules.Lowercase.Enabled {
		activeRules = append(activeRules, rules.LowercaseRule{})
	}
	if cfg.Rules.English.Enabled {
		activeRules = append(activeRules, rules.EnglishRule{})
	}
	if cfg.Rules.SpecChars.Enabled {
		activeRules = append(activeRules, rules.SpecCharsRule{})
	}
	if cfg.Rules.Sensitive.Enabled {
		activeRules = append(activeRules, rules.NewSensitiveRule(
			cfg.Rules.Sensitive.ExtraKeywords,
		))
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
