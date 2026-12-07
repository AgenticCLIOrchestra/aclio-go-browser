package session

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's settings dialog on one of its panels (globalCommands'
// activateDocumentFormattingDialog, NVDA+Control+D; activateBrowseModeDialog,
// NVDA+Control+B; activateObjectPresentationDialog, NVDA+Control+O): a window
// of NVDA's own, in any mode with a document. NVDASettingsDialog opens on the
// panel with focus on its first control (MultiCategorySettingsDialog's
// setPostInitFocus = self.container.SetFocus), titled "NVDA Settings:
// Document Formatting (normal configuration)" (_getDialogTitle); the panel is
// a property page named by its title, described by its panelDescription
// (SettingsPanelAccessible), and each control in a group box (StaticBoxSizer)
// is in a grouping named by it. Keys go to the dialog while it is open, not
// the page, and NVDA speaks its controls as it speaks any object
// (preset.AnnounceNVDA). VoiceOver hears nothing of it.
//
// The panels' controls are gui/settingsDialogs.py's (DocumentFormattingPanel,
// BrowseModePanel, ObjectPresentationPanel), in their order, with their
// labels, but only those for settings preset.NVDASettings has: the others
// (Report tooltips, Small Caps, Comments, Cell borders, Keep search history,
// …) are left out. The categories list and the Apply button are left out
// too: Tab goes from the panel's last control to OK and Cancel, then back to
// its first. Space toggles a check box, the arrows choose a combo box's
// option and change a spin control's number (digits type one, replacing it
// as focus selects it: SelectOnFocusSpinCtrl), Alt with an access key goes to
// its control, toggling a check box only when no other control has that key;
// a shared key moves focus to the next control with it. Enter is OK (the dialog's default
// button): the settings are saved as each panel's onSave writes them, which
// is SetNVDASettings for those changed; Escape is Cancel, which drops them.
// Either way NVDA speaks the document's focus again, as the Elements List's
// Escape does.

// settingsPanelKind is which panel the dialog shows.
type settingsPanelKind int

const (
	panelDocumentFormatting settingsPanelKind = iota
	panelBrowseMode
	panelObjectPresentation
)

// The kinds of control a panel has.
type panelCtlKind int

const (
	ctlCheck panelCtlKind = iota // wx.CheckBox
	ctlCombo                     // wx.Choice (and FeatureFlagCombo)
	ctlSpin                      // wx.SpinCtrl (SelectOnFocusSpinCtrl)
)

// panelChoice is a combo box option: its message id, in context ctx.
type panelChoice struct{ ctx, id string }

// panelCtl is one of a panel's controls: its kind, its label (with the
// access key's "&"), the group box it is in ("" for none), its options (a
// combo box) or range (a spin control), how it reads its value from the
// settings (a check box: 1 checked; a combo box: the option's index; a spin
// control: the number) and writes it back, and when it is enabled (nil:
// always), from the panel's values as they are now.
type panelCtl struct {
	kind     panelCtlKind
	label    string
	group    string
	choices  []panelChoice
	min, max int
	get      func(s preset.NVDASettings) int
	set      func(s *preset.NVDASettings, v int)
	enabled  func(ctls []panelCtl, vals []int) bool
}

// check is a check box for a bool setting.
func check(group, label string, field func(s *preset.NVDASettings) *bool) panelCtl {
	return panelCtl{kind: ctlCheck, group: group, label: label,
		get: func(s preset.NVDASettings) int {
			if *field(&s) {
				return 1
			}
			return 0
		},
		set: func(s *preset.NVDASettings, v int) { *field(s) = v == 1 },
	}
}

// tableHeaderValues are the Headers combo box's options' settings, in
// ReportTableHeaders' order.
var tableHeaderValues = []preset.NVDATableHeaders{preset.NVDATableHeadersOff, preset.NVDATableHeadersRowsAndColumns,
	preset.NVDATableHeadersRows, preset.NVDATableHeadersColumns}

// lineIndentationValues are the Line indentation reporting combo box's,
// in ReportLineIndentation's order.
var lineIndentationValues = []preset.NVDALineIndentation{preset.NVDAIndentationOff, preset.NVDAIndentationSpeech,
	preset.NVDAIndentationTones, preset.NVDAIndentationBoth}

