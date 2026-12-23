package textx

import (
	"testing"
	"unicode/utf8"
)

func TestTruncateNeverSplitsRunes(t *testing.T) {
	s := "naïve café — ọ̀rọ̀ 日本語"
	for max := 0; max <= len(s); max++ {
		if got := Truncate(s, max); !utf8.ValidString(got) {
			t.Fatalf("max=%d produced invalid utf-8: %q", max, got)
		}
	}
}

func TestCleanDropsNULAndInvalidBytes(t *testing.T) {
	if got := Clean("a\x00b\xffc"); got != "abc" {
		t.Fatalf("got %q", got)
	}
}
