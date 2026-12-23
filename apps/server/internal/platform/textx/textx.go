// Package textx holds small, UTF-8-safe text helpers shared by every feature.
package textx

import (
	"strings"
	"unicode/utf8"
)

// Clean makes arbitrary extracted text safe for Postgres: valid UTF-8 and no NUL bytes.
func Clean(s string) string {
	s = strings.ToValidUTF8(s, "")
	return strings.ReplaceAll(s, "\x00", "")
}

// Truncate trims s to at most max bytes without splitting a rune, adding "..." when it cuts.
func Truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return strings.TrimSpace(Cut(s, max)) + "..."
}

// Cut returns at most max bytes of s, never splitting a rune.
func Cut(s string, max int) string {
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max]
}

// PlainMarkdown drops headings and emphasis so list previews read as prose.
func PlainMarkdown(md string) string {
	var parts []string
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts = append(parts, strings.TrimLeft(line, "-*> "))
	}
	return strings.NewReplacer("**", "", "__", "", "`", "").Replace(strings.Join(parts, " "))
}
