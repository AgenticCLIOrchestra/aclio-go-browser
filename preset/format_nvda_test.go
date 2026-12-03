package preset

import (
	"strings"
	"testing"
)

// The names NVDA's own colors._calcColorName gives these colors.
func TestNVDAColorName(t *testing.T) {
	for c, want := range map[RGB]string{
		{0, 0, 0}:       "black",
		{255, 255, 255}: "white",
		{255, 0, 0}:     "bright red",
		{0, 0, 255}:     "bright blue",
		{128, 128, 128}: "grey",
		{139, 69, 19}:   "brown",
		{0, 128, 0}:     "dark green",
		{51, 51, 51}:    "very dark grey",
		{26, 115, 232}:  "bright aqua-blue",
		{240, 240, 240}: "white",
		{255, 165, 0}:   "bright orange-yellow",
		{102, 51, 0}:    "brown",
		{200, 180, 170}: "red-orange grey",
	} {
		if got := NVDAColorName(nil, c); got != want {
			t.Errorf("NVDAColorName(%v) = %q, want %q", c, got, want)
		}
	}
}

func TestNVDAFormatting(t *testing.T) {
	for _, c := range []struct {
		f    TextFormat
		want string
	}{
		{TextFormat{FontFamily: "Times New Roman", FontSizePt: 12, Color: RGB{}, Background: RGB{255, 255, 255}, Align: "left"},
			"Times New Roman 12 pt black on white align left"},
		{TextFormat{FontFamily: "Arial", FontSizePt: 9.75, Color: RGB{255, 0, 0}, Background: RGB{255, 255, 255}, Bold: true, Italic: true, Strike: true, Underline: true, Position: "super", Align: "center"},
			"Arial 9.75 pt bright red on white bold italic strikethrough underlined superscript align center"},
		{TextFormat{FontFamily: "Consolas", FontSizePt: 10.5, Color: RGB{}, Background: RGB{51, 51, 51}, Position: "sub"},
			"Consolas 10.5 pt black on very dark grey subscript"},
		{TextFormat{FontFamily: "Arial", FontSizePt: 12, Background: RGB{255, 255, 255}, Marked: true, Bold: true, Align: "left", SpellingError: true},
			"Arial 12 pt black on white marked bold align left spelling error"},
		{TextFormat{FontFamily: "Arial", FontSizePt: 12, Background: RGB{255, 255, 255}, GrammarError: true},
			"Arial 12 pt black on white grammar error"},
		{TextFormat{FontFamily: "Arial", FontSizePt: 12, Background: RGB{255, 255, 255}, SpellingError: true, GrammarError: true},
			"Arial 12 pt black on white"}, // "spelling,grammar": neither, to NVDA
	} {
		if got := NVDAFormatting(nil, c.f); got != c.want {
			t.Errorf("NVDAFormatting(%+v) = %q, want %q", c.f, got, c.want)
		}
	}
}

// Reading reports what changed since speech last ended, under the
// settings: everything the first time, then only changes, "no bold" and
// "baseline" going back, the color alone or the background alone.
func TestNVDAFormatChange(t *testing.T) {
	set := NVDADefaults()
	set.ReportFontName, set.ReportFontSize, set.ReportColor, set.ReportFontAttributes = true, true, true, true
	set.ReportSuperscriptsAndSubscripts = true
	plain := TextFormat{FontFamily: "Arial", FontSizePt: 12, Color: RGB{0, 0, 0}, Background: RGB{255, 255, 255}}
	bold := plain
	bold.Bold, bold.Position = true, "super"
	red := plain
	red.Color = RGB{255, 0, 0}
	shaded := plain
	shaded.Background = RGB{128, 128, 128}
	join := func(s []string) string { return strings.Join(s, " ") }
	for _, c := range []struct {
		old  *TextFormat
		f    TextFormat
		want string
	}{
		{nil, plain, "Arial 12 pt black on white"},
		{&plain, plain, ""},
		{&plain, bold, "bold superscript"},
		{&bold, plain, "no bold baseline"},
		{&plain, red, "bright red"},
		{&plain, shaded, "grey background"},
	} {
		if got := join(NVDAFormatChange(nil, &set, c.old, c.f, false)); got != c.want {
			t.Errorf("NVDAFormatChange(%+v, %+v) = %q, want %q", c.old, c.f, got, c.want)
		}
	}
	// Off by default: nothing but the markers.
	if got := NVDAFormatChange(nil, nil, &plain, bold, false); len(got) != 0 {
		t.Errorf("defaults: %q", got)
	}
}
