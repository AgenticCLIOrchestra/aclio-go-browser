package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// NVDA's mouse tracking (mouseHandler, NVDAObject.event_mouseMove), on by
// default (mouse.enableMouseTracking): as the pointer moves, NVDA speaks
// the text under it, a paragraph by default (mouseTextUnit), as IAccessible2
// text has it: the object under the pointer's text around the point, cut at
// the objects inside it ("Read the" over the text before a link, "terms"
// over the link, "first." after it), and only when that chunk changes,
// cutting off what it was saying. The hover action moves the pointer, as a
// user moving the mouse would. NVDA+M turns tracking off and on ("Mouse
// tracking off"). Numpad Slash / Numpad Star click the left / right button
// where the pointer is ("Left click" / "Right click"), and with Shift lock
// or unlock it ("Left mouse button lock", "Right mouse button locked").

// mouseAtJS is what is under the pointer at (x, y): the text node there
// (caretRangeFromPoint), when it is in the element there.
const mouseAtJS = `([x, y]) => {
  const el = document.elementFromPoint(x, y);
  if (!el) return null;
  const r = document.caretRangeFromPoint ? document.caretRangeFromPoint(x, y) : null;
  const t = r && r.startContainer;
  if (t && t.nodeType === 3 && el.contains(t)) { t.__aclioMouseOffset = r.startOffset; return t; }
  return el;
}`

// mouseUnitJS is the unit of this text node's text at the pointer (unit:
// "line", "word" or "character"; its offset there from mouseAtJS): its
// start and end, and its text. A word runs between white space; a line is
// the characters drawn on the pointer's line.
const mouseUnitJS = `function (unit) {
  const d = this.data, off = Math.min(this.__aclioMouseOffset || 0, Math.max(d.length - 1, 0));
  delete this.__aclioMouseOffset;
  let s = off, e = off + 1;
  if (unit === 'word') {
    if (/\s/.test(d[off] || '')) return { start: off, end: off + 1, text: '' };
    while (s > 0 && !/\s/.test(d[s - 1])) s--;
    while (e < d.length && !/\s/.test(d[e])) e++;
  } else if (unit === 'line') {
    const top = (i) => { const r = document.createRange(); r.setStart(this, i); r.setEnd(this, i + 1); return r.getBoundingClientRect().top; };
    const t = top(off);
    while (s > 0 && Math.abs(top(s - 1) - t) < 2) s--;
    while (e < d.length && Math.abs(top(e) - t) < 2) e++;
  }
  return { start: s, end: e, text: d.slice(s, e) };
}`

// mouseMoved is the pointer moving to (x, y): NVDA speaks the chunk under
// it if it changed (see above), unless tracking is off or NVDA sleeps, and
// with ReportMouseShapeChanges on a new shape of the pointer.
func mouseMoved(b *Browser, x, y float64) error {
	st := nvdaOf(b)
	st.mouseX, st.mouseY = x, y
	a := b.announcer
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		a.nvda = st
	}
	if err := mouseMovedLocked(a, x, y); err != nil {
		return err
	}
	// VoiceOver's Mouse pointer "Moves VoiceOver cursor" (vonav.go), and
	// its "Speak text under mouse after delay" (vokeyannounce.go) in the
	// other modes; VoiceOver's alone, after NVDA's tracking.
	if err := voPointerMovesCursor(a, x, y); err != nil {
		return err
	}
	return voSpeakUnderMouse(a, x, y)
}

// mouseMovedLocked is mouseMoved with a.mu held: NVDA's mouse tracking
// (mouseTrackLocked), then the pointer's shape (mouseShapeLocked).
func mouseMovedLocked(a *announcer, x, y float64) error {
	if err := mouseTrackLocked(a, x, y); err != nil {
		return err
	}
	return mouseShapeLocked(a, x, y)
}