// progressValues are the Progress bar output combo box's, in
// ObjectPresentationPanel.progressLabels' order.
var progressValues = []preset.NVDAProgressBarOutput{preset.NVDAProgressOff, preset.NVDAProgressSpeak,
	preset.NVDAProgressBeep, preset.NVDAProgressBoth}

// enumCombo is a combo box choosing one of values, labelled by choices.
func enumCombo[T comparable](group, label string, choices []panelChoice, values []T, def T, field func(s *preset.NVDASettings) *T) panelCtl {
	return panelCtl{kind: ctlCombo, group: group, label: label, choices: choices,
		get: func(s preset.NVDASettings) int {
			v := *field(&s)
			var zero T
			if v == zero {
				v = def
			}
			for i, x := range values {
				if x == v {
					return i
				}
			}
			return 0
		},
		set: func(s *preset.NVDASettings, v int) { *field(s) = values[v] },
	}
}

// documentFormattingCtls are DocumentFormattingPanel's controls.
var documentFormattingCtls = []panelCtl{
	check("Font", "&Font name", func(s *preset.NVDASettings) *bool { return &s.ReportFontName }),
	check("Font", "Font &size", func(s *preset.NVDASettings) *bool { return &s.ReportFontSize }),
	// fontAttributeReporting is OutputMode's flags; the setting is its
	// speech: Speech when on, Off when not.
	{kind: ctlCombo, group: "Font", label: "Font attrib&utes",
		choices: []panelChoice{{"", "Off"}, {"", "Speech"}, {"", "Braille"}, {"", "Speech and braille"}},
		get: func(s preset.NVDASettings) int {
			if s.ReportFontAttributes {
				return 1
			}
			return 0
		},
		set: func(s *preset.NVDASettings, v int) { s.ReportFontAttributes = v == 1 || v == 3 },
	},
	check("Font", "Su&perscripts and subscripts", func(s *preset.NVDASettings) *bool { return &s.ReportSuperscriptsAndSubscripts }),
	check("Font", "Highlighted (mar&ked) text", func(s *preset.NVDASettings) *bool { return &s.ReportHighlight }),
	check("Font", "&Colors", func(s *preset.NVDASettings) *bool { return &s.ReportColor }),
	check("Document information", "&Editor revisions", func(s *preset.NVDASettings) *bool { return &s.ReportRevisions }),
	enumCombo("Pages and spacing", "Line &indentation reporting:", []panelChoice{
		{"line indentation setting", "Off"}, {"line indentation setting", "Speech"},
		{"line indentation setting", "Tones"}, {"line indentation setting", "Both Speech and Tones"},
	}, lineIndentationValues, preset.NVDAIndentationOff, func(s *preset.NVDASettings) *preset.NVDALineIndentation { return &s.ReportLineIndentation }),
	// Enabled with line indentation reported (_onLineIndentationChange).
	func() panelCtl {
		c := check("Pages and spacing", "Ignore &blank lines for line indentation reporting", func(s *preset.NVDASettings) *bool { return &s.IgnoreBlankLinesForRLI })
		c.enabled = func(ctls []panelCtl, vals []int) bool {
			return vals[ctlIndex(ctls, "Line &indentation reporting:")] != 0
		}
		return c
	}(),
	check("Pages and spacing", "&Paragraph indentation", func(s *preset.NVDASettings) *bool { return &s.ReportParagraphIndentation }),
	check("Pages and spacing", "&Alignment", func(s *preset.NVDASettings) *bool { return &s.ReportAlignment }),
	check("Table information", "&Tables", func(s *preset.NVDASettings) *bool { return &s.ReportTables }),
	enumCombo("Table information", "H&eaders", []panelChoice{{"", "Off"}, {"", "Rows and columns"}, {"", "Rows"}, {"", "Columns"}},
		tableHeaderValues, preset.NVDATableHeadersRowsAndColumns, func(s *preset.NVDASettings) *preset.NVDATableHeaders { return &s.ReportTableHeaders }),
	check("Table information", "Cell c&oordinates", func(s *preset.NVDASettings) *bool { return &s.ReportTableCellCoords }),
	check("Elements", "&Headings", func(s *preset.NVDASettings) *bool { return &s.ReportHeadings }),
	check("Elements", "Lin&ks", func(s *preset.NVDASettings) *bool { return &s.ReportLinks }),
	// Enabled with links reported (_onLinksChange).
	func() panelCtl {
		c := check("Elements", "Link type", func(s *preset.NVDASettings) *bool { return &s.ReportLinkType })
		c.enabled = func(ctls []panelCtl, vals []int) bool { return vals[ctlIndex(ctls, "Lin&ks")] == 1 }
		return c
	}(),
	check("Elements", "&Graphics", func(s *preset.NVDASettings) *bool { return &s.ReportGraphics }),
	check("Elements", "&Lists", func(s *preset.NVDASettings) *bool { return &s.ReportLists }),
	check("Elements", "Block &quotes", func(s *preset.NVDASettings) *bool { return &s.ReportBlockQuotes }),
	check("Elements", "&Groupings", func(s *preset.NVDASettings) *bool { return &s.ReportGroupings }),
	check("Elements", "Lan&dmarks and regions", func(s *preset.NVDASettings) *bool { return &s.ReportLandmarks }),
	check("Elements", "Arti&cles", func(s *preset.NVDASettings) *bool { return &s.ReportArticles }),
	check("Elements", "Fra&mes", func(s *preset.NVDASettings) *bool { return &s.ReportFrames }),
	check("Elements", "&Figures and captions", func(s *preset.NVDASettings) *bool { return &s.ReportFigures }),
	check("Elements", "&Clickable", func(s *preset.NVDASettings) *bool { return &s.ReportClickable }),
}

