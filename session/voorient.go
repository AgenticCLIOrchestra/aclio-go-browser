package session

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's orientation commands for the window and the app, from Apple's
// orientation commands (https://support.apple.com/guide/voiceover/cpvokys03/mac),
// and the VO keys that take VoiceOver out of the browser, from its
// navigation (cpvokys04) and general (cpvokys01) commands:
//
//   - VO-Fn-F1, "Hear a summary of open apps": the one app the simulation
//     has, "Google Chrome", and its window count. Pressed twice (VO-Fn-F1-F1)
//     "Open the Application Chooser": a menu of that one app.
//   - VO-Fn-F2-F2, "Open the Window Chooser to access open windows and system
//     dialogs": a menu of the simulated Chrome window, by the title VO-Fn-F2
//     says (windowTitleJS). Both choosers filter, move and close as the Hot
//     Spot Chooser does; Return keeps the window (or app), which is already
//     the active one.
//   - VO-Fn-Command-F2, "Hear the dimensions of the current window and the
//     section of the screen where it's located": the browser window's width
//     and height (in the "Speak size and position in" unit, voLength) and
//     the ninth of the screen its centre is in, worded as VO-Fn-Command-F3 words an item's. Pressed twice, "Hear the
//     position of the current window and whether anything overlaps it": its
//     top left on the screen, worded as VO-Fn-F5-F5 words the pointer's, and
//     "nothing overlaps it" (the simulation has no other window).
//   - VO-Shift-Fn-F2 (bring the VoiceOver cursor's window to the front) and
//     VO-Shift-Z (save the last phrase and the crash log to the desktop) do
//     nothing audible: the window is in front already, and there is no
//     desktop to save to.
//   - VO-Command-Escape (close the window) and Apple's window and object keys
//     (cpvokys07: VO-Tilde and VO-Accent resize and move the window,
//     VO-Command-Tilde and VO-Command-Accent an object; voWindowObjectKeys)
//     aren't simulated: nothing is said, and the cursor stays.
//   - The keys of voOSKeys (the Dock, the desktop, the status menus,
//     Notification Center, Control Center, VoiceOver Utility, …) leave the
//     browser, which the simulation doesn't follow: nothing is said. VO-M
//     is the exception: it moves to Chrome's menu bar (vomenubar.go), and
//     only VO-M-M, pressed again right after, leaves for the status menus.
//     VO-Command-Backslash leaves for the Finder's parent folder only off
//     an outline row: on or in a tree item or a treegrid row it jumps to
//     the parent row (voutline.go).
//
// Apple prints none of the words VoiceOver speaks for them: the app's and
// windows' counts, the choosers' names and the window's dimensions are low
// confidence (voWords). NVDA hears none of it: VO keys never reach it.

// voChromeWindows is how many windows the simulated Chrome has: one, the
// page's.
const voChromeWindows = 1

// The units of Announcements' "Speak size and position in" (voLength): a
// CSS pixel at zoom 100% is a macOS point, the user-space point of 1/72
// inch, and an inch 25.4 millimetres.
const (
	voPointsPerInch      = 72.0
	voMillimetersPerInch = 25.4
)

// voLength is a length or coordinate of pt points (CSS pixels) as a's
// VoiceOver says it in its "Speak size and position in" unit
// (preset.VoiceOverSizeUnits; Inches by default): inches to two decimals,
// millimeters to one, points whole, trailing zeros dropped (real VoiceOver
// speaks decimals: "0.39 inches", "1.7 millimeters"), then the unit,
// singular for exactly 1: "2 inches", "1 inch", "0.39 inches", "200
// points", "70.6 millimeters".
func voLength(a *announcer, pt float64) string {
	var units preset.VoiceOverSizeUnits
	if a != nil {
		units = a.voAnnounce.sizeUnits
	}
	n, dec, one, many := pt/voPointsPerInch, 2, voWords["unitInch"], voWords["unitInches"]
	switch units {
	case preset.VoiceOverSizePoints:
		n, dec, one, many = pt, 0, voWords["unitPoint"], voWords["unitPoints"]
	case preset.VoiceOverSizeMillimeters:
		n, dec, one, many = pt/voPointsPerInch*voMillimetersPerInch, 1, voWords["unitMillimeter"], voWords["unitMillimeters"]
	}
	num := strconv.FormatFloat(n, 'f', dec, 64)
	if strings.Contains(num, ".") {
		num = strings.TrimSuffix(strings.TrimRight(num, "0"), ".")
	}
	if num == "-0" {
		num = "0"
	}
	if num == "1" {
		return num + " " + one
	}
	return num + " " + many
}