// mouseShapeNames are the names of the Windows cursors Chrome shows for
// the page's CSS cursors, as NVDA hears them: the accName of the cursor
// object (OBJID_CURSOR), whose nameChange IAccessibleHandler hands to
// mouseHandler.updateMouseShape. They are oleacc's names, from Microsoft's
// MSAA Cursor reference
// (https://learn.microsoft.com/en-us/windows/win32/winauto/cursor):
// IDC_ARROW "Normal", IDC_IBEAM "Edit", IDC_WAIT "Wait", IDC_CROSS
// "Graphic", IDC_SIZENWSE "NWSE size", IDC_SIZENESW "NESW size", IDC_SIZEWE
// "Horizontal size", IDC_SIZENS "Vertical size", IDC_SIZEALL "Move", IDC_NO
// "Forbidden", IDC_APPSTARTING "App start", IDC_HELP "Help", and "Unknown"
// for any other cursor. IDC_HAND isn't in that table: NVDA's issue #3519
// reports the hand over a link spoken "unknown cursor". Which Windows
// cursor each CSS cursor is comes from Chromium's
// ui/base/win/win_cursor_factory.cc (GetCursorId,
// https://chromium.googlesource.com/chromium/src/+/main/ui/base/win/win_cursor_factory.cc):
// the cursors it draws from its own resources (col-resize, row-resize,
// vertical-text, cell, zoom-in, zoom-out, grab, grabbing, copy, alias) are
// "Unknown"; context-menu is the arrow there. For none Chrome loads no
// cursor (the pointer is hidden), so its name is "": NVDA drops an empty
// name (updateMouseShape), and so does mouseShapeLocked. A url() cursor is taken as Chrome's
// custom cursor, "Unknown". Low confidence: neither NVDA's nor Chromium's
// source has these names (NV Access's own pages call the I-beam the
// "text cursor"), and a localized Windows names them in its language.
var mouseShapeNames = map[string]string{
	"default": "Normal", "context-menu": "Normal",
	"pointer": "Unknown", // IDC_HAND
	"text":    "Edit",
	"wait":    "Wait", "progress": "App start", "help": "Help",
	"crosshair": "Graphic", "move": "Move", "all-scroll": "Move",
	"not-allowed": "Forbidden", "no-drop": "Forbidden",
	"n-resize": "Vertical size", "s-resize": "Vertical size", "ns-resize": "Vertical size",
	"e-resize": "Horizontal size", "w-resize": "Horizontal size", "ew-resize": "Horizontal size",
	"ne-resize": "NESW size", "sw-resize": "NESW size", "nesw-resize": "NESW size",
	"nw-resize": "NWSE size", "se-resize": "NWSE size", "nwse-resize": "NWSE size",
	"col-resize": "Unknown", "row-resize": "Unknown", "vertical-text": "Unknown", "cell": "Unknown",
	"zoom-in": "Unknown", "zoom-out": "Unknown", "grab": "Unknown", "grabbing": "Unknown",
	"copy": "Unknown", "alias": "Unknown", "none": "", "url": "Unknown",
}

// mouseCursorJS is the CSS cursor Chrome shows at (x, y), going on into a
// same-origin frame under the point: the element's computed cursor (the
// first of a list, "url" for an image), and for auto what Blink's
// EventHandler::SelectAutoCursor picks: the I-beam ("text") over an
// editable element or over a text node's text that can be selected
// (user-select not none), else the arrow ("default"). "" when nothing is
// there or a cross-origin frame is.
const mouseCursorJS = `(([x, y]) => {
  let doc = document, px = x, py = y, el = null;
  for (let depth = 0; depth < 10; depth++) {
    el = doc.elementFromPoint(px, py);
    if (!el) return '';
    if (el.tagName !== 'IFRAME' && el.tagName !== 'FRAME') break;
    let next = null;
    try { next = el.contentDocument; } catch (e) { next = null; }
    if (!next) return '';
    const r = el.getBoundingClientRect();
    px -= r.left + el.clientLeft;
    py -= r.top + el.clientTop;
    doc = next;
  }
  const win = doc.defaultView || window;
  const c = win.getComputedStyle(el).cursor.trim();
  if (/^url\(/i.test(c)) return 'url';
  const kw = c.split(',').pop().trim().toLowerCase();
  if (kw !== 'auto') return kw;
  const textish = /^(text|search|url|tel|email|password|number|date|datetime-local|month|time|week)$/;
  // Blink picks the vertical-text cursor for the I-beam in a vertical writing mode.
  const ibeam = win.getComputedStyle(el).writingMode === 'horizontal-tb' ? 'text' : 'vertical-text';
  if (el.isContentEditable || el.tagName === 'TEXTAREA' ||
      (el.tagName === 'INPUT' && textish.test(el.type || 'text'))) return ibeam;
  const r = doc.caretRangeFromPoint ? doc.caretRangeFromPoint(px, py) : null;
  const t = r && r.startContainer;
  if (!t || t.nodeType !== 3 || !el.contains(t) || !t.parentElement) return 'default';
  if (win.getComputedStyle(t.parentElement).userSelect === 'none') return 'default';
  const range = doc.createRange();
  range.selectNodeContents(t);
  for (const b of range.getClientRects()) {
    if (px >= b.left && px < b.right && py >= b.top && py < b.bottom) return ibeam;
  }
  return 'default';
})`

