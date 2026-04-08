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
	firstRune, size := utf8.DecodeRuneInString(call.MsgLit)

	if !unicode.IsUpper(firstRune) {
		return analysis.Diagnostic{}, false
	}

	// Строим исправленную строку - меняем первую руну на строчную
	fixed := string(unicode.ToLower(firstRune)) + call.MsgLit[size:]

	// SuggestedFix работает только если у нас есть реальный узел AST
	// (MsgNode == nil когда IsConcat == true)
	var fixes []analysis.SuggestedFix
	if call.MsgNode != nil {
		fixes = []analysis.SuggestedFix{
			{
				Message: "convert first letter to lowercase",
				TextEdits: []analysis.TextEdit{
					{
						// Pos/End указывают на весь строковый литерал включая кавычки
						Pos:     call.MsgNode.Pos(),
						End:     call.MsgNode.End(),
						NewText: []byte("\"" + fixed + "\""),
					},
				},
			},
		}
	}

	return analysis.Diagnostic{
		Pos:            call.Pos,
		Message:        "log message must start with a lowercase letter",
		SuggestedFixes: fixes,
	}, true
}

// вспомогательная функция для тестов
func lowercaseFirst(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[size:]
}