// voUnitsName is a's "Speak size and position in" unit for a result:
// "inches", "millimeters" or "points".
func voUnitsName(a *announcer) string {
	if a == nil || a.voAnnounce.sizeUnits == "" {
		return string(preset.VoiceOverSizeInches)
	}
	return string(a.voAnnounce.sizeUnits)
}

// voOSKeys are the VO keys that take VoiceOver out of the browser, by key as
// the command table writes it: where each goes, for the result. VO+M stays
// in the browser, on Chrome's menu bar (voOSKey); pressed twice it leaves.
var voOSKeys = map[string]string{
	"VO+D":                 "to the Dock",
	"VO+Shift+D":           "to the desktop",
	"VO+M":                 "to the menu bar",
	"VO+O":                 "to Notification Center (opening or closing it)",
	"VO+Shift+O":           "to Control Center (opening or closing it)",
	"VO+Shift+J":           "to an input method or autocorrection panel",
	"VO+Command+Backslash": "to the parent folder in the Finder",
	"VO+Fn+F8":             "to VoiceOver Utility",
	"VO+Fn+Command+F8":     "to the VoiceOver Tutorial",
	"VO+?":                 "to the VoiceOver User Guide",
}

// voOSKey handles VO key k when it is one of voOSKeys (VO-M opening Chrome's
// menu bar, voOpenMenuBar; VO-M pressed twice, VO-M-M, going to the status
// menus in the menu bar), and reports what to report back; ok is false for
// any other key.
func voOSKey(a *announcer, k key) (string, bool) {
	id := voCommandID(k)
	for written, where := range voOSKeys {
		if voCommandID(parseKey(written)) != id {
			continue
		}
		name, doc := written, voCommandDoc(k)
		if written == "VO+M" {
			if voCursorOf(a).repeats%2 == 0 {
				return voOpenMenuBar(a), true // Chrome's menu bar (vomenubar.go)
			}
			name, where, doc = "VO+M+M", "to the status menus in the menu bar", "Move to the status menus in the menu bar"
		}
		return voLeavesBrowser(name, doc, where), true
	}
	return "", false
}

// voOnlineHelpWhere is where the VoiceOver Help menu's Online Help item
// (vohelp.go) takes VoiceOver: Apple's VoiceOver User Guide online.
const voOnlineHelpWhere = "to Apple's online VoiceOver User Guide"

// voLeavesBrowser reports that name (described as doc) takes VoiceOver out of
// the browser, where, which isn't simulated.
func voLeavesBrowser(name, doc, where string) string {
	return fmt.Sprintf("%s (%q) takes VoiceOver out of the browser, %s, which isn't simulated: VoiceOver said nothing, its cursor stayed, and the key reached neither the page nor NVDA.", name, doc, where)
}

