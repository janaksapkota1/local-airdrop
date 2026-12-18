package transfer

import (
	"reflect"
	"testing"
)

func TestWindowsName(t *testing.T) {
	cases := map[string]string{
		"photo.jpg":        "photo.jpg",
		"notes: today.txt": "notes_ today.txt",
		`a<b>c"d|e?f*g`:    "a_b_c_d_e_f_g",
		"trailing.":        "trailing_",
		"trailing  ":       "trailing__",
		"CON":              "_CON",
		"nul.txt":          "_nul.txt",
		"com1.tar.gz":      "_com1.tar.gz",
		"Con .txt":         "_Con .txt",
		"console.txt":      "console.txt",
		"COM10":            "COM10",
		".hidden":          ".hidden",
		"文件.txt":           "文件.txt",
	}
	for in, want := range cases {
		if got := windowsName(in); got != want {
			t.Errorf("windowsName(%q) = %q, want %q", in, got, want)
		}
	}
}

// A trailing dot that Windows would drop must not turn a name into a
// ".part" file, which the receiver uses for unfinished downloads.
func TestWindowsNameKeepsPartSuffixOut(t *testing.T) {
	if got := windowsName("x" + partSuffix + "."); got == "x"+partSuffix {
		t.Fatalf("windowsName produced %q", got)
	}
}

func TestSegmentsForOnlyChangesWindows(t *testing.T) {
	segs := []string{"a:b", "CON"}
	if got := segmentsFor("linux", segs); !reflect.DeepEqual(got, segs) {
		t.Errorf("linux changed segments: %q", got)
	}
	if got := segmentsFor("windows", segs); !reflect.DeepEqual(got, []string{"a_b", "_CON"}) {
		t.Errorf("windows segments = %q", got)
	}
	if segs[0] != "a:b" {
		t.Error("segmentsFor modified its input")
	}
}

func TestKeyForCaseOnWindows(t *testing.T) {
	a, b := []string{"Dir", "A.txt"}, []string{"dir", "a.txt"}
	if keyFor("linux", a) == keyFor("linux", b) {
		t.Error("linux paths differing in case should not collide")
	}
	if keyFor("windows", a) != keyFor("windows", b) {
		t.Error("windows paths differing in case should collide")
	}
	// After renaming, "a:b" and "a?b" are the same file on Windows.
	if keyFor("windows", segmentsFor("windows", []string{"a:b"})) != keyFor("windows", segmentsFor("windows", []string{"a?b"})) {
		t.Error("renamed names should collide")
	}
}
