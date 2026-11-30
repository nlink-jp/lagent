package tools

import (
	"strings"
	"unicode"
)

// OneLine reduces text the runtime did not write to one line of
// printable runes: every run of whitespace, a newline included, becomes
// one space, and control and format runes are dropped. A server's or the
// model's text that rides a line the runtime writes — the MCP catalog in
// the runtime-facts message, the mcp_load list, the round-limit question
// — could otherwise write lines of its own there: a forged catalog entry
// or note (#3), or a line shaped like the runtime's verdict (#7). A cap
// bounds the length, not the shape. firstSentence ends a sentence only at
// ". ", so this runs first.
func OneLine(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