// voOrientationKey handles VO key k when it is one of the window and app
// orientation commands (VO-Fn-F1, VO-Fn-F2-F2, VO-Fn-Command-F2,
// VO-Shift-Fn-F2, VO-Shift-Z, VO-Command-Escape), a window or object key
// (voWindowObjectKeys) or a voOSKeys key, with VoiceOver on and a's lock
// held, as voReportKey does.
func voOrientationKey(a *announcer, k key) (*string, bool, error) {
	handled := func(msg string) (*string, bool, error) { return &msg, true, nil }
	const unchanged = "; nothing changed, and the key didn't reach the page or NVDA."
	again := voCursorOf(a).repeats%2 == 1
	switch voGestureID(k) {
	case "vo+fn+f1":
		if again {
			return voChooserReport(voOpenAppChooser(a))
		}
		sayVOOwn(a, voWords["chromeApp"], voWindowCount(voChromeWindows))
		return handled("VoiceOver summarised the open apps: the one the simulation has, Google Chrome, and its window count (the words are low confidence: Apple doesn't document them; VO+Fn+F1 again opens the Application Chooser)" + unchanged)
	case "vo+fn+f2":
		if again {
			return voChooserReport(voOpenWindowChooser(a))
		}
		return nil, false, nil // the window's summary (voReportKey)
	case "vo+fn+cmd+f2":
		return voWindowPlaceReport(a, again)
	case "vo+fn+shift+f2":
		return handled("VO+Shift+Fn+F2 brings the window holding the VoiceOver cursor to the front, and the browser's window is the active one already: VoiceOver said nothing" + unchanged)
	case "vo+shift+z":
		return handled("VO+Shift+Z saves VoiceOver's last spoken phrase and its crash log to a file on the desktop, which the simulation has none of (not simulated): VoiceOver said nothing" + unchanged)
	case "vo+cmd+escape":
		return handled(`VO+Command+Escape ("Close the current window or the selected desktop in Mission Control") would close Chrome's only window, ending the session, which isn't simulated: VoiceOver said nothing` + unchanged)
	}
	for _, w := range voWindowObjectKeys {
		if voCommandID(parseKey(w.key)) == voCommandID(k) {
			return handled(fmt.Sprintf("%s (%q): %s by VoiceOver isn't simulated, so VoiceOver said nothing and its cursor stayed", w.key, voCommandDoc(k), w.what) + unchanged)
		}
	}
	if voCommandID(k) == voOutlineParentID && a.page != nil {
		// On or in an outline row it jumps to the parent row; voCursorKey
		// decides, answering as voOSKey does off one (voutline.go).
		return nil, false, nil
	}
	if msg, ok := voOSKey(a, k); ok {
		return handled(msg)
	}
	return nil, false, nil
}

// voWindowObjectKeys are Apple's keys for resizing and moving the window or
// an object (cpvokys07: "Resize a window" VO-Tilde, "Move a window"
// VO-Accent, "also called Grave Accent", "Resize an object" VO-Command-Tilde,
// "Move an object" VO-Command-Accent), as the command table writes them
// (voCommandID makes VO+~ and VO+Shift+` one key), with what each does, for
// the result. None is simulated: VoiceOver says nothing, as for
// VO-Command-Escape.
var voWindowObjectKeys = []struct{ key, what string }{
	{"VO+~", "resizing Chrome's window"},
	{"VO+`", "moving Chrome's window"},
	{"VO+Command+~", "resizing an object"},
	{"VO+Command+`", "moving an object"},
}

// voChooserReport is a chooser's opening result as voReportKey reports it.
func voChooserReport(_ bool, msg *string, err error) (*string, bool, error) {
	return msg, true, err
}

// voWindowCount is VoiceOver's count of n windows ("1 window", "2
// windows"; voWords, low confidence).
func voWindowCount(n int) string {
	if n == 1 {
		return voWords["windowCountOne"]
	}
	return fmt.Sprintf(voWords["windowCount"], n)
}

