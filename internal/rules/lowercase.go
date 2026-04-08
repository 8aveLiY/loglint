package rules

import (
	"unicode"
	"unicode/utf8"

	"github.com/8aveLiY/loglint/internal/logcall"
	"golang.org/x/tools/go/analysis"
)

type LowercaseRule struct{}

func (r LowercaseRule) Check(call logcall.Call) (analysis.Diagnostic, bool) {
	if call.MsgLit == "" {
		return analysis.Diagnostic{}, false
	}
	// Важно использовать utf8, т к первый символ может быть многобайтовым
	firstRune, _ := utf8.DecodeRuneInString(call.MsgLit)

	// Если первый символ не буква - правило не применяется
	if !unicode.IsLetter(firstRune) {
		return analysis.Diagnostic{}, false
	}

	//Нарушение: первая буква заглавная
	if unicode.IsUpper(firstRune) {
		return analysis.Diagnostic{
			Pos:     call.Pos,
			Message: "log message must start with a lowercase letter",
		}, true
	}

	return analysis.Diagnostic{}, false
}
