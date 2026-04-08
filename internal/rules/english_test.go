package rules_test

import (
	"go/token"
	"testing"

	"github.com/8aveLiY/loglint/internal/logcall"
	"github.com/8aveLiY/loglint/internal/rules"
)

func TestEnglishRule(t *testing.T) {
	rule := rules.EnglishRule{}

	tests := []struct {
		name    string
		msg     string
		wantErr bool
	}{
		{"english ok", "starting server on port 8080", false},
		{"cyrillic bad", "запуск сервера", true},
		{"mixed bad", "server запущен", true},
		{"empty ok", "", false},
		{"digits and latin ok", "retrying attempt 3", false},
		{"chinese bad", "服务器启动", true},
		{"arabic bad", "بدء التشغيل", true},
		{"punctuation ok", "failed to connect, retrying", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := logcall.Call{
				Pos:    token.NoPos,
				MsgLit: tt.msg,
			}
			_, got := rule.Check(call)
			if got != tt.wantErr {
				t.Errorf("EnglishRule.Check(%q) = %v, want %v", tt.msg, got, tt.wantErr)
			}
		})
	}
}