// mouseShapeLocked is the pointer's shape at (x, y) as NVDA hears it
// (mouseHandler.updateMouseShape): the Windows cursor Chrome shows for the
// CSS cursor there (mouseShapeNames). A shape other than the last one
// (curMouseShape, kept with the setting off too) becomes the last, and
// with ReportMouseShapeChanges on NVDA says "<name> cursor" (_reportShape's
// ui.message, after SHAPE_REPORT_DELAY, so after what mouse tracking said
// of the move). It doesn't hang on mouse tracking, and nothing on this path
// checks sleep mode, so it is said with tracking off and asleep too. The
// message comes from a timer, not a script: on-demand speech mode drops
// it, beeps mode beeps. VoiceOver hears none of it.
func mouseShapeLocked(a *announcer, x, y float64) error {
	st := a.nvda
	if a.cdp == nil {
		return nil
	}
	on := nvdaSettingsOf(st).ReportMouseShapeChanges
	var res struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	arg, _ := json.Marshal([]float64{x, y})
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression": mouseCursorJS + "(" + string(arg) + ")", "returnByValue": true,
	}, &res); err != nil {
		if on {
			return err
		}
		return nil // the setting off: nothing would be said anyway
	}
	kw := res.Result.Value
	if kw == "" {
		return nil
	}
	name, ok := mouseShapeNames[kw]
	if !ok {
		name = "Unknown"
	}
	if name == "" || name == st.mouseShape {
		return nil
	}
	st.mouseShape = name
	if !on {
		return nil
	}
	was := st.onDemand
	st.onDemand = false // a timer's message, not a speakOnDemand script's
	defer func() { st.onDemand = was }()
	// speakUtterances: spoken asleep too (appendUtterances would drop it).
	speakUtterances(a, 1, preset.Announcement{Text: nvdalocale.TF(localeOf(a), "", "%s cursor", name), NVDA: true})
	return nil
}

// mouseTrackLocked is NVDA's mouse tracking with a.mu held: with mouse
// audio coordinates on, NVDA beeps first (playAudioCoordinates); with
// reportObjectRoleOnMouseEnter on, an object the pointer enters is said
// next (its role and states, preset.NVDAMouseObject), then the chunk under
// the pointer when it changed, each cutting off what NVDA was saying (not
// the beep).
func mouseTrackLocked(a *announcer, x, y float64) error {
	st := a.nvda
	st.mouseX, st.mouseY = x, y
	if !nvdaSettingsOf(st).MouseTracking || modeOf(st) == action.NVDAModeSleep || a.cdp == nil {
		return nil
	}
	if err := playAudioCoordinates(a, x, y); err != nil {
		return err
	}
	m, err := mouseChunk(a, x, y)
	if err != nil || m.buf == nil {
		return err
	}
	if nvdaSettingsOf(st).FollowMouse {
		reviewToMouse(a, m)
	}
	canceled := false
	if objID := m.buf.nodes[m.obj].ax.BackendNodeID; objID != st.mouseObj {
		st.mouseObj = objID
		if nvdaSettingsOf(st).ReportObjectRoleOnMouseEnter {
			cutOffNVDA(a, a.batchFrom, len(a.said))
			canceled = true
			sayNVDA(a, preset.NVDAMouseObject(localeOf(a), settingsOf(a), objectElement(m.buf, m.obj))...)
		}
	}
	if m.key == st.mouseChunk {
		return nil
	}
	st.mouseChunk = m.key
	if strings.TrimSpace(m.text) == "" {
		return nil
	}
	if !canceled {
		cutOffNVDA(a, a.batchFrom, len(a.said)) // speech.cancelSpeech
	}
	sayNVDA(a, m.text)
	return nil
}

// audioCoordinatesSound starts the beep NVDA plays as the pointer moves with
// mouse audio coordinates on (AudioCoordinatesOnMouseMove), recorded with
// its pitch and its left and right volumes: "(sound: audio coordinates 550
// Hz, left 42, right 42)". tones.beep is a tone, not speech: it plays in
// every speech mode, and cancelSpeech doesn't stop it (cancellable).
const audioCoordinatesSound = "(sound: audio coordinates "

