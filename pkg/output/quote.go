package output

import (
	"strings"
	"unicode"
)

// shellQuote quotes s so that a shell evaluates `export KEY=<returned value>` to s as is.
// A value that is safe without quotes is returned unchanged,
// because some users read the output without a shell, such as by writing it to $GITHUB_ENV.
func shellQuote(s string) string {
	if !needsQuote(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func needsQuote(s string) bool {
	var prev rune
	for i, r := range s {
		if r == '=' {
			// zsh expands "=ls" to the path of ls at the start of a value and right after a colon.
			if i == 0 || prev == ':' {
				return true
			}
		} else if !isSafeRune(r) {
			return true
		}
		prev = r
	}
	return false
}

// isSafeRune reports whether r has no special meaning in the value of an assignment.
// It lists safe characters rather than dangerous ones, so that an omission only causes an unnecessary quote.
// Invalid UTF-8 is decoded to U+FFFD, which isn't safe.
func isSafeRune(r rune) bool {
	if strings.ContainsRune("_-./:,@%+#[]", r) {
		return true
	}
	return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r)
}
