package main

import "testing"

func TestWindowsTextLineEndings(t *testing.T) {
	cases := []struct{ synced, windows string }{
		{"", ""},
		{"one line", "one line"},
		{"a\nb\n", "a\r\nb\r\n"},
		{"a\n\nb", "a\r\n\r\nb"},
	}
	for _, c := range cases {
		if got := toWindowsText(c.synced); got != c.windows {
			t.Errorf("toWindowsText(%q) = %q, want %q", c.synced, got, c.windows)
		}
		if got := fromWindowsText(c.windows); got != c.synced {
			t.Errorf("fromWindowsText(%q) = %q, want %q", c.windows, got, c.synced)
		}
	}
	// Text that already has "\r\n" must not gain a second "\r".
	if got := toWindowsText("a\r\nb"); got != "a\r\nb" {
		t.Errorf("toWindowsText kept CRLF as %q", got)
	}
}
