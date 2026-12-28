package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The Mac's Colors panel (MacColorPanel): no OK or Cancel, Red, Green and
// Blue sliders and the Hex Color # field; a slider's arrows and the field's
// Return choose a colour at once (colorLive), Escape and Command+W close
// it, reporting whether change fires; NVDA and VoiceOver say the new value.
func TestMacColorPanelKeys(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{})}
	jd := openColorChooser(a, "#ff0000", true)
	if nvda := preset.NVDASaid(a.said); !slices.Equal(nvda, []string{"Colors", "dialog", "Red", "slider", "255"}) {
		t.Errorf("opening: NVDA %q", nvda)
	}
	vo := preset.VoiceOverSaid(a.said)
	if len(vo) < 3 || !slices.Equal(vo[:3], []string{"Colors", "window", "Red"}) || slices.Contains(vo, "OK") || slices.Contains(vo, "Cancel") {
		t.Errorf("opening: VoiceOver %q", vo)
	}
	if !slices.Equal(jsDialogControls(jd), []jsControl{colorRed, colorGreen, colorBlue, colorHex}) || jd.title != "Colors" || string(jd.text) != "FF0000" {
		t.Errorf("panel: controls %v, title %q, hex %q", jsDialogControls(jd), jd.title, string(jd.text))
	}
	key := func(k string) (string, bool, []string, []string) {
		t.Helper()
		a.said = nil
		msg, _, closes := jsDialogKeyLocked(a, jd, parseKey(k), 0)
		return msg, closes, preset.NVDASaid(a.said), preset.VoiceOverSaid(a.said)
	}
	if msg, closes, _, _ := key("ArrowUp"); closes || jd.colorLive != "" || !strings.Contains(msg, "at 255 already") {
		t.Errorf("ArrowUp on Red at 255: %q, closes %v, live %q", msg, closes, jd.colorLive)
	}
	if _, closes, nvda, vo := key("ArrowLeft"); closes || jd.colorLive != "#fe0000" || !slices.Equal(nvda, []string{"254"}) || !slices.Equal(vo, []string{"254"}) || string(jd.text) != "FE0000" {
		t.Errorf("ArrowLeft on Red: closes %v, live %q, NVDA %q, VoiceOver %q, hex %q", closes, jd.colorLive, nvda, vo, string(jd.text))
	}
	jd.colorLive = ""
	key("Tab")
	key("Tab")
	if _, _, nvda, _ := key("Tab"); jd.focus != colorHex || !slices.Equal(nvda, []string{"Hex Color number", "edit", "selected FE 0000"}) {
		t.Errorf("Tab onto Hex Color #: focus %d, NVDA %q", jd.focus, nvda)
	}
	for _, r := range "00ff80" {
		key(string(r))
	}
	if msg, closes, _, _ := key("Enter"); closes || jd.colorLive != "#00ff80" || jd.colors != [3]string{"0", "255", "128"} {
		t.Errorf("Return in Hex Color #: %q, closes %v, live %q, colours %q", msg, closes, jd.colorLive, jd.colors)
	}
	jd.colorLive = ""
	key("Control+a")
	key("z")
	if msg, _, _, _ := key("Enter"); jd.colorLive != "" || string(jd.text) != "00FF80" || !strings.Contains(msg, "isn't six hex digits") {
		t.Errorf("Return with no colour: %q, live %q, hex %q", msg, jd.colorLive, string(jd.text))
	}
	if msg, closes, _, _ := key("Space"); closes || strings.Contains(msg, "OK") {
		t.Errorf("Space in the panel: %q, closes %v", msg, closes)
	}
	for _, k := range []string{"Escape", "Command+W", "Meta+w"} {
		if msg, closes, _, _ := key(k); !closes || !strings.Contains(msg, "fired change") {
			t.Errorf("%s: %q, closes %v", k, msg, closes)
		}
	}
	if _, closes, _, _ := key("Alt+F4"); closes {
		t.Error("Alt+F4, no Mac key, closed the Colors panel")
	}
	// Unchanged, closing fires no change.
	jd = openColorChooser(a, "#336699", true)
	if msg, closes, _, _ := key("Escape"); !closes || !strings.Contains(msg, "no change fired") {
		t.Errorf("Escape, unchanged: %q, closes %v", msg, closes)
	}
	// Off, the Windows dialog is as before.
	if jd := openColorChooser(a, "#336699", false); jd.mac || jd.title != "Color" || jd.focus != jsOK || !slices.Equal(jsDialogControls(jd), colorChooserControls) {
		t.Errorf("Windows dialog: %+v", jd)
	}
}
