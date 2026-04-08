package rules

import (
	"strings"

	"github.com/8aveLiY/loglint/internal/logcall"
	"golang.org/x/tools/go/analysis"
)

// sensitiveKeywords - слова, которые сигнализируют об утечке данных.
var sensitiveKeywords = []string{
	"password",
	"passwd",
	"secret",
	"token",
	"api_key",
	"apikey",
	"auth",
	"credential",
	"private_key",
	"access_key",
	"bearer",
	"jwt",
	"ssn",
	"card_number",
	"cvv",
}

// SensitiveRule проверяет наличие чувствительных данных в лог-сообщениях
type SensitiveRule struct {
	keywords []string
}

// NewSensitiveRule создаёт правило с базовыми + кастомными keywords
func NewSensitiveRule(extraKeywords []string) SensitiveRule {
	kw := make([]string, len(sensitiveKeywords))
	copy(kw, sensitiveKeywords)
	kw = append(kw, extraKeywords...)
	return SensitiveRule{keywords: kw}
}

func (r SensitiveRule) Check(call logcall.Call) (analysis.Diagnostic, bool) {
	// Случай 1: конкатенация - это почти всегда плохо
	// "token: " + tokenVar, т е строка содержит "token" + переменная рядом
	if call.IsConcat {
		keyword := r.findKeyword(call.MsgLit)
		if keyword != "" {
			return analysis.Diagnostic{
				Pos:     call.Pos,
				Message: "log message contains sensitive keyword \"" + keyword + "\" and appends a variable — possible data leak",
			}, true
		}
	}
	// Случай 2: ключевое слово прямо в строке
	lower := strings.ToLower(call.MsgLit)
	for _, kw := range r.keywords {
		idx := strings.Index(lower, kw)
		if idx == -1 {
			continue
		}
		rest := strings.TrimSpace(lower[idx+len(kw):])
		if strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, "=") {
			return analysis.Diagnostic{
				Pos:     call.Pos,
				Message: "log message contains sensitive keyword \"" + kw + "\" followed by a value",
			}, true
		}
	}

	// Даже без ":" - конкатенация с переменной уже поймана выше
	// Здесь репортим только если IsConcat, чтобы не было ложных срабатываний на "user authenticated successfully" (нет "auth=")
	if call.IsConcat {
		return analysis.Diagnostic{
			Pos:     call.Pos,
			Message: "log message may expose sensitive data via string concatenation",
		}, true
	}
	return analysis.Diagnostic{}, false

}

// findSensitiveKeyword возвращает первое найденное чувствительное слово
func (r SensitiveRule) findKeyword(msg string) string {
	lower := strings.ToLower(msg)
	for _, kw := range r.keywords {
		if strings.Contains(lower, kw) {
			return kw
		}
	}
	return ""
}