// browseModeCtls are BrowseModePanel's controls.
var browseModeCtls = []panelCtl{
	// The spin controls take 0 to 1000 and 5 to 150; 0 characters a line
	// being the setting's "NVDA's default", the least here is 1.
	{kind: ctlSpin, label: "&Maximum number of characters on one line", min: 1, max: 1000,
		get: func(s preset.NVDASettings) int { return preset.NVDAMaxLineLengthOf(s) },
		set: func(s *preset.NVDASettings, v int) { s.MaxLineLength = v }},
	{kind: ctlSpin, label: "&Number of lines per page", min: 5, max: 150,
		get: func(s preset.NVDASettings) int { return preset.NVDALinesPerPageOf(s) },
		set: func(s *preset.NVDASettings, v int) { s.LinesPerPage = v }},
	check("", "Use &screen layout (when supported)", func(s *preset.NVDASettings) *bool { return &s.UseScreenLayout }),
	check("", "&Enable browse mode on page load", func(s *preset.NVDASettings) *bool { return &s.EnableOnPageLoad }),
	check("", "Automatic &Say All on page load", func(s *preset.NVDASettings) *bool { return &s.AutoSayAllOnPageLoad }),
	check("", "Include l&ayout tables", func(s *preset.NVDASettings) *bool { return &s.IncludeLayoutTables }),
	check("", "Automatic focus mode for focus changes", func(s *preset.NVDASettings) *bool { return &s.AutoPassThroughOnFocusChange }),
	check("", "Automatic focus mode for caret movement", func(s *preset.NVDASettings) *bool { return &s.AutoPassThroughOnCaretMove }),
	check("", "Audio indication of focus and browse modes", func(s *preset.NVDASettings) *bool { return &s.PassThroughAudioIndication }),
	check("", "&Trap all non-command gestures from reaching the document", func(s *preset.NVDASettings) *bool { return &s.TrapNonCommandGestures }),
	// A FeatureFlagCombo: "Default (Disabled)", "Disabled", "Enabled"; on is
	// Enabled, off the default.
	{kind: ctlCombo, label: "Nati&ve selection mode on page load",
		choices: []panelChoice{{"", "Default ({default})"}, {"", "Disabled"}, {"", "Enabled"}},
		get: func(s preset.NVDASettings) int {
			if s.NativeSelectionMode {
				return 2
			}
			return 0
		},
		set: func(s *preset.NVDASettings, v int) { s.NativeSelectionMode = v == 2 }},
}

