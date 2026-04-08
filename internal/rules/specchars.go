package rules

import (
	"unicode"

	"github.com/8aveLiY/loglint/internal/logcall"
	"golang.org/x/tools/go/analysis"
)

// forbiddenChars - символы, которые запрещены в лог-сообщениях
var forbiddenChars = map[rune]bool{
	'!':  true,
	'?':  true,
	'\n': true,
	'\t': true,
	'\r': true,
}

// forbiddenSuffixes - строки, которые не должны быть в конце сообщения
var forbiddenSuffixes = []string{"...", ":"}

// emojiRanges - unicode блоки, в которых живут эмодзи, это точнее чем любой regexp
var emojiRanges = &unicode.RangeTable{
	R16: []unicode.Range16{
		{0x2600, 0x26FF, 1}, // Miscellaneous Symbols
		{0x2700, 0x27BF, 1}, // Dingbats
	},
	R32: []unicode.Range32{
		{0x1F300, 0x1F5FF, 1}, // Misc Symbols and Pictographs
		{0x1F600, 0x1F64F, 1}, // Emoticons
		{0x1F650, 0x1F67F, 1}, // Ornamental Dingbats
		{0x1F680, 0x1F6FF, 1}, // Transport and Map
		{0x1F700, 0x1F77F, 1}, // Alchemical Symbols
		{0x1F780, 0x1F7FF, 1}, // Geometric Shapes Extended
		{0x1F800, 0x1F8FF, 1}, // Supplemental Arrows-C
		{0x1F900, 0x1F9FF, 1}, // Supplemental Symbols and Pictographs
		{0x1FA00, 0x1FA6F, 1}, // Chess Symbols
		{0x1FA70, 0x1FAFF, 1}, // Symbols and Pictographs Extended-A
		{0x231A, 0x231B, 1},   // Watch, Hourglass
		{0x23E9, 0x23F3, 1},   // various clock/time symbols
		{0x23F8, 0x23FA, 1},   // pause, stop buttons
	},
}

type SpecCharsRule struct{}

func (r SpecCharsRule) Check(call logcall.Call) (analysis.Diagnostic, bool) {
	if call.MsgLit == "" {
		return analysis.Diagnostic{}, false
	}

	for _, ch := range call.MsgLit {
		if unicode.Is(emojiRanges, ch) {
			return analysis.Diagnostic{
				Pos:     call.Pos,
				Message: "log message must not contain emoji",
			}, true
		}

		if forbiddenChars[ch] {
			return analysis.Diagnostic{
				Pos:     call.Pos,
				Message: "log message must not contain special characters",
			}, true
		}
	}

	for _, suffix := range forbiddenSuffixes {
		if hasSuffix(call.MsgLit, suffix) {
			return analysis.Diagnostic{
				Pos:     call.Pos,
				Message: "log message must not end with \"" + suffix + "\"",
			}, true
		}
	}
	return analysis.Diagnostic{}, false
}

// hasSuffix - своя реализация, чтобы не тащить strings пакет
func hasSuffix(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	return s[len(s)-len(suffix):] == suffix
}
