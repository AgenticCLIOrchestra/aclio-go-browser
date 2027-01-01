package session

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's braille display output (preset.Preset's NVDABraille,
// SetNVDABraille), the counterpart of VoiceOver's (vobraille.go). With it
// on, what NVDA's braille handler shows is added to what was said as an
// announcement with NVDABraille set, in neither reader's feed, worded by
// preset/nvda_braille.go:
//
//   - Focus (handleGainFocus): in focus mode the focus ancestors that
//     changed and the focus object (preset.NVDABrailleFocus), the focus
//     ancestors' aria-brailleroledescription read from the DOM; the focus
//     object changing while focused shows it again (handleUpdate), after
//     the context already shown. In browse mode the focus is shown as the
//     line at the caret, which browse mode's focus reading moves there.
//   - Browse mode (handleCaretMove, a CursorManagerRegion): the line at
//     the caret as moving by line, quick navigation and say all take the
//     caret to it (nvdaBrailleLine), each field's text where it starts.
//   - A focused text field in focus mode (handleCaretMove, its region
//     updated by _handlePendingUpdate): after typing, deleting, a caret
//     key or selecting, its properties and the line at its caret again,
//     with the cursor or selection marked under it (nvdaBrailleCaret). A
//     rich text editor's line has its control fields' braille, as browse
//     mode's (nvdaBrailleRichLine).
//   - Review (handleReviewMove): the line the review cursor moves to, and
//     the object object navigation moves the navigator to
//     (preset.NVDABrailleObject).
//   - Messages (braille.handler.message, nvdaBrailleMessage):
//     the ui.messages the simulation shows, which NVDA brailles too ("no next
//     heading", "Pass next key through", "caps lock on", "Braille
//     tethered to focus"), a live region's text
//     (nvdaControllerInternal_reportLiveRegion's), an ariaNotify call's
//     text (event_UIA_notification's ui.message), and an alert's or a
//     toast's name and role (event_alert's getPropertiesBraille(name,
//     role): "Saved alert", "Reminder wnd"; nvdaBrailleAlert). Not with
//     braille.showMessages Disabled. A message stays messageTimeout
//     seconds (4) or, shown indefinitely, until dismissed; what the
//     display gets meanwhile goes behind it, and it is dismissed by the
//     first thing shown after a key NVDA got since (_doNewObject,
//     _handlePendingUpdate: keyboardHandler.keyCounter past
//     _keyCountForLastMessage). Its timeout ending shows what went behind
//     it, if anything did.
//
// braille.tetherTo (NVDA+Control+T, magnifier.go) decides what it
// follows: automatically (the default) both focus and review, "to focus"
// not the review cursor, "to review" not focus or the caret. With the
// braille mode set to speech output (NVDA+Alt+T) the display shows NVDA's
// speech, already in NVDA's feed, so nothing is added. Asleep (NVDA+Shift+S)
// NVDA shows nothing but a live region's text and a toast, which
// braille.handler.message shows asleep too (nvdaBrailleLive,
// toastBrailleNVDA).
//
// The display is a.nvdaBrailleCells cells wide (preset.NVDABrailleCells,
// NVDA's brailleViewer.defaultCellCount 40 by default): what the main
// buffer gets is held whole, and the announcement is the window of it the
// display shows (braille/buffers.py, preset.NVDABrailleWindow): on focus
// the window shows the focus object, scrolled back as far as fits but not
// past the region with focusToHardLeft (BrailleBuffer.focus), then to the
// cursor (scrollToCursorOrSelection); a region updated (a caret move, the
// review cursor's) keeps the window where it was (saveWindow /
// restoreWindow) and scrolls it to the cursor. The cursor is marked under
// its cell (_displayWithCursor): cursorShapeFocus (⣀) for the caret,
// cursorShapeReview (⢀) for the review cursor. The display's keys
// (nvdabraillekeys.go) pan the window, route, and move by line; NVDA+Alt+K's
// automatic scroll pans it forward by itself (nvdaBrailleAutoScroll).

// nvdaBrailleState is what NVDA's braille display shows: ctx the regions
// of the focus context the display starts with on focus, obj the focus
// object's text after it, shown the whole main buffer (its cells and the
// row of cursor and selection shapes; the display shows its window from
// cell pan when no message is up); regions are its regions (for routing
// and line movement), hardLeft where the display never scrolls back past
// (the region with focusToHardLeft), cursor the cursor's cell (-1 for
// none). reviewing is set while the review cursor stands in for the
// browse mode cursor (withReview), so what it reads is the review
// cursor's.
//
// msg is set while a braille message is up (its messageBuffer shown, msgText
// from cell msgPan): msgKeys is the key count when it came
// (_keyCountForLastMessage), msgEnd when its timeout dismisses it (zero:
// shown indefinitely), and under what the main buffer had when it came:
// shown differing from it when the message goes, the display shows the
// text that went behind it.
//
// field is the node of the focused field whose caret the display follows
// (nvdaBrailleCaret) since its caret moved or its text changed, 0 for
// none: its region is then updated with its caret, not as the focus
// object changing (handleUpdate) shows it. ctxRegions are the context's
// regions, which a field's first line still has in front of it.
//
// raw is what was written to the main buffer before it was normalised
// (nvdaBrailleNormalize; shown itself with normalization off), rawCursor
// its cursor cell, for telling whether a write shows the same thing again.
// marker is the paragraph start marker's cells the buffer starts with
// (nvdaBrailleMarkerCells).
//
// input is braille keyboard input's state (brailleInput's handler).
type nvdaBrailleState struct {
	raw                    string
	rawCursor, marker      int
	ctx, obj, shown, under string
	reviewing, msg         bool
	msgKeys                int
	msgEnd                 time.Time
	field                  int
	pan, hardLeft, cursor  int
	regions, ctxRegions    []nvdaBrailleRegion
	msgText                string
	msgPan                 int
	input                  nvdaBrailleInput
	// docFormat is browse mode's document's braille format field cache
	// (the virtual buffer's _brailleFormatFieldAttributesCache: its lines,
	// browse mode's and review's, in the order rendered), emptied with a new
	// document; fieldFormat the focused field's (a plain text field's or a
	// rich text editor's, its NVDAObject's), by its node, emptied when it
	// gains focus (a new NVDAObject). See preset.NVDABrailleFormatCache.
	docFormat   preset.NVDABrailleFormatCache
	fieldFormat map[int]*preset.NVDABrailleFormatCache
}

// nvdaBrailleFieldFormat is focused field node's braille format field
// cache (nvdaBrailleState.fieldFormat), new when fresh is set (the field
// gained focus).
func nvdaBrailleFieldFormat(st *nvdaBrailleState, node int, fresh bool) *preset.NVDABrailleFormatCache {
	if st.fieldFormat == nil {
		st.fieldFormat = map[int]*preset.NVDABrailleFormatCache{}
	}
	c, ok := st.fieldFormat[node]
	if !ok || fresh {
		// Only the focus's is kept: an object focused again is a new one.
		clear(st.fieldFormat)
		c = &preset.NVDABrailleFormatCache{}
		st.fieldFormat[node] = c
	}
	return c
}

// nvdaBrailleKind is what a region of the main buffer is.
type nvdaBrailleKind int

const (
	// nvdaRegionText is text routing does nothing on (a TextRegion).
	nvdaRegionText nvdaBrailleKind = iota
	// nvdaRegionObject is an NVDAObjectRegion (a focus ancestor, the focus
	// object, a field's properties, the navigator object): routing onto it
	// does its default action, if it has one.
	nvdaRegionObject
	// nvdaRegionField is the focused field's TextInfoRegion, in focus mode.
	nvdaRegionField
	// nvdaRegionBrowse is browse mode's CursorManagerRegion.
	nvdaRegionBrowse
	// nvdaRegionReview is the review cursor's ReviewTextInfoRegion (or
	// ReviewCursorManagerRegion).
	nvdaRegionReview
)

// nvdaBrailleRegion is a region of the main buffer: its cells start to end
// (excluded, the blank cell after it included), its kind, the DOM node
// (backendDOMNodeId) of its object and whether that has a default action
// (an object region), and for a text region each cell's offset in its text
// (offs, runes: a field's value, or line line's text of buf), the text
// cells content (a field's text before the content it maps to, the blank
// cells between, map to that content's offset, as TextInfoRegion's
// _rawToContentPos does).
type nvdaBrailleRegion struct {
	start, end int
	kind       nvdaBrailleKind
	node       int
	acts       bool
	offs       []int
	line       int
	buf        *vbuf
	// lines is, for a reading unit over several lines of buf (a paragraph,
	// braille.readByParagraph), the line of each cell's offset; nil when
	// every cell is on line.
	lines []int
	// review is set for the navigator object's region (braille tethered to
	// review), which braille:toFocus leaves for the focus.
	review bool
	// inStart and inLen are the cells (of the region) of braille input's
	// untranslated braille with its indicators, 0 for none.
	inStart, inLen int
	// langs is, for a text region, each cell's language
	// (TextInfoRegion._languageIndexes: nvdaBrailleTextLangs); nil, and a
	// cell past it, the region's default (nvdaBrailleRegionLang).
	langs []string
	// blankAfter is set for a text region whose text NVDA ends with a blank
	// cell (TextInfoRegion.update's TEXT_SEPARATOR, unless the text ends
	// with field text), the cell after its text, which the buffer's text
	// leaves out: an object region (NVDAObjectRegion) has none.
	blankAfter bool
}