// objectPresentationCtls are ObjectPresentationPanel's controls.
var objectPresentationCtls = []panelCtl{
	check("", "Report object shortcut &keys", func(s *preset.NVDASettings) *bool { return &s.ReportKeyboardShortcuts }),
	check("", "Report object &position information", func(s *preset.NVDASettings) *bool { return &s.ReportPositionInfo }),
	check("", "Report when objects support &multiple selection", func(s *preset.NVDASettings) *bool { return &s.ReportMultiSelect }),
	check("", "Report object &descriptions", func(s *preset.NVDASettings) *bool { return &s.ReportObjectDescriptions }),
	enumCombo("", "Progress &bar output:", []panelChoice{{"", "off"}, {"", "Speak"}, {"", "Beep"}, {"", "Speak and beep"}},
		progressValues, preset.NVDAProgressBeep, func(s *preset.NVDASettings) *preset.NVDAProgressBarOutput { return &s.ProgressBarOutput }),
	check("", "Report dynamic &content changes", func(s *preset.NVDASettings) *bool { return &s.ReportDynamicContentChanges }),
}

// settingsPanels are the panels' titles, descriptions (panelDescription;
// BrowseModePanel has none) and controls.
var settingsPanels = map[settingsPanelKind]struct {
	title, description string
	ctls               []panelCtl
}{
	panelDocumentFormatting: {"Document Formatting",
		"The following options control the types of document formatting reported by NVDA.", documentFormattingCtls},
	panelBrowseMode: {"Browse Mode", "", browseModeCtls},
	panelObjectPresentation: {"Object Presentation",
		"Configure how much information NVDA will present about controls." +
			" These options apply to focus reporting and NVDA object navigation," +
			" but not when reading text content e.g. web content with browse mode.", objectPresentationCtls},
}

// ctlIndex is the index of the control labelled label in ctls.
func ctlIndex(ctls []panelCtl, label string) int {
	for i, c := range ctls {
		if c.label == label {
			return i
		}
	}
	panic("session: no settings control " + label)
}

// The dialog's buttons, focus being on one of them when it is past the
// panel's controls.
const (
	panelOK     = -1
	panelCancel = -2
)

// settingsPanel is the open settings dialog.
type settingsPanel struct {
	kind  settingsPanelKind
	ctls  []panelCtl
	vals  []int // each control's value, as get reads it
	focus int   // a control's index, or panelOK / panelCancel
	// spinText is what was typed into the focused spin control, nil while
	// it shows its value (selected, as focus selects it).
	spinText []rune
	last     *preset.FocusedElement // the control NVDA spoke last
}

// settingsPanelKey is the panel key k opens (NVDA+Control+D, B or O), if any.
func settingsPanelKey(k key) (settingsPanelKind, bool) {
	if !k.nvda || !k.ctrl || k.shift || k.alt || k.meta {
		return 0, false
	}
	switch strings.ToLower(k.base) {
	case "d":
		return panelDocumentFormatting, true
	case "b":
		return panelBrowseMode, true
	case "o":
		return panelObjectPresentation, true
	}
	return 0, false
}

// openSettingsPanel opens NVDA's settings dialog on panel kind, focus on its
// first control, its values the settings as they are now.
func openSettingsPanel(a *announcer, kind settingsPanelKind) {
	p := settingsPanels[kind]
	d := &settingsPanel{kind: kind, ctls: p.ctls}
	for _, c := range p.ctls {
		d.vals = append(d.vals, c.get(a.nvda.settings))
	}
	d.focus = panelTabOrder(d)[0]
	a.nvda.settingsPanel = d
	saySettingsControl(a, d)
}

// panelTabOrder is the controls focus reaches, in order: the panel's enabled
// ones, then OK and Cancel.
func panelTabOrder(d *settingsPanel) []int {
	var out []int
	for i, c := range d.ctls {
		if c.enabled == nil || c.enabled(d.ctls, d.vals) {
			out = append(out, i)
		}
	}
	return append(out, panelOK, panelCancel)
}

// choiceLabel is combo box option ch's label in loc.
func choiceLabel(loc *nvdalocale.Locale, ch panelChoice) string {
	if ch.id == "Default ({default})" {
		return nvdalocale.TNamed(loc, "", ch.id, map[string]string{"default": nvdalocale.T(loc, "", "Disabled")})
	}
	return nvdalocale.T(loc, ch.ctx, ch.id)
}

