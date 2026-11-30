package tools

import "testing"

// Whitespace of every kind folds to one space; control and format runes
// are dropped.
func TestOneLine(t *testing.T) {
	for in, want := range map[string]string{
		" a\r\n\u2028b\u00a0\u200bc ": "a b c",
		"x\u0085y\vz\f":               "x y z",
		"r\u202el\u0007":              "rl",
		"":                            "",
	} {
		if got := OneLine(in); got != want {
			t.Errorf("OneLine(%q) = %q, want %q", in, got, want)
		}
	}
}