// nvdaBrailleOwnLang is NVDA's own language, as its code
// (languageHandler.getLanguage): the language of field text, its roles
// and states, in a text region (TextInfoRegion._addFieldText).
func nvdaBrailleOwnLang(a *announcer) string {
	return normalizeLang(nvdalocale.Code(localeOf(a)))
}

// nvdaBrailleRegionLang is the language of a's braille regions where
// their text gives none (Region._getDefaultRegionLanguage): the output
// table's (louisHelper.getTableLanguage, its liblouis "#+language"), else
// NVDA's own. The table is the automatic one for NVDA's language (the
// Braille panel's Output table setting being inert here): for English,
// Unified English Braille grade 1, whose language is "en"
// (preset.NVDABrailleDefaultLanguage); another language's automatic table
// is taken to be in that language.
func nvdaBrailleRegionLang(a *announcer) string {
	own := nvdaBrailleOwnLang(a)
	if preset.NVDABrailleAutoTable(own, true).File == preset.NVDABrailleDefaultTable {
		return preset.NVDABrailleDefaultLanguage
	}
	return own
}

// nvdaBrailleTextLangs is the language of each of a text region's cells
// (TextInfoRegion._languageIndexes, _getLanguageAtPos): from the region's
// default def, field text (content[i] false) in NVDA's own language own,
// the language before it back after it (_addFieldText); content in its
// text's language (lang(i): a formatChange field's "language", Chromium's
// IA2 text attribute, the text's lang), or, when it has none, in the
// language before it.
func nvdaBrailleTextLangs(def, own string, content []bool, lang func(i int) string) []string {
	out := make([]string, len(content))
	cur := def
	for i, c := range content {
		if !c {
			out[i] = own
			continue
		}
		if l := lang(i); l != "" {
			cur = l
		}
		out[i] = cur
	}
	return out
}

// nvdaBrailleBufferOf is the main buffer holding text with regions as
// preset.NVDABrailleWindowEndIn reads it: each cell's language
// (_getLanguageAtBufferPos: its region's langs, else
// nvdaBrailleRegionLang), and, when the last region ends with a blank cell
// (blankAfter), the buffer going on to its end.
func nvdaBrailleBufferOf(a *announcer, regions []nvdaBrailleRegion) preset.NVDABrailleBuffer {
	def := nvdaBrailleRegionLang(a)
	b := preset.NVDABrailleBuffer{Lang: func(cell int) string {
		for _, r := range regions {
			if cell >= r.start && cell < r.end {
				if i := cell - r.start; i < len(r.langs) && r.langs[i] != "" {
					return r.langs[i]
				}
				break
			}
		}
		return def
	}}
	if n := len(regions); n > 0 && regions[n-1].blankAfter {
		b.End = regions[n-1].end
	}
	return b
}

// nvdaBrailleMainBuffer is nvdaBrailleBufferOf a's main buffer.
func nvdaBrailleMainBuffer(a *announcer) preset.NVDABrailleBuffer {
	return nvdaBrailleBufferOf(a, a.nvda.braille.regions)
}

// nvdaBrailleMessageBuffer is the message buffer as
// preset.NVDABrailleWindowEndIn reads it: a TextRegion, in its default
// language, with no blank cell after its text.
func nvdaBrailleMessageBuffer(a *announcer) preset.NVDABrailleBuffer {
	return nvdaBrailleBufferOf(a, nil)
}

// nvdaBrailleWrite is what a write to the main buffer holds: its text, its
// regions, hardLeft (the cell of the region with focusToHardLeft), the
// cursor's cell (-1 for none), the selection's first cell with no cursor
// (-1 for none), and update, set when it updates the region the display
// had (_handlePendingUpdate: the window restored) rather than showing a new
// object (_doNewObject: the last region focused).
type nvdaBrailleWrite struct {
	text     string
	regions  []nvdaBrailleRegion
	hardLeft int
	cursor   int
	sel      int
	update   bool
}

// nvdaBrailleWrap is a's braille.textWrap (NVDASettings.BrailleTextWrap),
// which NVDA's braille buffers, the main one and the message one, wrap
// their windows with (_calculateWindowRowBufferOffsets, _set_windowEndPos).
func nvdaBrailleWrap(a *announcer) preset.NVDABrailleTextWrap {
	return nvdaSettingsOf(a.nvda).BrailleTextWrap
}

// nvdaBrailleSize is how many cells a's NVDA braille display has.
func nvdaBrailleSize(a *announcer) int {
	return preset.NVDABrailleDisplaySize(a.nvdaBrailleCells)
}

// SetNVDABrailleCells sets how many cells b's NVDA braille display has
// (preset.Preset's NVDABrailleCells; 0: preset.NVDABrailleDefaultCells),
// from the next thing it shows.
func SetNVDABrailleCells(b *Browser, n int) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.nvdaBrailleCells = n
	}
	b.nvdaBrailleCells = n
}

// nvdaBrailleFocusWindow is where the window starts for a new object's
// buffer text whose last region starts at cell last
// (BrailleBuffer.focus): there, or, when that region isn't the one with
// focusToHardLeft and what follows it doesn't fill the display, scrolled
// back to show as much as fits, not past hardLeft. With
// focusContextPresentation "scroll" (scroll set) it stays there: the
// context is a scroll back away. marker is the paragraph start marker's
// cells (nvdaBrailleBack), wrap braille.textWrap.
func nvdaBrailleFocusWindow(text string, last, hardLeft, size, marker int, scroll bool, wrap preset.NVDABrailleTextWrap, b preset.NVDABrailleBuffer) int {
	if last <= hardLeft || scroll {
		return last
	}
	if end, _ := preset.NVDABrailleWindowEndIn(text, last, size, wrap, b); end-last < size {
		return nvdaBrailleBack(text, end, size, hardLeft, marker, wrap)
	}
	return last
}

// nvdaBrailleBack is preset.NVDABrailleWindowBack under braille.textWrap
// wrap with _set_windowEndPos' last step, which Off and Show mark when
// words are cut return before (preset.NVDABrailleWrapsAtWords): with a
// paragraph start marker of marker cells (0 for none) starting the
// buffer's last region, which starts the buffer, a window that would start
// within the marker or the blank cell after it starts at the region's
// start instead, so the marker shows.
func nvdaBrailleBack(text string, end, size, restrict, marker int, wrap preset.NVDABrailleTextWrap) int {
	start := preset.NVDABrailleWindowBack(text, end, size, restrict, wrap)
	if marker > 0 && preset.NVDABrailleWrapsAtWords(wrap) && start > restrict && start <= marker+1 {
		return 0
	}
	return start
}

// nvdaBrailleMarkerCells is how many cells the paragraph start marker has
// that text's last region (of regions) starts with, for nvdaBrailleBack: 0
// unless reading by paragraph with a marker, the last region starting the
// buffer (a browse mode or review line, a field's paragraph shown alone)
// with the marker and a blank cell.
func nvdaBrailleMarkerCells(a *announcer, text string, regions []nvdaBrailleRegion) int {
	m := preset.NVDABrailleParagraphMarker(localeOf(a), nvdaSettingsOf(a.nvda))
	if m == "" || len(regions) == 0 || regions[len(regions)-1].start != 0 || !strings.HasPrefix(text, m+" ") {
		return 0
	}
	return utf8.RuneCountInString(m)
}

// nvdaBrailleNext is _nextWindow: the window after the one at pan, and
// whether there is one, under braille.textWrap wrap.
func nvdaBrailleNext(text string, pan, size int, wrap preset.NVDABrailleTextWrap, b preset.NVDABrailleBuffer) (int, bool) {
	end, _ := preset.NVDABrailleWindowEndIn(text, pan, size, wrap, b)
	if end < preset.NVDABrailleLength(text) && end > pan {
		return end, true
	}
	return pan, false
}

// nvdaBraillePrevious is _previousWindow: the window before the one at pan
// (_set_windowEndPos), never back past hardLeft (nor, with no
// focusToHardLeft region before it, the buffer's start), and whether it
// moved; marker and wrap are as nvdaBrailleBack has them.
func nvdaBraillePrevious(text string, pan, size, hardLeft, marker int, wrap preset.NVDABrailleTextWrap) (int, bool) {
	if pan <= 0 {
		return pan, false
	}
	restrict := 0
	if hardLeft < pan {
		restrict = hardLeft
	}
	start := nvdaBrailleBack(text, pan, size, restrict, marker, wrap)
	return start, start != pan
}

// nvdaBrailleScrollTo is BrailleBuffer.scrollTo: the window from pan moved
// on or back until cell pos is in it, as far as it goes, under
// braille.textWrap wrap.
func nvdaBrailleScrollTo(text string, pan, pos, size, hardLeft, marker int, wrap preset.NVDABrailleTextWrap, b preset.NVDABrailleBuffer) int {
	for {
		end, _ := preset.NVDABrailleWindowEndIn(text, pan, size, wrap, b)
		if pos < end {
			break
		}
		next, ok := nvdaBrailleNext(text, pan, size, wrap, b)
		if !ok {
			break
		}
		pan = next
	}
	for pos < pan {
		prev, ok := nvdaBraillePrevious(text, pan, size, hardLeft, marker, wrap)
		if !ok {
			break
		}
		pan = prev
	}
	return pan
}

