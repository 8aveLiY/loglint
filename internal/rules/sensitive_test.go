package rules_test

import (
	"go/token"
	"testing"

	"github.com/8aveLiY/loglint/internal/logcall"
	"github.com/8aveLiY/loglint/internal/rules"
)

func TestSensitiveRule(t *testing.T) {
	rule := rules.NewSensitiveRule(nil)
	
	tests := []struct {
		name     string
		msg      string
		isConcat bool
		wantErr  bool
	}{
		// Прямые утечки через : и =
		{"password colon bad", "user password: admin123", false, true},
		{"api_key equals bad", "api_key=secret", false, true},
		{"token colon bad", "token: abc123", false, true},
		{"bearer colon bad", "bearer: xyz", false, true},

		// Конкатенация - всегда плохо, если есть ключевое слово
		{"concat token bad", "token: ", true, true},
		{"concat password bad", "user password: ", true, true},
		{"concat apikey bad", "api_key=", true, true},

		// Безопасные сообщения
		{"authenticated ok", "user authenticated successfully", false, false},
		{"token validated ok", "token validated", false, false},
		{"api completed ok", "api request completed", false, false},
		{"empty ok", "", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := logcall.Call{
				Pos:      token.NoPos,
				MsgLit:   tt.msg,
				IsConcat: tt.isConcat,
			}
			_, got := rule.Check(call)
			if got != tt.wantErr {
				t.Errorf("SensitiveRule.Check(%q, concat=%v) = %v, want %v",
					tt.msg, tt.isConcat, got, tt.wantErr)
			}
		})
	}
}
