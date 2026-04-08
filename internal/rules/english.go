package rules

import (
	"unicode"

	"github.com/8aveLiY/loglint/internal/logcall"
	"golang.org/x/tools/go/analysis"
)

// englishOnly - таблица допустимых символов.
// Разрешено: латиница, цифры, пробелы, пунктуация.
var nonLatinRanges = []*unicode.RangeTable{
	unicode.Cyrillic,
	unicode.Han,
	unicode.Arabic,
	unicode.Devanagari,
	unicode.Hebrew,
	unicode.Hiragana,
	unicode.Katakana,
	unicode.Greek,
	unicode.Thai,
}

// EnglishRule Проверяет, что сообщение написано на английском
type EnglishRule struct{}

func (r EnglishRule) Check(call logcall.Call) (analysis.Diagnostic, bool) {
	if call.MsgLit == "" {
		return analysis.Diagnostic{}, false
	}

	for _, ch := range call.MsgLit {
		for _, table := range nonLatinRanges {
			if unicode.Is(table, ch) {
				return analysis.Diagnostic{
					Pos:     call.Pos,
					Message: "log message must be in English only",
				}, true
			}
		}
	}
	return analysis.Diagnostic{}, false
}