// nvdaBrailleWindowText is what a's display shows now: the message's
// window while one is up, else the main buffer's.
func nvdaBrailleWindowText(a *announcer) string {
	st := &a.nvda.braille
	if st.msg {
		return preset.NVDABrailleWindowIn(st.msgText, st.msgPan, nvdaBrailleSize(a), nvdaBrailleWrap(a), nvdaBrailleMessageBuffer(a))
	}
	return preset.NVDABrailleWindowIn(st.shown, st.pan, nvdaBrailleSize(a), nvdaBrailleWrap(a), nvdaBrailleMainBuffer(a))
}

// SetNVDABraille turns NVDA's braille display output on or off for b
// (preset.Preset's NVDABraille), from the next thing NVDA reports.
func SetNVDABraille(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.nvda != nil && !on {
			// _handleEnabledDecisionFalse / terminate: autoScroll(enable=False).
			nvdaBrailleAutoScrollOff(a.nvda)
		}
		a.nvdaBrailleOut = on
		if a.nvda != nil {
			a.nvda.braille = nvdaBrailleState{reviewing: a.nvda.braille.reviewing, cursor: -1}
		}
	}
	b.nvdaBraille = on
}

// NVDABraille reports whether b's NVDA shows what it reports on a braille
// display.
func NVDABraille(b *Browser) bool {
	return b != nil && b.nvdaBraille
}

// nvdaBrailleShows reports whether a's NVDA braille display shows what NVDA
// reports now: the display on, NVDA awake (a live region's text and a toast
// are shown asleep too, through nvdaBrailleShowsAsleep; live set: a braille
// message), the braille mode following cursors, and the tether letting it
// through (review set: the review cursor's).
func nvdaBrailleShows(a *announcer, review, live bool) bool {
	return nvdaBrailleShowsAsleep(a, review, live, false)
}

// nvdaBrailleShowsAsleep is nvdaBrailleShows, with asleepToo set not
// stopping at NVDA's sleep mode (braille.handler.message doesn't check it).
func nvdaBrailleShowsAsleep(a *announcer, review, live, asleepToo bool) bool {
	if a == nil || !a.nvdaBrailleOut || a.nvda == nil {
		return false
	}
	st := a.nvda
	if st.brailleConf.speechOutput || (!asleepToo && modeOf(st) == action.NVDAModeSleep) || st.exited {
		return false
	}
	if live {
		return true
	}
	switch st.brailleConf.tether {
	case tetherFocus:
		return !review
	case tetherReview:
		return review
	}
	return true
}

// nvdaShowBraille writes text to NVDA's braille display's main buffer and
// adds it to what a said as what the display shows now. Nothing for an
// empty text. With a message up and no key NVDA got since it came, it goes
// behind the message, not shown yet; after a key it dismisses the message.
func nvdaShowBraille(a *announcer, text string) {
	nvdaShowWrite(a, nvdaBrailleWrite{text: text, cursor: -1, sel: -1})
}

// nvdaShowWrite writes w to NVDA's braille display's main buffer and adds
// the window of it the display shows to what a said (nvdaShowBraille):
// for a new object the window on its last region (BrailleBuffer.focus), for
// an update where it was, either way then on the cursor or the selection's
// start (scrollToCursorOrSelection). With braille.unicodeNormalization
// enabled the text is normalised first (nvdaBrailleNormalize).
func nvdaShowWrite(a *announcer, w nvdaBrailleWrite) {
	if nvdaExited(a.nvda) {
		return // no NVDA to show anything (nvdaexit.go)
	}
	text := w.text
	if cells, row, ok := strings.Cut(text, "\n"); ok && strings.TrimSpace(row) != "" {
		// A line with its cursor's or selection's row, lined up already: a
		// blank line shows its cursor alone.
		text = strings.TrimRight(cells, " ") + "\n" + strings.TrimRight(row, " ")
	} else if w.regions != nil {
		// The regions' cells stay where they are.
		if text = strings.TrimRight(cells, " "); strings.TrimSpace(text) == "" {
			return
		}
	} else if text = strings.TrimSpace(text); text == "" {
		return
	}
	if !w.update {
		// _doNewObject calls autoScroll(enable=False) first.
		nvdaBrailleAutoScrollOff(a.nvda)
	}
	nvdaBrailleMessageEnded(a)
	st := &a.nvda.braille
	raw, rawCursor := text, w.cursor
	w.text = text
	w = nvdaBrailleNormalize(a, w)
	text = w.text
	size := nvdaBrailleSize(a)
	last := 0
	if n := len(w.regions); n > 0 {
		last = w.regions[n-1].start
	}
	marker := nvdaBrailleMarkerCells(a, text, w.regions)
	scroll := preset.NVDABrailleFocusContextOf(nvdaSettingsOf(a.nvda)) == preset.NVDABrailleContextScroll
	wrap := nvdaBrailleWrap(a)
	buf := nvdaBrailleBufferOf(a, w.regions)
	pan := nvdaBrailleFocusWindow(text, last, w.hardLeft, size, marker, scroll, wrap, buf)
	if w.update && st.shown != "" {
		pan = nvdaBrailleRestoreWindow(st, w.regions, text, last)
	}
	if to := w.cursor; to >= 0 || w.sel >= 0 {
		if to < 0 {
			to = w.sel
		}
		pan = nvdaBrailleScrollTo(text, pan, to, size, w.hardLeft, marker, wrap, buf)
	}
	st.shown, st.pan, st.regions, st.hardLeft, st.cursor = text, pan, w.regions, w.hardLeft, w.cursor
	st.raw, st.rawCursor, st.marker = raw, rawCursor, marker
	if st.msg {
		if a.nvda.keyCount <= st.msgKeys {
			return // behind the message
		}
		st.msg = false // _dismissMessage
	}
	a.said = append(a.said, preset.Announcement{Text: preset.NVDABrailleWindowIn(text, pan, size, wrap, buf), NVDABraille: true})
}

// nvdaBrailleMessage is braille.handler.message: text, what NVDA says
// through ui.message (or a live region's text), shown on NVDA's braille
// display as a message, in place of what it showed. Not with the display
// off, NVDA asleep (a live region's text and a toast aside:
// nvdaBrailleMessageAsleep), the braille mode on speech output (its speech is
// shown, already in NVDA's feed) or braille.showMessages Disabled. The
// tether doesn't matter. It stays braille.messageTimeout seconds, or with
// Show indefinitely until the next thing shown after a key dismisses it
// (nvdaShowBraille).
func nvdaBrailleMessage(a *announcer, text string) {
	nvdaBrailleMessageAsleep(a, text, false)
}

// nvdaBrailleMessageAsleep is nvdaBrailleMessage; with asleepToo it shows
// the message in sleep mode too, for what NVDA brailles from outside
// Chrome's sleeping appModule (a toast, the shell's) or past it (a live
// region's text, from NVDA's in-process hook), as braille.handler.message
// doesn't check sleep.
func nvdaBrailleMessageAsleep(a *announcer, text string, asleepToo bool) {
	text = strings.TrimSpace(text)
	if text == "" || !nvdaBrailleShowsAsleep(a, false, true, asleepToo) {
		return
	}
	set := nvdaSettingsOf(a.nvda)
	show := preset.NVDABrailleShowMessagesOf(set)
	if show == preset.NVDABrailleMessagesDisabled {
		return
	}
	// braille.handler.message calls autoScroll(enable=False) first: a
	// running automatic scroll stops.
	nvdaBrailleAutoScrollOff(a.nvda)
	nvdaBrailleMessageEnded(a)
	st := &a.nvda.braille
	// A message replacing one leaves the main buffer as it was under that
	// one.
	if !st.msg {
		st.under = st.shown
	}
	st.msg, st.msgKeys, st.msgEnd = true, a.nvda.keyCount, time.Time{}
	st.msgText, st.msgPan = nvdaBrailleNormalizeText(a, text), 0
	nvdaBrailleResetMessageTimer(a)
	a.said = append(a.said, preset.Announcement{Text: preset.NVDABrailleWindowIn(st.msgText, 0, nvdaBrailleSize(a), nvdaBrailleWrap(a), nvdaBrailleMessageBuffer(a)), NVDABraille: true})
}

// nvdaBrailleAutoScrollMaxSteps bounds the automatic scroll's steps caught
// up on at once (nvdaBrailleAutoScroll); the timer's later ones are let go.
const nvdaBrailleAutoScrollMaxSteps = 500

// nvdaBrailleAutoScrollInterval is _calculateAutoScrollTimeout: the
// display's size over braille.autoScrollRate, in whole milliseconds (4
// seconds for 40 cells at the default 10 cells a second).
func nvdaBrailleAutoScrollInterval(a *announcer) time.Duration {
	ms := int(float64(nvdaBrailleSize(a)) / a.nvda.brailleConf.autoScrollRate() * 1000)
	return time.Duration(ms) * time.Millisecond
}

// nvdaBrailleAutoScrollOff is BrailleHandler.autoScroll(enable=False): a
// running automatic scroll stops (its _autoScrollCallLater). A call
// NVDA+Alt+K scheduled that hasn't run yet still runs.
func nvdaBrailleAutoScrollOff(st *nvdaState) {
	if st != nil && nvdaBrailleScrolling(st, clock()) {
		nvdaBrailleAutoScrollClear(st)
	}
}

