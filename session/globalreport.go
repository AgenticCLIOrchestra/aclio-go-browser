package session

import (
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// globalCommands' scripts NVDA ships without a key that report something or
// open a settings panel (preset.NVDAGlobalScripts), bound with
// NVDASettings.Gestures (globalgestures.go), as globalCommands.py has them:
//
//   - reportCaretLocation (NVDA+Numpad Delete's script) and
//     reportReviewCursorLocation (NVDA+Shift+Numpad Delete's): see
//     globalinfo.go. reportCurrentNavigatorObjectLocation and
//     reportFocusObjectLocation: the object's locationText, its edges as
//     parts of the screen, or "No location information".
//   - readLineStartToCaret and readCaretToLineEnd (NVDA 2027.2): the line
//     at the caret cut there, from its start up to the caret or from the
//     caret to its end (report.go's reportLinePart); review_readFromLineStart
//     and review_readToLineEnd: the review cursor's line cut at it
//     (review.go). Pressed twice the cut is spelled, three times with
//     character descriptions.
//   - review_currentSymbol: the symbol replacement of the character at the
//     review cursor (processSpeechSymbol, in the character's language, else
//     the synthesizer's), or "No symbol replacement"; pressed twice, a
//     browseable message "Character: {character}\nReplacement:
//     {replacement}" titled "Expanded symbol ({lang})".
//   - reportFormattingAtReview / showFormattingAtReview / reportFormatting
//     (NVDA+Shift+F's), reportFormattingAtCaret / showFormattingAtCaret: the
//     formatting spoken, or shown in a browseable message (report.go).
//   - reportLinkDestinationInWindow: NVDA+K's script with forceBrowseable,
//     the destination always in a browseable message ("Not a link." and
//     "Link has no apparent destination" still spoken).
//   - mouseScrollUp / Down / Left / Right: the mouse wheel turned one notch
//     where the pointer is, NVDA saying nothing (see mouseWheel).
//   - activateBrailleSettingsDialog, activatePrivacyAndSecuritySettings,
//     activateReviewCursorDialog,
//     activateInputCompositionDialog, activateDocumentNavigationDialog,
//     activateMathSettings, activateWindowsOCRSettings,
//     activateAdvancedSettings: NVDA's settings dialog on that panel
//     (settingspanel.go); the Braille and Input Composition panels have
//     no simulated controls, so focus starts on the categories list, as
//     NVDA+Control+W's Magnifier panel.
//   - activateDefaultDictionaryDialog, activateVoiceDictionaryDialog,
//     activateTemporaryDictionaryDialog: NVDA's speech dictionary dialog
//     for that dictionary (speechdictdialog.go), blocked while a modal
//     message box waits (blockAction.when(MODAL_DIALOG_OPEN)).
//   - activateSpeechSymbolsDialog: NVDA's Punctuation/symbol pronunciation
//     dialog (symbolsdialog.go), blocked the same way.
//   - activateInputGesturesDialog: NVDA's Input Gestures dialog
//     (gesturesdialog.go), blocked the same way.
//   - reportActiveConfigurationProfile: the profile being edited, the one
//     on top of config.conf's stack (profiles[-1]): "{profileName}
//     configuration profile active", or "normal configuration profile
//     active" (see profiles.go).
//   - toggleConfigProfileTriggers: "Configuration profile triggers disabled"
//     (disableProfileTriggers, the triggered profiles taken off) or
//     "Configuration profile triggers enabled" (Chrome's trigger entered
//     anew); see profiles.go.
//   - reportScreenCurtainState: "Temporary Screen curtain, enabled until
//     next restart", "Screen curtain enabled" or "Screen curtain disabled"
//     (see screencurtain.go).
//   - reportCaretLanguage: the language of the character at the caret
//     (_getTIAtCaret's formatChange language, as Chromium gives it, see
//     doclang.go), described by languageHandler.getLanguageDescription
//     (languageName), "{languageDescription} (not supported)" when the
//     synthesizer has no voice for it (languageIsSupported, whatever
//     reportNotSupportedLanguage is), "Unknown language" for none (always
//     supported); pressed twice, a browseable message titled "Language at
//     caret position". Its strings have pgettext's "reportLanguage" context.

// runGlobalReport runs script, one of preset.NVDAGlobalScripts that change
// no setting, in mode, repeats being the presses of the same key just
// before, and returns the result for the agent.
func runGlobalReport(a *announcer, st *nvdaState, script string, mode action.NVDAMode, repeats int) (string, error) {
	const reported = "NVDA reported this; nothing changed, and the key didn't reach the page."
	if script == "reportActiveConfigurationProfile" {
		// config.conf.profiles[-1].name: the profile being edited.
		if name := editedProfileName(st); name != "" {
			sayNVDA(a, nvdalocale.TNamed(localeOf(a), "", "{profileName} configuration profile active", map[string]string{"profileName": name}))
		} else {
			sayNVDA(a, tr(a, "normal configuration profile active"))
		}
		return reported, nil
	}
	if script == "toggleConfigProfileTriggers" {
		return toggleProfileTriggers(a, st), nil
	}
	if script == "reportScreenCurtainState" {
		reportScreenCurtainState(a) // see screencurtain.go
		return reported, nil
	}
	if a.cdp == nil {
		return "NVDA ran " + script + ", the script NVDASettings.Gestures binds this key to, but there is no page for it: NVDA said nothing, and the key didn't reach the page.", nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	// The caret is browse mode's in a browse mode document, as the report
	// commands take it (_getTIAtCaret: the tree interceptor unless it
	// passes keys through).
	browse := mode == action.NVDAModeBrowse || mode == action.NVDAModeReview && st.before == action.NVDAModeBrowse
	var err error
	switch script {
	case "reportCaretLocation":
		err = sayCaretLocation(a, browse)
	case "reportReviewCursorLocation":
		err = sayReviewLocation(a, st)
	case "reportCurrentNavigatorObjectLocation":
		err = sayNavigatorLocation(a, st)
	case "reportFocusObjectLocation":
		err = sayFocusLocation(a)
	case "readLineStartToCaret", "readCaretToLineEnd":
		err = reportLinePart(a, browse, script == "readCaretToLineEnd", repeats)
	case "review_readFromLineStart":
		return reviewKey(a, st, reviewLineStart, repeats)
	case "review_readToLineEnd":
		return reviewKey(a, st, reviewLineEnd, repeats)
	case "review_currentSymbol":
		return reviewKey(a, st, reviewSymbol, repeats)
	case "reportFormattingAtReview":
		return reviewKey(a, st, reviewFormatting, 0)
	case "showFormattingAtReview":
		return reviewRun(a, st, reviewFormatting, 1)
	case "reportFormatting":
		return reviewKey(a, st, reviewFormatting, repeats)
	case "reportFormattingAtCaret", "showFormattingAtCaret":
		show := 0
		if script == "showFormattingAtCaret" {
			show = 1
		}
		shown, err := reportFormattingAtCaret(a, browse, show)
		if err != nil {
			return "", err
		}
		return formattingResult(shown, show), nil
	case "reportLinkDestinationInWindow":
		shown, err := reportLinkDestination(a, browse, 1) // forceBrowseable
		if err != nil {
			return "", err
		}
		if shown {
			return browseableResult("the link's destination"), nil
		}
	case "mouseScrollUp", "mouseScrollDown", "mouseScrollLeft", "mouseScrollRight":
		return mouseWheel(a, st, script)
	case "activateBrailleSettingsDialog":
		openSettingsPanel(a, panelBraille)
		return settingsPanelOpened(panelBraille), nil
	case "activatePrivacyAndSecuritySettings":
		openSettingsPanel(a, panelPrivacy)
		return settingsPanelOpened(panelPrivacy), nil
	case "activateInputCompositionDialog":
		openSettingsPanel(a, panelInputComposition)
		return settingsPanelOpened(panelInputComposition), nil
	case "activateReviewCursorDialog":
		openSettingsPanel(a, panelReviewCursor)
		return settingsPanelOpened(panelReviewCursor), nil
	case "activateDocumentNavigationDialog":
		openSettingsPanel(a, panelDocumentNavigation)
		return settingsPanelOpened(panelDocumentNavigation), nil
	case "activateMathSettings":
		openSettingsPanel(a, panelMath)
		return settingsPanelOpened(panelMath), nil
	case "activateWindowsOCRSettings":
		openSettingsPanel(a, panelWindowsOCR)
		return settingsPanelOpened(panelWindowsOCR), nil
	case "activateAdvancedSettings":
		openSettingsPanel(a, panelAdvanced)
		return settingsPanelOpened(panelAdvanced), nil
	case "activateDefaultDictionaryDialog", "activateVoiceDictionaryDialog", "activateTemporaryDictionaryDialog":
		if modalBoxOpen(st) {
			// blockAction.when(MODAL_DIALOG_OPEN).
			sayNVDA(a, tr(a, modalBlocked))
			return "NVDA did nothing: one of its message boxes waits for an answer first. The key didn't reach the page.", nil
		}
		buf, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		return dictCommand(a, buf, dictScripts[script]), nil
	case "activateSpeechSymbolsDialog":
		if modalBoxOpen(st) {
			// blockAction.when(MODAL_DIALOG_OPEN).
			sayNVDA(a, tr(a, modalBlocked))
			return "NVDA did nothing: one of its message boxes waits for an answer first. The key didn't reach the page.", nil
		}
		buf, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		return symbolsCommand(a, buf), nil
	case "activateInputGesturesDialog":
		if modalBoxOpen(st) {
			// blockAction.when(MODAL_DIALOG_OPEN).
			sayNVDA(a, tr(a, modalBlocked))
			return "NVDA did nothing: one of its message boxes waits for an answer first. The key didn't reach the page.", nil
		}
		buf, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		return gesturesCommand(a, buf), nil
	case "reportCaretLanguage":
		shown, err := reportCaretLanguage(a, browse, repeats)
		if err != nil {
			return "", err
		}
		if shown {
			return browseableResult("the language at the caret"), nil
		}
		if repeats > 1 {
			return "NVDA did nothing more; the key didn't reach the page.", nil
		}
	default:
		return "NVDA has no script " + script + "; nothing happened.", nil
	}
	if err != nil {
		return "", err
	}
	return reported, nil
}

// sayObjectLocation says the location of the object whose element has
// object id (NVDAObject's locationText: its edges as parts of the screen),
// or "No location information".
func sayObjectLocation(a *announcer, id string) error {
	var r screenRect
	if err := callOn(a, id, objectRectJS, &r); err != nil {
		return err
	}
	if !r.OK {
		sayNVDA(a, tr(a, "No location information"))
		return nil
	}
	sayNVDA(a, objectEdges(localeOf(a), r))
	return nil
}

// sayNavigatorLocation says where the navigator object is
// (reportCurrentNavigatorObjectLocation).
func sayNavigatorLocation(a *announcer, st *nvdaState) error {
	full, err := vbufFor(a)
	if err != nil {
		return err
	}
	n := -1
	if len(full.nodes) > 0 {
		n = navNode(a, st, full)
	}
	for n >= 0 && full.nodes[n].ax.BackendNodeID == 0 {
		n = full.nodes[n].parent
	}
	if n < 0 {
		sayNVDA(a, tr(a, "No location information"))
		return nil
	}
	id, err := resolveBackend(a.cdp, full.nodes[n].ax.BackendNodeID, reportGroup)
	if err != nil {
		return err
	}
	return sayObjectLocation(a, id)
}

// sayFocusLocation says where the focus object is
// (reportFocusObjectLocation): the focused element, or with nothing
// focused, the document.
func sayFocusLocation(a *announcer) error {
	if a.last == nil {
		var r screenRect
		if err := evalValue(a, `(`+objectRectJS+`).call(document)`, &r); err != nil {
			return err
		}
		if !r.OK {
			sayNVDA(a, tr(a, "No location information"))
			return nil
		}
		sayNVDA(a, objectEdges(localeOf(a), r))
		return nil
	}
	id, err := focusObject(a)
	if err != nil {
		return err
	}
	return sayObjectLocation(a, id)
}

// reviewCurrentSymbol says the symbol replacement of the character at off
// of line l of buf, the review cursor's text (review_currentSymbol), or
// shows it with the character in a browseable message when pressed again;
// it reports whether it did.
func reviewCurrentSymbol(a *announcer, buf *vbuf, l, off, repeats int) (shown bool) {
	char, code := "", ""
	if l >= 0 && l < len(buf.lines) {
		if text := []rune(lineText(buf.lines[l])); off >= 0 && off < len(text) {
			char = string(text[off])
			if s, ok := segAt(buf, l, off); ok {
				code = buf.nodes[s.node].lang
			}
		}
	}
	return symbolReplacement(a, char, code, repeats)
}

// symbolReplacement says char's symbol replacement in language code (""
// for the synthesizer's), or shows it in a browseable message when pressed
// again (repeats); it reports whether it did.
func symbolReplacement(a *announcer, char, code string, repeats int) (shown bool) {
	if code == "" {
		code = synthLanguageOf(a.nvda) // speech.getCurrentLanguage(): the synthesizer's
	}
	// processSpeechSymbol: the language's symbols, else its root's, else
	// English's.
	symLoc := localeFor(a, code)
	if symLoc == nil && langRoot(code) == langRoot(nvdalocale.Code(localeOf(a))) {
		symLoc = localeOf(a)
	}
	replacement := spellName(symLoc, settingsOf(a), char)
	loc := localeOf(a)
	if replacement == char {
		sayNVDA(a, tr(a, "No symbol replacement"))
		return false
	}
	if repeats == 0 {
		sayNVDA(a, replacement)
		return false
	}
	openBrowseable(a,
		nvdalocale.TNamed(loc, "", "Expanded symbol ({lang})", map[string]string{"lang": languageName(loc, code)}),
		nvdalocale.TNamed(loc, "", "Character: {character}\nReplacement: {replacement}",
			map[string]string{"character": char, "replacement": replacement}))
	return true
}

// caretLangJS is the language of the text at this node as Chromium gives
// it NVDA (fieldLangJS): in a contenteditable, of the element at its
// selection's focus; with its document's URL and the browser's accept
// language, for docLanguage.
const caretLangJS = `function () {
  let el = this.nodeType === 1 ? this : this.parentElement;
  if (el && el.isContentEditable) {
    const sel = el.ownerDocument.getSelection();
    const n = sel && sel.focusNode;
    if (n && el.contains(n)) el = n.nodeType === 1 ? n : n.parentElement;
  }
  return { lang: el ? (` + fieldLangJS + `)(el) : ` + docLangJS + `,
    docURL: location.href, accept: (navigator.languages && navigator.languages[0]) || '' };
}`

// caretLanguage is the language (NVDA's code, "de_CH") of the character at
// the caret: in browse mode, of the browse mode cursor's text; otherwise of
// the focused element's text at its caret. "" for none.
func caretLanguage(a *announcer, browse bool) (string, error) {
	if browse {
		buf, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		if len(buf.lines) > 0 {
			l := min(max(a.nvda.line, 0), len(buf.lines)-1)
			if s, ok := segAt(buf, l, a.nvda.offset); ok {
				return buf.nodes[s.node].lang, nil
			}
		}
	}
	var r struct {
		Lang   string `json:"lang"`
		DocURL string `json:"docURL"`
		Accept string `json:"accept"`
	}
	if err := callOnFocus(a, caretLangJS, &r); err != nil {
		return "", err
	}
	header := ""
	if r.Lang == "" && r.DocURL != "" {
		header = contentLangsOf(a)(r.DocURL)
	}
	return docLanguage(r.Lang, header, r.Accept), nil
}

// reportCaretLanguage says the language of the text at the caret
// (reportCaretLanguage), or shows it in a browseable message when pressed
// again, and reports whether it did.
func reportCaretLanguage(a *announcer, browse bool, repeats int) (shown bool, err error) {
	code, err := caretLanguage(a, browse)
	if err != nil {
		return false, err
	}
	loc := localeOf(a)
	var msg string
	if code == "" {
		// languageIsSupported(None) is true: no "(not supported)".
		msg = nvdalocale.T(loc, "reportLanguage", "Unknown language")
	} else {
		msg = languageName(loc, code)
		if !synthSupports(a.nvda, code) {
			msg = nvdalocale.TNamed(loc, "reportLanguage", "{languageDescription} (not supported)",
				map[string]string{"languageDescription": msg})
		}
	}
	switch repeats {
	case 0:
		sayNVDA(a, msg)
	case 1:
		openBrowseable(a, nvdalocale.T(loc, "reportLanguage", "Language at caret position"), msg)
		return true, nil
	}
	return false, nil
}