// NVDA's [mouse] audio coordinates settings no dialog shows (configSpec's
// defaults): the pitch from the bottom of the screens to their top, the
// volume from black to white, and how far up and left of the pointer the
// pixel whose brightness counts is (blurFactor).
const (
	audioCoordinatesMinPitch  = 220.0
	audioCoordinatesMaxPitch  = 880.0
	audioCoordinatesMinVolume = 0.1
	audioCoordinatesMaxVolume = 1.0
	audioCoordinatesBlur      = 3.0
)

// screenGeometryJS is how the page's viewport sits on the screen, in screen
// pixels as Chromium gives NVDA locations (screenRectJS): the viewport's top
// left (OX, OY), the screen's size (W, H), the device pixel ratio and the
// viewport's size in CSS pixels (VW, VH).
const screenGeometryJS = `(() => {
  const dpr = window.devicePixelRatio || 1;
  const frameX = Math.max(0, (window.outerWidth - window.innerWidth) / 2);
  const frameY = Math.max(0, window.outerHeight - window.innerHeight - frameX);
  return {
    OX: (window.screenX + frameX) * dpr, OY: (window.screenY + frameY) * dpr,
    W: window.screen.width * dpr, H: window.screen.height * dpr, DPR: dpr,
    VW: window.innerWidth, VH: window.innerHeight,
  };
})()`

