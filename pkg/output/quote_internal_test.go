package output

import "testing"

func Test_shellQuote(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		s    string
		exp  string
	}{
		{name: "empty", s: "", exp: ""},
		{name: "normal", s: "feat/foo-bar_1.0", exp: "feat/foo-bar_1.0"},
		{name: "safe symbols", s: "a:b,c@d%e+f", exp: "a:b,c@d%e+f"},
		{name: "bot", s: "renovate[bot]", exp: "renovate[bot]"},
		{name: "number sign", s: "fix/#123", exp: "fix/#123"},
		{name: "non-ASCII letters", s: "feat/\u65e5\u672c", exp: "feat/\u65e5\u672c"},
		{name: "combining mark", s: "e\u0301", exp: "e\u0301"},
		{name: "equal sign", s: "a=b", exp: "a=b"},
		{name: "leading equal sign", s: "=ls", exp: "'=ls'"},
		{name: "equal sign after colon", s: "a:=ls", exp: "'a:=ls'"},
		{name: "space", s: "/tmp/my dir", exp: "'/tmp/my dir'"},
		{name: "command substitution", s: "feat/$(uname)", exp: "'feat/$(uname)'"},
		{name: "backquote", s: "feat/`uname`", exp: "'feat/`uname`'"},
		{name: "semicolon", s: "a;uname", exp: "'a;uname'"},
		{name: "single quote", s: "a'b", exp: `'a'\''b'`},
		{name: "double quote", s: `a"b`, exp: `'a"b'`},
		{name: "backslash", s: `C:\foo`, exp: `'C:\foo'`},
		{name: "exclamation mark", s: "fix!", exp: "'fix!'"},
		{name: "tilde", s: "~", exp: "'~'"},
		{name: "brace", s: "{a,b}", exp: "'{a,b}'"},
		{name: "newline", s: "a\nb", exp: "'a\nb'"},
		{name: "ideographic space", s: "a\u3000b", exp: "'a\u3000b'"},
		{name: "invalid UTF-8", s: "a\xffb", exp: "'a\xffb'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := shellQuote(tt.s); got != tt.exp {
				t.Fatalf("wanted %q, got %q", tt.exp, got)
			}
		})
	}
}
