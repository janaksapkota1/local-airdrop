package transfer

import (
	"errors"
	"runtime"
	"strings"
)

var errBadPath = errors.New("unsafe or invalid path")

// SafeSegments validates a relative "/"-separated path from a remote peer and
// returns its segments. It rejects anything that could escape the download
// directory or produce odd filenames.
func SafeSegments(p string) ([]string, error) {
	if p == "" || len(p) > 4096 || strings.HasPrefix(p, "/") || strings.ContainsAny(p, "\\\x00") {
		return nil, errBadPath
	}
	segs := strings.Split(p, "/")
	for _, s := range segs {
		if s == "" || s == "." || s == ".." || len(s) > 255 || strings.HasSuffix(s, partSuffix) {
			return nil, errBadPath
		}
		for _, r := range s {
			if r < 0x20 || r == 0x7f {
				return nil, errBadPath
			}
		}
	}
	return segs, nil
}

// localSegments adapts segments that passed SafeSegments to names this OS can
// create. Only Windows needs it: a phone can send "notes: today.txt", which
// Windows cannot create (and ":" would write an NTFS alternate data stream).
func localSegments(segs []string) []string { return segmentsFor(runtime.GOOS, segs) }

// localKey is what two received paths collide on: on Windows, names that
// differ only in case are the same file.
func localKey(segs []string) string { return keyFor(runtime.GOOS, segs) }

func segmentsFor(goos string, segs []string) []string {
	if goos != "windows" {
		return segs
	}
	out := make([]string, len(segs))
	for i, s := range segs {
		out[i] = windowsName(s)
	}
	return out
}

func keyFor(goos string, segs []string) string {
	k := strings.Join(segs, "/")
	if goos == "windows" {
		k = strings.ToLower(k)
	}
	return k
}

// windowsName replaces what Windows does not allow in a file name with "_":
// the characters <>:"|?*, a trailing dot or space (Windows would silently
// drop it), and device names such as CON or nul.txt.
func windowsName(s string) string {
	b := []byte(s)
	for i, c := range b {
		if strings.IndexByte(`<>:"|?*`, c) >= 0 {
			b[i] = '_'
		}
	}
	for i := len(b) - 1; i >= 0 && (b[i] == '.' || b[i] == ' '); i-- {
		b[i] = '_'
	}
	s = string(b)
	stem, _, _ := strings.Cut(s, ".")
	if windowsReserved[strings.ToUpper(strings.TrimRight(stem, " "))] {
		s = "_" + s
	}
	return s
}

var windowsReserved = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true, "CONIN$": true, "CONOUT$": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}
