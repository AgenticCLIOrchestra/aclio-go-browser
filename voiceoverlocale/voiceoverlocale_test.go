package voiceoverlocale

import "testing"

// xtb is an .xtb file with body, in Chromium's format.
func xtb(body string) []byte {
	return []byte("<?xml version=\"1.0\" ?>\n<!DOCTYPE translationbundle>\n<translationbundle lang=\"xx\">\n" + body + "\n</translationbundle>")
}

func TestLoad(t *testing.T) {
	l, err := Load(
		Files{Code: "xx-YY",
			Strings:      xtb(`<translation id="1">ONE &amp; "A"</translation><translation id="2">TITLE <ph name="LEVEL" />!</translation><translation id="4"></translation>`),
			ImageStrings: xtb(`<translation id="9">IMAGE</translation>`)},
		Files{Code: "xx", Strings: xtb(`<translation id="1">OTHER</translation><translation id="3">THREE</translation>`)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := Code(l); got != "xx-YY" {
		t.Errorf("Code = %q", got)
	}
	// 1 is the first file's, 3 the fallback's, 4 has no text.
	for id, want := range map[string]string{"1": `ONE & "A"`, "2": "TITLE {LEVEL}!", "3": "THREE", "4": "", "5": "", "9": "IMAGE"} {
		if got, ok := Message(l, id); got != want || ok != (want != "") {
			t.Errorf("Message(%s) = %q, %v, want %q", id, got, ok, want)
		}
	}
}

func TestLoadErrors(t *testing.T) {
	good := xtb(`<translation id="1">ONE</translation>`)
	for name, files := range map[string][]Files{
		"no files":       nil,
		"no code":        {{Strings: good}},
		"no strings":     {{Code: "xx", ImageStrings: good}},
		"no translation": {{Code: "xx", Strings: xtb("")}},
		"cut short":      {{Code: "xx", Strings: good[:len(good)-30]}},
		"bad images":     {{Code: "xx", Strings: good, ImageStrings: []byte("<a")}},
	} {
		if l, err := Load(files...); err == nil {
			t.Errorf("%s: loaded %+v", name, l)
		}
	}
}

func TestNil(t *testing.T) {
	if got := Code(nil); got != "en" {
		t.Errorf("Code(nil) = %q", got)
	}
	if got, ok := Message(nil, "1"); ok {
		t.Errorf("Message(nil) = %q", got)
	}
}