// settingsControlElement is d's focused control as NVDA sees it, in loc.
func settingsControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	p := settingsPanels[d.kind]
	title := nvdalocale.T(loc, "", p.title)
	dialogTitle := nvdalocale.T(loc, "", "NVDA Settings") + ": " + title + " (" + nvdalocale.T(loc, "", "normal configuration") + ")"
	ctx := []preset.ContextItem{{Role: "dialog", Name: dialogTitle}}
	switch d.focus {
	case panelOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: 700, Context: ctx}
	case panelCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: 701, Context: ctx}
	}
	ctx = append(ctx, preset.ContextItem{Role: "tabpanel", Name: title, Description: nvdalocale.T(loc, "", p.description)})
	if p.description == "" {
		ctx[len(ctx)-1].Description = ""
	}
	c := d.ctls[d.focus]
	if c.group != "" {
		ctx = append(ctx, preset.ContextItem{Role: "group", Name: nvdalocale.T(loc, "", c.group)})
	}
	label := nvdalocale.T(loc, "", c.label)
	name, _ := stripAccel(label)
	fe := &preset.FocusedElement{Name: str(name), NodeID: 600 + d.focus, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	v := d.vals[d.focus]
	switch c.kind {
	case ctlCheck:
		fe.Role, fe.Checked = str("checkbox"), str(strconv.FormatBool(v == 1))
	case ctlCombo:
		collapsed := false
		fe.Role, fe.Value, fe.Expanded = str("combobox"), str(choiceLabel(loc, c.choices[v])), &collapsed
	case ctlSpin:
		text := strconv.Itoa(v)
		if d.spinText != nil {
			text = string(d.spinText)
		}
		fe.Role, fe.Value = str("spinbutton"), str(text)
	}
	return fe
}

// saySettingsControl says d's focused control, as NVDA speaks a focus change
// (or what changed in it) since the control it spoke last.
func saySettingsControl(a *announcer, d *settingsPanel) {
	cur := settingsControlElement(localeOf(a), d)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, d.last)...)
	d.last = cur
}

// commitSpin ends typing in the focused spin control: its number is what was
// typed, kept in its range (as the control does when focus leaves it).
func commitSpin(d *settingsPanel) {
	if d.spinText == nil || d.focus < 0 {
		d.spinText = nil
		return
	}
	c := d.ctls[d.focus]
	if n, err := strconv.Atoi(string(d.spinText)); err == nil {
		d.vals[d.focus] = max(c.min, min(n, c.max))
	}
	d.spinText = nil
}

// settingsPanelName is the panel's name for the agent ("Document Formatting").
func settingsPanelName(d *settingsPanel) string {
	return "NVDA's " + settingsPanels[d.kind].title + " settings"
}

// settingsPanelKeyPressed handles key k while the dialog is open, and returns what
// to report back.
func settingsPanelKeyPressed(a *announcer, buf *vbuf, k key) string {
	d := a.nvda.settingsPanel
	name := settingsPanelName(d)
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda:
		return closeSettingsPanel(a, buf, d, false)
	case k.nvda || k.meta:
		return name + " dialog is open: that command isn't simulated there, and the key didn't reach the page."
	case k.alt && !k.ctrl && singleChar(k):
		r, _ := utf8.DecodeRuneInString(strings.ToLower(k.base))
		// Controls sharing the key: each press goes to the next one after
		// the focused control, wrapping; a lone check box is also toggled.
		var hits []int
		for _, i := range panelTabOrder(d) {
			if i < 0 {
				continue
			}
			if _, acc := stripAccel(nvdalocale.T(localeOf(a), "", d.ctls[i].label)); acc == r {
				hits = append(hits, i)
			}
		}
		if len(hits) > 0 {
			commitSpin(d)
			i := hits[0]
			for _, h := range hits {
				if h > d.focus {
					i = h
					break
				}
			}
			d.focus = i
			if len(hits) == 1 && d.ctls[i].kind == ctlCheck {
				d.vals[i] = 1 - d.vals[i]
				saySettingsControl(a, d)
				return name + ": toggled that check box (not saved until OK)."
			}
			saySettingsControl(a, d)
			return name + ": focus moved to that control."
		}
		return name + ": no control has that access key."
	case k.base == "Tab" && !k.ctrl && !k.alt:
		commitSpin(d)
		order := panelTabOrder(d)
		i := 0
		for j, c := range order {
			if c == d.focus {
				i = j
			}
		}
		if k.shift {
			i = (i - 1 + len(order)) % len(order)
		} else {
			i = (i + 1) % len(order)
		}
		d.focus = order[i]
		saySettingsControl(a, d)
		return name + ": focus moved to the next control."
	case k.base == "Enter" && !k.ctrl && !k.alt:
		commitSpin(d)
		return closeSettingsPanel(a, buf, d, d.focus != panelCancel)
	case k.base == "Space" && k.plain() && d.focus < 0:
		return closeSettingsPanel(a, buf, d, d.focus == panelOK)
	}
	if d.focus < 0 {
		return name + ": that key does nothing on the button, and it didn't reach the page."
	}
	c := d.ctls[d.focus]
	switch c.kind {
	case ctlCheck:
		if k.base == "Space" && k.plain() {
			d.vals[d.focus] = 1 - d.vals[d.focus]
			saySettingsControl(a, d)
			return name + ": toggled the check box (not saved until OK)."
		}
	case ctlCombo:
		step := map[string]int{"ArrowDown": 1, "ArrowRight": 1, "ArrowUp": -1, "ArrowLeft": -1}
		if s, ok := step[k.base]; ok && k.plain() {
			v := d.vals[d.focus] + s
			if v < 0 || v >= len(c.choices) {
				return name + ": no more options that way in the combo box."
			}
			d.vals[d.focus] = v
		} else if (k.base == "Home" || k.base == "End") && k.plain() {
			d.vals[d.focus] = 0
			if k.base == "End" {
				d.vals[d.focus] = len(c.choices) - 1
			}
		} else {
			break
		}
		saySettingsControl(a, d)
		return name + ": chose another option in the combo box (not saved until OK)."
	case ctlSpin:
		return spinKey(a, d, c, k, name)
	}
	return name + ": that key does nothing here, and it didn't reach the page."
}