// nvdaBrailleAutoScrollClear forgets NVDA+Alt+K's automatic scroll, pending
// or running.
func nvdaBrailleAutoScrollClear(st *nvdaState) {
	st.brailleScrollPending, st.brailleScrollEvery, st.brailleScrollNext = time.Time{}, 0, time.Time{}
}

// nvdaBrailleAutoScrollRestart is _resetAutoScroll, which BrailleHandler's
// scrollForward and scrollBack call while the automatic scroll runs: its
// timer counts its interval again from now (CallLater.Restart).
func nvdaBrailleAutoScrollRestart(st *nvdaState) {
	if st.brailleScrollEvery != 0 && nvdaBrailleScrolling(st, clock()) {
		st.brailleScrollNext = clock().Add(st.brailleScrollEvery)
	}
}

// nvdaBrailleAutoScroll catches up on NVDA's automatic braille scroll
// (NVDA+Alt+K) with a.mu held: once NVDA+Alt+K's call has run with a
// display (BrailleHandler.autoScroll(enable=True)), its timer calls
// BrailleHandler.scrollForward every interval fixed then
// (_calculateAutoScrollTimeout), each restarting it (_resetAutoScroll). Each
// step the time since allows scrolls the display forward as
// braille:scrollForward does (nvdaBrailleScroll): the window moves on, or at
// the end of what it shows the last region moves to its next line
// (nextLine), which at the document's end stops the scroll. It stops too on
// a new object (_doNewObject), a braille message and routing. With the
// braille mode on speech output or NVDA asleep the display shows nothing
// simulated, so its steps change nothing here.
func nvdaBrailleAutoScroll(a *announcer) {
	if a == nil || a.nvda == nil || !a.nvdaBrailleOut {
		return
	}
	st := a.nvda
	now := clock()
	if !nvdaBrailleScrolling(st, now) {
		return
	}
	if st.brailleScrollEvery <= 0 {
		// autoScroll(enable=True) ran when the call's wait ended.
		st.brailleScrollEvery = max(nvdaBrailleAutoScrollInterval(a), time.Millisecond)
		st.brailleScrollNext = st.brailleScrollPending.Add(st.brailleScrollEvery)
	}
	type mark struct {
		window       string
		line, offset int
		said         int
		caret        int // a focused field's caret
		rline, roff  int // the review cursor
	}
	markOf := func() mark {
		m := mark{window: nvdaBrailleWindowText(a), line: st.line, offset: st.offset, said: len(a.said), rline: st.review.line, roff: st.review.offset}
		if r, ok := nvdaBrailleLastRegion(a); ok && r.kind == nvdaRegionField {
			c := caretOf(a)
			if c.OK {
				m.caret = c.Start*1000003 + c.End
			}
		}
		return m
	}
	for n := 0; !now.Before(st.brailleScrollNext); n++ {
		every := st.brailleScrollEvery
		if n == nvdaBrailleAutoScrollMaxSteps {
			// The steps still due are let go: the timer runs on from now.
			skip := now.Sub(st.brailleScrollNext)/every + 1
			st.brailleScrollNext = st.brailleScrollNext.Add(skip * every)
			return
		}
		at := st.brailleScrollNext
		before := markOf()
		if !st.brailleConf.speechOutput && modeOf(st) != action.NVDAModeSleep {
			nvdaBrailleScroll(a, true) //nolint:errcheck // a step with no page to read does nothing
		}
		if st.brailleScrollEvery == 0 {
			return // it stopped (the document's end, a new object)
		}
		st.brailleScrollNext = at.Add(every) // _resetAutoScroll
		if markOf() == before {
			// Nothing moved (an object's region has no lines): the steps
			// still due move nothing either.
			if !now.Before(st.brailleScrollNext) {
				skip := now.Sub(st.brailleScrollNext)/every + 1
				st.brailleScrollNext = st.brailleScrollNext.Add(skip * every)
			}
			return
		}
	}
}

// nvdaBrailleResetMessageTimer is _resetMessageTimer: the message up stays
// braille.messageTimeout seconds from now, but shown indefinitely.
func nvdaBrailleResetMessageTimer(a *announcer) {
	set := nvdaSettingsOf(a.nvda)
	st := &a.nvda.braille
	if preset.NVDABrailleShowMessagesOf(set) == preset.NVDABrailleMessagesUseTimeout {
		st.msgEnd = clock().Add(time.Duration(preset.NVDABrailleMessageTimeoutOf(set)) * time.Second)
	}
}

// nvdaBrailleMessageEnded dismisses the braille message whose timeout has
// passed (_dismissMessage, by its wx.CallLater), showing what went behind
// it, if anything did, as the display shows its main buffer again. Call it
// with a.mu held.
func nvdaBrailleMessageEnded(a *announcer) {
	if a == nil || a.nvda == nil || a.nvda.exited {
		return
	}
	st := &a.nvda.braille
	if !st.msg || st.msgEnd.IsZero() || clock().Before(st.msgEnd) {
		return
	}
	st.msg = false
	if st.shown != st.under && st.shown != "" && a.nvdaBrailleOut && !a.nvda.brailleConf.speechOutput {
		a.said = append(a.said, preset.Announcement{Text: nvdaBrailleWindowText(a), NVDABraille: true})
	}
}

// messageNVDA is ui.message: NVDA says text and, with its braille display
// on, shows it as a braille message (nvdaBrailleMessage). Object and text
// speech (sayNVDA) isn't a message.
func messageNVDA(a *announcer, text string) {
	messageBrailleNVDA(a, text, text)
}

// messageBrailleNVDA is ui.message with its brailleText: NVDA says text,
// and its braille display shows brailleText instead (as
// ui.reportTextCopiedToClipboard's "Copied: …" for "Copied to clipboard:
// …").
func messageBrailleNVDA(a *announcer, text, brailleText string) {
	sayNVDA(a, text)
	nvdaBrailleMessage(a, brailleText)
}

// reviewMessageNVDA is ui.reviewMessage, a message of review or object
// navigation: NVDA says text, and its braille display shows it as a
// message only while braille isn't tethered to focus (the tether set to
// review, or to automatic: braille.handler.shouldAutoTether, whichever
// way it points now).
func reviewMessageNVDA(a *announcer, text string) {
	sayNVDA(a, text)
	if a != nil && a.nvda != nil && a.nvda.brailleConf.tether != tetherFocus {
		nvdaBrailleMessage(a, text)
	}
}

// nvdaBrailleFocus shows fe, focused now (or changed) after a.last, on
// NVDA's braille display, in focus mode: the focus context that changed
// and the focus object, or the focus object updated after the context
// shown. In browse mode a change of the focused element is shown by the
// line instead.
func nvdaBrailleFocus(a *announcer, fe *preset.FocusedElement) {
	nvdaBrailleFocusFrom(a, nvdaImageFocused(a, fe), nvdaImageFocused(a, a.last)) // as Chrome gives NVDA its unlabeled images (voimage.go)
}

// nvdaBrailleFocusFrom is nvdaBrailleFocus with prev the focus the display
// showed before (nil: none, every focus ancestor new).
func nvdaBrailleFocusFrom(a *announcer, fe, prev *preset.FocusedElement) {
	if a != nil && a.nvda != nil {
		nvdaBrailleAutoTether(a, false) // focus tethers braille back to it
	}
	if fe == nil || !nvdaBrailleShows(a, false, false) {
		return
	}
	st := &a.nvda.braille
	regions, moved := preset.NVDABrailleFocusRegions(localeOf(a), settingsOf(a), nvdaBrailleContextAttrs(a, fe), prev)
	if moved {
		// handleGainFocus's _doNewObject (in browse mode on the document,
		// its treeInterceptor) stops the automatic scroll.
		nvdaBrailleAutoScrollOff(a.nvda)
	}
	if len(regions) == 0 {
		return
	}
	ctxTexts := make([]string, 0, len(regions)-1)
	for _, r := range regions[:len(regions)-1] {
		ctxTexts = append(ctxTexts, r.Text)
	}
	ctx, obj := strings.Join(ctxTexts, " "), regions[len(regions)-1].Text
	if !moved {
		if obj == st.obj || modeOf(a.nvda) == action.NVDAModeBrowse {
			return
		}
		// An editable field (its text changed, say): its region is updated
		// with its caret, as a caret move updates it (nvdaBrailleCaret).
		if nvdaBrailleCaret(a, fe) {
			st.obj = obj
			return
		}
		ctx = st.ctx
	} else {
		// The context's regions, each with its separator.
		st.ctxRegions = nil
		at := 0
		for _, r := range regions[:len(regions)-1] {
			n := utf8.RuneCountInString(r.Text) + 1
			st.ctxRegions = append(st.ctxRegions, nvdaBrailleRegion{start: at, end: at + n, kind: nvdaRegionObject, node: r.NodeID, acts: r.Acts})
			at += n
		}
	}
	st.ctx, st.obj, st.field = ctx, obj, 0
	// A focused editable field: its properties and its TextInfoRegion,
	// with its cursor or selection, right on focus (getFocusRegions,
	// _doNewObject's scrollToCursorOrSelection).
	if moved && nvdaBrailleFieldFocus(a, fe) {
		return
	}
	// The context's regions, then the focus object's, the last: the window
	// shows it, scrolled back over the context as far as fits.
	last := regions[len(regions)-1]
	w := nvdaBrailleWrite{text: strings.TrimLeft(ctx+" "+obj, " "), cursor: -1, sel: -1}
	at := 0
	if ctx != "" {
		w.regions = slices.Clone(st.ctxRegions)
		if n := len(w.regions); n > 0 {
			at = w.regions[n-1].end
		}
	}
	w.regions = append(w.regions, nvdaBrailleRegion{start: at, end: at + utf8.RuneCountInString(obj) + 1, kind: nvdaRegionObject, node: last.NodeID, acts: last.Acts})
	nvdaShowWrite(a, w)
}