// playAudioCoordinates is NVDA's beep as the pointer moves to (x, y), the
// page's viewport's CSS pixels, with mouse audio coordinates on and NVDA
// awake (mouseHandler.executeMouseMoveEvent and playAudioCoordinates): the
// point kept on the screen, its pitch from its height (minPitch at the
// bottom, maxPitch at the top), its left and right volumes from its place
// across, 85 between them, times the brightness: maxVolume, or with
// audioCoordinates_detectBrightness on the grey of the screen's pixel
// blurFactor up and left of it (screenBitmap.rgbPixelBrightness, blue and
// red weighed as NVDA weighs them), from minVolume to maxVolume. The pixel
// is the page's screenshot's: one outside the page's viewport (the
// browser's own window, the desktop) is taken at the viewport's nearest
// edge. VoiceOver hears none of it.
func playAudioCoordinates(a *announcer, x, y float64) error {
	st := a.nvda
	s := nvdaSettingsOf(st)
	if !s.AudioCoordinatesOnMouseMove || modeOf(st) == action.NVDAModeSleep || a.cdp == nil {
		return nil
	}
	var res struct {
		Result struct {
			Value struct {
				OX, OY, W, H, DPR, VW, VH float64
			} `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{"expression": screenGeometryJS, "returnByValue": true}, &res); err != nil {
		return err
	}
	g := res.Result.Value
	if g.W <= 0 || g.H <= 0 || g.DPR <= 0 {
		return nil
	}
	// getMouseRestrictedToScreens: on the screen, whole pixels.
	sx := math.Floor(min(max(g.OX+x*g.DPR, 0), g.W))
	sy := math.Floor(min(max(g.OY+y*g.DPR, 0), g.H))
	pitch := audioCoordinatesMinPitch + (audioCoordinatesMaxPitch-audioCoordinatesMinPitch)*((g.H-sy)/g.H)
	brightness := audioCoordinatesMaxVolume
	if s.AudioCoordinatesDetectBrightness {
		startX := min(max(sx-audioCoordinatesBlur, 0), g.W)
		startY := min(max(sy-audioCoordinatesBlur, 0), g.H)
		cx := min(max((startX-g.OX)/g.DPR, 0), max(g.VW-1, 0))
		cy := min(max((startY-g.OY)/g.DPR, 0), max(g.VH-1, 0))
		grey, err := pixelGrey(a, cx, cy)
		if err != nil {
			return err
		}
		brightness = float64(grey)/255*(audioCoordinatesMaxVolume-audioCoordinatesMinVolume) + audioCoordinatesMinVolume
	}
	left := int(85 * ((g.W - sx) / g.W) * brightness)
	right := int(85 * (sx / g.W) * brightness)
	sayNVDA(a, fmt.Sprintf("%s%.0f Hz, left %d, right %d)", audioCoordinatesSound, pitch, left, right))
	return nil
}

// pixelGrey is the brightness of the page's pixel at (x, y), the viewport's
// CSS pixels, as screenBitmap.rgbPixelBrightness has it: 0.3 blue, 0.59
// green and 0.11 red, 0 to 255. It is Playwright's screenshot, through its
// own session: a clipped Page.captureScreenshot on another session resets
// the screen size Playwright emulates.
func pixelGrey(a *announcer, x, y float64) (int, error) {
	raw, err := a.page.Screenshot(playwright.PageScreenshotOptions{
		Type: playwright.ScreenshotTypePng, Caret: playwright.ScreenshotCaretInitial,
		Clip: &playwright.Rect{X: x, Y: y, Width: 1, Height: 1},
	})
	if err != nil {
		return 0, err
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return 0, err
	}
	r, g, b, _ := img.At(img.Bounds().Min.X, img.Bounds().Min.Y).RGBA()
	return int(0.3*float64(b>>8) + 0.59*float64(g>>8) + 0.11*float64(r>>8)), nil
}

// mouseAt is what is under the pointer: the buffer, the object there (the
// nearest node Chromium doesn't ignore), and the chunk of its text under
// the pointer with a key telling chunks apart (see mouseChunk).
type mouseAt struct {
	buf       *vbuf
	obj       int
	key, text string
	// textNode is the text node under the pointer (-1 for none) and
	// textOff where the pointer is in its text, as Chromium names it.
	textNode, textOff int
}

// mouseOffsetJS is where the pointer is (its offset there from mouseAtJS)
// in this text node's text, whitespace collapsed as rendered, and that text.
const mouseOffsetJS = `function () {
  const off0 = this.__aclioMouseOffset || 0;
  const ws = this.parentElement ? getComputedStyle(this.parentElement).whiteSpace : '';
  const keep = /pre|break-spaces/.test(ws);
  let text = '', at = -1, space = false, i = 0;
  for (const ch of this.data) {
    if (i >= off0 && at < 0) at = [...text].length;
    i += ch.length;
    if (!keep && /\s/.test(ch)) { if (space) continue; space = true; text += ' '; continue; }
    space = false; text += ch;
  }
  if (at < 0) at = [...text].length;
  return { off: at, text };
}`

// reviewToMouse moves the review cursor to the character under the pointer
// (reviewCursor.followMouse): the navigator object the object there, the
// review cursor at the character in its text, as NVDA's event_mouseMove
// sets the review position.
func reviewToMouse(a *announcer, m mouseAt) {
	st := a.nvda
	full, err := vbufFor(a)
	if err != nil {
		return
	}
	n, ok := full.byBackend[m.buf.nodes[m.obj].ax.BackendNodeID]
	if !ok {
		return
	}
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	reviewAt(a, st, full, n)
	if m.textNode < 0 {
		return
	}
	text := m.buf.nodes[m.textNode].ax.BackendNodeID
	place := func(buf *vbuf) {
		for l, ln := range buf.lines {
			pos := 0
			for _, s := range ln.segs {
				c := utf8.RuneCountInString(s.text)
				if !s.field && buf.nodes[s.node].ax.BackendNodeID == text && m.textOff >= s.at && m.textOff < s.at+c {
					setCursor(st, buf, l, pos+m.textOff-s.at)
					return
				}
				if c > 0 {
					pos += c + 1
				}
			}
		}
	}
	withReview(st, func() {
		switch reviewModeOf(st) {
		case reviewObject:
			place(objectText(full, n))
		case reviewDocument:
			place(full)
		}
	})
}

// mouseChunk is the chunk of text under the pointer at (x, y) and a key
// telling chunks apart: the object under the pointer (the nearest node
// Chromium doesn't ignore), and in its text the run around the point
// between the objects inside it and line breaks; with no text there, the
// object's text whole.
func mouseChunk(a *announcer, x, y float64) (mouseAt, error) {
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	arg, _ := json.Marshal([]float64{x, y})
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression": "(" + mouseAtJS + ")(" + string(arg) + ")", "objectGroup": reportGroup,
	}, &res); err != nil || res.Result.ObjectID == "" {
		return mouseAt{}, err
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if err := cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": res.Result.ObjectID}, &desc); err != nil {
		return mouseAt{}, err
	}
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a), browserSpellOn(a), nvdaImages(a))
	if err != nil {
		return mouseAt{}, err
	}
	n, ok := buf.byBackend[desc.Node.BackendNodeID]
	if !ok {
		return mouseAt{}, nil
	}
	obj := n
	for obj >= 0 && (buf.nodes[obj].ax.Ignored || isTextNode(buf, obj)) {
		obj = buf.nodes[obj].parent
	}
	if obj < 0 {
		return mouseAt{}, nil
	}
	m := mouseAt{buf: buf, obj: obj, key: fmt.Sprint(obj), textNode: -1}
	if isTextNode(buf, n) && buf.nodes[n].ax.Name != nil {
		var at struct {
			Off  int    `json:"off"`
			Text string `json:"text"`
		}
		if callOn(a, res.Result.ObjectID, mouseOffsetJS, &at) == nil {
			name := strings.TrimSpace(buf.nodes[n].ax.Name.Value)
			off := at.Off
			if i := strings.Index(at.Text, name); i >= 0 {
				off -= utf8.RuneCountInString(at.Text[:i])
			}
			m.textNode, m.textOff = n, max(0, min(off, utf8.RuneCountInString(name)-1))
		}
	}
	if !isTextNode(buf, n) {
		m.text = strings.Join(strings.Fields(buf.textOf(obj)), " ")
		return m, nil
	}
	// A smaller unit than the paragraph (mouseTextUnit): that unit of the
	// text at the point.
	if unit := nvdaSettingsOf(a.nvda).MouseTextUnit; unit != "" && unit != preset.NVDAMouseParagraph {
		var u struct {
			Start int    `json:"start"`
			End   int    `json:"end"`
			Text  string `json:"text"`
		}
		var out struct {
			Result struct {
				Value json.RawMessage `json:"value"`
			} `json:"result"`
		}
		if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
			"objectId": res.Result.ObjectID, "functionDeclaration": mouseUnitJS, "returnByValue": true,
			"arguments": []map[string]any{{"value": string(unit)}},
		}, &out); err != nil {
			return mouseAt{}, err
		}
		if json.Unmarshal(out.Result.Value, &u) == nil {
			m.key, m.text = fmt.Sprintf("%d:%d:%d", n, u.Start, u.End), strings.Join(strings.Fields(u.Text), " ")
			return m, nil
		}
	}
	// The object's text as runs between the objects inside it.
	var runs [][]int // each run's text nodes
	cur := []int{}
	var walk func(i int)
	walk = func(i int) {
		for _, c := range buf.nodes[i].children {
			switch {
			case buf.nodes[c].internal == "StaticText":
				cur = append(cur, c)
			case buf.nodes[c].internal == "LineBreak" || !buf.nodes[c].ax.Ignored:
				runs, cur = append(runs, cur), []int{}
			default:
				walk(c) // an ignored node's text is the object's own
			}
		}
	}
	walk(obj)
	runs = append(runs, cur)
	for _, run := range runs {
		for _, t := range run {
			if t != n {
				continue
			}
			var parts []string
			for _, s := range run {
				if name := buf.nodes[s].ax.Name; name != nil {
					parts = append(parts, name.Value)
				}
			}
			m.key, m.text = fmt.Sprintf("%d:%d", obj, run[0]), strings.Join(strings.Fields(strings.Join(parts, "")), " ")
			return m, nil
		}
	}
	return m, nil
}

// isTextNode reports whether node i is text (Chromium's StaticText or an
// inline text box in it).
func isTextNode(buf *vbuf, i int) bool {
	return buf.nodes[i].internal == "StaticText" || buf.nodes[i].internal == "InlineTextBox"
}

// hoverTo moves the pointer to target t, as the hover action does, and lets
// NVDA's mouse tracking hear it.
func hoverTo(b *Browser, page playwright.Page, t action.Target) error {
	if err := moveTo(page, t); err != nil {
		return err
	}
	x, y := 0.0, 0.0
	if t.Selector != nil {
		box, err := page.Locator(*t.Selector).First().BoundingBox()
		if err != nil || box == nil {
			return err
		}
		x, y = box.X+box.Width/2, box.Y+box.Height/2
	} else {
		x, y = t.Point.X, t.Point.Y
	}
	return mouseMoved(b, x, y)
}

// cssRectJS is the element this is (or a text node's parent) in the page's
// CSS pixels: [left, top, width, height], or null without a box.
const cssRectJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return null;
  const r = el.getBoundingClientRect();
  return r.width || r.height ? [r.left, r.top, r.width, r.height] : null;
}`

// mouseToNavigator moves the pointer to the review position
// (NVDA+Numpad Slash, moveMouseToNavigatorObject): its start
// (pointAtStart), the top left of the object or element the review cursor
// is in (a buffer's point is its field's object's location); NVDA's mouse
// tracking then hears it. With no location, "Object has no location".
func mouseToNavigator(a *announcer) (string, error) {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	st := a.nvda
	full, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n := reviewNodeAt(a, st, full)
	for n >= 0 && full.nodes[n].ax.BackendNodeID == 0 {
		n = full.nodes[n].parent
	}
	var r []float64
	if n >= 0 {
		id, err := resolveBackend(a.cdp, full.nodes[n].ax.BackendNodeID, reportGroup)
		if err != nil {
			return "", err
		}
		if err := callOn(a, id, cssRectJS, &r); err != nil {
			return "", err
		}
	}
	if len(r) != 4 {
		messageNVDA(a, tr(a, "Object has no location"))
		return "NVDA found no location to move the mouse pointer to.", nil
	}
	// The review position's start (pointAtStart), just inside its top left.
	x, y := r[0]+1, r[1]+1
	if err := a.page.Mouse().Move(x, y); err != nil {
		return "", err
	}
	if !nvdaSettingsOf(st).MouseTracking {
		// The script runs executeMouseMoveEvent itself, so its beep plays
		// with mouse tracking off too.
		if err := playAudioCoordinates(a, x, y); err != nil {
			return "", err
		}
	}
	return "NVDA moved the mouse pointer to its review position.", mouseMovedLocked(a, x, y)
}

// navigatorToMouse makes the object under the pointer the navigator object
// and speaks it (NVDA+Numpad Star, moveNavigatorObjectToMouse).
func navigatorToMouse(a *announcer) (string, error) {
	st := a.nvda
	messageNVDA(a, tr(a, "Move navigator object to mouse"))
	m, err := mouseChunk(a, st.mouseX, st.mouseY)
	if err != nil || m.buf == nil {
		return "NVDA found no object under the mouse pointer.", err
	}
	full, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n, ok := full.byBackend[m.buf.nodes[m.obj].ax.BackendNodeID]
	if !ok {
		return "NVDA found no object under the mouse pointer.", nil
	}
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	reviewAt(a, st, full, n)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), withDialogText(a, objectElement(full, n)), nil)...)
	return "NVDA's navigator object is now the object under the mouse pointer.", nil
}