// spinKey handles k in spin control c: the arrows step its number, a digit
// types one (replacing the number, selected, at first), Backspace deletes.
func spinKey(a *announcer, d *settingsPanel, c panelCtl, k key, name string) string {
	switch {
	case (k.base == "ArrowUp" || k.base == "ArrowDown") && k.plain():
		commitSpin(d)
		v := d.vals[d.focus] + 1
		if k.base == "ArrowDown" {
			v = d.vals[d.focus] - 1
		}
		if v < c.min || v > c.max {
			return name + ": the spin control is at its limit."
		}
		d.vals[d.focus] = v
		saySettingsControl(a, d)
		return name + ": changed the number (not saved until OK)."
	case k.base == "Backspace" && k.plain():
		if d.spinText == nil {
			// The number is selected: Backspace deletes it all.
			sayNVDA(a, strconv.Itoa(d.vals[d.focus]))
			d.spinText = []rune{}
		} else if len(d.spinText) > 0 {
			r := d.spinText[len(d.spinText)-1]
			d.spinText = d.spinText[:len(d.spinText)-1]
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		} else {
			return name + ": the spin control is empty."
		}
		d.last = settingsControlElement(localeOf(a), d)
		return name + ": deleted from the spin control."
	case k.plain() && len(k.base) == 1 && k.base[0] >= '0' && k.base[0] <= '9':
		if d.spinText == nil {
			d.spinText = []rune{}
		}
		d.spinText = append(d.spinText, rune(k.base[0]))
		if preset.NVDATypedCharactersOf(a.nvda.settings) != preset.NVDAEchoOff {
			sayNVDA(a, spellChar(a, []rune{rune(k.base[0])}, 0)...)
		}
		d.last = settingsControlElement(localeOf(a), d)
		return name + ": typed into the spin control (kept in its range as focus leaves it)."
	}
	return name + ": that key does nothing in the spin control."
}

// savedSettings are s with d's values saved (onSave): each control whose
// value differs from what s gives it writes its setting.
func savedSettings(s preset.NVDASettings, d *settingsPanel) preset.NVDASettings {
	for i, c := range d.ctls {
		if c.get(s) != d.vals[i] {
			c.set(&s, d.vals[i])
		}
	}
	return s
}

// closeSettingsPanel closes d: with ok (OK, onOk) the panel's values are
// saved to NVDA's settings (onSave), else (Cancel) dropped. NVDA speaks the
// document's focus again either way.
func closeSettingsPanel(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	st := a.nvda
	st.settingsPanel = nil
	name := settingsPanelName(d)
	if ok {
		st.settings = savedSettings(st.settings, d)
	}
	returnToDocument(a, buf)
	if ok {
		return "NVDA saved " + name + " (OK) and closed its settings dialog, back in the document."
	}
	return "NVDA closed its settings dialog without saving " + name + " (Cancel), back in the document."
}