// nvdaBrailleFieldFocus shows fe, newly focused, on NVDA's braille display
// when it is an editable field in focus mode whose caret can be read: the
// context (st.ctx), its properties and its line at the caret, with the
// cursor or selection marked, as a caret move shows them (nvdaBrailleCaret).
// It reports whether it did.
func nvdaBrailleFieldFocus(a *announcer, fe *preset.FocusedElement) bool {
	if fe == nil || fe.NodeID == 0 || !nvdaTyping(a) || !preset.NVDAEditable(fe) {
		return false
	}
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
		return false
	}
	c, rt := nvdaBrailleFieldCaret(a)
	if !c.OK {
		return false
	}
	nvdaBrailleFieldFormat(&a.nvda.braille, fe.NodeID, true) // a new NVDAObject: its format field cache empty
	nvdaBrailleShowField(a, fe, c, rt, false)
	return true
}

// nvdaBrailleFieldCaret is the focused field's caret as NVDA's braille
// display reads it: caretOf, or for a rich text editor its text and
// selection read through NVDA's buffer (richTextOf), which rt then is (nil
// for another field). c is not OK when it can't be read.
func nvdaBrailleFieldCaret(a *announcer) (c fieldCaret, rt *richText) {
	c = caretOf(a)
	if c.OK && c.Rich {
		r := richTextOf(a)
		return richFieldCaret(r), &r
	}
	return c, nil
}

// nvdaBrailleShowField writes focused field fe's region at caret c to NVDA's
// braille display (nvdaBrailleFieldWrite); update set for its region
// updated (a caret move), else shown as a new object (focus).
func nvdaBrailleShowField(a *announcer, fe *preset.FocusedElement, c fieldCaret, rt *richText, update bool) {
	a.nvda.braille.field = fe.NodeID
	nvdaShowWrite(a, nvdaBrailleFieldWrite(a, fe, nvdaBrailleContextAttrs(a, fe), c, rt, update))
}

// nvdaBrailleFieldWrite is focused field fe's region at caret c as a write
// to NVDA's braille display's main buffer: the context and its properties
// (attrs being fe with its braille attributes) on its first line, the line
// at the caret, the cursor or selection marked. A multiline field's line is
// the region with focusToHardLeft (TextInfoRegion._isMultiline): the window
// never scrolls back past it. A rich text editor's line (rt, read from
// NVDA's buffer) has its control fields' braille in it, as browse mode's
// line has (nvdaBrailleRichLine).
func nvdaBrailleFieldWrite(a *announcer, fe, attrs *preset.FocusedElement, c fieldCaret, rt *richText, update bool) nvdaBrailleWrite {
	st := &a.nvda.braille
	c = nvdaBrailleFieldUnit(a, c)
	cc, lineStart := nvdaBrailleCaretAt(c)
	cc.Context = st.ctx
	cc.Untranslated = nvdaBrailleUntranslated(a)
	cc.UntranslatedCursor = st.input.cursor
	content := utf8.RuneCountInString(cc.Line) // the line's content's length
	fc := nvdaBrailleFieldFormat(st, fe.NodeID, false)
	if c.Rich && rt != nil {
		nvdaBrailleRichLine(a, *rt, lineStart, &cc, fc)
	} else if !c.Rich {
		nvdaBrailleFieldTags(a, fe, c, lineStart, &cc, fc)
	}
	text, base := preset.NVDABrailleFieldLayout(localeOf(a), settingsOf(a), attrs, cc)
	w := nvdaBrailleWrite{text: text, cursor: -1, sel: -1, update: update}
	if base > 0 {
		at := 0
		if cc.Context != "" {
			w.regions = slices.Clone(st.ctxRegions)
			if n := len(w.regions); n > 0 {
				at = w.regions[n-1].end
			}
		}
		w.regions = append(w.regions, nvdaBrailleRegion{start: at, end: base, kind: nvdaRegionObject, node: fe.NodeID, acts: true})
	}
	// The line's cells, the untranslated braille's among them, and the
	// blank cell after them, each mapped to its offset in the field's text:
	// a control field's text to its content's (_rawToContentPos).
	line := []rune(cc.Line)
	cursor, selStart, selEnd, input := preset.NVDABrailleCaretColumns(cc)
	lineOff := func(i int) int {
		if i >= len(line) {
			return content
		}
		if cc.Offs != nil {
			return cc.Offs[i]
		}
		return i
	}
	inserted, sep := 0, 0
	if cc.Untranslated != "" && selStart >= selEnd && cursor >= 0 {
		// Field text after the input has a blank cell before it, which
		// maps to that field's content position like the text does.
		if len(cc.Offs) > 0 && input < len(cc.Content) && !cc.Content[input] {
			sep = 1
		}
		inserted = utf8.RuneCountInString("⣏" + cc.Untranslated + " ⣹") // INPUT_START_IND, INPUT_END_IND
		input = min(input, len(line))
		cursor = input + 1 + min(a.nvda.braille.input.cursor, utf8.RuneCountInString(cc.Untranslated))
	}
	n := len(line) + inserted + sep + 1
	offs := make([]int, n)
	for i := range offs {
		switch {
		case inserted > 0 && i >= input && i < input+inserted:
			offs[i] = lineStart + cc.Cursor
		case sep > 0 && i == input+inserted:
			offs[i] = lineStart + lineOff(input)
		case inserted > 0 && i >= input+inserted:
			offs[i] = lineStart + lineOff(i-inserted-sep)
		default:
			offs[i] = lineStart + lineOff(i)
		}
	}
	// The paragraph start marker and its blank cell, reading by paragraph,
	// map to the content's start (getFormatFieldBraille's field text).
	lead := 0
	if m := preset.NVDABrailleParagraphMarker(localeOf(a), nvdaSettingsOf(a.nvda)); m != "" {
		lead = utf8.RuneCountInString(m) + 1
		offs = append(slices.Repeat([]int{lineStart}, lead), offs...)
	}
	// Each cell's language: the field's text in the field's (c.Lang), the
	// paragraph start marker, field text and braille input's indicators in
	// NVDA's own (nvdaBrailleTextLangs).
	isContent := make([]bool, lead+n)
	for i := range n {
		j := i // the cell's place in line
		switch {
		case inserted > 0 && i >= input && i < input+inserted+sep:
			continue
		case inserted > 0 && i >= input+inserted:
			j = i - inserted - sep
		}
		isContent[lead+i] = j >= len(line) || cc.Content == nil || j < len(cc.Content) && cc.Content[j]
	}
	langs := nvdaBrailleTextLangs(nvdaBrailleRegionLang(a), nvdaBrailleOwnLang(a), isContent, func(int) string { return c.Lang })
	fr := nvdaBrailleRegion{start: base, end: base + lead + n, kind: nvdaRegionField, node: fe.NodeID, offs: offs, langs: langs,
		blankAfter: len(line) == 0 || isContent[lead+n-2]}
	if inserted > 0 {
		fr.inStart, fr.inLen = lead+input, inserted
	}
	w.regions = append(w.regions, fr)
	if selStart < selEnd {
		w.sel = base + lead + selStart
	} else if cursor >= 0 {
		w.cursor = base + lead + min(cursor, len(line)+inserted)
	}
	if fe.Multiline || c.Rich {
		w.hardLeft = base
	}
	return w
}

// nvdaBrailleRichLine puts the control fields' braille into a rich text
// editor's line cc, the line of rt's text starting at lineStart, as NVDA's
// TextInfoRegion._addTextWithFields does over Chromium's compound text
// (ia2TextMozilla's _getText): the line's cells as browse mode's line has
// them (nvdaBrailleLineCells), with only the fields inside the editor (its
// ancestors above it, the editor itself never a field on its line: rootObj
// is the editor), each cell's content offset in cc.Offs, its formatting
// tags against the editor's format field cache fc. A blank line keeps its
// plain text.
func nvdaBrailleRichLine(a *announcer, rt richText, lineStart int, cc *preset.NVDABrailleCaret, fc *preset.NVDABrailleFormatCache) {
	buf := rt.buf
	if buf == nil || a.last == nil {
		return
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return
	}
	for i, l := range rt.lines {
		if l.start != lineStart || i >= len(rt.bufLines) {
			continue
		}
		text, offs, content := nvdaBrailleLineCellsIn(a, buf, rt.bufLines[i], ed, fc)
		if text == "" {
			return
		}
		cc.Line, cc.Offs, cc.Content = text, offs, content
		return
	}
}