// wheelDeltas are the mouseScroll scripts' wheel turns as the page's wheel
// event has them (deltaX, deltaY). NVDA injects one notch, WHEEL_DELTA (120),
// but Chromium on Windows turns a notch into ticks (wheel_delta / WHEEL_DELTA)
// times SPI_GETWHEELSCROLLLINES (SPI_GETWHEELSCROLLCHARS horizontally),
// default 3, times kScrollbarPixelsPerLine (100/3): the page sees 100
// (deltaMode 0) and scrolls 100 px. mouseHandler.scrollMouseWheel's
// WHEEL_DELTA is up (MOUSEEVENTF_WHEEL) or right (MOUSEEVENTF_HWHEEL),
// -WHEEL_DELTA down or left; Chromium turns Windows' vertical wheel round (a
// positive deltaY scrolls down), not its horizontal one.
var wheelDeltas = map[string][2]float64{
	"mouseScrollUp":    {0, -100},
	"mouseScrollDown":  {0, 100},
	"mouseScrollLeft":  {-100, 0},
	"mouseScrollRight": {100, 0},
}

// wheelScrollersJS keeps the scroll positions of the element at (x, y), its
// ancestors and the document's scrolling element, going on into a same-origin
// frame under the point (a cross-origin one can't be read), for wheelScrolledJS.
const wheelScrollersJS = `(([x, y]) => {
  const els = [];
  let doc = document, px = x, py = y;
  for (let depth = 0; doc && depth < 10; depth++) {
    let frame = null;
    for (let el = doc.elementFromPoint(px, py); el; el = el.parentElement) {
      if (!frame && (el.tagName === 'IFRAME' || el.tagName === 'FRAME')) frame = el;
      els.push(el);
    }
    const s = doc.scrollingElement;
    if (s && !els.includes(s)) els.push(s);
    let next = null;
    if (frame) {
      try {
        next = frame.contentDocument;
        const r = frame.getBoundingClientRect();
        px -= r.left + frame.clientLeft;
        py -= r.top + frame.clientTop;
      } catch (e) { next = null; }
    }
    doc = next;
  }
  Object.defineProperty(window, '__aclioWheel', { value: els.map((el) => [el, el.scrollLeft, el.scrollTop]), configurable: true });
})`

