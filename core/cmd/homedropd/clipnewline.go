package main

import "strings"

// Windows apps put "\r\n" line endings on the clipboard; other systems use
// "\n". Text is synced with "\n", so a clip received from Linux and written to
// the Windows clipboard reads back the same, and is not echoed back.

func fromWindowsText(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func toWindowsText(s string) string {
	return strings.ReplaceAll(fromWindowsText(s), "\n", "\r\n")
}