// nvdaBrailleFieldTags puts the formatting tags into plain text field fe's
// line cc (an <input>'s or <textarea>'s, c's line starting at lineStart),
// with braille.fontFormattingDisplay Tags and the braille bit of
// fontAttributeReporting or reportSpellingErrors2 set, as NVDA's
// TextInfoRegion._addTextWithFields does over the field's IA2 text, whose
// format fields Chromium gives as runs of its text attributes
// (preset.NVDABrailleTaggedLine, against the field's cache fc): the font
// attributes of the field's text (formatJS, as NVDA+F reads them: one run,
// a field's text being styled whole) and Chrome's spelling markers
// (fieldSpellRuns). Each cell's offset in the line in cc.Offs; the line is
// left as it is with no tag.
func nvdaBrailleFieldTags(a *announcer, fe *preset.FocusedElement, c fieldCaret, lineStart int, cc *preset.NVDABrailleCaret, fc *preset.NVDABrailleFormatCache) {
	set := nvdaSettingsOf(a.nvda)
	if cc.Line == "" || !preset.NVDABrailleShowsFormattingTags(set) {
		return
	}
	var font preset.TextFormat
	if preset.NVDAFontAttributeReporting(set)&2 != 0 && a.cdp != nil {
		if obj, err := resolveBackend(a.cdp, fe.NodeID, nvdaBrailleGroup); err == nil && obj != "" {
			var f *preset.TextFormat
			if callOn(a, obj, formatJS, &f) == nil && f != nil {
				font = preset.TextFormat{Bold: f.Bold, Italic: f.Italic, Underline: f.Underline, Strike: f.Strike}
			}
			a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": nvdaBrailleGroup}) //nolint:errcheck // best-effort cleanup
		}
	}
	spell := fieldSpellRuns(a, c)
	n := utf8.RuneCountInString(cc.Line)
	formats := make([]preset.TextFormat, n)
	for i := range formats {
		formats[i] = font
		formats[i].SpellingError = spellingAt(spell, lineStart+i)
	}
	if text, offs, content, ok := preset.NVDABrailleTaggedLine(localeOf(a), set, cc.Line, formats, fc); ok {
		cc.Line, cc.Offs, cc.Content = text, offs, content
	}
}

// nvdaBrailleCaret is BrailleHandler.handleCaretMove for the focused
// editable field fe (a.last when nil), whose caret moved or text changed
// in focus mode (typing, deleting, the caret keys, selecting): with the
// field's region the display's last (or braille tethered back to focus
// automatically), the region is updated (_handlePendingUpdate) and shown
// again, its properties and the line at its caret (TextInfoRegion), the
// cursor or selection marked under it (preset.NVDABrailleField). Nothing
// when that is what the display shows already, nor in browse mode, with
// braille tethered to review, or for a field whose active descendant is
// NVDA's focus. It reports whether fe is such a field, whose region it
// updated (or found as shown).
func nvdaBrailleCaret(a *announcer, fe *preset.FocusedElement) bool {
	if fe == nil {
		fe = a.last
	}
	if a != nil && a.nvda != nil {
		nvdaBrailleAutoTether(a, false) // the caret tethers braille back to focus
	}
	if fe == nil || fe.NodeID == 0 || !nvdaBrailleShows(a, false, false) || !nvdaEditing(a) || a.last == nil || a.last.NodeID != fe.NodeID {
		return false
	}
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
		return false
	}
	c, rt := nvdaBrailleFieldCaret(a)
	if !c.OK {
		return false
	}
	st := &a.nvda.braille
	// The field's region updated (_handlePendingUpdate) when it is the
	// display's last; shown anew otherwise (handleCaretMove after the
	// review cursor's: _doNewObject).
	update := st.field == fe.NodeID && len(st.regions) > 0 && st.regions[len(st.regions)-1].kind == nvdaRegionField
	w := nvdaBrailleFieldWrite(a, fe, nvdaBrailleContextAttrs(a, fe), c, rt, update)
	nvdaBrailleMessageEnded(a)
	if st.field == fe.NodeID && w.text == st.raw && !st.msg {
		return true
	}
	st.field = fe.NodeID
	nvdaShowWrite(a, w)
	return true
}

// nvdaBrailleCaretAt is nvdaBrailleCaretOf and where its line starts in the
// field's text (runes).
func nvdaBrailleCaretAt(c fieldCaret) (preset.NVDABrailleCaret, int) {
	cc := nvdaBrailleCaretOf(c)
	text := []rune(c.Text)
	lines := fieldLines(text, c.Wraps)
	return cc, lines[fieldLineAt(lines, nvdaBrailleCaretPos(c))].start
}

// nvdaBrailleCaretPos is where field c's reading unit is read at: its
// caret, or with a selection its unanchored end (one character back when
// anchored at its start).
func nvdaBrailleCaretPos(c fieldCaret) int {
	n := utf8.RuneCountInString(c.Text)
	s, e := min(max(c.Start, 0), n), min(max(c.End, 0), n)
	if e > s && !c.Backward {
		return e - 1
	}
	return s
}

// nvdaBrailleCaretOf is field c's reading unit at its caret as NVDA's
// TextInfoRegion takes it (its update): the line (as laid out, wrapped
// lines too) the caret is on, or with a selection the line its unanchored
// end is on (the selection's end, one character back, when anchored at its
// start), the selection restricted to the line; the selection going on
// past the line's end (its line break) takes in the blank cell after it.
func nvdaBrailleCaretOf(c fieldCaret) preset.NVDABrailleCaret {
	text := []rune(c.Text)
	lines := fieldLines(text, c.Wraps)
	s, e := min(max(c.Start, 0), len(text)), min(max(c.End, 0), len(text))
	at := s
	if e > s && !c.Backward {
		at = e - 1
	}
	l := lines[fieldLineAt(lines, at)]
	out := preset.NVDABrailleCaret{Value: c.Text, Line: string(text[l.start:l.end]), First: l.start == 0, Cursor: -1}
	if e <= s {
		out.Cursor = s - l.start
		return out
	}
	out.SelStart = max(s, l.start) - l.start
	out.SelEnd = min(e, l.end) - l.start
	if e > l.end && l.brk {
		out.SelEnd = l.end - l.start + 1
	}
	return out
}

// nvdaBrailleRoleJS is this element's aria-brailleroledescription, as it
// is ("" for none).
const nvdaBrailleRoleJS = `function () {
  return this.nodeType === 1 ? (this.getAttribute('aria-brailleroledescription') || '') : '';
}`

// nvdaBrailleGroup is the object group the braille attribute reads use.
const nvdaBrailleGroup = "aclio-nvda-braille"

