package rules

import (
	"github.com/8aveLiY/loglint/internal/logcall"
	"golang.org/x/tools/go/analysis"
)

// Rule - интерфейс для каждого правила линтера
type Rule interface {
	// Check проверяет один лог-вызов.
	// Возвращает диагностику и true, если правило нарушено.
	Check(call logcall.Call) (analysis.Diagnostic, bool)
}