// voOpenSystemChooser opens the Window or Application Chooser, named name,
// of items, saying its name and the selected item.
func voOpenSystemChooser(a *announcer, name string, items []voItem, about string) (bool, *string, error) {
	m := &voMenu{chooser: true, system: true, url: a.page.URL(), lists: []voList{{name: name, items: items}}}
	a.vo.menu = m
	voFilter(m)
	sayVOOwn(a, name)
	sayVO(a, voSelected(m))
	msg := fmt.Sprintf("VoiceOver opened its %s (%s, %s): ArrowUp / ArrowDown move through it, typing filters it, Enter or Space keeps the selected one (it is the active one already), Escape closes. Keys go to it, not the page or NVDA.", name, voCount(m), about)
	return true, &msg, nil
}

// voOpenWindowChooser opens the Window Chooser (VO-Fn-F2-F2): the
// simulated Chrome window, by its title.
func voOpenWindowChooser(a *announcer) (bool, *string, error) {
	var title string
	if err := evalValue(a, windowTitleJS, &title); err != nil {
		return true, nil, err
	}
	return voOpenSystemChooser(a, voWords["windowChooser"], []voItem{{node: -1, text: title, name: title}},
		"the simulated Chrome window, by its title")
}

// voOpenAppChooser opens the Application Chooser (VO-Fn-F1-F1): the one
// app, Google Chrome.
func voOpenAppChooser(a *announcer) (bool, *string, error) {
	app := voWords["chromeApp"]
	return voOpenSystemChooser(a, voWords["appChooser"], []voItem{{node: -1, text: app, name: app}},
		"the one app the simulation has")
}

// voWindowFrame is the browser window's place and size on the screen and
// the screen's size, in points (CSS pixels at zoom 100%): [screenX,
// screenY, outer width, outer height, screen width, screen height], the
// viewport's size standing in for an outer size of 0.
const voWindowFrame = `[window.screenX, window.screenY, window.outerWidth || window.innerWidth, window.outerHeight || window.innerHeight, screen.width, screen.height]`

// voWindowPlaceReport is VO-Fn-Command-F2 (cpvokys03): the browser window's
// width and height (voLength) and the ninth of the screen its centre is in,
// as voItemPlaceReport words an item's; pressed again (again true) its top
// left on the screen ("pointerAt") and that nothing overlaps it.
func voWindowPlaceReport(a *announcer, again bool) (*string, bool, error) {
	handled := func(msg string) (*string, bool, error) { return &msg, true, nil }
	const unchanged = "; nothing changed, and the key didn't reach the page or NVDA."
	var w []float64
	if err := evalValue(a, voWindowFrame, &w); err != nil {
		return nil, true, err
	}
	if len(w) != 6 {
		w = make([]float64, 6)
	}
	if again {
		sayVOOwn(a, fmt.Sprintf(voWords["pointerAt"], voLength(a, w[0]), voLength(a, w[1])), voWords["noOverlap"])
		return handled("VoiceOver said where the browser's window is on the screen, its top left in " + voUnitsName(a) + ", and that nothing overlaps it (the simulation has no other window; the words are low confidence: Apple doesn't document them)" + unchanged)
	}
	sayVOOwn(a, fmt.Sprintf(voWords["itemSize"], voLength(a, w[2]), voLength(a, w[3])))
	if w[4] > 0 && w[5] > 0 {
		sayVOOwn(a, fmt.Sprintf(voWords["screenSection"], voScreenSection((w[0]+w[2]/2)/w[4], (w[1]+w[3]/2)/w[5])))
	}
	return handled("VoiceOver said the width and height of the browser's window, in " + voUnitsName(a) + ", and the part of the screen it is in (the words are low confidence: Apple doesn't document them; VO+Fn+Command+F2 again says its position and whether anything overlaps it)" + unchanged)
}

// voSystemChooserKept is the result of Return or Space in the Window or
// Application Chooser m (what names it): the window or app stays the
// active one.
func voSystemChooserKept(m *voMenu, what string) string {
	it := m.lists[m.list].items[m.shown[m.sel]]
	return fmt.Sprintf("%s closed: %q is the active one already, so it stayed in front and VoiceOver said nothing.", what, strings.TrimSpace(it.text))
}