// nvdaBrailleContextAttrs is fe with the aria-brailleroledescription of its
// focus ancestors (and its active descendant's), read from the DOM, which
// Chromium gives NVDA as each one's IA2 attribute brailleroledescription:
// a copy, fe left as it is; fe itself when none has one.
func nvdaBrailleContextAttrs(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if a.cdp == nil {
		return fe
	}
	read := func(ctx []preset.ContextItem) []preset.ContextItem {
		var out []preset.ContextItem
		for i, c := range ctx {
			if c.NodeID == 0 {
				continue
			}
			obj, err := resolveBackend(a.cdp, c.NodeID, nvdaBrailleGroup)
			if err != nil || obj == "" {
				continue
			}
			var role string
			if callOn(a, obj, nvdaBrailleRoleJS, &role) != nil || role == "" {
				continue
			}
			if out == nil {
				out = slices.Clone(ctx)
			}
			out[i].State.BrailleRoleDescription = role
		}
		return out
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": nvdaBrailleGroup}) //nolint:errcheck // best-effort cleanup
	cp := *fe
	changed := false
	if ctx := read(fe.Context); ctx != nil {
		cp.Context, changed = ctx, true
	}
	if ad := fe.ActiveDescendant; ad != nil {
		if ctx := read(ad.Context); ctx != nil {
			d := *ad
			d.Context, cp.ActiveDescendant, changed = ctx, &d, true
		}
	}
	if !changed {
		return fe
	}
	return &cp
}

// nvdaBrailleLine shows buf's line l on NVDA's braille display, the browse
// mode caret (or the review cursor, reading for withReview) having moved
// to offset off of it, marked under its cell (cursorShapeFocus, or
// cursorShapeReview for the review cursor). once leaves out a line the
// display already shows (say all moving on within it), whatever its
// cursor.
func nvdaBrailleLine(a *announcer, buf *vbuf, l, off int, once bool) {
	nvdaBrailleAutoTether(a, a.nvda.braille.reviewing)
	if buf == nil || l < 0 || l >= len(buf.lines) || !nvdaBrailleShows(a, a.nvda.braille.reviewing, false) {
		return
	}
	w := nvdaBrailleLineWrite(a, buf, l, off)
	nvdaBrailleMessageEnded(a)
	if once && preset.NVDABrailleCellsOf(w.text) == preset.NVDABrailleCellsOf(a.nvda.braille.raw) && nvdaBrailleLastKind(a) == w.regions[0].kind && !a.nvda.braille.msg {
		// Shown already; a message up still goes when a key came since.
		return
	}
	nvdaShowWrite(a, w)
}

// nvdaBrailleCursorMoved shows the browse mode caret's line again (or the
// review cursor's, reading for withReview) after it moved within or off
// the line some other way than a line read (by character or word: the
// region's cursor updated), unless the display shows it already.
func nvdaBrailleCursorMoved(a *announcer, buf *vbuf) {
	st := a.nvda
	nvdaBrailleAutoTether(a, st.braille.reviewing)
	if buf == nil || st.line < 0 || st.line >= len(buf.lines) || !nvdaBrailleShows(a, st.braille.reviewing, false) {
		return
	}
	w := nvdaBrailleLineWrite(a, buf, st.line, st.offset)
	nvdaBrailleMessageEnded(a)
	if w.text == st.braille.raw && nvdaBrailleLastKind(a) == w.regions[0].kind && !st.braille.msg {
		return
	}
	nvdaShowWrite(a, w)
}

// nvdaBrailleLastKind is the kind of the main buffer's last region
// (nvdaRegionText for none).
func nvdaBrailleLastKind(a *announcer) nvdaBrailleKind {
	if r := a.nvda.braille.regions; len(r) > 0 {
		return r[len(r)-1].kind
	}
	return nvdaRegionText
}

// nvdaBrailleLineWrite is buf's line l as a write to the main buffer, the
// cursor at offset off: the line (nvdaBrailleLineCells) as one region,
// browse mode's CursorManagerRegion (or the review cursor's, reading),
// with focusToHardLeft (_isMultiline), the cursor on the first cell of
// content at or after off (TextInfoRegion moves it off field text onto the
// content), or on the blank cell after the text. An update when the
// display's last region is the same kind (the same document's region,
// _handlePendingUpdate), else a new object. With braille.readByParagraph on
// the region is the paragraph line l is in (its lines, a blank cell between
// each but where a word was cut), the paragraph start marker and a blank
// cell before it (mapped to its start); the cursor is the tether's shape
// (none with braille.showCursor off).
func nvdaBrailleLineWrite(a *announcer, buf *vbuf, l, off int) nvdaBrailleWrite {
	first, last := nvdaBrailleUnit(a, buf, l)
	var text string
	var offs, lines []int
	var content []bool
	if m := preset.NVDABrailleParagraphMarker(localeOf(a), nvdaSettingsOf(a.nvda)); m != "" {
		text = m + " "
		for range utf8.RuneCountInString(text) {
			offs, lines, content = append(offs, 0), append(lines, first), append(content, false)
		}
	}
	lead := len(offs)
	for i := first; i <= last; i++ {
		t, o, c := nvdaBrailleLineCells(a, buf, i, &a.nvda.braille.docFormat)
		if t == "" {
			continue
		}
		if len(offs) > lead && !nvdaBrailleCutWord(buf, i-1) {
			// The paragraph's space where it wrapped: the previous line's end.
			text += " "
			offs, lines, content = append(offs, offs[len(offs)-1]+1), append(lines, lines[len(lines)-1]), append(content, true)
		}
		text += t
		offs, content = append(offs, o...), append(content, c...)
		for range o {
			lines = append(lines, i)
		}
	}
	if lead > 0 && len(offs) > lead {
		// The marker maps to where the content starts.
		for i := range lead {
			offs[i] = offs[lead]
		}
	}
	review := a.nvda.braille.reviewing
	kind := nvdaRegionBrowse
	if review {
		kind = nvdaRegionReview
	}
	n := utf8.RuneCountInString(text)
	cursor := -1
	for i, o := range offs {
		if content[i] && (lines[i] == l && o >= off || lines[i] > l) {
			cursor = i
			break
		}
	}
	if cursor < 0 {
		cursor = n // the blank cell after the text
	}
	// The blank cell after the text maps to the unit's end.
	end := 0
	if len(offs) > 0 {
		end = offs[len(offs)-1] + 1
	}
	offs = append(offs, end)
	endLine := last
	if len(lines) > 0 {
		endLine = lines[len(lines)-1]
	}
	lines = append(lines, endLine)
	// Each cell's language: its text's (the lang Chromium gives the text
	// of its node), field text in NVDA's own; the blank cell after the
	// text, there unless the text ends with field text, in the language
	// before it.
	blankAfter := len(content) == 0 || content[len(content)-1]
	langs := nvdaBrailleTextLangs(nvdaBrailleRegionLang(a), nvdaBrailleOwnLang(a), append(slices.Clone(content), true), func(i int) string {
		return nvdaBrailleSegLang(buf, lines[i], offs[i])
	})
	if first == last {
		lines = nil // every cell on line l
	}
	shown := text
	if shape, ok := preset.NVDABrailleCursorShapeOf(settingsOf(a), review); ok {
		shown = preset.NVDABrailleWithCursor(text, cursor, shape)
	}
	return nvdaBrailleWrite{
		text:    shown,
		regions: []nvdaBrailleRegion{{start: 0, end: n + 1, kind: kind, offs: offs, line: l, buf: buf, lines: lines, langs: langs, blankAfter: blankAfter}},
		cursor:  cursor, sel: -1,
		update: nvdaBrailleLastKind(a) == kind,
	}
}

// nvdaBrailleSegLang is the language of the text at offset off of buf's
// line l (lineText's, its segments' texts joined by a space): its node's
// (vbufNode.lang), "" for none or for the space between segments.
func nvdaBrailleSegLang(buf *vbuf, l, off int) string {
	if buf == nil || l < 0 || l >= len(buf.lines) {
		return ""
	}
	at := 0
	for _, s := range buf.lines[l].segs {
		if s.text == "" {
			continue
		}
		n := utf8.RuneCountInString(s.text)
		if off < at {
			break
		}
		if off < at+n {
			return buf.nodes[s.node].lang
		}
		at += n + 1
	}
	return ""
}

// nvdaBrailleLineText is buf's line l as NVDA's braille display shows it
// (nvdaBrailleLineCells).
func nvdaBrailleLineText(a *announcer, buf *vbuf, l int) string {
	text, _, _ := nvdaBrailleLineCells(a, buf, l, nil)
	return text
}

// nvdaBrailleLineCells is buf's line l as NVDA's braille display shows it
// (TextInfoRegion._addTextWithFields over the line): each field that
// starts on the line its text (preset.NVDABrailleFieldStart) before its
// content, "clk" before a clickable layout field outside another
// (reportClickable), a container ending on the line "… end"
// (preset.NVDABrailleFieldEnd), the text between, joined by spaces. offs
// is each cell's offset in the line's text (lineText's), content whether
// the cell is the line's content: a field's text maps to where its content
// starts, a field's end text to its content's last character, a blank
// cell between to the content before (_rawToContentPos). With
// braille.fontFormattingDisplay Tags, each run of text has its formatting
// tags before it (preset.NVDABrailleFormattingTags) where its formatting
// changed from the run before, against format field cache fc (nil: one
// emptied for the line, as when nothing was rendered before it).
func nvdaBrailleLineCells(a *announcer, buf *vbuf, l int, fc *preset.NVDABrailleFormatCache) (string, []int, []bool) {
	return nvdaBrailleLineCellsIn(a, buf, l, -1, fc)
}

// nvdaBrailleLineCellsIn is nvdaBrailleLineCells with only the fields inside
// node root (-1: every field), root itself not one: a rich text editor's
// line, whose compound text NVDA walks up to the editor and no further
// (ia2TextMozilla's _getText: rootObj is the editor). A field segment that
// is root or above it is its content alone.
func nvdaBrailleLineCellsIn(a *announcer, buf *vbuf, l, root int, fc *preset.NVDABrailleFormatCache) (string, []int, []bool) {
	if fc == nil {
		fc = &preset.NVDABrailleFormatCache{}
	}
	loc := localeOf(a)
	set := preset.NVDADefaults()
	if buf.settings != nil {
		set = *buf.settings
	}
	// part is a piece of the line: its text and, for content, its offset in
	// the line's text; a field's text maps whole to off.
	type part struct {
		text    string
		off     int
		content bool
		// closes is a container's end text.
		closes bool
	}
	var out []part
	var stack []int
	inClickable := false
	// next is where the next content starts in the line's text, last where
	// the content so far ended (lineText joins the segments' texts with a
	// space).
	next, last := 0, 0
	field := func(n int, content string) part {
		return part{text: preset.NVDABrailleFieldStart(loc, buf.settings, buf.nodes[n].field, buf.nodes[n].cat, content), off: next}
	}
	end := func(n int) {
		out = append(out, part{text: preset.NVDABrailleFieldEnd(loc, buf.nodes[n].field, buf.nodes[n].cat), off: max(last-1, 0), closes: true})
	}
	clickable := func(n int) {
		if inClickable || !buf.nodes[n].field.Clickable {
			return
		}
		inClickable = true
		if set.ReportClickable && buf.nodes[n].cat == preset.BrowseLayout {
			out = append(out, part{text: preset.NVDABrailleClickable(loc), off: next})
		}
	}
	content := func(text string) part {
		p := part{text: text, off: next, content: true}
		last = next + utf8.RuneCountInString(text)
		next = last + 1
		return p
	}
	// tagged appends text segment s, each run of its formatting a format
	// field: its formatting tags against the field cache fc before its text
	// (getFormatFieldBraille, nothing unless braille.fontFormattingDisplay
	// is Tags), mapped to where the run's text starts, the text before them
	// content as content's is; the runs without tags join the text before.
	tagged := func(s vbufSeg) {
		texts, formats := formatPieces(buf, s)
		if s.field {
			// A control's own text is the format fields of its text
			// descendants, one run per text node (only text nodes have a
			// format); one run in the first's format when they don't make
			// up its text.
			texts, formats = []string{s.text}, []preset.TextFormat{{}}
			var descs []int
			var find func(n int)
			find = func(n int) {
				if buf.nodes[n].internal == "StaticText" {
					descs = append(descs, n)
					return
				}
				for _, c := range buf.nodes[n].children {
					find(c)
				}
			}
			find(s.node)
			var ts []string
			var fs []preset.TextFormat
			var ends []int // where each text node's pieces end in ts
			for _, d := range descs {
				nm := buf.nodes[d].ax.Name
				if nm == nil || strings.TrimSpace(nm.Value) == "" {
					continue
				}
				pt, pf := formatPieces(buf, vbufSeg{node: d, text: strings.TrimSpace(nm.Value)})
				ts, fs = append(ts, pt...), append(fs, pf...)
				ends = append(ends, len(ts))
			}
			// The text nodes' texts are joined with a space or none.
			for _, sep := range []string{"", " "} {
				if len(ts) == 0 {
					break
				}
				joined := make([]string, len(ts))
				copy(joined, ts)
				if sep != "" {
					for _, e := range ends[:len(ends)-1] {
						joined[e-1] += sep
					}
				}
				if strings.Join(joined, "") == s.text {
					texts, formats = joined, fs
					break
				}
			}
			if len(texts) == 1 && len(descs) > 0 {
				formats[0] = nodeFormatAt(buf, descs[0], 0)
			}
		}
		runes := []rune(s.text)
		base, from, pos := next, 0, 0
		for i, t := range texts {
			n := utf8.RuneCountInString(t)
			if tag := fc.Tags(loc, set, formats[i]); tag != "" {
				if pos > from {
					out = append(out, part{text: strings.TrimRight(string(runes[from:pos]), " \t\n\r\v\f"), off: base + from, content: true})
				}
				lead := n - utf8.RuneCountInString(strings.TrimLeft(t, " \t\n\r\v\f"))
				out = append(out, part{text: tag, off: base + pos + min(lead, max(n-1, 0))})
				from = pos
			}
			pos += n
		}
		if from == 0 {
			out = append(out, content(s.text))
			return
		}
		out = append(out, part{text: string(runes[from:]), off: base + from, content: true})
		last = base + len(runes)
		next = last + 1
	}
	inRoot := func(n int) bool { return root < 0 || n != root && buf.isInside(n, root) }
	stackIn := func(s vbufSeg) []int {
		to := segStack(buf, s)
		if root < 0 {
			return to
		}
		return slices.DeleteFunc(slices.Clone(to), func(n int) bool { return !inRoot(n) })
	}
	segs := buf.lines[l].segs
	for _, s := range segs {
		to := stackIn(s)
		k := 0
		for k < len(stack) && k < len(to) && stack[k] == to[k] {
			k++
		}
		for i := len(stack) - 1; i >= k; i-- {
			inClickable = false
			end(stack[i])
		}
		for _, n := range to[k:] {
			// A container that started on an earlier line isn't shown again
			// (its _startOfNode unset).
			if first, ok := buf.lineOf[n]; ok && first != l && buf.nodes[n].cat != preset.BrowseCell {
				continue
			}
			clickable(n)
			out = append(out, field(n, ""))
		}
		stack = to
		switch {
		case s.field && inRoot(s.node):
			clickable(s.node)
			out = append(out, field(s.node, s.text))
			if s.text != "" {
				tagged(s)
			}
		case s.text != "" && buf.nodes[s.node].internal != "ListMarker":
			inClickable = false
			tagged(s)
		case s.text != "":
			inClickable = false
			out = append(out, content(s.text))
		}
	}
	// The containers whose end is on this line: the next line's text isn't
	// inside them.
	var nextStack []int
	if l+1 < len(buf.lines) && len(buf.lines[l+1].segs) > 0 {
		nextStack = segStack(buf, buf.lines[l+1].segs[0])
	}
	for i := len(stack) - 1; i >= 0; i-- {
		if !slices.Contains(nextStack, stack[i]) {
			end(stack[i])
		}
	}
	var b strings.Builder
	var offs []int
	var isContent []bool
	prevContent := false
	prevEnd := 0 // where the content before ended: its space's offset
	for _, p := range out {
		t := strings.TrimSpace(p.text)
		if t == "" {
			continue
		}
		lead := utf8.RuneCountInString(p.text) - utf8.RuneCountInString(strings.TrimLeft(p.text, " \t\n\r\v\f"))
		if b.Len() > 0 {
			// The blank cell between: a field's text's own (its offset), else
			// the content's (after a field, its start; after content, the
			// space lineText has between them).
			b.WriteByte(' ')
			switch {
			case root >= 0 && !p.content && prevContent && !p.closes:
				// In a rich editor, before a field's text: the space lineText has after the
				// content, a content cell (the selection and the braille input
				// take it with the chunk before the field).
				offs, isContent = append(offs, prevEnd), append(isContent, true)
			case !p.content:
				offs, isContent = append(offs, p.off), append(isContent, false)
			case prevContent:
				offs, isContent = append(offs, p.off+lead-1), append(isContent, true)
			default:
				offs, isContent = append(offs, p.off+lead), append(isContent, false)
			}
		}
		b.WriteString(t)
		for i := range utf8.RuneCountInString(t) {
			if p.content {
				offs, isContent = append(offs, p.off+lead+i), append(isContent, true)
			} else {
				offs, isContent = append(offs, p.off), append(isContent, false)
			}
		}
		prevContent = p.content
		if p.content {
			prevEnd = p.off + utf8.RuneCountInString(p.text)
		}
	}
	return b.String(), offs, isContent
}

// nvdaBrailleNavigator shows fe, the object object navigation moved the
// navigator object to, on NVDA's braille display (braille tethered to
// review): a new object (_doNewObject), one region, a
// ReviewNVDAObjectRegion, whose routing does the object's default action,
// if it has one.
func nvdaBrailleNavigator(a *announcer, fe *preset.FocusedElement) {
	if a != nil && a.nvda != nil {
		nvdaBrailleAutoTether(a, true)
	}
	if !nvdaBrailleShows(a, true, false) {
		return
	}
	text := preset.NVDABrailleObject(localeOf(a), settingsOf(a), fe)
	node, acts := 0, false
	if fe != nil {
		node = fe.NodeID
		acts = preset.NVDABrailleActs(derefString(fe.Role))
	}
	nvdaShowWrite(a, nvdaBrailleWrite{text: text, cursor: -1, sel: -1,
		regions: []nvdaBrailleRegion{{start: 0, end: utf8.RuneCountInString(text) + 1, kind: nvdaRegionObject, node: node, acts: acts, review: true}}})
}

// nvdaBrailleAlert shows fe, an alert NVDA speaks (IAccessible's
// event_alert) or a toast (Notification.event_alert), on NVDA's braille
// display as a braille message: getPropertiesBraille(name, role), its name
// and role alone ("Saved alert", "Reminder wnd";
// preset.NVDABrailleNameRole). Not asleep (nvdaBrailleMessage); a toast
// (toastBrailleNVDA) is shown asleep too.
func nvdaBrailleAlert(a *announcer, fe *preset.FocusedElement) {
	nvdaBrailleMessage(a, preset.NVDABrailleNameRole(localeOf(a), fe))
}

// nvdaBrailleLive shows a live region's text on NVDA's braille display, as
// a braille message (not with Show messages Disabled, the braille mode on
// speech output or NVDA exited), asleep too:
// nvdaControllerInternal_reportLiveRegion returns early only for
// sleepMode == SLEEP_FULL (the secure desktop's), while NVDA+Shift+S sets
// sleepMode to True, so it still calls braille.handler.message, which
// doesn't check sleep.
func nvdaBrailleLive(a *announcer, text string) {
	nvdaBrailleMessageAsleep(a, text, true)
}

// focusNodeOf is a's focus's node (0 for none): the field a key is pressed
// in, whose caret NVDA's braille display follows after it
// (nvdaBrailleCaret) as long as the key leaves the focus there.
func focusNodeOf(a *announcer) int {
	if a.last == nil {
		return 0
	}
	return a.last.NodeID
}

// nvdaBrailleRestoreWindow is restoreWindow after saveWindow: the window
// start st had, as a position in the region it was in (bufferPosToRegionPos),
// found again in the updated regions (the same object's region of the same
// kind) at that position, or at that region's start for a position it no
// longer has; for a region no longer shown, the start of the last (last).
// Without regions, where it was while the text still has that cell.
func nvdaBrailleRestoreWindow(st *nvdaBrailleState, regions []nvdaBrailleRegion, text string, last int) int {
	if len(st.regions) == 0 || len(regions) == 0 {
		if st.pan < preset.NVDABrailleLength(text) {
			return st.pan
		}
		return last
	}
	for _, old := range st.regions {
		if st.pan >= old.end {
			continue
		}
		for _, r := range regions {
			if r.kind == old.kind && r.node == old.node && r.review == old.review {
				if pos := st.pan - old.start; pos < r.end-r.start {
					return r.start + pos
				}
				return r.start
			}
		}
		break
	}
	return last
}

// lineAt is the line of buf cell i of r (counted from its start) maps to.
func (r nvdaBrailleRegion) lineAt(i int) int {
	if i >= 0 && i < len(r.lines) {
		return r.lines[i]
	}
	if len(r.lines) > 0 {
		return r.lines[len(r.lines)-1]
	}
	return r.line
}