// wheelScrolledJS waits for what wheelScrollersJS kept to scroll and settle
// (Chromium animates a wheel's scroll), or for 600 ms without any scroll,
// and says whether anything scrolled.
const wheelScrolledJS = `new Promise((resolve) => {
  const saved = window.__aclioWheel || [];
  delete window.__aclioWheel;
  const at = () => saved.map(([el]) => el.scrollLeft + ',' + el.scrollTop).join(';');
  const from = saved.map(([, l, t]) => l + ',' + t).join(';');
  const start = performance.now();
  let last = from, still = 0;
  const tick = () => {
    const now = at();
    if (now !== from) {
      still = now === last ? still + 1 : 0;
      last = now;
      if (still >= 3) return resolve(true);
    }
    if (performance.now() - start > (now === from ? 600 : 2000)) return resolve(now !== from);
    setTimeout(tick, 16);
  };
  setTimeout(tick, 16);
})`

// mouseWheel runs a mouseScroll script (mouseScrollUp, …): it turns the
// mouse wheel one notch where the pointer is (mouseHandler.scrollMouseWheel,
// an injected wheel event NVDA ignores), and says nothing; the pointer
// doesn't move, so mouse tracking hears nothing of it either. What the page
// does with it (scrolls, loads more, updates a live region) is heard as any
// page change is. The result says whether the page scrolled there.
func mouseWheel(a *announcer, st *nvdaState, script string) (string, error) {
	d, ok := wheelDeltas[script]
	if !ok {
		return "NVDA has no script " + script + "; nothing happened.", nil
	}
	x, y := st.mouseX, st.mouseY
	arg, _ := json.Marshal([]float64{x, y})
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression": wheelScrollersJS + "(" + string(arg) + ")",
	}, &map[string]any{}); err != nil {
		return "", err
	}
	if err := cdpSend(a.cdp, "Input.dispatchMouseEvent", map[string]any{
		"type": "mouseWheel", "x": x, "y": y, "deltaX": d[0], "deltaY": d[1], "pointerType": "mouse",
	}, &map[string]any{}); err != nil {
		return "", err
	}
	var res struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression": wheelScrolledJS, "awaitPromise": true, "returnByValue": true,
	}, &res); err != nil {
		return "", err
	}
	ran := fmt.Sprintf("NVDA ran %s, the script NVDASettings.Gestures binds this key to: it turned the mouse wheel one notch %s where the mouse pointer is (%g, %g)",
		script, strings.ToLower(strings.TrimPrefix(script, "mouseScroll")), x, y)
	if res.Result.Value {
		return ran + " and the page scrolled there; NVDA said nothing itself, and the key didn't reach the page.", nil
	}
	return ran + ", but nothing scrolled there (nothing to scroll that way, or the page cancelled the wheel event); NVDA said nothing itself, and the key didn't reach the page.", nil
}

