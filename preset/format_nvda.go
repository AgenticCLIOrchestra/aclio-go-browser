package preset

import (
	"math"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// TextFormat is the formatting of the text at a position, as Chromium gives
// it to NVDA (IAccessible2 text attributes, plus the paragraph's alignment).
type TextFormat struct {
	FontFamily string  // the font used
	Position   string  // "super", "sub" or ""
	Align      string  // "left", "center", "right", "justify" or ""
	FontSizePt float64 // in points; 0 when unknown
	Color      RGB     // the text's color
	Background RGB     // the background behind it, ancestors' blended in
	Bold       bool
	Italic     bool
	// FontSizePx and BoldExact are what Chromium gives VoiceOver on a Mac
	// (not NVDA): the size in CSS pixels, which its Cocoa node passes on
	// unconverted, and bold only for a font weight of exactly 700.
	FontSizePx float64
	BoldExact  bool
	Underline  bool
	Strike     bool // line-through
	// Marked, SpellingError and GrammarError are Chromium's text markers at
	// the text (its "mark" and "invalid" text attributes): a highlight, a
	// spelling error, a grammar error.
	Marked        bool
	SpellingError bool
	GrammarError  bool
	// FirstLineIndentMM is the paragraph's first line indent (CSS
	// text-indent) in millimetres, as Chromium gives it (its "text-indent"
	// object attribute), 0 for none. NVDA has it only from focused text
	// (IAccessible's FORMAT_OBJECT_ATTRIBS), not from its virtual buffer.
	FirstLineIndentMM float64
}

// NVDALength is NVDA's text for a length of mm millimetres
// (_convertCssLengthToText): in inches, Windows' measurement system for
// the United States, the region the synthesizer's English (United States)
// voices go with ("0.39 inches", "1.00 inch").
func NVDALength(loc *nvdalocale.Locale, mm float64) string {
	val := mm / 25.4
	n := 2 // ngettext's plural, for any value but 1
	if val == 1 {
		n = 1
	}
	return nvdalocale.TNNamed(loc, "", "{val:.2f} inch", "{val:.2f} inches", n, map[string]string{"val": strconv.FormatFloat(val, 'f', 2, 64)})
}

// firstLineIndent is NVDA's paragraph format speech for f's first line
// indent: "first line indent 0.39 inches".
func firstLineIndent(loc *nvdalocale.Locale, f TextFormat) string {
	return nvdalocale.T(loc, "", "first line indent") + " " + NVDALength(loc, f.FirstLineIndentMM)
}

// RGB is a color.
type RGB struct{ R, G, B uint8 }

// NVDAFormatting is what NVDA+F (globalCommands' reportFormattingAtCaret)
// says for f: one message of NVDA's format field speech (speech's
// getFormatFieldSpeech) with every reported attribute, in its order: font,
// size, "{color} on {background}", "marked", bold, italic, strikethrough,
// underlined, superscript / subscript, alignment, "spelling error" /
// "grammar error". Attributes that are off aren't spoken, as nothing is
// compared against. Its words are NVDA's, in loc (nil for NVDA's own
// English).
func NVDAFormatting(loc *nvdalocale.Locale, f TextFormat) string {
	return strings.Join(NVDAFormattingItems(loc, f), " ")
}

// NVDAFormattingItems are NVDAFormatting's parts, one per attribute: what
// NVDA+F pressed twice shows in its "Formatting" window, one per line.
func NVDAFormattingItems(loc *nvdalocale.Locale, f TextFormat) []string {
	var out []string
	t := func(word string) string { return nvdalocale.T(loc, "", word) }
	out = appendNonEmpty(out, f.FontFamily)
	if f.FontSizePt > 0 {
		out = append(out, nvdalocale.TF(loc, "font size", "%s pt", strconv.FormatFloat(float64(float32(f.FontSizePt)), 'g', -1, 32)))
	}
	out = append(out, nvdalocale.TNamed(loc, "", "{color} on {backgroundColor}",
		map[string]string{"color": NVDAColorName(loc, f.Color), "backgroundColor": NVDAColorName(loc, f.Background)}))
	if f.Marked {
		out = append(out, t("marked"))
	}
	for _, a := range []struct {
		on   bool
		word string
	}{{f.Bold, "bold"}, {f.Italic, "italic"}, {f.Strike, "strikethrough"}, {f.Underline, "underlined"}} {
		if a.on {
			out = append(out, t(a.word))
		}
	}
	switch f.Position {
	case "super":
		out = append(out, t("superscript"))
	case "sub":
		out = append(out, t("subscript"))
	}
	switch f.Align {
	case "left", "center", "right", "justify":
		out = append(out, t("align "+f.Align))
	}
	if f.FirstLineIndentMM != 0 {
		out = append(out, firstLineIndent(loc, f))
	}
	// Both at once is Chromium's "invalid:spelling,grammar", which NVDA
	// reads as neither.
	if f.SpellingError != f.GrammarError {
		if f.SpellingError {
			out = append(out, t("spelling error"))
		} else {
			out = append(out, t("grammar error"))
		}
	}
	return out
}

// NVDAFormatChange is what NVDA says (in loc) reading text formatted f,
// where its speech last ended on text formatted *old (nil: nothing read
// yet), under its settings set (speech's getFormatFieldSpeech with its
// format field cache): each reported attribute that changed, in its order:
// font, size, color, marked, bold, italic, strikethrough, underlined,
// superscript / subscript / baseline, alignment, paragraph indentation,
// spelling and grammar errors (NVDA's error sound before or instead of
// "spelling error", as SpellingErrorReport has it). A font attribute turned
// off says so ("no bold"), leaving marked text "not marked"; leaving an
// error is said only with extraDetail (moving by character or word): "out
// of spelling error".
func NVDAFormatChange(loc *nvdalocale.Locale, set *NVDASettings, old *TextFormat, f TextFormat, extraDetail bool) []string {
	s := settingsOrDefaults(set)
	o := TextFormat{}
	if old != nil {
		o = *old
	}
	t := func(word string) string { return nvdalocale.T(loc, "", word) }
	var out []string
	if s.ReportFontName && f.FontFamily != "" && (old == nil || f.FontFamily != o.FontFamily) {
		out = append(out, f.FontFamily)
	}
	if s.ReportFontSize && f.FontSizePt > 0 && (old == nil || f.FontSizePt != o.FontSizePt) {
		out = append(out, nvdalocale.TF(loc, "font size", "%s pt", strconv.FormatFloat(float64(float32(f.FontSizePt)), 'g', -1, 32)))
	}
	if s.ReportColor {
		color, bg := old == nil || f.Color != o.Color, old == nil || f.Background != o.Background
		switch {
		case color && bg:
			out = append(out, nvdalocale.TNamed(loc, "", "{color} on {backgroundColor}",
				map[string]string{"color": NVDAColorName(loc, f.Color), "backgroundColor": NVDAColorName(loc, f.Background)}))
		case color:
			out = append(out, NVDAColorName(loc, f.Color))
		case bg:
			out = append(out, nvdalocale.TNamed(loc, "", "{backgroundColor} background",
				map[string]string{"backgroundColor": NVDAColorName(loc, f.Background)}))
		}
	}
	// An on/off attribute: said when it changes, or first read when on.
	toggle := func(on, was bool, yes, no string) {
		switch {
		case on && (old == nil || !was):
			out = append(out, t(yes))
		case !on && old != nil && was:
			out = append(out, t(no))
		}
	}
	if s.ReportHighlight {
		toggle(f.Marked, o.Marked, "marked", "not marked")
	}
	if s.ReportFontAttributes {
		toggle(f.Bold, o.Bold, "bold", "no bold")
		toggle(f.Italic, o.Italic, "italic", "no italic")
		toggle(f.Strike, o.Strike, "strikethrough", "no strikethrough")
		toggle(f.Underline, o.Underline, "underlined", "not underlined")
	}
	if s.ReportSuperscriptsAndSubscripts && (old == nil || f.Position != o.Position) {
		switch {
		case f.Position == "super":
			out = append(out, t("superscript"))
		case f.Position == "sub":
			out = append(out, t("subscript"))
		case old != nil:
			out = append(out, t("baseline"))
		}
	}
	if s.ReportAlignment && (old == nil || f.Align != o.Align) {
		switch f.Align {
		case "left", "center", "right", "justify":
			out = append(out, t("align "+f.Align))
		}
	}
	// Paragraph indentation: said as it changes, "no first line indent"
	// back at none.
	if s.ReportParagraphIndentation && f.FirstLineIndentMM != o.FirstLineIndentMM && (f.FirstLineIndentMM != 0 || old != nil) {
		if f.FirstLineIndentMM != 0 {
			out = append(out, firstLineIndent(loc, f))
		} else {
			out = append(out, t("no first line indent"))
		}
	}
	// Entering an error, NVDA's error sound with SpellingErrorReport's
	// sound, then its word with its speech; leaving one, "out of …" with
	// either (_shouldReportOutOfError).
	if speech, sound, on := NVDASpellingErrorsOf(s); on {
		for _, e := range []struct {
			on, was   bool
			word, out string
		}{{f.SpellingError, o.SpellingError, "spelling error", "out of spelling error"},
			{f.GrammarError, o.GrammarError, "grammar error", "out of grammar error"}} {
			switch {
			case e.on && !e.was:
				if sound {
					out = append(out, NVDATextErrorSound)
				}
				if speech {
					out = append(out, t(e.word))
				}
			case !e.on && e.was && extraDetail && (speech || sound):
				out = append(out, t(e.out))
			}
		}
	}
	return out
}

// NVDAColorName is NVDA's name for c (colors.RGB.name, _calcColorName): a
// shade of grey for an unsaturated color, else the nearest of its hues
// qualified by brightness and saturation ("dark pale blue", "bright red",
// "brown"), in loc: hues and shades in its "color hue" context, the
// qualified forms in "color variation".
func NVDAColorName(loc *nvdalocale.Locale, c RGB) string {
	h, s, v := rgbToHSV(float64(c.R)/255, float64(c.G)/255, float64(c.B)/255)
	if s*v < 0.02 {
		return nvdalocale.T(loc, "color hue", nearest(nvdaShades, v*100, absDist).name)
	}
	h, s, v = h*360, s*100, v*100
	hue := nearest(nvdaHues, h, func(a, b float64) float64 { return 180 - math.Abs(math.Abs(a-b)-180) })
	labels := nearest(nvdaBrightnessBySaturation, s, absDist).labels
	nv := nearest(labels, v, absDist).key
	name := hue.name
	if brown := nearest(nvdaBrownHues, hue.key, absDist); brown.key == hue.key {
		if to, ok := map[float64]float64{44: 72, 16: 44}[nv]; ok {
			nv, name = to, brown.name
		}
	}
	name = nvdalocale.T(loc, "color hue", name)
	for _, l := range labels {
		if l.key == nv {
			return nvdalocale.TNamed(loc, "color variation", l.name, map[string]string{"color": name})
		}
	}
	return name
}

type colorLabel struct {
	key    float64
	name   string
	labels []colorLabel
}

// nearest is the label whose key is nearest x by dist, the first of equals,
// as Python's min over NVDA's dicts picks.
func nearest(ls []colorLabel, x float64, dist func(a, b float64) float64) colorLabel {
	best := ls[0]
	for _, l := range ls[1:] {
		if dist(l.key, x) < dist(best.key, x) {
			best = l
		}
	}
	return best
}

func absDist(a, b float64) float64 { return math.Abs(a - b) }

// rgbToHSV is Python's colorsys.rgb_to_hsv.
func rgbToHSV(r, g, b float64) (h, s, v float64) {
	maxc, minc := max(r, g, b), min(r, g, b)
	v = maxc
	if minc == maxc {
		return 0, 0, v
	}
	s = (maxc - minc) / maxc
	rc, gc, bc := (maxc-r)/(maxc-minc), (maxc-g)/(maxc-minc), (maxc-b)/(maxc-minc)
	switch {
	case r == maxc:
		h = bc - gc
	case g == maxc:
		h = 2 + rc - bc
	default:
		h = 4 + gc - rc
	}
	h = math.Mod(h/6, 1)
	if h < 0 {
		h++
	}
	return h, s, v
}

// NVDA's color tables (colors.py), in its order.
var (
	nvdaShades = []colorLabel{
		{key: 100, name: "white"}, {key: 84, name: "very light grey"}, {key: 66, name: "light grey"},
		{key: 50, name: "grey"}, {key: 34, name: "dark grey"}, {key: 16, name: "very dark grey"}, {key: 0, name: "black"},
	}
	nvdaHues = []colorLabel{
		{key: 0, name: "red"}, {key: 15, name: "red-orange"}, {key: 30, name: "orange"}, {key: 45, name: "orange-yellow"},
		{key: 60, name: "yellow"}, {key: 90, name: "yellow-green"}, {key: 120, name: "green"}, {key: 150, name: "green-aqua"},
		{key: 180, name: "aqua"}, {key: 210, name: "aqua-blue"}, {key: 240, name: "blue"}, {key: 270, name: "blue-purple"},
		{key: 300, name: "purple"}, {key: 312, name: "purple-pink"}, {key: 324, name: "pink"}, {key: 342, name: "pink-red"},
	}
	nvdaBrightnessBySaturation = []colorLabel{
		{key: 100, labels: []colorLabel{
			{key: 100, name: "bright {color}"}, {key: 72, name: "{color}"}, {key: 44, name: "dark {color}"}, {key: 16, name: "very dark {color}"},
		}},
		{key: 60, labels: []colorLabel{
			{key: 100, name: "light pale {color}"}, {key: 72, name: "pale {color}"}, {key: 44, name: "dark pale {color}"}, {key: 16, name: "very dark pale {color}"},
		}},
		{key: 10, labels: []colorLabel{
			{key: 100, name: "{color} white"}, {key: 72, name: "{color} grey"}, {key: 44, name: "dark {color} grey"}, {key: 16, name: "very dark {color} grey"},
		}},
	}
	nvdaBrownHues = []colorLabel{{key: 15, name: "red-brown"}, {key: 30, name: "brown"}, {key: 45, name: "brown-yellow"}}
)