// mouseButtonKey handles the numpad mouse keys (Numpad Slash and Numpad
// Star, with Shift locking), and reports whether k was one.
func mouseButtonKey(a *announcer, k key) (bool, string, error) {
	st := a.nvda
	id := gestureID(k)
	mouse := mouseOf(a)
	loc := localeOf(a)
	switch id {
	case gestureID(parseKey("NVDA+numpadDivide")):
		msg, err := mouseToNavigator(a)
		return true, msg, err
	case gestureID(parseKey("NVDA+numpadMultiply")):
		msg, err := navigatorToMouse(a)
		return true, msg, err
	case gestureID(parseKey("numpadDivide")):
		messageNVDA(a, nvdalocale.T(loc, "", "Left click"))
		return true, "NVDA clicked the left mouse button where the pointer is.", mouse.Click(st.mouseX, st.mouseY)
	case gestureID(parseKey("numpadMultiply")):
		messageNVDA(a, nvdalocale.T(loc, "", "Right click"))
		return true, "NVDA clicked the right mouse button where the pointer is.",
			mouse.Click(st.mouseX, st.mouseY, playwright.MouseClickOptions{Button: playwright.MouseButtonRight})
	case gestureID(parseKey("shift+numpadDivide")):
		st.leftLocked = !st.leftLocked
		if st.leftLocked {
			messageNVDA(a, nvdalocale.T(loc, "", "Left mouse button lock"))
			return true, "NVDA is holding the left mouse button down.", mouse.Down()
		}
		messageNVDA(a, nvdalocale.T(loc, "", "Left mouse button unlock"))
		return true, "NVDA released the left mouse button.", mouse.Up()
	case gestureID(parseKey("shift+numpadMultiply")):
		st.rightLocked = !st.rightLocked
		right := playwright.MouseButtonRight
		if st.rightLocked {
			messageNVDA(a, nvdalocale.T(loc, "", "Right mouse button locked"))
			return true, "NVDA is holding the right mouse button down.", mouse.Down(playwright.MouseDownOptions{Button: right})
		}
		messageNVDA(a, nvdalocale.T(loc, "", "Right mouse button unlocked"))
		return true, "NVDA released the right mouse button.", mouse.Up(playwright.MouseUpOptions{Button: right})
	}
	return false, "", nil
}
