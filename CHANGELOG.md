# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.405.1] - 2026-12-23

### Fixed
- VoiceOver calls Chrome's web area "web content" in every utterance, not "HTML content": a page load ("Doc", "web content"), a tab entered, focus coming back from Chrome's UI (address bar, find bar), VO+Fn+F3, the hints' location sentence ("You are currently on a link, inside of web content."), "out of web content" and the webpage summary, as for focus falling back to the page before. Real VoiceOver with Chrome said "Case 47 — Screen reader comparison lab web content" for that same root web area (macOS 26.7.3 and 27.2.1), whose AXRoleDescription is Chromium's "HTML content" (`IDS_AX_ROLE_WEB_AREA`) whatever the utterance, so VoiceOver says its own word for AXWebArea; AppleVis's macOS Sierra article ("Now, it's just 'out of web content'") and the Safari transcripts cited in `preset/hints.go` agree. Medium-high confidence. `preset.VoiceOverWebArea` is now "web content", and `preset.VoiceOverWebAreaFocus` is kept as an alias of it. German keeps "HTML-Inhalte" (low confidence: VoiceOver's own German word isn't published), now as focus falls back to the page too, where it said the English "web content". NVDA is unchanged
- Tests: every VoiceOver expectation of "HTML content" now expects "web content" (`TestAnnounceLanguages`, `TestVoiceOverHintLocation`, `TestVoiceOverWindowHint`, the browser tests of page loads, tab switches, hints, Chrome's UI and window). README and the agent's guide (`agent/SCREEN_READER.md`) are updated

## [0.405.0] - 2026-12-23

### Added
- NVDA touch interaction, an opt-in touch screen: `NVDASettings.TouchScreen` (off, not a profile setting) gives the simulated NVDA a touch screen (`touchHandler.touchSupported()`), and the new `nvdaTouch` action (`action.TypeNVDATouch`, `{"gesture": …, "point": …}`, gestures in `action.NVDATouchGestures()`) makes one of NVDA's touch gestures, for a preset whose NVDA has one (`preset.Validate` refuses it otherwise). Taken from NVDA's `touchHandler.py`, `globalCommands.py`, `browseMode.py` and `NVDAObjects`' touch bindings: NVDA starts in object mode, `threeFingerTap` (`changeMode`) cycles text mode, object mode and, while in browse mode, browse mode, saying "text mode" / "object mode" / "browse mode"; entering browse mode switches to browse mode and leaving it falls back to object mode (`post_browseModeStateChange`). Object mode flicks are NVDA's object navigation keys (flick up / down NVDA+Numpad8 / Numpad2, two-finger flick right / left NVDA+Numpad6 / Numpad4, flick right / left NVDA+Numpad3 / Numpad9, two-finger flick up / down the review modes), text mode flicks the review cursor's (line, character, word, `hoverUp` the current word, three-finger flick down say all), browse mode flick down / up select a touch navigation element type ("default", "headings", "tables", "links", "form fields", "lists", per document) and flick right / left move to the next / previous one through its quick navigation script. `tap` / `hoverDown` explore (the object under the point becomes the navigator object and is read), `hover` reads a changed object, `doubleTap` is NVDA+NumpadEnter, `tapAndHold` a right click at the review position, `twoFingerDoubleTap` the NVDA menu (NVDA's binding, `showGui`). Input help says the gesture's name ("3 finger tap") and description; hovers neither cancel speech nor show in input help; sleep mode drops every gesture. VoiceOver is unchanged: its feed gets nothing for a gesture, only what it did on the page
- NVDA+Control+Alt+T with a touch screen toggles `NVDASettings.TouchEnabled` (NVDA's `touch.enabled`, on by default, so the first press says "Touch interaction disabled", the next "Touch interaction enabled"); without one it still says "Touch interaction not supported"
- `NVDASettings.TouchNavigationElements` (NVDA's `touch.touchNavigationElements`, nil for its default; `preset.NVDATouchNavigationElements()` lists the 46 types) and the Browse Mode panel's Touch navigation elements list, now holding NVDA's items ("headings", "headings level 1", …, "references") and enabled when `TouchScreen` is on
- The agent's prompt explains `nvdaTouch` to a preset allowing it, and the agent guide (`agent/SCREEN_READER.md`) describes NVDA's gestures and that VoiceOver hears none of them. Not simulated: the Touch Interaction settings panel, touch typing and the touch keyboard
- Tests: new `TestNVDATouchSupportKey`, `TestNVDATouchGestureNames`, `TestSettingsPanelTouchNavigationElements`, `TestNVDATouchGestures`, `TestNVDATouchNavigationElements`, `TestNVDATouchActionPreset` and `TestE2ENVDATouchModes` (mode cycle, browse flick to a heading, object flicks, double tap on a button); `TestNVDADefaultsConfigSpec` covers the new settings. README is updated

## [0.404.0] - 2026-12-23

### Added
- VoiceOver speaks German: `Preset.Language` `"de"` (`preset.LanguageDe`; `preset.Languages()` and `ResolveLanguage`'s error list it) words VoiceOver as on a Mac set to German, with the role descriptions Chrome hands it in German. Chromium's `accessibilityRoleDescription` (`ax_platform_node_cocoa.mm`) returns its `IDS_AX_ROLE_*` strings (`GetLocalizedStringForRoleDescription`) and `IDS_AX_ROLE_WEB_AREA`; their German, from Chromium's `ui/strings/translations/ax_strings_de.xtb` (BSD-licensed), is a Go table in `preset/voiceover_de.go`, each word with its message id: "Kästchen", "Link", "Button", "E-Mail", "Telefonnummer", "Feld für den Suchtext", "Datumsauswahl", "Ein-/Aus-Button", "Navigation", "Banner", "HTML-Inhalte" for the page (new `preset.VoiceOverWebAreaIn`, used for the page as it loads, at the window level and in "out of …"), the DPUB and Graphics roles, and Chromium's English leftovers as they are ("main", "article", "math", "marquee"). Each language has its own words in `wording` (roles, Chromium's internal roles, input types, date and time pickers, the toggle button, the rotor's pop-up button, the web area, the "status" and "audio" heard words). A heading with a level is "Überschrift 2", Chromium's `IDS_AX_ROLE_HEADING_WITH_LEVEL`, low confidence: on the Mac Chromium hands VoiceOver `IDS_AX_ROLE_HEADING` ("Kopfzeile" in German, said for a heading with no level) and VoiceOver words the level itself. The words AppKit and VoiceOver supply ("outline row", "edit text", "color well", "level indicator", "tab group", the states, counts, "checkmark", the session's `voWords`) and the hints (whole English sentences, their role words English too) stay English, low confidence: Apple doesn't publish their German, and its German VoiceOver guide prints none of them. VoiceOver's own voice follows the language, so with `"de"` English text is marked "(voice: English)" and "(voice: German)" marks the switch back. NVDA is unchanged: its feed is byte-identical whatever `Preset.Language` is
- The agent's prompt says which language VoiceOver speaks: a German VoiceOver gets a note on which of its words are German, and the NVDA locale note and the Detect Languages off note name VoiceOver's language ("German" rather than "English")
- With German, Chrome's unlabeled-image prompt ("Wenn du fehlende Bildbeschreibungen abrufen möchtest, öffne das Kontextmenü.") and role word ("Bild ohne Label") are German too (`preset.VoiceOverImageNameIn`), and the toggle button's "Ein-/Aus-Button" goes through the punctuation level like all speech, so it is "Ein- slash Aus-Button" (the symbol names are English; `TestE2EVoiceOverGermanToggleAndUnlabeledImage`).
- Tests: `TestAnnounceLanguages` has a German case (a heading "Überschrift 2", an email field "E-Mail", the web area "HTML-Inhalte", NVDA's feed the same whatever the language), `TestResolveLanguage` accepts "de", `TestAnnounceRoles` checks the German run words; new `TestE2EVoiceOverRoleDescriptionsGerman` and `TestVoiceOverLanguageInPrompt`. README is updated

## [0.403.5] - 2026-12-23

### Fixed
- VoiceOver's cursor walking through a table with VO+Right / VO+Left no longer stops on the table's `<caption>` or on its rows, as real VoiceOver with Chrome doesn't (recorded on macOS 27.2.1 and 26.7.3): from the table, "Revenue by quarter table 3 columns, 3 rows", VO+Right goes straight to its first cell. Chromium names the table from its caption (`NameFrom::kCaption`), so the caption it is named from is no stop (`voTableCaption`); a row of a table or grid that takes no focus is passed through (`voPassedRow`). A focusable row and a tree grid's row stay stops
- The VoiceOver cursor reaching a table cell, header cells included, says what changed since the cell before, in real VoiceOver's order: "row R of N" and the row's header text when the row changed (not entering the table), the column's header text when the column changed (not for a column header itself, which Chromium gives no `AXColumnHeaderUIElements`), the cell's text, then "column C of M" when the column changed. So VO+Right through the issue's case 24 says "Region column 1 of 3", "Q1 column 2 of 3", "Q2 column 3 of 3", "row 2 of 3 Region Europe column 1 of 3", "Q1 1,000 column 2 of 3", and VO+Down "row 3 of 3 America 2,000", where it said "Region column header", "1,000 Q1 row 2 of 3, column 2 of 3". A header cell says no "column header" / "row header": Chromium gives VoiceOver every header cell as a cell (`AXCell`). "Speak column and row numbers" off leaves the numbers out, as before. Not measured, so inferred: the row header before the column header when both change, a captionless table, `aria-rowcount` / `aria-colcount`, and the hint after a header cell (unchanged). Focus speech in a table, VO+Shift+T and NVDA are unchanged
- A caption with a link or control in it keeps that as a stop (`TestE2EVoiceOverCursorCaptionLink`)
- Tests: new `TestAnnounceVoiceOverCursorCell` and `TestE2EVoiceOverCursorCaptionedTable` (the issue's case 24); `TestAnnounceVoiceOverGridFocusedCell`, `TestE2EVoiceOverGridCells`, `TestE2EVoiceOverCursorWalksThroughTable`, `TestE2EVoiceOverGroupTableItems`, `TestE2EVoiceOverCursorFocusableGrid`, `TestE2EVoiceOverCursorTable`, `TestE2EVoiceOverGroupTableItemsPerTable`, `TestE2EVoiceOverSortButton` and `TestE2EVoiceOverRowColumnNumbersOff` expect the new speech. README and the agent's guide (`agent/SCREEN_READER.md`) are updated

## [0.403.4] - 2026-12-23

### Fixed
- VoiceOver says a focused menu (or menu bar) with an `aria-activedescendant` after its active descendant, as a container entered, as real VoiceOver with Chrome does (recorded on macOS 26.7.3 and 27.2.1): focus landing on `role="menu"` "Options" in a dialog, pointing at its first item, says "Column chart dialog Summarize menu item 1 of 5 menu Options 5 items", not "Column chart dialog Options menu Summarize menu item 1 of 5". Chromium on macOS posts its focus change for the active descendant (`BrowserAccessibilityManagerMac::FireGeneratedEvent` keeps the element only for a tree and an editable combo box), so VoiceOver's focus is the item (`voDescendantFocus` in `preset/announce.go`). The menu says its items' count when the item, its child, has an explicit `aria-setsize`, which Chromium lists to VoiceOver (`AXARIASetSize`) only then (new `preset.ActiveDescendant.AriaSetSize` and `preset.ContextItem.MenuItems`, not in the JSON); with none, no count ("Rename menu item 1 of 3 menu Actions"). A missing or ignored active descendant leaves the menu the focus. Not measured, so left as they were: another role with an active descendant (a list box), a grid, a tree, a native `<select>`'s dropdown. The dialog's count ("with 1 item", which real VoiceOver doesn't say here) is unchanged, and NVDA is unchanged
- Tests: new `TestAnnounceVoiceOverFocusedMenuActiveDescendant`, `TestAriaSetSizeListed` and `TestE2EVoiceOverFocusedMenuActiveDescendant` (the issue's case 50); `TestAnnounceRoles` and `TestAnnounceCustomOrder` expect the new speech. README is updated

## [0.403.3] - 2026-12-23

### Fixed
- VoiceOver no longer says "collapsed" / "expanded" for a toggle button (a button with `aria-pressed`) on focus or on the VoiceOver cursor, as real VoiceOver with Chrome doesn't (recorded on macOS 26.7.3 and 27.2.1): Tab onto `<button aria-pressed="false" aria-haspopup="dialog" aria-expanded="false">` in a group says "Static period toggle button Custom period type group", not "Static period collapsed toggle button …". Chromium exposes a toggle button to macOS as a check box (`kToggleButton` → `NSAccessibilityCheckBoxRole`, `ax_platform_node_cocoa.mm`), which VoiceOver reads with its value word ("selected" when pressed) and role only (`voUnsaidExpanded` in `preset/announce.go`). A plain button with `aria-expanded` keeps "collapsed" / "expanded". Not measured, so left as they were or inferred: a pressed toggle button with `aria-expanded="true"` and one without `aria-haspopup` (inferred the same), and `aria-expanded` changing on a focused toggle button (still read with its new state word). NVDA is unchanged
- Tests: new `TestAnnounceVoiceOverToggleButtonExpanded` and `TestE2EVoiceOverToggleButtonExpanded` (the issue's case 41). README is updated

## [0.403.2] - 2026-12-23

### Fixed
- VoiceOver no longer says a heading or a list box focus enters, as real VoiceOver with Chrome doesn't (recorded on macOS 26.7.3 and 27.2.1): Tab onto a `role="button"` in a `role="heading"` says "Rename document Audit walkthrough document button", not "… heading … button", and Tab into a list box says "1-3M selected 1 of 4", not "Legend: Customer age list box 1-3M …" (`voUnsaidOnEntry`). The list box of a popup Chrome draws (a `<datalist>`'s suggestions, a time picker's columns) keeps its "list box", "3 items" (`voPopupList`). Not measured: a heading around a link or form field, a single-select list box
- VoiceOver says only the innermost of the groups focus enters: a button in an `<svg role="group">` inside a `role="group"` "Combo chart" no longer adds "Combo chart group" (`voInnermostGroup`)
- VoiceOver says a group in a list box or menu after the item as its name, "group" and its place among the parent's children, options or menu items and groups alike ("This year to date (YTD) YEAR group 2 of 3", "Increase in 2022 menu item EXPLAIN group 2 of 2"), where it said "YEAR dimmed" before the option, or the menu then the group with no place. The option or menu item in such a group says no position of its own ("This year", not "This year 2 of 3"), the menu around the group isn't said, and an option or menu item directly in a list box or menu holding groups counts among its items and groups ("All time selected 1 of 3", not "1 of 1"): Chromium gives VoiceOver no position without `aria-posinset`/`aria-setsize`, so VoiceOver counts its parent's children itself. The session measures the group's place from the DOM (`addPos` in `focusedElementJS`; new `preset.ContextItem.VoiceOverPosInSet`/`VoiceOverSetSize`, not in the JSON). Not measured: groups nested deeper in a list box or menu, separators in a grouped menu, an active descendant's groups (still not said; it keeps its count among its same-role siblings). The VoiceOver cursor's "dimmed" for a labelled `<optgroup>`, and NVDA, are unchanged
- Tests: new `TestAnnounceVoiceOverContainersOnEntry` and `TestE2EVoiceOverContainersOnEntry` (the issue's cases 37, 43, 51, 52 and 53); `TestAnnounceRoles`, `TestE2ENVDAPosition` and `TestE2EVoiceOverRoleDescriptions` expect the new speech. README and the agent's guide (`agent/SCREEN_READER.md`) are updated

## [0.403.1] - 2026-12-23

### Fixed
- VoiceOver reads a grid's (or tree grid's) cell taking real focus (roving tabindex), and a grid's row doing so, as it reads a grid's active row or cell, as real VoiceOver with Chrome does (recorded on macOS 26.7.3 and 27.2.1): the cell's text, then "column C, row" and its row's name, with no column header text, no "of" counts, and the table's name, "table" and size after the cell, said tabbing in and from a row, not from cell to cell. They had the table navigation wording, the table first: "Product sales table 3 columns, 3 rows Audio & Video Accessories selected Product category row 2 of 3, column 1 of 3 Drillable, press Enter to drill". In a grid Chromium names a row by its cells' text (`AXObject::SupportsNameFromContents`), so a row with no name of its own is said by its content; a focused row whose name is still empty says its text (`gridFocusVoiceOver` in `preset/table_voiceover.go`). The VoiceOver cursor reaching a cell, a tree grid's row taking focus and a focused column or row header keep their speech
- VoiceOver says a grid's focused or active row's and cell's description, where it left it out: a cell's before its text ("Drillable, press Enter to drill Bose column 2, row Audio & Video Accessories Bose $201.4 K"), a row's after its name, before "row" ("Audit walkthrough schedule Press Enter to open details row List of scheduled exports table 2 columns, 2 rows"). Chromium gives a cell named by its contents no title on macOS ("Cell and list item titles are empty if they came from content", `ax_platform_node_cocoa.mm`), so VoiceOver reads its description first; a row named by `aria-labelledby` has a title. A description from `title` stays VoiceOver's hint. Not measured, so best guesses: a cell named by `aria-label` (its description first too), a cell with its own row header, tree grid rows and cells
- VoiceOver no longer says "selected" for a grid's focused or active cell, as real VoiceOver with Chrome doesn't. NVDA is unchanged
- Tests: `TestAnnounceVoiceOverGridFocusedCell` and `TestE2EVoiceOverGridFocusedCellDescriptions` (the issue's cases 40 and 48); `TestE2EVoiceOverGridCells`, `TestE2EFocusGridCells`, `TestE2EFocusGridCellsIndexText` and `TestE2EVoiceOverRowColumnNumbersOff` expect the new speech, and the table cell unit tests use a table's cells. README and the agent's guide (`agent/SCREEN_READER.md`) are updated

## [0.403.0] - 2026-12-23

### Added
- NVDA braille display (`Preset.NVDABraille`): automatic scrolling (NVDA+Alt+K, `script_toggleBrailleAutoScroll`) now moves the display. Once its call has run (`BrailleHandler.autoScroll(enable=True)`, after the message timeout, at once with Show messages Disabled), the display scrolls forward every `_calculateAutoScrollTimeout()` ms: its size over `braille.autoScrollRate`, every 4 seconds for 40 cells at the default 10 cells a second, the interval fixed when it starts
  - Before each action, the steps the elapsed time allows are caught up on (`processLocked`). Each step does what `braille:scrollForward` does (`BrailleHandler.scrollForward`): the window moves on, or at the end of what it shows the last region moves to its next line (`nextLine`). That moves browse mode's caret, the review cursor or a focused field's caret, spoken with `speakOnNavigatingByUnit` on, and each window shown is an "NVDA braille" line. An object's region has no next line, so the display stays at its end
  - A catch-up stops early only when a step moved nothing: the window, the browse caret, a focused field's caret and the review cursor all count as movement
  - `braille:scrollForward` / `braille:scrollBack` start the countdown again (`_resetAutoScroll`)
  - It stops at the document's or the field's end (`nextLine` calls `autoScroll(enable=False)`), on a focus change (in browse mode too) or a new object shown (`_doNewObject`), with the display turned off, and as before on a braille message, a routing key, and at once on NVDA+Alt+K again
  - NVDA+Alt+L / NVDA+Alt+J: their "Scroll rate" braille message stops a running scroll, as in NVDA. With Show messages Disabled a running scroll keeps its interval, and the new rate applies the next time it starts
  - NVDA+Alt+K's, NVDA+Alt+L's and NVDA+Alt+J's results tell how often the display scrolls, no longer that it doesn't scroll by itself
  - VoiceOver is unchanged
- README: NVDA+Alt+K's scrolling; "automatic scrolling's movement" removed from what is not simulated
- Tests: `TestNVDABrailleKeys` expects the new results; new `TestNVDABrailleWindowKeysAutoScroll` and `TestE2ENVDABrailleOutputAutoScroll`; new `TestE2ENVDABrailleOutputAutoScrollIdenticalLines` (a field caret moving between identical lines keeps scrolling)

## [0.402.1] - 2026-12-23

### Fixed
- VoiceOver: focus lost to the page (the focused element removed, hidden or blurred, nothing taking focus after) says the page itself, its title then "web content": a dialog's "Close dialog" button that hides the dialog without moving focus says "Case 47 — Screen reader comparison lab web content", as real VoiceOver with Chrome says it (recorded on macOS 26.7.3 and 27.2.1). Chromium makes the root web area the focus and posts `NSAccessibilityFocusedUIElementChangedNotification` for it (`BrowserAccessibilityManagerMac::FireFocusEvent`), which VoiceOver speaks as any new focus. Before, VoiceOver said nothing. It speaks whatever NVDA's mode; a focus arriving straight after still wins, spoken alone. The VoiceOver cursor, when it was on the element that lost focus (not with cursor tracking off), follows focus to the web area, its next VO-Right going to the page's first item (not measured: low confidence); a cursor on another item stays where it is. The landmark it was in is kept for focus speech's comparison. The word is the recorded one, new `preset.VoiceOverWebAreaFocus`; the web area's other utterances (page load, tab entered, VO-Fn-F3, hints) keep Chrome's "HTML content" (`preset.VoiceOverWebArea`), unrecorded for this. A loss inside an iframe stays silent, and so does Tab or Shift+Tab running off the page's end (Chromium hands that focus to the browser's UI, `WebContentsDelegate::TakeFocus`, not the web area; neither measured). An untitled page says the word alone (not measured); no hint follows. Following a same-page link to a target that can't take focus clears focus, so VoiceOver now says the page there too ("Blank", "web content" on a page titled Blank). NVDA is unchanged
- README and the agent's guide (`agent/SCREEN_READER.md`): VoiceOver on focus lost
- Tests: new `TestE2EFocusLostDialogClosed`, `TestE2EFocusLostAfterTab`, `TestE2EFocusLostTabOffEnd`, `TestE2EFocusLostTabOntoRemoved` and `TestE2EFocusLostTabOffEndFieldset`; `TestE2EFocusLost`, `TestE2EFocusLostInlineBody`, `TestE2EFocusLostWrapped`, `TestE2EPageLoadEditableDocument` and `TestE2EVoiceOverDragAndDrop` expect the web area from VoiceOver; `TestE2EVoiceOverPropertyCursorChange` blurs with cursor tracking off so the cursor stays on the blurred radio; `TestE2EBrowseSamePageLink` and `TestE2EVoiceOverCursorSamePageLink` expect "Blank", "web content" after a same-page link; `TestE2ENVDACustomGlobalGestures` consumes the page speech with `browseStep`

## [0.402.0] - 2026-12-23

### Added
- NVDA's settings dialog: the Braille panel has NVDA's other controls, in NVDA's order and with its wording (`BrailleSettingsPanel` and `BrailleSettingsSubPanel`). Tab from the categories list now lands on the "Braille display" group's read-only edit ("Automatic", as `getCurrentAutoDisplayDescription` shows the `auto` display; the simulated display has no driver of NVDA's to name), not on Show cursor. Then come:
  - its "Change..." button (Alt+H; it and Enter in the edit open the Select Braille Display dialog, which isn't simulated, so nothing happens)
  - "Output table:" and "Input table:" (Alt+O, Alt+I), both inert, each starting with "Automatic (Unified English Braille Code grade 1)", named by the table `getDefaultTableForCurLang` gives NVDA's language, then NVDA's 220 output / 199 input tables
  - "Braille mode:" (follow cursors / display speech output)
  - in the follow cursors group: "Expand to computer braille for the word at the cursor" (Alt+X, inert, on), then after Show cursor, "Blink cursor" (inert, on; enabled with Show cursor) and "Cursor blink rate (ms)" (inert, 200 to 2000, 500; enabled with Show cursor and Blink cursor, `onShowCursorChange` / `onBlinkCursorChange`), then after Message timeout, "Tether Braille:" (Alt+R; automatically / to focus / to review)
  - after Interrupt speech while scrolling: "Automatic scroll rate" (Alt+M, a slider, 0 to 100, page 10: `braille.autoScrollRate` as a percentage of its range, 47 for the default 10) and "Use Chinese word segmentation" (Alt+C, inert, on)
- The Braille mode, Tether Braille and Automatic scroll rate controls are the state that NVDA+Alt+T, NVDA+Control+T and NVDA+Alt+J / L change. The panel opens with that state, OK sets it (`onSave`), and NVDA+Control+C / NVDA+Control+R save and revert it as before. Choosing display speech output disables the follow cursors group at once (`_onModeChange`), and choosing to focus disables "Move system caret when routing review cursor" at once (`onTetherToChange`). Both rules now read the dialog's own controls, not the state the dialog opened with
- New `preset.NVDAInertSettings`: `NVDABrailleTranslationTable`, `NVDABrailleInputTable`, `NVDABrailleExpandAtCursor`, `NVDABrailleCursorBlink`, `NVDABrailleCursorBlinkRate` and `NVDAUseChineseWordSegmentation`, with configSpec's defaults, saved, reverted and profile keys like the others. New `preset.NVDABrailleTable`, `NVDABrailleTables`, `NVDABrailleAutoTable` and `NVDABrailleDefaultTable` (`brailleTables/__tables.py`)
- VoiceOver is unchanged
- README: the Braille panel's controls; "the Braille panel's other controls" removed from what is left out
- Tests: new cases in `TestSettingsPanelBraille` and `TestNVDADefaultsConfigSpec`; new `TestSettingsPanelBrailleModeAndTether` and `TestSettingsPanelBrailleAutoTable`; `TestSettingsPanelBrailleUnknownShape` tabs to the shape past the new controls; `TestE2ENVDACustomGlobalGesturesReports` expects the Braille panel to open on the Braille display edit

## [0.401.0] - 2026-12-23

### Added
- NVDA braille display (`Preset.NVDABraille`): the Braille panel's "Formatting display" (`braille.fontFormattingDisplay`, NVDA's `FontFormattingBrailleModeFlag` feature flag), new `NVDASettings.BrailleFontFormattingDisplay`: `NVDAFontFormattingDefault` (Liblouis, in `NVDADefaults()`), `NVDAFontFormattingLiblouis` or `NVDAFontFormattingTags`, validated, a profile key, saved and reverted with NVDA+Control+C / NVDA+Control+R; its combo box ("Formatting display": Default (Liblouis) / Liblouis / Tags) is in the panel's follow cursors group right after "Show selection". New `preset.NVDABrailleFontFormattingDisplayOf` and `NVDABrailleShowsFormattingTags`
  - With Tags, the display shows NVDA's formatting tags (`getFormatFieldBraille`'s `_getFormattingTags`, `braille/formatting.py`) where the formatting reported in braille changes: between ⣋ and ⣙, the start marker of each attribute that starts and the end marker of each that ends, in NVDA's order, bold ⠃ / ⡃, italic ⠊ / ⡊, underline ⠥ / ⡥, strikethrough ⠎ / ⡎, spelling error ⠑ / ⡑, grammar error ⠛ / ⡛; the font attributes' with `fontAttributeReporting`'s braille bit, the errors' with `reportSpellingErrors2`'s (`FormattingMarker.shouldBeUsed`): "Some ⣋⠃⣙ bold ⣋⡃⣙ text" in browse mode's and review's line and a rich text editor's, "⣋⠑⣙ teh ⣋⡑⣙  cat" in a focused `<textarea>` or `<input>` (its font attributes as NVDA+F reads them, Chrome's spelling markers). A tag is field text: blank cells around it, its cells mapped to the text after it (`_addFieldText`). A link's or button's own text is a format field like any other: its tags follow the control's field text, one run per text node ("lnk ⣋⡃⣙ link", "z smp lnk ⣋⠥⣙ plain ⣋⠃⣙ strong ⣋⡃⡥⣙ w"); list markers get none
  - The tags are worked out against the format last rendered on the object (`_brailleFormatFieldAttributesCache`, kept on the browse mode document across lines and renderings, on a focused field until it gains focus again): an end tag shows before the next text without the attribute, and a line after one ending in bold starts with ⣋⡃⣙, as NVDA shows it
  - New `preset.NVDABrailleFormattingTags`, `NVDABrailleFormatCache` and `NVDABrailleTaggedLine`; the text's formatting is taken with the buffer when tags can show, as for speech's font settings
  - With Liblouis, the default, nothing changes: NVDA passes bold, italic and underline to liblouis as typeforms, which the simulated display, showing print characters, doesn't show
  - NVDA's speech and VoiceOver's braille and speech are unchanged
- The agent's prompt names the Tags formatting display (with `Preset.NVDABraille` on)
- README: **NVDA braille display output**'s Formatting display; the Braille panel's controls; toggleReportSpellingErrorsInBraille; "the font formatting display" removed from Not simulated
- Tests: new cases in `TestNVDABrailleFieldsPresentation`, `TestNVDASpellingErrorReport`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec` and `TestSettingsPanelBraille`; new `TestNVDABrailleFormattingTags`, `TestNVDABrailleFormattingTagsLink` and `TestE2ENVDABrailleFormattingTags`

## [0.400.1] - 2026-12-23

### Fixed
- VoiceOver: a multi-line text field (a `<textarea>`, a `role="textbox"` with `aria-multiline="true"`, `AXState.Multiline`) is a "text entry area", not "edit text", with its value before the role as a single-line field's: Tab onto `<label>Message</label><textarea>Hello, your scheduled export is ready.</textarea>` says "Message · Hello, your scheduled export is ready. · text entry area", as real VoiceOver with Chrome says it (recorded on macOS 26.7.3 and 27.2.1). Chromium gives such a field AppKit's `NSAccessibilityTextAreaRole` (`BrowserAccessibilityCocoa`'s role) and no role description of its own, so VoiceOver speaks AppKit's word for `AXTextArea`. The word reaches focus, the VoiceOver cursor, Custom verbosity orders, hints ("You are currently on a text entry area"), "out of text entry area" and VO+Fn+F4 twice ("…from top-left corner of text entry area"). This replaces the name, "edit text", value order of 0.237.4 (TetraLogical's, medium-low confidence). Single-line fields still say "edit text"; `aria-roledescription`, a search field's "search text field" and an editable combo box's "combo box" are unchanged. NVDA is unchanged
- README and the agent's guide (`agent/SCREEN_READER.md`): VoiceOver's word and order for a multi-line text field
- Tests: new and updated cases in `TestAnnounceFull`, `TestAnnounceRoles`, `TestAnnounceCustomOrder`, `TestVoiceOverRoleWords` and `TestVoiceOverHintLocation`; `TestE2EFieldProperties`, `TestE2EVoiceOverTextCommands`, `TestE2EVoiceOverReportCommands` and `TestE2EVoiceOverTrackpadCommander` expect "text entry area" for their textareas

## [0.400.0] - 2026-12-23

### Added
- NVDA braille display (`Preset.NVDABraille`): a focused rich text editor's (a contenteditable's) line in focus mode has its control fields' braille in it, as `TextInfoRegion._addTextWithFields` builds it over Chromium's compound text with `getControlFieldBraille`, the same field braille browse mode's line has (`nvdaBrailleLineCells`, now with only the fields inside the editor: `ia2TextMozilla`'s `rootObj` is the editor, so its own role and what is around it never show). The heading line shows "h2 Notes", the link's "See smp lnk the docs now", a list's "lst2 • One" … "• Two lst end", "clk" before a clickable layout element, each following the Document Formatting settings; a container that started on an earlier line isn't shown again. Before, the line was its plain text
  - The cursor stays under the caret's character, never on field text (`shouldMoveCursorToFirstContent`): on the link's first character "t", not on "lnk"; on the space before the link, which "lnk"'s blank cell stands in for, that cell; on a line ending in field text ("lst end") its last cell, as no blank cell follows it. A selection marks its content, field text between included, field text before or after it not (`selectionStart` / `selectionEnd`). Braille input's untranslated cells go where the chunk before the caret ends. Field text maps to its content's start and end text to its content's last character (`_addFieldText`), so each cell maps to the right character of the editor's text (routing the caret or selecting with routing keys in a rich text editor stays not simulated)
  - New `preset.NVDABrailleCaret` fields `Offs` and `Content`, and `preset.NVDABrailleCaretColumns`; a plain text field's line is unchanged
  - VoiceOver's braille (`session/vobraille.go`, `preset/voiceover_braille.go`) and every speech feed are unchanged
- README: **NVDA braille display output**: a rich text editor's line; "a rich text editor's fields on its line" removed from Not simulated
- Tests: new cases in `TestNVDABrailleFieldsCaret` and `TestE2ERichEditor`; new `TestNVDABrailleRichUntranslatedOffsets` and `TestNVDABrailleReviewRoutingRichEditor`

## [0.399.2] - 2026-12-23

### Fixed
- VoiceOver: a menu item with `aria-haspopup="dialog"` is a "button", not a "submenu", in a menu or in a group in one ("Schedule export · button · 4 of 7"; "Product rating · button · Drill down · group"), as real VoiceOver with Chrome says it (measured on macOS 26.7.3 and 27.2.1). Chromium keeps the menu item role and gives the popup type as `AXPopupValue`. `menu` and `true` stay "submenu"; `listbox`, `tree` and `grid`, and a dialog item in a menu bar or outside any menu, weren't measured and are unchanged
- VoiceOver: a menu item in a `role="menu"` without `aria-posinset` / `aria-setsize` is counted among the menu's menu items of every kind and its separators, as real VoiceOver counts them (measured): a menu of 5 items and 2 separators says "Summarize this tab · menu item · 1 of 7", then "Export · collapsed · submenu · 3 of 7". Explicit ARIA values keep Chromium's numbers. An `<hr>` counts too (Blink gives it the same splitter role as `role="separator"`). Separators in a menu bar or in a group in a menu weren't measured and aren't counted. NVDA is unchanged (Chromium's ordered set leaves separators out)
- README: VoiceOver's word for a menu item that opens a dialog, and its menu positions
- Tests: new cases in `TestAnnounceRoles`; new `TestE2EVoiceOverMenuSeparatorsDialogItems`; `TestE2ENVDAPosition` expects VoiceOver to count a menu's checkbox item with its other items ("2 of 3")

## [0.399.1] - 2026-12-22

### Fixed
- The agent's screen reader guide (`agent/SCREEN_READER.md`) no longer tells the agent VoiceOver says "3 rows" when the row count under its VoiceOver cursor changes: VoiceOver says the difference with a verb, "2 rows added" or "2 rows removed" ("1 row added" for one row), as `session/vocursorchange.go` speaks it and the README words it, the words marked uncertain as the README rates them. No behaviour changes; NVDA is unaffected

## [0.399.0] - 2026-12-22

### Added
- VoiceOver's Trackpad Commander: Command-drag (`drag` with `modifier` `Command`; Apple: "Press Command while dragging your finger around on the trackpad in a text field or while interacting with a text element", "Change the granularity with which VoiceOver reads text (by word, line, sentence, or paragraph)"), in a text field VoiceOver interacts with (VO+Shift+ArrowDown, `twoFingerFlickRight`), steps that field's reading granularity word → line → sentence → paragraph → word, saying the new unit's name ("Line", "Sentence", "Paragraph", "Word"; `voWords`, low confidence: Apple prints no words for it). `flickRight` / `flickLeft` then read the next / previous line, sentence or paragraph from VoiceOver's own position in the text, as VO+L, VO+S and VO+P read it ("blank" for an empty one, the boundary sound past either end, the caret left alone); at word they read words, as before. The granularity starts at word each time VoiceOver starts interacting with the field; VO+ArrowRight / VO+ArrowLeft on the keyboard keep to words (low confidence). Also low confidence: that the flicks are what reads by the chosen unit (Apple's row names no flick and lists them as "Move the VoiceOver cursor to the next / previous item"; they were chosen as the gestures that step through text). Known gap: Apple also takes the gesture on a text element under the cursor without interacting; here only while VoiceOver interacts with the field. Elsewhere the gesture still does nothing unless the User command set assigns it, and the result says it isn't simulated there; with VoiceOver's menus, Find field, label field, keyboard help or scrolling open it is refused as before. It reaches neither NVDA nor the page; NVDA is unchanged
- README: Trackpad Commander's Command-drag; the agent's guide names the gesture
- Tests: new cases in `TestVOTrackpadCommands` and `TestE2EVoiceOverTrackpadCommander` (which expected the "isn't simulated" result)

## [0.398.1] - 2026-12-22

### Fixed
- NVDA: focus landing in focus mode in a dialog's own browse mode document (a menu item, a text field, in a modal or non-modal `role="dialog"` / `alertdialog`) is in that document, as NVDA picks the focus's tree interceptor on every focus change, pass-through or not (`api.setFocusObject`, `doPreGainFocus`); the dialog's cursor follows the focus, silently. Escape from a menu item in a "More actions" dialog, back on its opener, says the page's line at its cursor first, "button · collapsed · opens dialog · More actions", then "More actions · button · collapsed · opens dialog", as from browse mode in the dialog; and Tab from a field in a "Date range" dialog to a toggle button in it no longer says "Date range · dialog" again. Leaving a dialog from browse mode and VoiceOver are unchanged
- README: a dialog's own browse mode document in focus mode
- Tests: new `TestE2EDialogFocusModeMenuItemLeave`, `TestE2EDialogFocusModeFieldLeave` and `TestE2EDialogFocusModeToBrowseInside`

## [0.398.0] - 2026-12-22

### Added
- NVDA braille display (`Preset.NVDABraille`): `NVDASettings.BrailleTextWrap` is NVDA 2026.3's `braille.textWrap` (`featureFlag(optionsEnum="BrailleTextWrapFlag", behaviorOfDefault="AT_WORD_BOUNDARIES")`; `""` or `DEFAULT` is the default, At word boundaries, as before). `NONE` ("Off") fills every cell with no mark; `MARK_WORD_CUTS` ("Show mark when words are cut") fills every cell, but ends a cell early with ⣀ (dots 7-8, `CONTINUATION_SHAPE`) where a word is cut (`_isMidWordCut`); `AT_WORD_BOUNDARIES` breaks after the last blank cell; `AT_WORD_OR_SYLLABLE_BOUNDARIES` wraps as At word boundaries, which is not NVDA (it breaks a cut word at a Pyphen hyphenation point with the mark, for English and most languages), since the simulation has no hyphenation patterns (`_calculateWindowRowBufferOffsets`). With Off and Show mark when words are cut, `braille:scrollBack` goes back a display's width exactly and skips the paragraph start marker step (`_set_windowEndPos`). `braille:scrollForward`, `braille:scrollBack`, the routing keys, a new object's window and messages follow the new window edges. New `preset.NVDABrailleTextWrap` with its values and labels (`NVDABrailleTextWrapValues`, `NVDABrailleTextWrapLabels`, pgettext context "braille text wrap"), `preset.NVDABrailleTextWrapOf` and `preset.NVDABrailleWrapsAtWords`. `preset.NVDABrailleWindowEnd`, `NVDABrailleWindowBack` and `NVDABrailleWindow` take the wrap value
- The Braille panel's "Text wrap" combo box (a `FeatureFlagCombo`: Default (At word boundaries) / Off / Show mark when words are cut / At word boundaries / At word or syllable boundaries; Alt+W), after the follow cursors group and before Unicode normalization. As in NVDA, it isn't in that group, so it stays enabled with the braille mode on speech output
- `BrailleTextWrap` is validated, in `NVDADefaults()` (`DEFAULT`), a profile key, and saved and reverted by NVDA+Control+C / NVDA+Control+R. The agent's prompt names a text wrap other than At word boundaries. VoiceOver's braille (`WordWrapOff`) is unchanged
- README: **NVDA braille display output** and the Braille panel's controls
- Tests: new cases in `TestNVDABrailleWindow`, `TestNVDABrailleWindowKeys`, `TestNVDABrailleFocusContextWindow`, `TestSettingsPanelBraille`, `TestNVDADefaultsConfigSpec`, `TestValidateNVDASettings`, `TestNVDABrailleGuide` and `TestE2ENVDABrailleOutput`

## [0.397.1] - 2026-12-22

### Fixed
- NVDA's browse mode: focus landing on a container spanning several lines (a skip link's `tabindex="-1"` target region), or Tab onto it while it has focus, reads the whole of it, as `event_gainFocus` (and `_tabOverride`) speak a text range over the whole focused object (`speakTextInfo` over `makeTextInfo(obj)`), not only its first line: Enter on the skip link says "Dashboard content · region · Accessibility audit 2027 · heading · level 3 · Time zone: Prague · Share dashboard · button · Net sales: 1,204,000", cut off by the next key. The cursor stays at its start, so ArrowDown reads its second line, and the braille display shows that line. Focus on a one-line element, quick navigation and VoiceOver are unchanged
- README: NVDA's browse mode focus speech reads the whole focused element
- Tests: new `TestE2EBrowseFocusMultiLineContainer`

## [0.397.0] - 2026-12-22

### Added
- NVDA braille display (`Preset.NVDABraille`): `braille:reportFormatting1` … `braille:reportFormattingN` (`braille_reportFormatting`, "Reports formatting info for the text under this braille cell") say the formatting of the text under the cell as NVDA+F says the caret's (`_reportFormattingHelper(info, False)`, a message shown in braille too), or "No formatting information" on an object's region or with a message up (`getTextInfoForWindowPos` gives no text)
- Two or more routing keys at once, `braille:routing3+routing9` (`braille_selectRange`, "Selects the text from the first up to the last braille cell", NVDA 2026.3's `multiRouting` binding), select from the lowest cell's character up to the highest's: in browse mode NVDA's selection (the caret at its start, put into the page in native selection mode), in document review the same, in a focused text field the field's selection, which NVDA's auto select detection says. The change is spoken as `speakSelectionChange` speaks it ("Hello selected", "llo unselected", one character spelt; NVDA 2027.1's #21086). "No selectable text under routing keys" with neither cell on text, "Selection must start and end in text" with one, "Unable to select text in this control" for screen review's text (in object review the navigator object's text is selected: the focused field's, said by auto select detection, any other object's in the page, silently)
- The braille keyboard's modifier toggles (`SCRCAT_KBEMU`, "Emulated system keyboard keys"): `braille:toggleShift`, `braille:toggleControl`, `braille:toggleAlt`, `braille:toggleWindows`, `braille:toggleNVDAKey`, `braille:toggleControlShift`, `braille:toggleAltShift`, `braille:toggleWindowsShift`, `braille:toggleNVDAKeyShift`, `braille:toggleControlAlt`, `braille:toggleControlAltShift` (`toggleModifiers`): text pending is translated first, then each modifier is held ("shift", "ctrl", "alt", "left windows", "nvda") or let go of ("ctrl released"); the next braille character is pressed as a shortcut with them (`emulateKey`, in a text field too: `braille:toggleControl` then `braille:dots1` is Control+A), more than one character at once dropped, then they are let go of, as on a focus change. They run in input help too (`bypassInputHelp`)
- Each new key cancels NVDA's speech, is described in input help (the toggles run instead), and does nothing asleep, with the braille mode on speech output, or with `Preset.NVDABraille` off
- `preset.NVDAGlobalScripts` has the 13 scripts, so `NVDASettings.Gestures` can bind them and NVDA's Input Gestures dialog lists `braille_reportFormatting` and `braille_selectRange` under Braille and the toggles under a new "Emulated system keyboard keys" category (`preset.NVDAScriptCategoryKeyboardEmulation`); bound to a keyboard key a toggle works (in input help too), the two routing scripts do nothing (no braille cells). New `preset.NVDABrailleToggles`, `preset.NVDABrailleToggleModifiers` and `preset.NVDAGlobalScriptBypassesInputHelp`
- The agent's prompt names the new braille keys; README: **NVDA braille display output**, the Input Gestures dialog and the global scripts
- Tests: new cases in `TestNVDABrailleWindowKeys`, `TestNVDABrailleReviewRouting`, `TestNVDABrailleGuide`, `TestInputGesturesDialog`, `TestValidateNVDASettings`, `TestE2ENVDABrailleOutput` and `TestE2EInputGesturesDialog`

## [0.396.2] - 2026-12-22

### Fixed
- NVDA: focus landing on an element with an `aria-activedescendant` (not missing or ignored; for a combo box's popup option outside the element, the element is left out of the ancestors entered) no longer speaks the element as the focus. Chromium fires the focus event on the active descendant (`GetActiveDescendant`), so NVDA's focus is the item and the element is the innermost ancestor focus enters, spoken by NVDA's `event_focusEntered` rules: a focused menu or menu bar says nothing and cancels NVDA's speech (a menu opening with its item active says "Drill down · grouping · Product rating · opens dialog · 1 of 2", no "Choose drill action · menu"; a dialog entered just before a widget menu is cut off and the menu's "Options · menu" is gone), and a list box or grid is still said as an ancestor entered ("Fruit · list"). VoiceOver is unchanged
- README: NVDA's focus speech for an element with an active descendant
- Tests: new `TestAnnounceNVDAFocusedActiveDescendantAncestor`, `TestAnnounceNVDAFocusedActiveDescendantOutsideLeavesElementOut` and `TestE2EFocusEnteredActiveDescendantContainer`

## [0.396.1] - 2026-12-22

### Fixed
- NVDA's browse mode gives a focusable element inside a heading, link or other single-line field whose name is its content (a `role="button"` `<div>` in a heading, a link in an `<h2>`) a place of its own in the buffer, inside that field, as gecko_ia2 renders the children of a field whose name isn't explicit. Before, the field was one piece and the element had no line: Tab onto it spoke it as object focus ("… heading · … button"), the cursor stayed on the line before, NVDA+ArrowUp read that line and Enter activated what was there. Now Tab says "Rename document Audit walkthrough document · button · heading · level 1" and puts the cursor on it, and Enter activates it. Quick navigation (B, K) reaches it too
- The field around it is read as NVDA reads a control field: by line (and NVDA+ArrowUp from inside it) its role and level before its content ("heading · level 1 · button · Rename …"), on focus and quick navigation (H included) after it, nothing leaving it; by character it is entered as a field. A heading with nothing focusable in it, and one with an `aria-label` or `aria-labelledby` (whose children NVDA's buffer doesn't render), read as before. VoiceOver's buffer is unchanged
- NVDA's focus speech no longer enters a focus ancestor again when it is the same node with the same role, its name or description changed (NVDA compares the objects): a heading named by its content, its button swapped for a text field, isn't said again on focusing the field
- README: the virtual buffer's fields with a focusable element inside
- Tests: new `TestE2EFocusableInHeadingNVDA`, `TestE2EFieldsInHeadingNVDA`, `TestVbufFocusableInHeading`, `TestVbufFocusableInNamedHeading` and `TestNVDAEnteredContextSameNode`

## [0.396.0] - 2026-12-22

### Fixed
- NVDA braille: the cursor shape (`braille_cycleCursorShape`, the cursor row) follows NVDA's automatic tether, kept as state (`brailleConf.autoReview`): it points at review after a user review-cursor or navigator move, and back at focus on a focus change, a document gaining focus, a caret move or a browse-mode line show; with no braille display or the braille mode on speech output the tether stays as it was (`nvdaBrailleAutoTether`)
- The Braille panel's cursor shape lists show a shape that isn't one of NVDA's three with no selection and no value, as NVDA's list does; OK saves it as `cursorShapes[-1]` (All dots)

## [0.395.2] - 2026-12-22

### Fixed
- Tests: `TestE2ENVDABrailleOutput` was flaky on slow runners: a braille message could time out mid-test and show the text behind it. The test now uses a 20 second message timeout

## [0.395.1] - 2026-12-22

### Fixed
- NVDA's browse mode activates an SVG element with a role (a chart's `<path role="button">`, say): Enter or Space focuses it and clicks it as NVDA's `doAction` has Chromium do (`AXObject::OnNativeClickAction` → `SVGElement::AccessKeyAction`'s `DispatchSimulatedClick`: pointerdown, mousedown, pointerup, mouseup and click, bubbling and composed, the click a `PointerEvent` with detail 1), so the page's click handler runs. A MathML element is only focused, as `Element::AccessKeyAction` does nothing for it. Before, `el.click()`, which only HTML elements have, threw and nothing happened, the key still reported as handled. The review cursor's activate (NVDA+NumpadEnter), the braille routing key and braille activate, which failed with an error on such an element, click it too
- VoiceOver's VO-Space (Chromium's AXPress) and a custom action's default action likewise click an SVG element (a MathML element is only focused). An HTML element still gets its own `click()`, as before
- Browse mode's activate reports a script error instead of passing over it
- README: browse mode's "Keys kept from the page" names SVG elements
- Tests: new `TestE2EActivateSVGButtonNVDA` and `TestE2EVoiceOverActivateSVGButton`

## [0.395.0] - 2026-12-22

### Added
- NVDA's braille presentation settings for the simulated display (`Preset.NVDABraille`), with NVDA's `configSpec` defaults, so nothing changes until one is set:
  - `NVDASettings.BrailleShowCursor` (`braille.showCursor`, on) and `BrailleCursorShapeFocus` / `BrailleCursorShapeReview` (`cursorShapeFocus` 192 ⣀, `cursorShapeReview` 128 ⢀; 0 to 255, `preset.NVDABrailleCursorShapes` names `CURSOR_SHAPES`): off, no cursor row; the shape is the current tether's (`_displayWithCursor`)
  - `BrailleShowSelection` (`braille.showSelection`, a `BoolFlag` whose default is enabled; `preset.NVDABrailleShowsSelection`): Disabled, a selection isn't marked (`Region.update`)
  - `BrailleFocusContextPresentation` (`braille.focusContextPresentation`: `changedContext` by default, `fill`, `scroll`): fill and scroll show all of the focus's ancestors (`getFocusContextRegions`); scroll keeps the window on the focused object (`BrailleBuffer.focus` returns early)
  - `BrailleUnicodeNormalization` (`braille.unicodeNormalization`, a `BoolFlag` whose default is disabled; `preset.NVDABrailleNormalizes`): Enabled, the display's text and messages are NFKC-normalised as `UnicodeNormalizationOffsetConverter` does, cursor, selection and routing mapped through it
  - `BrailleReviewRoutingMovesSystemCaret` (`braille.reviewRoutingMovesSystemCaret`: Default (Never), Never, Only when tethered automatically, Always; `preset.NVDABrailleRoutingMovesCaret`): routing the review cursor in document review moves browse mode's caret too (a focused field's caret isn't moved) (`_routingShouldMoveSystemCaret`, `ReviewTextInfoRegion._routeToTextInfo`)
  - `BrailleReadByParagraph` (`braille.readByParagraph`, off) and `BrailleParagraphStartMarker` (`paragraphStartMarker`: none, " " or "¶"): the reading unit is the paragraph (browse mode's wrapped lines joined, a field's text up to a hard line break), the marker before it (`getParagraphStartMarker`, `_set_windowEndPos`); `braille:previousLine` / `braille:nextLine` move by paragraph
- `NVDASettings.Gestures` binds the scripts for them, with `globalCommands.py`'s messages: `braille_toggleShowCursor` ("Braille cursor on" / "… off"), `braille_cycleCursorShape` ("Braille cursor Dot 8", "Braille cursor is turned off"), `braille_cycleShowSelection` ("Braille show selection Disabled", "… default (Enabled)"), `braille_toggleFocusContextPresentation` ("Braille focus context presentation: always fill display"), `braille_cycleReviewRoutingMovesSystemCaret` ("Braille move system caret when routing review cursor Never", "Action unavailable. Braille is tethered to focus"), `braille_cycleUnicodeNormalization` ("Braille Unicode normalization Enabled") and `toggleReportSpellingErrorsInBraille` ("Report errors in braille on" / "… off"; braille shows spelling errors only with the "tags" font formatting display, which isn't simulated, so the display is unchanged). Those NVDA blocks with the braille mode on speech output (`gui.blockAction.Context.BRAILLE_MODE_SPEECH_OUTPUT`) say "Action unavailable while the braille mode is set to speech output" and change nothing; Unicode normalization's and the spelling script aren't blocked. Validation no longer refuses them; only toggleBrailleViewer is still refused
- The simulated Braille panel has NVDA's Show cursor, Cursor shape for focus / review (enabled with Show cursor), Move system caret when routing review cursor (disabled tethered to focus), Read by paragraph, Paragraph start marker (enabled with Read by paragraph), Focus context presentation, Show selection and Unicode normalization controls, in NVDA's order; OK applies them, NVDA+Control+C / NVDA+Control+R save and revert them, and a profile can override them
- The agent's prompt names each when it differs from NVDA's default, with `NVDABraille` on

### Changed
- VoiceOver is unchanged: its braille (`Preset.VoiceOverBraille`) and every VoiceOver feed are byte-identical. With `Preset.NVDABraille` off nothing changes but the new bindable scripts, panel controls and settings
- README: "NVDA braille display output" (the presentation settings; review routing; what is still not simulated) and "NVDA's settings" (the Braille panel's controls, the braille scripts `Gestures` binds, validation)
- Tests: `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestNVDABrailleFieldsPresentation`, `TestNVDABrailleFocusContextPresentation`, `TestSettingsPanelBraille`, `TestSettingKeysGlobalGestures`, `TestNVDABrailleGuide`; new `TestNVDABrailleCursorSettings`, `TestNVDABrailleUnicodeNormalization`, `TestNVDABrailleReadByParagraph`, `TestNVDABrailleFocusContextWindow`, `TestNVDABrailleReviewRoutingMovesCaret`

## [0.394.0] - 2026-12-22

### Added
- `NVDASettings.BrailleSpeakOnNavigatingByUnit` (`braille.speakOnNavigatingByUnit`, the Braille panel's "Speak when navigating by line or paragraph", off by default): with `Preset.NVDABraille` on, `braille:previousLine` / `braille:nextLine` (and the scroll keys where they move on to a line) cancel NVDA's speech and say the line moved to, as moving by line does (`braille/regions/textInfo.py` `_speakOnNavigatingByUnit`: `speakTextInfo` by line, reason caret), in browse mode, a focused text field and review. `previousLine` on the first line still does nothing
- `NVDASettings.BrailleInterruptSpeechWhileScrolling` (`braille.interruptSpeechWhileScrolling`, a `BoolFlag` feature flag whose default is enabled; `preset.NVDABrailleInterruptsSpeechWhileScrolling`): Disabled, `braille:scrollForward` / `braille:scrollBack` leave NVDA's speech running (`braille/display/gesture.py` `_get_speechEffectWhenExecuted` returns None), in input help too
- `NVDASettings.Gestures` binds braille's toggle scripts (`SCRCAT_BRAILLE`, the Input Gestures dialog's new Braille category), with `globalCommands.py`'s messages: `braille_toggleSpeakOnRouting` ("Enabled speak character when routing cursor in text" / "Disabled …"), `toggleSpeakingOnNavigatingByUnit` ("Speak when navigating by line or paragraph with braille on" / "… off") and `braille_cycleShowMessages` ("Braille show messages Show indefinitely", `ShowMessages`' display strings). With the braille mode on speech output each says "Action unavailable while the braille mode is set to speech output" and changes nothing (`gui.blockAction.Context.BRAILLE_MODE_SPEECH_OUTPUT`). Validation no longer refuses them
- The simulated Braille panel has NVDA's "Speak character when routing cursor in text" and "Speak when navigating by line or paragraph" check boxes (in the follow cursors group, disabled with the braille mode on speech output) and the "Interrupt speech while scrolling" combo box (Default (Enabled) / Disabled / Enabled, always enabled); OK applies them, NVDA+Control+C / NVDA+Control+R save and revert them, and a profile can override them
- The agent's prompt names either new setting when it differs from NVDA's default, with `NVDABraille` on

### Changed
- Each NVDA braille display key (`braille:…`) now cancels NVDA's speech as a keyboard key does (`inputCore.executeGesture`: a braille gesture's speech effect is cancel), in input help too; not asleep, nor a key the display doesn't have. Before, the display's keys never cut NVDA's speech off
- VoiceOver is unchanged: its braille (`Preset.VoiceOverBraille`) and every VoiceOver feed are byte-identical. With `Preset.NVDABraille` off nothing changes but the new bindable scripts, panel controls and settings
- README: "NVDA braille display output" (the line keys' speech, speech cancelling and interruption while scrolling) and "NVDA's settings" (the Braille panel's controls, the braille scripts `Gestures` binds)
- Tests: `TestValidateNVDASettings` (the braille scripts bind), `TestNVDADefaultsConfigSpec`, `TestSettingsPanelBraille`, `TestSettingKeysGlobalGestures`, `TestNVDABrailleWindowKeys`, `TestNVDABrailleReviewRouting`, `TestNVDABrailleGuide`, `TestInputGesturesDialog`; `TestE2ENVDABrailleOutput` (line keys with the setting on, scroll keys with interruption disabled), `TestE2ENVDACustomGlobalGestures` (the braille toggles), `TestE2EInputGesturesDialog`

## [0.393.1] - 2026-12-22

### Fixed
- VoiceOver says a `<header>` or `<footer>` scoped to an `<article>`, `<aside>`, `<main>`, `<nav>` or `<section>` (no banner or contentinfo landmark), and `role="sectionheader"` / `role="sectionfooter"`, as Chromium hands it: a "section header" / "section footer" group (CDP's `sectionheader` / `sectionfooter`, Chromium's `kSectionHeader` / `kSectionFooter`; `NSAccessibilityGroupRole` with the `AXSectionHeader` / `AXSectionFooter` subrole, `ax_platform_node_cocoa.mm`; `IDS_AX_ROLE_SECTIONHEADER` / `_SECTIONFOOTER`, `browser_accessibility.cc`, `ax_strings.grd`). Before, VoiceOver said nothing for an article's header or footer
  - Both are groups to the VoiceOver cursor (`preset.VoiceOverGroupRoles`): VO+ArrowRight stops on one ("section header", its hint, "To enter this section header, …"), then goes into it; VO+Shift+ArrowDown interacts with it; a hint inside it names it ("You are currently on a link, inside of a section footer."); focus entering it says it before the item, as other groups ("article", "section footer", "link", "Share")
  - High confidence on the words Chromium hands VoiceOver; medium-low that VoiceOver speaks them as Chromium's other `AXGroup` role descriptions: no recording was found
  - NVDA is unchanged: its speech, browse mode buffer and quick navigation for such a page are as before
- README: the VoiceOver wording section names the two roles beside the graphics roles
- Tests: `TestAnnounceRoles`, `TestAnnounceVoiceOverLandmarks` and `TestVoiceOverHintLocation` have the two roles; new `TestE2EVoiceOverSectionHeaderFooter`

## [0.393.0] - 2026-12-22

### Added
- NVDA's braille display (`Preset.NVDABraille`) has a width and a window (`braille/buffers.py`): 40 cells (`defaultCellCount`) by default, set with `Preset.NVDABrailleCells` / `session.SetNVDABrailleCells` (20 to 160, NVDA's `configSpec` range; 0 means 40). The announcement is only the window of `BrailleBuffer` the display shows, a row ending at the last space in it (`_calculateWindowRowBufferOffsets`, "at word boundaries"; a word with no space before it cut a cell early with ⣀, `CONTINUATION_SHAPE`). A new object's window is on its last region, scrolled back over the context unless the region is `focusToHardLeft` (`BrailleBuffer.focus`); an update restores the window relative to its region (`saveWindow` / `restoreWindow`); then it scrolls to the cursor or the selection (`scrollToCursorOrSelection`). A 60-cell link line shows its first 40 cells' window, and `braille:scrollForward` shows the rest
- The display's keys as `press` keys: `braille:scrollForward` / `braille:scrollBack` (pan; at either end the last region's `nextLine` / `previousLine`; a message up scrolls instead, its timeout restarting), `braille:routing1` … `braille:routing40` (`braille_routeTo`: a field's caret, browse mode's caret or the review cursor moves to the cell's character, silently; on the cursor's own cell it activates, on an object region its default action runs; stops automatic scrolling and dismisses a message), `braille:previousLine` / `braille:nextLine` (silent), `braille:toFocus`. Input help says NVDA's `globalCommands` descriptions (the scroll keys bypass it); asleep the keys do nothing; with the display off they say there is none
- Braille keyboard input (`brailleInput`, uncontracted `en-ueb-g1`): `braille:dots1+2`, `braille:space`, `braille:dot7` (`eraseLastCell`), `braille:dot8` (`enter`), `braille:dot7+8` (`translate`). A cell that makes no text yet stays untranslated, shown at the cursor between "⣏" and " ⣹"; input help says "dot 1 2"
- Cursor marks: browse mode's caret ⣀ (`cursorShapeFocus` 192) and the review cursor ⢀ (`cursorShapeReview` 128) under their cell; a focused text field shows its cursor or selection on focus too (`_doNewObject`)
- `NVDASettings.BrailleSpeakOnRouting` (the Braille panel's "Speak character when routing cursor in text", off by default): a routing key that moves a cursor in text spells the character
- The agent's prompt names the width, the `braille:` keys and the cursor marks, only with `NVDABraille` on, and a non-default width or `BrailleSpeakOnRouting` among the settings that differ
- `preset.NVDABrailleWindow`, `NVDABrailleWindowEnd`, `NVDABrailleWindowBack`, `NVDABrailleWithCursor`, `NVDABrailleCursorShape`, `NVDABrailleDisplaySize`, `NVDABrailleLength`, `NVDABrailleFocusRegions`, `NVDABrailleFieldLayout`, `NVDABrailleActs`, `NVDABrailleRegion`

### Changed
- A textarea's focus shows the line from its text (its region is `focusToHardLeft`), not "Notes mln edt one"; browse mode and review lines carry their cursor row; Tab onto an empty field shows its cursor
- NVDA+Alt+K / NVDA+Alt+L / NVDA+Alt+J with `NVDABraille` on say the simulated display doesn't scroll by itself (automatic scrolling isn't simulated; `braille:scrollForward` pans it)
- VoiceOver is unchanged: its braille and every speech feed are byte-identical. With `Preset.NVDABraille` off nothing changes
- README: "NVDA braille display output" (the width and window, the keys, routing, braille input, the cursor marks, speak on routing; what stays not simulated)
- Tests: new `TestNVDABrailleWindow`, `TestNVDABrailleFocusRegions`, `TestNVDABrailleWindowKeys`, `TestNVDABrailleReviewRouting`, `TestNVDABrailleBackTranslate`, `TestNVDABrailleRestoreWindow`, `TestNVDABrailleGuide`; `TestNVDABrailleKeys` (NVDA+Alt+K wording); `TestE2ENVDABrailleOutput` (cursor rows, the textarea's window, the long line, scrolling, routing in browse mode and a field, speak on routing, braille input, sleep)

## [0.392.0] - 2026-12-22

### Added
- NVDA's braille display (`Preset.NVDABraille`) follows the caret in a focused text field in focus mode (`braille.handler.handleCaretMove`: the field's region is the display's last, so it is updated, `_handlePendingUpdate`, its `TextInfoRegion` reading the line at the caret again). Typing (the type action too), Backspace / Delete, the caret keys (arrows, Home / End, Page Up / Down, by word, line, paragraph or sentence) and Shift-selection show the field's region again whenever its text or caret changed: its properties as on focus, then the line at the caret. Before, the display kept the text it showed on focus
  - The cursor and the selection (`config.conf["braille"]`'s defaults: `showCursor` on, `cursorShapeFocus` 192, `showSelection` on, `SELECTION_SHAPE` 0xC0): a second row, after a newline, of ⣀ (dots 7-8) under the caret's cell, or with a selection under each selected cell (no cursor then), which `DescribeAnnouncement` lines up under the cells, as VoiceOver's braille row already is. The caret at the text's end is on the blank cell `TextInfoRegion` adds after it; a selection is restricted to the line its moving end is on, and one going on past the line's end takes in that blank cell. Typing "cat" into `<input aria-label="Name">` ends with "NVDA braille: Name edt cat" and ⣀ after the "t"; ArrowLeft moves it under the "t"; Shift+Home marks "ca"
  - A textarea's line other than its first is shown alone (`TextInfoRegion.hidePreviousRegions`): ArrowDown onto "two" shows "two". The focused field's text changing otherwise (the focus object updating, `handleUpdate`) shows its region the same way, with its cursor
  - Not in browse mode, nor with braille tethered to review; not for a field whose active descendant is NVDA's focus. A key that moves the focus elsewhere shows the new focus as before
  - VoiceOver is unchanged: its braille (`Preset.VoiceOverBraille`) and every speech feed are byte-identical. With `Preset.NVDABraille` off nothing changes
- `preset.NVDABrailleField`, `preset.NVDABrailleCaret` and `preset.NVDABrailleCellsOf`

### Changed
- README: "NVDA braille display output" (a focused text field's caret, cursor and selection; what stays not simulated: the cursor on focus, before the first caret move or edit, the browse mode caret's and the review cursor's marks, the Braille panel's Show cursor, Cursor shape and Show selection settings, a rich text editor's fields on its line); the agent's prompt (with `NVDABraille` on)
- Tests: new `TestNVDABrailleFieldsCaret`; `TestDescribeAnnouncementNVDABraille` (the cursor row); `TestE2ENVDABrailleOutput` (typing, the caret keys, Shift+Home, the type action, Backspace, a textarea's lines and a selected line break)

## [0.391.0] - 2026-12-22

### Changed
- VoiceOver reads the colour input's chooser, the simulated Windows "Color" dialog, as it reads the file chooser's Open dialog, instead of going silent while the dialog took every key. On a Mac Chrome opens AppKit's shared colour panel and makes it key (`[[NSColorPanel sharedColorPanel] makeKeyAndOrderFront:nil]`, `components/remote_cocoa/app_shim/color_panel_bridge.mm`), so VoiceOver speaks there; that panel ("Colors") isn't simulated, so VoiceOver gets the Windows dialog with its Windows strings, worded with low confidence (Apple prints none)
  - As it opens: "Color", "dialog", then "OK", "button" and its hint (`sayJSDialogVO`); with `VoiceOverDialogTextOff`, OK alone
  - Tab / Shift+Tab: each control in VoiceOver's focus wording, a field as "Red:", "255", "edit text" and its hint (no "selected": VoiceOver's focus wording has none for the selected number, as for the Open dialog's File name); typing, Backspace and the caret keys echoed as in `prompt()`'s field (`voiceOverEdit`, `voiceOverEcho`)
  - VO+ArrowRight / VO+ArrowLeft go over the title and the controls, focus following onto a control (a field's number selected, as Tab has it); VO+Space presses the button the cursor is on (OK chooses the colour, Cancel leaves it) or focuses the field
  - Closing it, VoiceOver speaks the page's focus again (`voDescribeFocus`), then the input's value change as before
  - Control+A (Windows) and Command+A (a Mac) in a field select its number, for both readers, as in `prompt()`'s field (`jsIsSelectAll` / `jsSelectAllKey`, shared with it); before, Control+A did nothing in the Color dialog's fields, and NVDA now says "255 selected", as a Windows edit control does
  - NVDA is otherwise unchanged: its speech, keys and results in the Color dialog are the same
- Removed `quietVO` / `voCutOffs`, which muted VoiceOver in the dialog; the action's report says VoiceOver read it
- README: the colour chooser's paragraph; `TestE2EColorChooser` asserts VoiceOver's feed for opening, Tab, typing, VO+ArrowRight / VO+ArrowLeft, VO+Space on OK and Cancel, and closing, plus Command+A, VO+ArrowRight / VO+Space with VoiceOver's cursor tracking off, and `VoiceOverDialogTextOff`

## [0.390.0] - 2026-12-22

### Added
- NVDA's braille display (`Preset.NVDABraille`) shows NVDA's messages: these `ui.message`s also go to `braille.handler.message` (`ui.py`), as "NVDA braille: …", whatever the tether. Among them quick navigation's "no next heading" and its other errors, "Pass next key through" (NVDA+F2), NVDA+S's "Speech mode …", "Sleep mode on/off", NVDA+F12's time and date, "No next occurrence" / "No previous occurrence" (NVDA+F3), the toggle keys' "caps lock on", the setting toggles' messages (NVDA+5, NVDA+U, … and those bound with `NVDASettings.Gestures`), "Focus mode" / "Browse mode" with `passThroughAudioIndication` off (by default only the sound plays, so nothing is shown), braille's, the magnifier's and the configuration's keys' messages ("Braille tethered to focus", "Configuration saved"). Object and text speech isn't a message. Not asleep, nor with the braille mode on speech output. Before, only live region text was shown
  - A message stays `braille.messageTimeout` seconds; what the display gets meanwhile goes behind it, unless NVDA got a key since: then the next thing shown dismisses it (`_doNewObject` / `_handlePendingUpdate`, `keyboardHandler.keyCounter` past `_keyCountForLastMessage`; a key NVDA passes through isn't counted). When the timeout ends, what went behind it is shown, if anything did
  - VoiceOver is unchanged: its braille (`Preset.VoiceOverBraille`) and every speech feed are byte-identical. With `Preset.NVDABraille` off nothing changes
- `NVDASettings.BrailleShowMessages` (`braille.showMessages`: `"disabled"`, `"useTimeout"`, the default, or `"showIndefinitely"`) and `NVDASettings.BrailleMessageTimeout` (`braille.messageTimeout`, 1 to 20 seconds, 4 by default; 0 is the default), validated, overridable by a configuration profile, saved and reverted by NVDA+Control+C / NVDA+Control+R. Disabled shows no message, live region text included; Show indefinitely keeps one until the next thing shown after a key
- The settings dialog's Braille panel has NVDA's "Show messages" combo box (Disabled / Use timeout / Show indefinitely) and "Message timeout (sec)" spin control (1 to 20, enabled with Use timeout alone, `onShowMessagesChange`), both disabled with the braille mode on speech output (`BrailleSettingsSubPanel`'s follow cursors group)

### Changed
- NVDA+Alt+K's pending automatic scroll waits `BrailleMessageTimeout` seconds, and not at all with Show messages Disabled (`script_toggleBrailleAutoScroll`); with the defaults it is the same 4 seconds; with a display, once the wait ends the scrolling is on, so pressing again says it was disabled, and any message shown stops it (`braille.handler.message`)
- README: "NVDA braille display output", the "Braille" keys and the settings dialog's Braille panel; the agent's prompt (with `NVDABraille` on, and the message settings when they differ from the defaults)
- Tests: `TestNVDABrailleKeys` (each key's braille message; the timeout, a key's dismissal, Show indefinitely, Disabled), `TestSettingsPanelBraille`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestE2ENVDABrailleOutput` ("no next heading", "Pass next key through", "Focus mode" / "Browse mode", Show messages Disabled)

## [0.389.0] - 2026-12-22

### Added
- NVDA's braille display output, opt-in: `Preset.NVDABraille` (off by default: with it off every feed, golden and result is byte-identical) and `session.SetNVDABraille`, the counterpart of `Preset.VoiceOverBraille`. With it on, what NVDA reports on focus, in browse mode (by line, quick navigation, a focus change, say all), with its review cursor (its line, object navigation) and for a live region is also shown as NVDA's braille: an announcement with the new `preset.Announcement.NVDABraille` set, in neither reader's feed, rendered by `DescribeAnnouncement` as "NVDA braille: …" after NVDA's feed. Before, NVDA had no braille output, so testing `aria-brailleroledescription` gave it nothing
  - Worded as NVDA's braille, from its source, the tables in one place (`preset/nvda_braille.go`): `braille/labels.py`'s `roleLabels` ("btn", "lnk", "edt", "chk", "rbtn", "cbo", "lst", "dlg", "mnuitem", "tvitem", "gra", "prgbar", …), `positiveStateLabels` / `negativeStateLabels` (checked "⣏⣿⣹", not checked "⣏⣀⣹", half checked "⣏⣸⣹", "sel" / "nsel", …) and `landmarkLabels` ("lmk navi"); `braille/regions/properties.py`'s `getPropertiesBraille` order (name, value, states, role, error message, description, details, keyboard shortcut, position, current, placeholder), with "h2" for a heading, "vlnk" for a visited link, "mslst" for a multi-select list and a browse mode list's item count ("lst3"); "lst end" where a container ends on a browse mode line
  - The author's `aria-brailleroledescription` replaces the role: Chromium's IA2 attribute `brailleroledescription`, read by `Ia2Web._get_roleTextBraille` on focus and kept by `virtualBuffers/gecko_ia2.py` in browse mode; the session reads it from the DOM, the focus ancestors' too. `aria-braillelabel` is never used, as NVDA's source has no reference to it: `<button aria-braillelabel="OK" aria-brailleroledescription="bttn">Okay</button>` shows "Okay bttn" for NVDA, while VoiceOver's display still shows "OK bttn"
  - On focus the display starts at the first new focus ancestor (`braille.focusContextPresentation`'s default "changedContext"), menus included; the focused object changing shows it again
  - Live region text is brailled as a message (`nvdaControllerInternal_reportLiveRegion`; not asleep, and `reportDynamicContentChanges` (NVDA+5) turns it off with the speech)
  - `braille.tetherTo` (NVDA+Control+T) decides what it follows; with the braille mode on speech output (NVDA+Alt+T) nothing is added. NVDA+Control+T, NVDA+Alt+T, NVDA+Alt+K, NVDA+Alt+L and NVDA+Alt+J no longer say there is no braille display when it is on. NVDA+Control+A stays not simulated
  - Not simulated: the display's width, NVDA's other braille messages (`ui.message`), the caret and selection on the display, formatting
  - VoiceOver is unchanged: its braille output and every feed are byte-identical

### Changed
- README: the preset field list, a "NVDA braille display output" entry, and NVDA's "Braille" keys; the agent's prompt (with the setting on)
- Tests: new `TestNVDABrailleRoleLabels`, `TestNVDABrailleStateCells`, `TestNVDABrailleRoleDescription` (with `aria-braillelabel` ignored), `TestNVDABrailleFocusContext`, `TestNVDABrailleFields`, `TestDescribeAnnouncementNVDABraille`, `TestNVDABrailleKeys`, `TestE2ENVDABrailleOutput` (focus, browse mode line, quick navigation, review, live region, tether)

## [0.388.0] - 2026-12-22

### Added
- VoiceOver's braille display output (`Preset.VoiceOverBraille`) follows what Apple documents as VoiceOver's default (vo15607), where it showed only the spoken parts of the one item under the cursor. Off, every feed, golden and result is byte-identical
  - Multiple items: "By default, VoiceOver shows multiple items on a braille display and not just where the VoiceOver cursor is focused". The line is the items VO+ArrowLeft / VO+ArrowRight walk through on the same visual line of the page as the cursor's (their line boxes overlapping), each its text and role word with `aria-braillelabel` / `aria-brailleroledescription` swapped in, joined by one blank cell. With `<a>Home</a> <button aria-braillelabel="OK" aria-brailleroledescription="btn">Okay</button> <a>News</a>` on one line, VO+ArrowRight onto the button shows "Home link OK btn News link"
  - The cursor: "In multi-item mode VoiceOver raises dots 7 and 8 to indicate the position of the VoiceOver cursor". The braille announcement has a second row, after a newline, of `⣀` (dots 7-8) under the cursor's item's cells, which `DescribeAnnouncement` lines up under them. A focused text field's insertion point is dot 8 (`⢀`) under the cell before it and dot 7 (`⡀`) under the cell after it
  - Word wrap: "VoiceOver wraps long words that don't fit on the current braille line to the next line, which is displayed after you pan". A window never ends inside a word (`preset.VoiceOverBrailleWindows`). The display shows the window the cursor (or insertion point) is in, as it "pans when necessary to follow" the cursor
  - A text field's insertion point is read when focus lands in it; moving the caret or typing afterwards doesn't refresh it. On focus the cursor's item is worded as its neighbours are (name, then role word), not as the focus speech with its context. A line reads at most 20 items each side of the cursor's item, to bound the per-item page reads (not the focus cost: with the display on, each focus change also reads the whole VoiceOver tree, about 0.5-1.2 s per Tab press on a page of 4,000 items against 0.17-0.2 s with it off). Panning past a line cut at 20 items goes on with the rest of that line
  - Panning crosses lines, "even wrapping to the previous or next line": Dot 5 + Space past a line's end shows the next line, Dot 2 + Space past its start the previous one. It says nothing and doesn't move the VoiceOver cursor. This replaces "moving on to the next/previous item isn't simulated". At the page's first or last line the display stays
  - `Preset.VoiceOverBrailleLayout` (`session.SetVoiceOverBrailleLayout`), VoiceOver Utility > Braille > Layout (cpvoubralayout), each on by default: `SingleItem` turns "Show multiple items" off ("only the item in the VoiceOver cursor is shown", the line as before, no dots 7-8), `CursorDotsOff` turns "Use dots 7 and 8 to indicate VoiceOver cursor" off, `WordWrapOff` turns "Use word wrap" off. Auto Advance Duration isn't simulated
  - Confidence: the quoted behaviour is Apple's; the rest stays low, in `voBrailleTable` (`preset/voiceover_braille.go`): 40 cells, uncontracted, one blank cell between items, the dots row's characters
  - NVDA is unchanged: its braille keys and speech stay as they are, and nothing here reaches its feed

### Fixed
- VoiceOver's braille display: on focus, the ancestor context VoiceOver speaks with the element has its `aria-braillelabel` / `aria-brailleroledescription` substituted too, not only the focused element's. Focus on a button in `<div role="group" aria-label="Sort by" aria-brailleroledescription="grp">` shows "grp" where VoiceOver says "group". This removes the known limit

### Changed
- README: "Braille display output" and Braille Keyboard Input's panning describe multi-item lines, dots 7-8, word wrap, line-crossing pans and the Layout settings; the agent's prompt (with the setting on) too
- Tests: `TestVoiceOverBrailleLine`, `TestVoiceOverBrailleSubstitutions`, `TestVoiceOverBrailleWindow` (word wrap), new `TestVoiceOverBrailleItems`, `TestVoiceOverBrailleContextSubstitutions`; `TestVOBraillePanned`, new `TestVOBraillePannedLines`; `TestE2EVoiceOverBrailleFocusWording`, `TestE2EVoiceOverBrailleOutput` (a multi-item line, cursor dots, line-crossing pans, a group's context, a text field's insertion point); `TestDescribeAnnouncement` has a dots row

## [0.387.1] - 2026-12-21

### Fixed
- VoiceOver says Chromium's words for the WAI-ARIA Graphics roles, which had no role word: `role="graphics-document"` is a "graphics document", `role="graphics-object"` a "graphics object", `role="graphics-symbol"` a "graphics symbol" (`IDS_AX_ROLE_GRAPHICS_DOCUMENT`, `_OBJECT`, `_SYMBOL`, which `accessibilityRoleDescription` returns for them, `ax_platform_node_cocoa.mm`, `browser_accessibility.cc`). `<svg role="graphics-document" aria-label="Sales chart">`, said "Sales chart" alone and never reached by the VoiceOver cursor, is "Sales chart", "graphics document" on the cursor and in the Item Chooser
  - A graphics-document and a graphics-object are `AXGroup`s to VoiceOver: groups to the VoiceOver cursor (`preset.VoiceOverGroupRoles`), their word said named or not, one item (in the Item Chooser too) when nothing in them is
  - A graphics-symbol is an `AXImage` (`nativeRoleFromAXRole:`; Chromium's `IsImage`), so VoiceOver counts it as an image (`voIsImage`): Navigate Images (an unnamed one skipped "With Descriptions"), the rotor's Images list, single-key Quick Nav I and VO+Command+G find it, as "Star", "graphics symbol"
  - Medium confidence, from the source: no recording of VoiceOver saying them was found
  - NVDA is unchanged
- README: VoiceOver's wording section names the three roles
- Tests: `TestAnnounceRoles` has the three roles; new `TestE2EVoiceOverGraphicsRoles`

## [0.387.0] - 2026-12-21

### Added
- VoiceOver's braille display output, opt-in: `Preset.VoiceOverBraille` (off by default: with it off every feed, golden and result is byte-identical) and `session.SetVoiceOverBraille`. With it on, each item the VoiceOver cursor or focus lands on, VoiceOver speaking it, is also shown on a simulated refreshable braille display (Apple's vo15607, vo15620, vo15621): an announcement with the new `preset.Announcement.Braille` set, in neither reader's feed, rendered by `DescribeAnnouncement` as "VoiceOver braille: …" after VoiceOver's feed
  - The line is the parts VoiceOver speaks, joined by spaces, sounds left out, with the name replaced by the element's `aria-braillelabel` and the role word by its `aria-brailleroledescription` when present, as Chromium gives VoiceOver both verbatim for braille alone (`kAXBrailleLabelAttribute` / `AXBrailleLabel`, `kAXBrailleRoleDescriptionAttribute` / `AXBrailleRoleDescription`, `ax_platform_node_cocoa.mm`). The session reads them from the DOM into `preset.AXState.BrailleLabel` and `BrailleRoleDescription` (not in the JSON). `<button aria-braillelabel="OK" aria-brailleroledescription="btn">Okay</button>` reached by VO+ArrowRight says "Okay", "button" and shows "OK btn"
  - Braille Keyboard Input's panning chords (d+Space / k+Space) move the display 40 cells along that line, saying nothing, where they said there was no braille display to pan (still so with the setting off)
  - Known limit: on focus only the focused element's own attributes are substituted, not those of the ancestor context VoiceOver speaks with it
  - Confidence: the two attributes high (Chromium's code); the rest low, as Apple prints no cell contents or role abbreviations, kept in one table (`preset/voiceover_braille.go`): Default Braille Verbosity High (cpvouverbbraille), one cell a character, a 40-cell display, no status cells (optional, cpvoubrastatus); verbosity and status cells can't be set
  - NVDA is unchanged: its braille keys stay as they are, and neither attribute reaches its speech
- The README's preset field list, its Braille Keyboard Input panning and a "Braille display output" entry, and the agent's prompt (with the setting on) describe it
- Tests: `TestVoiceOverBrailleLine`, `TestVoiceOverBrailleSubstitutions`, `TestVoiceOverBrailleWindow`, `TestVOBraillePanned`, `TestE2EVoiceOverBrailleOutput`; `TestDescribeAnnouncement` has braille cases

## [0.386.22] - 2026-12-21

### Fixed
- VoiceOver echoes the text a script puts into or takes out of the focused text field with no key (`VALUE_IN_TEXT_FIELD_CHANGED`), which was silent: a `.value` set on a text input or a textarea, `setRangeText`, `execCommand('insertText')`, a contenteditable editor changed by script, an inline autocompletion or input mask a timer applies. Chromium on macOS diffs every changed editable's old and new value by their common start and end (`OnAtomicUpdateFinished`, `computeTextEdit`) and posts the text inserted and deleted with the value changed notification (`AXTextEditTypeTyping` for one inserted character, `AXTextEditTypeInsert` for more, `AXTextEditTypeDelete`), whatever caused it and with no focus check. VoiceOver says it as it says a key's: `el.value = 'Hello'` on an empty field says "Hello"; `el.value = ''` on "abc" says "abc" ("delete", "abc" with "When deleting text: Speak", the delete tone with Play Tone, nothing with Do Nothing); one character put in is echoed as typed; through VoiceOver's punctuation, numbers and pronunciation. A password field plays `(sound: secure character)` for each character put in, nothing for one taken out. Apple prints no words: medium-low confidence; "delete" stays in `voWords`
  - The page side wraps the text fields' `value` setters, `setRangeText` and `document.execCommand`, and watches the focused contenteditable's mutations, queuing a text entry with the field's text before the change; text a key typed, deleted or pasted (a trusted `input` event outside `execCommand`) is queued as already heard
  - `voScriptEdit` (`session/voiceover_editing.go`) diffs the field now against the text VoiceOver last heard (`voTextEdit`), refreshed around each key it echoes, so a change a key's handler made (an input mask) is said once, in the key's echo; else against the page's text before the change
  - NVDA is unchanged: `EditableTextWithAutoSelectDetection.event_valueChange` says nothing, and the entry is VoiceOver's alone

### Changed
- README §"Focus stayed on the same element": VoiceOver's echo of a script's text change replaces "what VoiceOver says for `VALUE_IN_TEXT_FIELD_CHANGED` isn't known"
- New tests: `TestVoTextEdit`, `TestVoiceOverScriptEcho`, `TestE2EVoiceOverScriptTextEdit`; updated: `TestE2ENVDAPropertyStateChange` (a text field's value set says "abc" to VoiceOver), `TestE2EVoiceOverBrailleKeyboardInput` (its field cleared by script says "abc")

## [0.386.21] - 2026-12-21

### Fixed
- NVDA: a switch between browse and focus mode caused by focus moving now plays its sound (or says "Focus mode" / "Browse mode" with `PassThroughAudioIndication` off) after the focus speech, not before it, as browse mode's `event_gainFocus` speaks the focus and `_set_selection` queues `reportPassThrough` "so that it will be spoken after the actual content". Tab onto a field from browse mode gives `["Name" "edit" "blank" "(sound: focus mode)"]`, Tab off it `["Go" "button" "(sound: browse mode)"]`; so do an active descendant moving onto a grid row or cell and a field focused in a `role="document"`'s own document. A switch from a command (NVDA+Space, Enter activating an element, Alt+ArrowDown, Escape), a page load or tab switch, and a return from an inner document still report the mode first. VoiceOver is unchanged

### Changed
- README: a switch caused by focus moving is reported after the focus speech, one from a command first
- Updated tests: `TestE2ENVDAActiveDescendantGridPassThrough`, `TestE2EBrowseModeSwitching`, `TestE2EEmbeddedApps`, `TestE2EBrowseTabPanel`, `TestE2EMenuStartFocus`, `TestE2ENVDAContentEditablePassThrough`, `TestE2EActiveDescendantComboBox`, `TestE2EShadowDOMChanges`, `TestE2EVoiceOverTrackpadCommander`, `testdata/select.golden`, `testdata/select_linux.golden`

## [0.386.20] - 2026-12-21

### Fixed
- NVDA reads only the first drawn line of the page's root text when it speaks the document as focus in focus mode (focus lost, a page load with browse mode off on load, coming back to a tab, returning from NVDA's or Chrome's dialogs, NVDA+Tab with nothing focused). Before, a long bare text run directly in the body, followed by a block, was read whole even when it wrapped over several lines on screen. NVDA reads the root's text by line through `IA2TextTextInfo` (`IA2_TEXT_BOUNDARY_LINE`). Chromium maps that to `kLineStart` (`ax_platform_text_boundary.cc`), whose lines come from layout's inline text boxes, so the line ends where the text wraps. `docMarkWrap` in `session/doctext.go` measures the first line's text and inline children on the page with a DOM Range and `getClientRects()`, and cuts the line at the first one drawn below it. The existing rules are kept: the line stops at a block child or a line break, and a block child that comes first is the line alone. VoiceOver is unchanged
- The first line's bottom is the largest bottom seen on it, and a box counts as on a later line only when its top is at or below it, so a raised or lowered inline box (`vertical-align`) that starts on the first line stays on it. One page call walks the DOM for it, not one call per piece
- Tests: `TestDocFirstLine` has wrapped cases; new `TestDocLineHead`, `TestE2EFocusLostWrappedInlineBoxes` and `TestE2EFocusLostWrapped` (a `width: 10em` body: "Wrapped", "document", then the first drawn line)

## [0.386.19] - 2026-12-21

### Fixed
- ARIA a custom element sets through its `ElementInternals` is read as Chromium reads it (`AXObject::AriaAttribute`, which falls back to `GetInternalsAttribute` when the content attribute is absent). Until now agb read `role`, `aria-current`, `aria-sort`, `aria-live`, `aria-atomic`, `aria-relevant` and `aria-busy` from attributes only, so for such elements:
  - `internals.ariaCurrent = 'page'` was never said: a focused element's now is (NVDA "Home", "link", "current page"; VoiceOver "current page", "link", "Home"), and so is a focus ancestor's as focus enters it ("Size", "grouping", "current step") and browse mode's ("link", "current page", "Home"), with a header's `ariaSort`
  - an element whose internals make it `role = 'status'` (or set `ariaLive`, `ariaAtomic`) was no live region, so its changes were silent in both feeds; now "Saved" is heard from both, by each reader's rules, and VoiceOver's "Toggle announcements for web region" can silence it
- The page side keeps each element's internals where its `attachInternals` hook already noted them, and reads those attributes through one accessor (`ariaOf`, exposed as `window.__aclioAnnouncer.aria`): `roleOf`, `regionOf`, `liveArea`, `isRegionRoot`, the region lookups by selector (which now take the elements with internals too) and the batch's node attributes, so `liveRegionOf`, `nvdaOwnAtomic` and the other rules see them. `focusedElementJS`'s `currentOf` / `sortOf` use it; `contextAttributes` and browse mode's `pageDOMOf` ask it for custom elements without the attribute (`session/internals.go`). A content attribute still wins
- The README says so, and that internals made before the page side started, or read while the session isn't announcing, can't be seen
- New tests: `TestE2EInternalsCurrent`, `TestE2EInternalsLiveRegion`, `TestE2EInternalsBrowseCurrent`, `TestE2EInternalsContextCurrent`

## [0.386.18] - 2026-12-21

### Fixed
- NVDA live regions: a changed name or description is spoken whatever its source, not only for `aria-label` and `aria-description`. A name changed through `alt`, `title` or `aria-labelledby`, a description changed through `title` or `aria-describedby`, and a text change inside an element an `aria-labelledby` / `aria-describedby` points to (even outside the region, Blink's `AXRelationCache::UpdateRelatedText`) used to be silent. So `img.alt = 'Done'` now says "Done", a new `title` on `<button>x</button>` says it as the description, and `setAttribute('aria-describedby', 'dd')` says the hint's text
  - The page's live-region observer also watches `alt`, `title`, `aria-labelledby` and `aria-describedby`. It keeps records inside elements that an element in a live region refers to, and it records those elements whole along with the `id`, `aria-labelledby`, `aria-describedby` and `href` attributes
  - `nvdaLiveSpoken` compares each element's computed name and description before and after the batch, in Blink's order (`aria-labelledby`, `aria-label`, an image's `alt`, contents, `title`; `aria-describedby`, `aria-description`, then `title` when it isn't the name or the text). It speaks a name change only when the name doesn't come from contents, as Chromium fires `EVENT_OBJECT_NAMECHANGE` only then (`browser_accessibility_manager_win.cc`). It speaks a description change whenever the description differs. Descriptions come before names, and an object whose name changed has no text events, as in Chromium. Removing a button's `aria-label` so its name falls back to its text still says nothing
  - VoiceOver is unchanged: it skips the new records, as it does `aria-label` and `aria-description`
  - A referred element added, removed or whose `id` moves (`innerHTML` replacing it, an `id` set on another element) counts too, as Blink's `MaybeNewRelationTarget` does: the page also watches `id`, and Go notes the referrers of the old and the new `id`
  - An element whose name changed and doesn't come from contents loses its text events whether or not NVDA speaks the name change (an "additions" only region, an emptied name). A name or description change on an input button, checkbox or image is spoken; only editable objects (text fields, textareas) are skipped

### Changed
- The README's NVDA live region "Names" bullet, now "Names and descriptions", describes this
- New tests: `TestNVDALiveName`, `TestNVDALiveRefsMoved`, and `TestNVDALiveSpoken` cases (alt, title as name and as description, `aria-describedby` set, a labelledby / describedby target's text changed, `aria-label` removed, name and description together). New `TestE2ELiveRegionRules` cases: the issue's three cases ("alt changed", "title changed: the description", "aria-describedby set"), "aria-labelledby target changed outside the region", "aria-label removed: name from contents", "aria-labelledby target replaced outside the region", "id moved to another element", "title on an input button", and the two name-change cases ("name changed, text events dropped, additions only" and "name emptied, text appended")

## [0.386.17] - 2026-12-21

### Fixed
- NVDA's browse mode treats a `<dl>` description list as a list, as Chrome exposes it to NVDA (Chromium's `DescriptionList`, which has no ARIA role, is `ROLE_SYSTEM_LIST` with no IA2 role, read-only by default). L and Shift+L found only a list or list box, by the ARIA role, so they skipped a `<dl>` ("no next list"); they now match NVDA's buffer role, LIST, as gecko_ia2's list search does. Entering a `<dl>` says "list with 4 items", its items counted as NVDA's `_childcontrolcount` counts them (its `<dt>`s and `<dd>`s; a plain `<div>` around a pair is ignored by Chromium, so isn't one), and leaving it "out of list"; the container keys take it as a container. Focus speech and focus ancestors have it as NVDA's list too, and NVDA+F1 reports LIST (`preset.NVDARoleName`). NVDA's Elements List has no lists, so it is unchanged; so is VoiceOver, whose buffer reads a `<dl>` itself (`VoiceOverBufferCategory` keeps it layout)

### Changed
- The README's quick navigation paragraph describes L and the `<dl>`
- New tests: `TestE2EQuickNavDescriptionList`, `TestNVDARoleNameDescriptionList`; updated: `TestNVDABrowseEnter`

## [0.386.16] - 2026-12-21

### Fixed
- NVDA now switches to focus mode on a contenteditable that has no `role="textbox"`, such as a plain `<div contenteditable>` editor, `<p contenteditable>` or `<h2 contenteditable>`. NVDA's `browseMode.shouldPassThrough` checks the EDITABLE state, whatever the role and before the focusable and read-only checks. Chromium gives that state to everything inside a contenteditable (`IA2_STATE_EDITABLE`). agb used to decide by the role alone, so it stayed in browse mode: Tab to the editor said `"Notes" "Hello"` with no sound, and `a` ran quick navigation ("no next annotation") where it should type. `shouldPassThroughNVDA` now uses Chromium's editable state too (`editableStateNVDA`). As in Chromium, that state is cleared on a focusable tree item or list box option and on a native `<select>`'s popup and options. The fix covers focus changes, page load, embedded objects and caret moves with `AutoPassThroughOnCaretMove`
- Enter or Space on a contenteditable's text in browse mode focuses the editor and switches to focus mode, with its sound and then the editor's focus speech. Before, nothing happened. The innermost element there, a `<p>` in the editor, can't take focus, so `activate` now focuses the focusable element at the cursor (the editing host), as NVDA's `_focusLastFocusableObject` does before `_activatePosition`

### Changed
- The doc comments on `NVDAShouldPassThrough` and `NVDAShouldPassThroughOnActivate`, and the README's browse mode switching paragraph, now say that any editable element switches
- Tests: new `TestE2ENVDAContentEditablePassThrough` (Tab, typing and Enter on a contenteditable `div`, `p` and `h2`); updated `TestNVDAShouldPassThrough` and `TestNVDAShouldPassThroughOnActivate` (contenteditable generic, paragraph and heading cases; disabled, read-only and cleared-state cases)

## [0.386.15] - 2026-12-21

### Fixed
- NVDA: a `<canvas>` without fallback content is a graphic, as Chromium gives it NVDA (ROLE_SYSTEM_GRAPHIC, with IA2_ROLE_CANVAS only when `kCanvasHasFallback` is set, which Blink's `CanvasHasFallbackContent` sets for a canvas with any DOM child, white space too). It was a "canvas" on focus and a section in browse mode, where a named one wasn't read and G said "no next graphic":
  - on focus and NVDA+Tab, `<canvas aria-label="Chart">` is "Chart", "graphic"
  - in browse mode it is a single-line graphic, its name its text: "graphic", "Chart" by line, "Chart", "graphic" by G; inside a link it is a graphic of its own ("same page", "link", "graphic", "Pie", "Pie chart")
  - a canvas with fallback content stays a "canvas" (IA2_ROLE_CANVAS), layout in browse mode, its content read; so is a canvas focus is inside. NVDA+F1 gives it IA2_ROLE_CANVAS
  - object navigation, the mouse and NVDA+F1's role line (`objectElement` in `session/review.go`, and the Windows review paths that use it): a canvas is a graphic, or a canvas with fallback content, where it was a section ("Chart", "graphic"; "Sales", "canvas")
  - `preset.AXState.CanvasFallback` (set by the session from the DOM) tells the two apart
- VoiceOver is unchanged

### Changed
- The README (Roles; Outputs, abbreviations, videos, audio, embedded objects, canvases and option groups) describes it
- New tests: `TestNVDABrowseCanvas`, `TestE2EQuickNavGraphicCanvas`; updated: `TestAnnounceNVDARoles`, `TestVoiceOverRoleWords`, `TestE2EVoiceOverRoleDescriptions`, `TestE2ENVDADevInfo`

## [0.386.14] - 2026-12-21

### Fixed
- Read only is no longer lost where the tree CDP gives leaves it out. CDP has the `readonly` property only for a grid, a grid cell, a text field, a column or row header and a tree grid (`RoleAllowsReadonly`), while Chromium gives screen readers its read-only restriction on any role (`AXNodeObject::Restriction`). The session now works it out from the DOM as `Restriction` does, for the focused element, its active descendant and browse mode's fields (`domReadOnly`), and adds it to CDP's:
  - a `<textarea>` or an `<input>` of a text-field type (text, search, email, tel, url, password, number; not a date or time input, as in Chromium) with `readonly`, whatever its `aria-readonly` says. A read-only search field now says "Search edit read only cats" to NVDA. A read-only number field stays "Qty spin button 3" on focus (NVDA's `processAndLabelStates` keeps READONLY only for an edit field and a check box), and says "read only" for NVDA+Tab
  - otherwise `aria-readonly` (any value but "false", empty or "undefined") on a role that supports it (`ui::IsReadOnlySupported`): a check box, combo box, list box, menu item check box or radio, radio button, radio group, search box, slider, spin button, switch, text field, grid, tree grid, and the date, time and colour inputs (an ARIA check box with `aria-readonly="true"` now says "Agree check box not checked read only" to NVDA); not with a `contenteditable` attribute that makes the element editable
  - never when disabled
  - neither NVDA nor VoiceOver treats a read-only search or number field as editable any more (`preset.NVDAEditable`, `preset.VoiceOverEditable`): typing in it isn't echoed
- Browse mode no longer takes `aria-readonly` on a role that doesn't support it (a button, tab, tree, option, …), which Chromium ignores: the F quick navigation key now finds such a button, tab or tree

### Changed
- The README's `Focused` and quick navigation passages and `preset.AXState`'s doc comment describe it
- New tests: `TestDOMReadOnly`, `TestE2EReadOnlyFields`; `TestAnnounceNVDARoles` has a read-only search field, number field and check box

## [0.386.13] - 2026-12-21

### Fixed
- Alt+F4 (no other modifier), Windows' close key, now closes the active window that isn't the page exactly as Escape or Cancel does there, with the same outcome and NVDA speech (it did nothing, or was "not simulated"): NVDA's Elements List, its Find dialog and "0 matches" box, the settings dialog (dropping unsaved changes), the speech dictionary, symbol pronunciation, Input Gestures and Configuration Profiles dialogs and the dialogs they open (Close where that is the escape button), their message boxes (the fallback action), its message windows and Log Viewer, the Exit dialog (Cancel) and the "Factory Defaults Restored" box (Undo). A wx dialog's close handler is its Cancel / escape button (`settingsDialogs.py`'s `wx.ID_CANCEL`, `EscapeId`), and `gui.message.MessageDialog._onCloseEvent` takes Escape's fallback action: the screen curtain's warning has none, so there Alt+F4 does nothing, as Escape. While the Input Gestures dialog waits for a gesture, Alt+F4 is captured as any key
- Chrome's JavaScript dialogs close on Alt+F4 as on Escape (alert dismissed, confirm and prompt cancelled, `beforeunload` staying on the page), and so do Windows' Open dialog (no file chosen; its "File not found" box back in File name) and Color dialog (the input keeps its colour), and Chrome's permission prompt (closed unanswered). VoiceOver hears what it hears after Escape, the page's focus again, with no new wording
- On the page, Alt+F4 would close Chrome's window: the result says it isn't simulated, and the page gets no keydown. Input help still only names it ("alt plus f 4"). The Mac's Option+F4 is unchanged. In NVDA's menu and the settings dialog's popup menus Alt+F4 is reported as not simulated (the menu stays open): NVDA's menu is popped up from its hidden main frame, whose close handler is `onExitCommand`, so where the key would end up is unknown
- Each window's key help mentions Alt+F4 next to Escape, as do the README and `agent/SCREEN_READER.md`
- New test: `TestJSDialogAltF4`; updated: `TestSpeechDictDialog`, `TestSymbolsDialog`, `TestProfilesDialog`, `TestInputGesturesDialog`, `TestE2EJavaScriptDialogs`, `TestE2EFileChooser`, `TestE2EColorChooser`, `TestE2EElementsList`, `TestE2EFind`, `TestE2ENVDASettingsPanels`, `TestE2ENVDAMenu`, `TestE2ENVDASpeechDictDialogs`, `TestE2ENVDASymbolsDialog`, `TestE2EInputGesturesDialog`, `TestE2ENotifications`

## [0.386.12] - 2026-12-21

### Fixed
- NVDA now says a combo box's typed popup: "opens list", "opens dialog", "opens grid" or "opens tree". Until now every popup word was dropped on every combo box, but NVDA's `processAndLabelStates` drops only the generic HASPOPUP there (`aria-haspopup` `true` or `menu`), after `Ia2Web._get_states` has mapped IA2's `haspopup` to the typed states (`aria.ariaHaspopupValuesToNVDAStates`). So `<div role="combobox" aria-label="Size">Large</div>` is "Size", "combo box", "Large", "collapsed", "opens list" (with no `aria-haspopup`, or `"false"`, Chromium's implicit listbox, as `ComputeHasPopupForSerialization` gives it), and with `aria-haspopup="dialog"`, "Date", "combo box", "collapsed", "opens dialog". This applies on focus, on state changes, as focus enters one, in browse mode and in the Elements List. A native `<select>` (menu), `aria-haspopup="true"` or `"menu"`, and a combo box with `aria-autocomplete` in focus mode (not in browse mode, whose buffer keeps the popup: gecko_ia2 maps it with no AUTOCOMPLETE check) still say no popup. The combo boxes of NVDA's own dialogs (settings panels, Find, the symbols, profiles, synthesizer and exit dialogs) are MSAA objects with no IA2 `haspopup`, so they are marked `Win32` and stay silent about it too. VoiceOver is unchanged
- New test: `TestNVDAComboBoxPopup`; updated: `TestAnnounceNVDARoles`, `TestE2ECollapseOrExpand`, `TestE2EGraphicInLink`

## [0.386.11] - 2026-12-21

### Fixed
- NVDA's live regions: when an element's `aria-label` and its text change in the same batch (a Play/Pause toggle), NVDA spoke the new name twice, once as inserted text and once as the name change. Chromium fires no text event on an object whose name changed and doesn't come from its contents (`BrowserAccessibilityComWin`), so only the name change is spoken now. The name is compared before and after the batch (the old `aria-label`, else the element's contents, against the new `aria-label`), so it also applies to text in a roleless inline child (`<button aria-label><span>…`), and an `aria-label` set equal to the old name from contents keeps the text spoken. An `aria-label` removed, or on a generic `<div>` / `<span>`, leaves the text spoken as before
- NVDA's live regions: an `aria-label` or `aria-description` written more than once in a batch spoke the new value once per write; it is now spoken once per element, by its value before the batch and now (A to B and back to A says nothing)

### Changed
- The README's NVDA live region rules and the `livenvda.go` header comment describe it
- New tests: `TestNVDALiveSpoken` "a name and text change together" and "a name changed twice in a batch is spoken once", "the text in an inline child of the renamed button" and "a label equal to a name from inline children", `TestE2ELiveRegionRules` "aria-label and text changed", "button text changed", "label equal to the old name from contents" and "aria-label and inline child text changed"

## [0.386.10] - 2026-12-21

### Fixed
- NVDA: Escape with focus in a `role="application"` (or a dialog in one) reaches the page, with nothing said and focus mode kept. Until now it was taken for leaving the focus mode NVDA entered by itself: it played "(sound: browse mode)", never reached the application, and the arrows after it read the outer document. An application has no tree interceptor (`ChromeVBuf.__contains__`), so browse mode's `script_disablePassThrough` is never found there
- NVDA: NVDA+F7 in an application is unbound, as browse mode's Elements List script isn't there; until now it opened the page's Elements List. It opens again once NVDA+Space makes the application a browse mode document of its own
- New test: `TestE2EEmbeddedAppKeys` (Escape and ArrowDown reach the application, checked with its key log; NVDA+F7; Escape after NVDA+Space twice)

## [0.386.9] - 2026-12-21

### Fixed
- VoiceOver: a description from `aria-describedby` targets whose text Chromium computes (an `<img>`'s `alt`, a nested label) or that are set by element reflection (`ariaDescribedByElements`) was taken for another source ("other"), so it was the help tag, left out of focus speech and spoken last in the hint. It now counts as from `aria-describedby`, as Blink's `kRelatedElement`, which Chromium on macOS gives VoiceOver as the description: `<a aria-describedby="newwin">Docs</a><img id="newwin" alt="opens in a new window">` says "link", "Docs", "opens in a new window". The source is now told by the tree's `describedby` relation (CDP's related nodes, those Blink takes the text of) instead of a DOM check of the targets' text and `aria-label`. NVDA is unchanged. Targets set only on `ElementInternals` aren't in CDP's relation and still count as another source
- The README's VoiceOver descriptions paragraph says the tree gives the relation, not the source
- New tests: `TestE2EVoiceOverDescribedByRelation` (an `<img alt>` target, `ariaDescribedByElements`, an empty target next to a title), `TestAXFromNodeDescribedBy`; updated: `TestDescriptionFrom`

## [0.386.8] - 2026-12-21

### Fixed
- NVDA keeps "collapsed"/"expanded" on a menu item whose `aria-haspopup` is `dialog`, `listbox`, `grid` or `tree` ("Settings… collapsed opens dialog"; it said "Settings… opens dialog"), in focus speech, browse mode, the Elements List and on a state change. As NVDA's `processAndLabelStates` does, only the generic popup (`true` or `menu`, said "subMenu") drops them; `Ia2Web._get_states` has made the others `HASPOPUP_DIALOG`, `HASPOPUP_LIST`, `HASPOPUP_GRID` and `HASPOPUP_TREE`. A query (NVDA+Tab) says them for every value, as before. VoiceOver is unchanged
- The README's NVDA States and NVDA+Tab passages say which menu items drop the state
- New test: `TestNVDAMenuItemPopupExpanded`

## [0.386.7] - 2026-12-21

### Fixed
- NVDA names a whitespace character by its own symbol, as `getSpellingSpeech` takes `processSpeechSymbol`'s name: moving by character onto a tab (in a text field, or in a `<pre>` in browse mode) says "tab", not "space". `charName` no longer folds every Unicode space into a space, so the character at the caret, a one-character word, typed echo, a single selected character and a normalized character's parts follow suit: a space or no-break space is still "space", a lone selected line feed "line feed", and whitespace without a symbol (an em space) its normalized form ("space normalized", as before) with Unicode normalization on, NVDA's default, or the character itself with it off
- New test: `TestE2ETabCharacter`; updated: `TestCaretUnits`, `TestSelectionWords` (tab, line feed, no-break space and em space), `TestSpellItemsLocale` (a localized tab)

## [0.386.6] - 2026-12-21

### Fixed
- NVDA browse mode: B and F, and the Elements List's Buttons and Form fields, no longer find a colour input (`<input type="color">`). Chromium gives NVDA's buffer its IA2 role, IA2_ROLE_COLOR_CHOOSER (not editable), which neither gecko_ia2's button search (PUSHBUTTON, BUTTONMENU, IA2_ROLE_TOGGLE_BUTTON) nor its formField search takes; the session matched the ARIA stand-in role `button` it reports for the input. B now matches NVDA's buffer role (`preset.NVDABrowseRole`: a button, menu button, toggle button or switch), and F leaves out ChromeRole `ColorWell` as it does a date or time input. Arrowing onto the input still reads it ("color chooser", its value, its name), and its focus speech is unchanged; VoiceOver is unchanged
- The README's quick navigation and Roles passages say so
- Tests: `TestQuickNavRoleSets` (a colour input for B and F, a toggle, menu and disclosure button for B, date and time inputs for F); `TestE2ENVDAWindowsRoles` (F and B pass the colour input, and the Elements List's Form fields leave it out); `preset/elements_nvda_test.go` no longer has the "Ink; color chooser" case, since a colour input is not listed

## [0.386.5] - 2026-12-21

### Fixed
- "required" was said, and `Focused().required` (and `IA2_STATE_REQUIRED` in the dev info) set, where Chromium exposes no required state: `aria-required="true"` on a role that doesn't support it (a `<button>`: neither NVDA nor VoiceOver says "required" now), and `required` on an `<input type="range">`. The DOM fallback in `focusedElementJS` now drops `aria-required` (CDP's answer is Chromium's own for ARIA widgets) and takes the `required` attribute only on a native control Blink takes it on (`IsRequiredFormControl`): a `<select>`, a `<textarea>`, an `<input>` other than hidden, range, color, button, submit, reset and image. A required native checkbox still says "required". The README and the `preset.AXState` doc say so
- New test: `TestE2ERequiredOnlyWhereExposed`

## [0.386.4] - 2026-12-21

### Fixed
- NVDA said "half pressed" for a toggle button with `aria-pressed="mixed"`, a state NVDA sets only on its UI Automation path. Chromium gives NVDA a half pressed toggle button as `STATE_SYSTEM_MIXED`, NVDA's "half checked", with no pressed state, so NVDA now says "Bold toggle button not pressed half checked" (NVDA+Tab: "… focused not pressed half checked"), as `_processNegativeStates` does
- Browse mode and the Elements List build their states the same way, so a toggle button with `aria-pressed="mixed"` there also said "half pressed" and now says "not pressed half checked" (browse mode by line: "toggle button not pressed half checked Bold")
- On a change, losing a half checked state with no checked state left now says "not checked", whatever the role (`_processNegativeStates`): a toggle button going from half pressed to not pressed says "not checked", to pressed "pressed not checked"; from pressed to half pressed it says "not pressed half checked". Check boxes, tree items and options are unchanged. VoiceOver is unchanged
- The README's NVDA states describe a half pressed toggle button
- New test: `TestAnnounceNVDAMixedToggleButton`; updated: `TestAnnounceNVDARoles`, `TestNVDABrowseEnter`

## [0.386.3] - 2026-12-21

### Fixed
- `<output>` is a live region: Chromium gives an `<output>` without a `role` the role `status` (`ax_node_object.cc`), so it is polite and atomic (`ax_object.cc`, `LiveRegionStatus` and `LiveRegionAtomic`), and changing its text is spoken by NVDA and VoiceOver ("42" for `o.textContent = '42'`, the whole output when only part of it changes). Until now the live region code read only the `role` and `aria-live` attributes, so such a change was silent in both feeds. The page's `roleOf` and Go's `liveRoleOf` now give such an `<output>` the role `status`; an explicit `aria-live` (`off` included), `aria-atomic` or `role` still wins. (An `<output>` with a role Chromium doesn't recognise stays as before.)
- The README's live region rules list `<output>`
- New tests: `TestE2ELiveRegionRules` cases "output is a status", "output's aria-live off wins" and "output is atomic"; `TestLiveRegionOf` cases for an `<output>`

## [0.386.2] - 2026-12-21

### Fixed
- NVDA's Elements List (NVDA+F7), Landmarks: a named region (`<section aria-label>`, `role="region"`) is listed by its name alone ("Sales"), as NVDA lists it, not "Sales; region": NVDA's `aria.landmarkRoles` has no region, so it gives the region no landmark word. A form keeps its word ("Prefs; form", "form")
- New test: `TestE2EElementsListRegions`; updated: `TestNVDAElementsListLabel` (a named region)

## [0.386.1] - 2026-12-21

### Fixed
- NVDA speaks an `aria-roledescription` on the roles it leaves unspoken on focus (`silentRolesOnFocus`: a named option, list item, menu item, tree item or table cell), as `getPropertiesSpeech` does, where its `roleText` wins over the silent-role rule. A focused option "Apple" with `aria-roledescription="fruit"` now says "Apple", "fruit", "not selected", "1 of 3" (until now "Apple", "not selected", "1 of 3"); a menu item "Bold", "formatting command"; a tree item "src", "folder", "collapsed". Say all reads them the same way. A named cell focus enters says its role description too ("Buy milk", "task", then its place). Query (NVDA+Tab) and VoiceOver are unchanged
- The README's NVDA Roles and Table cells paragraphs, and the `focusEnteredNVDA` and `focusCellNVDA` comments, say so
- Tests: new `TestAnnounceNVDARoles` cases (an option, a menu item, a tree item and a list item with a role description) and a `TestAnnounceNVDAContext` case (an entered named cell with one)

## [0.386.0] - 2026-12-21

### Added
- VoiceOver's custom actions for `aria-actions` (Chrome 151 on desktop). Chromium on macOS gives VoiceOver one `NSAccessibilityCustomAction` per `aria-actions` target (`accessibilityCustomActions` in `ui/accessibility/platform/browser_accessibility_cocoa.mm`, keyed on `kActionsIds`; `AriaActions` is stable on Mac). Each action is named by the target's accessible name, and its handler does the target's default action. The simulation now does the same:
  - The session reads the targets Chromium keeps from its tree (the `actions` property: each once, named, clickable, focusable and not ignored; the attribute's IDREFs, or `ariaActionsElements` on the element or its `ElementInternals`). It reads them for the focused element, its active descendant and the item the VoiceOver cursor lands on (`preset.AXState.Actions`, `preset.AXAction`, not in the JSON), as `AXState.AccessKey` is read
  - **VO+Command+Space**'s Actions menu lists one action per target, named by it, after Chromium's standard actions: `<div role="tab" aria-actions="close1">` with `<button id="close1" aria-label="Close">` lists "Press", "Close". Return (or Space) on one focuses its target (it is focusable) and clicks it, as Chromium's default action does; focus moves to the target and the VoiceOver cursor follows it.
  - VoiceOver's hint after the pause has "Actions available" as an item of its own, after the access key and before the help tag (`preset.VoiceOverActionsAvailable`; Apple doesn't print the words: low confidence, VoiceOver's iOS and macOS wording). `VO+Shift+N` reads it
  - VoiceOver Utility's Verbosity > Hints > "When an item has custom actions" is `Preset.VoiceOverCustomActions` (`session.SetVoiceOverCustomActions`, `VoiceOverActivity.CustomActions`, checked by `preset.Validate`). Its values are "speak actions" (the zero value, taken as the default: low confidence, as Apple doesn't print it), "play sound" (`(sound: actions available)` in its place, `preset.VoiceOverActionsSound`, low confidence; "Mute sound effects" silences it) and "do nothing" (left out). With "Speak instructions…" off the item stays, as its own setting has it (low confidence); `VoiceOverHintsOff` silences it. `preset.VoiceOverHintWith` gives the hint with the setting. `VoiceOverHint` and `VoiceOverInstructionlessHint` keep their signatures and take the default
  - The README (the Actions menu, the hints and their settings: "When an item has custom actions" is no longer listed as not simulated), `agent/SCREEN_READER.md` and the agent's prompt (when a preset sets the setting apart from its default) describe it. NVDA is unchanged: its Windows mapping of `aria-actions` (IA2 / UIA) is a separate question, left untouched
- Tests: `TestVoiceOverHintCustomActions`; updated: `TestVoActionsOf`, `TestE2EVoiceOverActionsMenu` (a tab's "Close" after Press, which Return clicks, focus moving to it; `ElementInternals`' `ariaActionsElements`; a target that isn't focusable dropped; a tab without them), `TestE2EVoiceOverHints` (the default, each setting, `VO+Shift+N`, instructions and hints off, NVDA without it), `TestE2EVoiceOverCursorHints` (the cursor landing on an item with them, the Actions menu from the cursor, "do nothing"), `TestVoiceOverHintsInPrompt`, `TestValidateCustom`

## [0.385.1] - 2026-12-21

### Fixed
- A customizable `<select>` (computed `appearance: base-select` on the select and on its `::picker(select)`, Chrome 135 on, e.g. `select, ::picker(select) { appearance: base-select }`) is no longer taken over by the native-menu emulation (`session/selectmenu.go`), with or without `Opts.MacSelectKeys`. The check is made at each key or click, as stylesheets change. Chrome never shows a native menu for such a select, only its in-page `::picker(select)` popover. So Chromium's own keys and picker now run (`select_type.cc`): the arrow keys, Alt+arrows, F4, Space and a click open it, Enter too on Linux and Windows, and opening moves focus to the selected option. VoiceOver now hears Chromium's tree through its ordinary focus speech: the combo box, then the focused option with "selected" and its position ("Green, selected, 2 of 3"; "Blue, 3 of 3" on ArrowDown). It no longer hears "menu", "N items", "checkmark" or "Closing menu", and the emulation never reports the select `expanded`. A select with `appearance: base-select` on itself alone (its picker computes to `none`) gets Chromium's native popup, so it is still emulated. Classic `<select>`s are still emulated as before
- NVDA: only customizable selects change, toward what Chrome on Windows really does, since it also draws their picker in the page: NVDA now hears the page's combo box and focused option ("Colour, combo box, expanded, Green, 2 of 3"). Its speech for classic `<select>`s is unchanged (`select.golden` and `select_linux.golden` are unchanged)
- The README's `NativeSelectMenus` section and its VoiceOver `<select>` paragraph describe it
- Tests: `TestE2ECustomizableSelect` (Space and ArrowDown open the picker on the selected option, ArrowDown moves, Escape closes, a click opens; no menu words; a classic select and a select-only base-select on the same page are still the emulated menu; with and without `MacSelectKeys`); updated: `TestE2ESelectMenusLeaveOthersAlone` (a base-select's ArrowDown is left to Chromium, opening its picker)

## [0.385.0] - 2026-12-20

### Added
- VoiceOver's drag and drop (Apple's "Drag and drop items", vo14056; `session/vodragdrop.go`):
  - **VO+Comma** ("Mark an item for drag and drop") marks the item under the VoiceOver cursor, per tab, by its `backendDOMNodeId`, as hot spots are. The mark stays through drops, until another item is marked, a new document loads, or the item is removed or hidden
  - **VO+Period** ("Drop the marked item on the cursor location"), **VO+<** / VO+Shift+Comma ("… in front of the cursor location") and **VO+>** / VO+Shift+Period ("… after the cursor location") drag the marked item with real pointer and drag events, as the sticky mouse does: the button is pressed at the marked item's centre (scrolled into view), moved with it held and released at the centre of the cursor's item, or 4 pixels inside its top left / bottom right corner for VO+< / VO+> (Apple doesn't say where: low confidence, kept in `voDropPoint`). The VoiceOver cursor doesn't move. An HTML `draggable` list can be reordered
  - VoiceOver says nothing for the mark or the drop, as with the sticky mouse; the result says what was marked, or dragged from where to where. With nothing marked (or the mark's item gone), a drop plays `(sound: not found)` (low confidence). Each key cuts VoiceOver's speech off and drops a waiting hint, as other VO keys do
  - "Drop Marked Item" has no key (`preset.VoiceOverDropMarkedItemCommand`): a User command set can give it one, and the Commands menu runs it. VoiceOver then asks for a hot spot's number ("Press the number key for the hot spot", low confidence: Apple prints no words), and the next number key drops the marked item on that hot spot, the cursor staying where it was; another key stops waiting
  - Holding VO+Comma for the Drag and Drop menu of modifiers isn't simulated: the mark's result says so
  - The commands are in `voiceOverCommandTable` under Interaction, in Apple's words, so keyboard help (VO+K: "Control-Option-Comma", "Control-Option-Less Than", …) and the Commands menu list them, and a User command set can name them. A User command set's `VO+<` is `VO+Shift+Comma` (one input), and `VO+>` `VO+Shift+Period`. NumPad Commander and Trackpad Commander bind none of them, as in VoiceOver
  - The README, `agent/SCREEN_READER.md` and the VO keys list describe them. NVDA is unchanged: VO keys never reach it, and it hears only what the page does with the drag
- Tests: `TestE2EVoiceOverDragAndDrop` (no mark, mark, drop after / in front of / on, a repeated drop of the same mark, Drop Marked Item on a hot spot from a User command set, the marked item removed), `TestVoiceOverDragKeys`; updated: `TestE2EVoiceOverHelpMenus` (keyboard help on the four keys, the Commands menu's Interaction list, Drop Marked Item run from it), `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestVoiceOverUserCommands`, `TestValidateCustom`

## [0.384.0] - 2026-12-20

### Added
- NVDA's "Report mouse shape changes" (`reportMouseShapeChanges`, off by default) now works. It is a field, `NVDASettings.ReportMouseShapeChanges`, and is no longer an inert setting: `preset.NVDAReportMouseShapeChanges` is gone. With it on, each pointer move (the hover action, NVDA+Numpad Slash) reads the CSS `cursor` under the pointer. `auto` is resolved as Blink does: the I-beam over editable or selectable text, else the arrow. When the shape differs from the last one, NVDA says "<name> cursor" (`mouseHandler.updateMouseShape`, `_reportShape`'s `ui.message`) after the mouse tracking speech for the move: "Edit cursor" over text, "Unknown cursor" over a link, "Normal cursor" for the arrow. The same shape again says nothing. The last shape is kept with the setting off too, as `curMouseShape` is
  - As in NVDA, the report doesn't depend on mouse tracking and is spoken asleep too: nothing on its path checks either. It comes from a timer, so on-demand speech mode drops it and beeps mode beeps
  - The names are the Windows cursor object's accName, from Microsoft's MSAA Cursor reference, in one table (`mouseShapeNames`). Chrome's Windows cursors come from its `ui/base/win/win_cursor_factory.cc`. The hand (`pointer`, "Unknown" as NVDA issue #3519 reports for links), the cursors Chrome draws itself (the vertical-text cursor too, which Blink picks for the I-beam in a vertical `writing-mode`) and `url()` cursors are "Unknown"; `cursor: none` loads no cursor, so nothing is said. Low confidence: neither NVDA's nor Chromium's source has these names
  - The settings panel's Mouse check box sets the field. The README and the agent's prompt (when a preset turns it on) describe it. VoiceOver is unchanged
- Tests: `TestE2EMouseShapeChanges` (off by default, text to link, the same shape again, a field, with tracking off, asleep, on-demand and beeps modes, nothing on VoiceOver's side), `TestNVDAMouseShapeChangesInPrompt`; updated: `TestNVDADefaultsConfigSpec`, `TestSettingsPanel`, `TestSettingsPanelInert`

## [0.383.0] - 2026-12-20

### Added
- VoiceOver's Trackpad Commander has Apple's four two-finger double-taps near the trackpad's edges (`action.VOGestures`, the `voGesture` action's schema): `twoFingerDoubleTapTop` is VO+M (Chrome's Mac menu bar: "menu bar", "Apple", "menu bar item"), `twoFingerDoubleTapBottom` VO+D (the Dock, which leaves the browser, as the key reports), `twoFingerDoubleTapLeft` VO+Fn+F1+F1 (the Application Chooser), `twoFingerDoubleTapRight` VO+Fn+F2+F2 (the Window Chooser). Each runs its key's handler as NumPad Commander runs the same key, so the words and results are the key's

### Fixed
- With Trackpad Commander on, VoiceOver's open menus (Chrome's Mac menu bar and context menu, the rotor menus, the Item Chooser, the Actions menu, the help, Commands and Notifications menus, the choosers) take `flickDown` / `flickUp` as ArrowDown / ArrowUp and `doubleTap` / `splitTap` as Return, said as the keys are: a double-tap performs the Actions menu's selected action or jumps to the rotor item. Until now every gesture but the scrub was refused there. The result names the menu's key (`flickDown (ArrowDown in VoiceOver's menu)`) and the refusal lists the menu gestures. Medium confidence for the Actions menu (AFB's macOS 27 notes), low for the other menus (by analogy). Other gestures are still refused in a menu, and the Find field, label field, keyboard help and scrolling still take only the scrub
- Command-drag (`drag` with `modifier` `Command`), Apple's granularity change in a text field, isn't simulated: the result now says so, where it said VoiceOver had no command for it
- The README no longer says the edge double-taps and Command-drag are outside the browser; `agent/SCREEN_READER.md` and the agent's gesture help describe the menus and the new gestures. NVDA is unchanged: gestures never reach it or the page
- Tests: `TestE2EVoiceOverTrackpadCommander` (flicks, `doubleTap` and `splitTap` in the Actions menu of a slider and of a link, flicks and `doubleTap` in the rotor menu, a refused gesture and the scrub in a menu, each edge double-tap against its key), `TestVOTrackpadCommands` (the new gestures' keys match NumPad Commander's; the menu keys), `TestVOGestures`, `TestResponseSchemaClaudePinned` (golden regenerated)

## [0.382.4] - 2026-12-20

### Fixed
- `Focused` reports `role` `generic` (and its active descendant likewise) for every element Chromium gives an internal role with no ARIA counterpart, as the README says, where it reported no `role` for those the mapping didn't list: `<dl>` (`DescriptionList`), `<legend>`, `<figcaption>`, `<ruby>` and `<rt>`, a layout table and its rows and cells, `<select>`'s popup (`MenuListPopup`), an unnamed `<svg>` (`SvgRoot`) and the like. `chromeRole` still names Chromium's role. `<math>` (`MathMLMath`) reports `math`, as HTML-AAM maps it. Chromium's nodes that aren't elements (`StaticText`, `InlineTextBox`, `LineBreak`, `ListMarker`, `RootWebArea`) still have no role. What NVDA and VoiceOver say is unchanged: the browse mode buffers and object navigation keep these elements without a role, as before, and focus speech keys on `chromeRole`
- New tests: `TestARIARoleChromiumInternalRoles` (Chromium's 73 internal-only roles, the 22 MathML ones included, from `aria_properties.json5` and `ax_enums.mojom`, each gets its stand-in (`math` for `MathMLMath`), `generic` or, for a non-element, none; every role the mappings list is one of them), `TestGenericInternalRoleSpeech` (NVDA's and VoiceOver's speech and hint, and NVDA's role name, are the same for these roles with `generic` as with no role), `TestE2EFocusedInternalRoles` (the issue's reproduction: `<svg>`, `<dl>`, `<legend>`, `<figcaption>`, `<ruby>`, `<video>`); updated: `TestARIARole`

## [0.382.3] - 2026-12-20

### Fixed
- Browse mode now wraps long lines the way NVDA's `VBufStorage_buffer_t::getLineOffsets` does. With the default maximum line length of 100:
  - A word or a link longer than the limit is cut every 100 characters. Until now it stayed whole on one line (250 a's were one line, not three). The line a link goes on to says "link" again, then the rest of its text. Fields, buttons and graphics are cut the same way, because NVDA's buffer holds their text as plain text.
  - The limit counts the space after a word, as NVDA does. Each line breaks at the last word start or text edge within those 100 characters, or right at the limit if there is none. So a word ending exactly at character 100 now moves to the next line, unless the paragraph ends there. Until now lines held one character more, which moved every later wrap point.
  - Line-by-line reading, line counts, paragraphs and Page Down follow from this. VoiceOver's buffer is laid out as before: links and fields stay whole and text wraps at a word.
- A Find match inside the part of a cut link on the next line is read from the match on (`sayFrom`). Selection maps a cut link piece to the static text of the link that holds it, and wrapped text to the DOM by where the piece starts (`domPoint`). A line of white space only is kept, so it reads "blank".
- The README and the `MaxLineLength` doc comment describe the new wrapping.
- New tests: `TestVbufLineWrapLikeNVDA` covers the issue's three cases, tokens of 100 and 101 characters, a text node's edge, a cut link's second line, and a VoiceOver buffer that keeps the link whole. `TestVbufCutLinkSelectionAndBlankLine` covers selection in a cut link and a line of white space only reading "blank".

## [0.382.2] - 2026-12-20

### Fixed
- NVDA now names `☭` ("hammer and sickle", level none: spoken at every symbol level, and spelled so), as NVDA's current English `symbols.dic` does. It was missing from agb's copy (`preset.NVDAEnglishSymbols`, the level "none" group in `session/symbollevel.go`, and `nvdaSymbolOrder`, after `⇒`, where NVDA's symbol pronunciation dialog lists it), so `<p>☭ Party</p>` read "☭ Party" where NVDA says "hammer and sickle Party". `cldr.dic` is unchanged: ☭ isn't an emoji, so CLDR's annotations leave it out
- VoiceOver's simulation, which falls back to NVDA's `symbols.dic` names for the symbols `cldr.dic` leaves out, says "hammer and sickle" for it too, where it gave the raw character
- Tests: `TestProcessSymbols`, `TestSpellItems` and `TestVoiceOverSymbols` cover `☭`; `TestSymbolsDialog`, `TestE2ENVDASymbolsDialog` and the README count the dialog's list one longer (4773 symbols, "51 of 4773")

## [0.382.1] - 2026-12-20

### Changed
- Requires aclio-go v0.28.0 (from v0.27.0): `codex.RunOpts.Config`, Codex configuration overrides passed as `-c key=value`, which apply with `--ignore-user-config` too. Turn mode and MCP mode run Codex with `--ignore-user-config`, so your `config.toml` isn't loaded there; a setting a run needs from it (a custom `model_provider` pointing at a proxy, say) can now be given as `CodexOpts.Config`, which reaches the runs as given (keys under `sandbox_mode`, `approval_policy`, `mcp_servers` and `model` are rejected by aclio-go, so the read-only sandbox and the MCP servers stay as set here)
- `agent.CheckCodexConfig`: turn mode and MCP mode accept only `CodexOpts.Config` keys whose first segment is `model_provider`, `model_providers`, `model_reasoning_effort`, `model_reasoning_summary`, `model_verbosity`, `model_context_window`, `request_max_retries`, `stream_max_retries` or `stream_idle_timeout_ms`, and return an error for any other (`web_search`, `features`, `tools`, `agents`, `plugins`, `apps` and the like could give the agent a Codex tool or MCP server the fixed tools exclude)
- The README's `--ignore-user-config` passages point to `CodexOpts.Config`
- New tests: `TestCheckCodexConfigToolKeys` (keys outside the allow-list are an error, in `lockDown` too), `TestMCPRequestCodexToolConfig`; updated: `TestLockDown`, `TestMCPRequestCodex` (a caller's `CodexOpts.Config` reaches the run, and the caller's map is unchanged)

## [0.382.0] - 2026-12-20

### Added
- An opt-in Mac key map for a closed native `<select>`: a preset's `VoiceOverMacSelectKeys` (`session.Opts.MacSelectKeys`, off by default). Until now a closed `<select>` always changed its value on ArrowUp / ArrowDown, Home / End and PageUp / PageDown, as Chrome on Windows and Linux does, so VoiceOver said the new option ("Large") where a Mac user hears the menu open. With the mode on, `selectMenuJS` takes Chromium's macOS keys (`select_type.cc` with `LayoutThemeMac`: `PopsMenuByArrowKeys` true, `PopsMenuByReturnKey` false):
  - ArrowUp, ArrowDown, Space, F4 and Alt+ArrowUp / ArrowDown open the dropdown as Space does, and VoiceOver says its existing opening speech: "menu", "3 items", "Medium", "checkmark". The value, with its input and change events, changes only when an option is chosen in the open menu (ArrowDown, ArrowDown, Enter fires input and change once)
  - ArrowLeft / ArrowRight, Home / End and PageUp / PageDown leave a closed `<select>` alone (`DefaultEventHandler`'s early return "for non spatial navigation mode Mac") and scroll, as on an element that doesn't take them
  - Enter doesn't open it; it submits the form implicitly, as `SubmitImplicitly` does (a click on the form's first enabled submit button). Type-ahead letters still pick an option
  - The open menu is unchanged. NVDA's wording is unchanged; with the mode on, NVDA's feed follows the page as it behaves on a Mac. With it off, nothing changes for either reader
- The agent's prompt says when dropdowns take a Mac's keys (`agent/render.go`), and `agent/SCREEN_READER.md`, the `selectmenu.go` header comment and the README's `<select>` paragraphs describe the mode
- Tests: `TestE2ENativeSelectMacKeys`, `TestVoiceOverMacSelectKeysInPrompt`; `TestSessionOpts` checks the option is passed from the preset

## [0.381.0] - 2026-12-20

### Added
- The list's context menu in three of NVDA's own dialogs. The Applications key, Shift+Applications and Shift+F10 (`wx.EVT_CONTEXT_MENU`) now pop up NVDA's menu, built as `onContextMenu` builds it. Until now the result said the menu "isn't simulated: nothing happened":
  - Symbol Pronunciation (`SpeechSymbolsDialog.onContextMenu`, NVDA 2027.2): "Re&move" (`OnRemoveClick`), only on a symbol the user added (`isBuiltin`). On a built-in symbol the menu is empty, and nothing pops up, as with the Input Gestures dialog's empty menu
  - Speech Dictionary (`DictionaryDialog.onContextMenu`): "&Edit" (`onEditClick`) and "&Remove" (`onRemoveClick`), whether or not an entry is selected. Edit with none selected does nothing, and focus is back on the list
  - Configuration Profiles (`ProfilesDialog.onContextMenu`): "&New" and "&Triggers...", then, on a profile other than the normal configuration, "Manual deactivate" or "Manual activate" (by `isProfileManual`, with no letter), "&Rename" and "&Delete". The Profile Triggers dialog's list has no context menu, and the result says so
  - Each item does what its button does. The menu works as the Input Gestures dialog's does: "context menu" as it opens, then its items with their letters; the arrows (wrapping), Home and End move, Enter or an item's letter chooses one, and Escape closes it, back on the list with nothing changed
- The README's paragraphs on these dialogs and the agent-facing help strings describe the menus
- VoiceOver is unchanged: these windows are NVDA's

### Changed
- The Input Gestures dialog's popup menus (the tree's context menu, the menu of a captured key's ids) now run on a shared popup menu (`session/popupmenu.go`) held by the dialog (`settingsPanel.menu`). Their key handling and wording are unchanged, but NVDA's object navigation now follows focus into all four popup menus (`popupMenuTree`): NVDA+Numpad5 on the open menu says "context menu", and on the highlighted item "New menu item focused N" (it said the dialog's name before); NVDA+Numpad6/4 move between items, NVDA+Numpad8 goes up to the menu, and NVDA+NumpadEnter presses the item. The tree's context menu also opens on Shift+Applications
- Updated tests: `TestSymbolsDialog`, `TestSpeechDictDialog`, `TestProfilesDialog` (also the navigator in the menu), `TestPassedNVDAKeyGestureCapture`, `TestE2ENVDASymbolsDialog`, `TestE2ENVDASpeechDictDialogs`, `TestE2EInputGesturesDialog`

## [0.380.0] - 2026-12-20

### Added
- VoiceOver's Braille Keyboard Input (macOS 26; `session/vobraille.go`). Until now VO+Y did nothing, and the result said the key isn't simulated. Apple ([vo1caec52b00](https://support.apple.com/guide/voiceover/braille-keyboard-input-vo1caec52b00/mac)): "With VoiceOver on, press VO-Y to turn Braille Keyboard Input on or off", to "type braille and execute braille commands—just like you would on an external braille display", using "ASDF and JKL; for the 8 braille dots" and Space:
  - VO+Y turns it on or off for the session, saying "Braille keyboard input on" / "Braille keyboard input off" (low confidence: Apple prints no words; in `voWords`). It is off by default. Keyboard help and the Commands menu list VO+Y under General as "Turn Braille Keyboard Input on or off"
  - The dots are the Perkins layout (AppleVis: "F, D, S, J, K, L, A and semicolon act as braille dots 1–8"): `f` `d` `s` dots 1-3, `j` `k` `l` dots 4-6, `a` dot 7, `;` dot 8. Keys pressed together are written as arrow chords are (`f+j`, `d+k+Space`); a `type` action's characters go one at a time, each a key alone
  - Without Space a chord types a character of uncontracted English braille (UEB grade 1, Apple's default: "uncontracted six-dot braille", [vo15607](https://support.apple.com/guide/voiceover/use-braille-displays-with-voiceover-vo15607/mac)), in one table (`voBrailleCells`): the letters, `, ; : . ! ? ' -`, the capital and numeric indicators (a comma or period inside a number keeps numeric mode, as in UEB: "1,3"); Space alone types a space. It goes into the focused text field as typed text (the field's input events fire, no key events), VoiceOver echoing it at `VoiceOverTypingEcho`. Outside a text field it does nothing. VoiceOver's open menus, Find and label fields take it as its key (the Item Chooser filters), and so do Chrome's context menu and the menu bar
  - With Space a chord is one of Apple's [braille display commands](https://support.apple.com/en-us/103560) (`voBrailleCommands`), running the existing VO key's handler: previous / next item, up / down, first / last item, start / stop interacting, perform action, previous / next rotor setting, Item Chooser, menu bar, shortcut menu, QuickNav, Escape. Tab (Dots 2-3-4-5 + Space), Delete (Dots 1-4-5 + Space, or dot 7) and Return (Dots 1-5 + Space, or dot 8) reach the page, VoiceOver echoing what they did in a field. Panning (Dot 2 / Dot 5 + Space) has no display: nothing happens, and the result says so. Apple's other commands aren't simulated (the README lists them). The result starts "Braille keyboard input, <chord> (<dots>, <command>): "
  - Keyboard help (VO+K) says a chord's name ("Dots 1-4-5 + Space", low confidence) and its command or character, and the Commands menu (VO+H+H) lists Apple's commands in a "Braille Keyboard Input" category after General (and Quick Nav and NumPad Commander), Return running one, while it is on
  - NVDA is unchanged: with the mode off every key reaches NVDA and the page as before. While it is on the chords reach neither NVDA nor the page as keys, NVDA hearing only their effects through its own rules; where NVDA's browse mode (or another mode that looks at the keys) would take them, it wins, as over Quick Nav, and the keys are NVDA's
- The README (NumPad Commander's neighbour, the VO keys, "When both readers would take a key"), `agent/SCREEN_READER.md` and the agent's prompt describe it
- New tests: `TestVOBrailleDots`, `TestVOBrailleChords`, `TestE2EVoiceOverBrailleKeyboardInput`. Updated tests: `TestVoiceOverKeys` (VO+Y toggles it), `TestVoiceOverCommandNames` (a User command set can name it), `TestE2EVoiceOverHelpMenus` (VO+Y described; on, keyboard help on chords, the Commands menu's Braille Keyboard Input category; off), `TestVoiceOverCommandsInPrompt`

## [0.379.0] - 2026-12-20

### Added
- NVDA speaks a table cell's `aria-colindextext` / `aria-rowindextext` as its coordinates in object speech, as NVDA's IAccessible `cellCoordsText` reads Chromium's IA2 `coltext` / `rowtext` and `getPropertiesSpeech` speaks it:
  - "B Monday" (column text, then row text); with only one of them, the other is the cell's grid row or column number (IAccessibleTableCell's, not `aria-rowindex` / `aria-colindex`): "B 3"
  - it comes where the numbers would, after the description and keyboard shortcut, and with it no "row 2", "column 3" or "through …" is said; the row's and column's header text still come as the row or column changed, and the last cell NVDA spoke (`NVDATableCellState`) is still updated
  - it keeps an unnamed cell's role unspoken, as a number does
  - `ReportTableCellCoords` off says no text; `ReportTables` off keeps it (NVDA doesn't remove `cellCoordsText` for that)
  - on focus, focus entering a cell, say all over objects (NVDA+B), NVDA+Tab and NVDA+Numpad5; a query adds the text alone
  - a cell without row text of its own takes its parent's, as NVDA does, but only a cell or header cell parent has one: real Chrome keeps a row's `aria-rowindextext` on the row, and Chromium gives a row no `rowtext`, so a cell with only `aria-colindextext` in such a row says "B 3"
  - `aria-coltext` / `aria-rowtext`, the deprecated names Blink still reads (Google Sheets uses them), are the fallback for each when the new attribute is empty
- `preset.BrowseTableCell.ColumnText` / `RowText`, filled by the session from the cell's attributes; the grid's watch now re-reads the table when `aria-colindextext` or `aria-rowindextext` changes
- Browse mode and its table navigation still say the numbers, as NVDA's Chrome buffer never takes these attributes; VoiceOver is unchanged

### Changed
- The README (NVDA's focus speech table cells, browse mode tables) describes it
- New tests: `TestE2EFocusGridCellsIndexText`, `TestE2EFocusGridCellsDeprecatedIndexText`; updated: `TestAnnounceNVDAGridCell`, `TestAnnounceNVDAGridCellSettings`, `TestAnnounceNVDATrackedGridCell`, `TestAnnounceVoiceOverTableCell`

## [0.378.0] - 2026-12-19

### Added
- The NVDA key pressed twice is passed through, as NVDA does (keyboardHandler's `_processKeyDownEvent`: `bypassNVDAModifier`, `lastNVDAModifierReleaseTime`). The same key again, alone, with no other action between, in one batch (the repeat rule, within `multiPressTimeout`), is an ordinary key:
  - Caps Lock with `NVDASettings.CapsLockNVDAKey`: the second press toggles Caps Lock through the plain toggle path, NVDA saying "caps lock on" / "caps lock off" (`reportExtra`, cut off and kept for NVDA+X as any toggle's; asleep, without a word), and typing then goes as with Caps Lock on (capitals, the lowercase beep)
  - Insert (written `NVDA` too): the second press reaches the page as Insert
  - presses alternate, as `_handleNVDAModifierKey` clears `lastNVDAModifier` for the passed press: kept, passed, kept, passed; `Shift+CapsLock` and the like are never passed
  - in input help the first press is named "NVDA", the passed one by its own key ("caps lock", "insert"); the Input Gestures dialog's capture takes the passed press as that key's gesture and refuses the kept one as a lone modifier
- VoiceOver is unchanged: its "caps lock on" / "caps lock off" (`Preset.VoiceOverCapsLockOff`) isn't said for the NVDA key's passed Caps Lock

### Fixed
- A lone Insert (or `NVDA`), and Insert with other modifiers, reached the page: NVDA traps the NVDA key when it has no script (`_executeKeyDownGesture`), asleep too, so it now does nothing and doesn't reach the page
- In one-key pass-through (NVDA+F2), Caps Lock with `CapsLockNVDAKey` goes straight to the page, toggling without a word, as `_shouldPassKeyThrough` runs first; it was kept

### Changed
- The README (pressing twice or three times, Caps Lock, the toggle keys, typing alerts) and the agent's `SCREEN_READER.md` describe it
- New test: `TestNVDAKeyDoublePress`; updated: `TestInsertForNVDAKey`, `TestE2EToggleKeys`, `TestE2ECapsLockBeep`

## [0.377.1] - 2026-12-19

### Changed
- Requires aclio-go v0.27.0 (from v0.24.5): `claude` constants for every model ID back to Claude 2.0 (each with the first Claude Code version that supports it), and `codex.Model` with constants for Codex's models (`codex.RunOpts.Model` is now a `codex.Model`). No API or behaviour change here: the Codex options this library builds set no model of their own

## [0.377.0] - 2026-12-19

### Fixed
- Turn mode (`ModeTurns`, the default) works on Codex: it failed at the first turn of every task, as Codex's `--output-schema` is OpenAI's strict structured output, which refused the response schema built in Claude's dialect before the model ran ("invalid_json_schema (400): … 'required' is required to be supplied and to be an array including every key in properties. Missing 'actions'."). The response schema is now built in the request provider's dialect (`aclio.SchemaDialect(Provider)`), sent by `agent.StartSession` and each turn and shown in the prompt as `{response_schema}`:
  - Claude: unchanged, byte for byte
  - Codex (`jsonschema.DialectOpenAIStrict`): every property required, `actions` (`anyOf` an array or `null`) and `answer` (`["string", "null"]`) nullable; each action an `anyOf` variant of its own, a closed `{type, data}` envelope whose `type` is that one action and whose `data` is its payload alone, every field required and the optional ones nullable, so the model can't pair one action's `type` with another's fields. The preset's targeting is applied inside each variant (a removed `selector`, `point` or `target` leaves `required` too, a nullable `target` restricted inside its `anyOf`), and `NVDAModes` narrows `nvdaChangeMode`'s `mode` enum, keeping its `null`. The schema is checked with `jsonschema.CheckStrict` before it is sent
  - a strict answer's `null` fields decode as the fields a Claude answer leaves out, so `action.Validate` and `preset.Check` see the same values
  - the MCP `act` tool's input schema stays in Claude's dialect on both providers (a tool input schema isn't a strict structured output)

### Changed
- Requires aclio-go v0.24.5 (from v0.20.0): its schema dialects, Codex's failure reasons in errors, field resolution and union fixes, and Claude-side fixes (a structured result without `structured_output` is an error, `claude.ErrNoStructuredOutput`, not a zero value)
- The turn prompt (`agent/INITIAL_PROMPT.md`) has the agent leave out `actions`, `answer` and unused optional fields, or set them to `null` where the schema requires them (Codex's strict dialect), never `""` or `0`
- `action.Schema`, `preset.Schema` and `agent.ResponseSchema` take a `jsonschema.Dialect`
- The README (One session per task, the response schema's dialect, `action.Schema`, MCP mode's `act`, the e2e tests) describes it
- New tests: `TestResponseSchemaClaudePinned`, `TestResponseSchemaStrict`, `TestResponseStrictDecode`, `TestPrepareSchemaDialect`, `TestSchemaStrictTargeting`, `TestE2ETurnsCodex`; updated: `TestSchemaErrors`, `TestNVDAModesRestriction`

## [0.376.0] - 2026-12-19

### Added
- VoiceOver gives `<audio>`, `<embed>`, `<object>` and a labelled `<canvas>` their role words, which it left out (CDP gives them Chromium's internal roles `Audio`, `EmbeddedObject`, `PluginObject` and `Canvas`, which no VoiceOver table had). As for `<summary>`, `<hr>` and the other `voHeardWords` entries, TetraLogical's recording (VoiceOver with Chrome 139, macOS 15.5) wins over Chromium's string:
  - a named `<audio>` is its name then "audio" ("Podcast", "audio"; Chromium's IDS_AX_ROLE_AUDIO agrees; medium-low confidence), an unnamed `<audio controls>` a "group" (TetraLogical's "Audio Controls, group": Chrome gives it no name, so only "group" is kept; low confidence). To the VoiceOver cursor each is a group whose controls are its items, as a named video's, and their hints say "inside of an audio" / "inside of a group"
  - an `<embed>` and an `<object>` are a "frame" (its title or label first; Chromium's role description would be "embedded object"; medium confidence): one item to the cursor, a group when what it shows is in the tree, listed in the rotor's Frames list and reached by VO+Command+F, as TetraLogical recorded, and in the Item Chooser ("Player frame")
  - a named `<canvas aria-label="Chart">` without fallback content is its name then "image" (Chromium's `AXImage`, AppKit's word; medium confidence): one item to the cursor, the Item Chooser and the Images list ("Chart image"); one with fallback content (Chromium's group) has that content read in its place, as before, as does an unnamed canvas, and one with neither is skipped
  - focus speech, the cursor, `preset.VoiceOverItem` (rotor, Item Chooser), "out of …" and the hints word them the same
- NVDA is unchanged ("grouping", "embedded object", "canvas", its browse mode and Elements List)
- The README (Outputs, abbreviations, videos, audio, embedded objects, canvases and option groups) describes it
- Updated tests: `TestAnnounceRoles`, `TestVoiceOverItem`, `TestVoiceOverRoleWords`, `TestVoiceOverHintLocation`, `TestVoTreeItems`, `TestE2EVoiceOverRoleDescriptions`, `TestE2EVoiceOverCursor`

## [0.375.0] - 2026-12-19

### Added
- VoiceOver hears a script's change that sets no attribute to the focused element, in the light DOM and inside a shadow root, which was NVDA's alone (an existing gap since 0.372.0): an input's `.checked` or `.indeterminate`, a range's `.value`, `.valueAsNumber`, `stepUp()` and `stepDown()`, a `<select>`'s `.value` and `.selectedIndex` (also `select.options.selectedIndex`), an option's `.selected`, `form.reset()`, and every `ElementInternals` `aria*` property. `BrowserAccessibilityManagerMac::FireGeneratedEvent` has no focus check and posts them from the accessibility tree whatever changed it (`CHECKED_STATE_CHANGED`, `RANGE_VALUE_CHANGED` and `SELECTED_VALUE_CHANGED` as `NSAccessibilityValueChangedNotification`, `EXPANDED` / `COLLAPSED` as `kAXExpandedChangedNotification` or a row's expanded / collapsed notification, `INVALID_STATUS_CHANGED`), so VoiceOver says, after NVDA, what it says for the same change made by an attribute: "checked", "Subscribe", "checkbox"; "on", "Dark mode", "switch"; "selected", "Bold", "toggle button"; "Details", "expanded", "button"; a tree item's "row 1 expanded"; a range's or `<select>`'s new value. The prop entry runs VoiceOver's same-element diff (`sayFocusVO`, or `shadowVO` for a component's inner element) against the element as VoiceOver last heard of it, and live text given with an expanded change cuts it off (`noteChangeVOFor`)
- A script's change that sets no attribute to the item under the VoiceOver cursor that isn't focused is said as a change under the cursor (the setter hooks queue the cursor's `state` entry): an `ElementInternals` `ariaChecked` "checked", "Agree", "checkbox"
- Kept silent for VoiceOver: `ariaSelected`, `ariaDisabled`, `ariaRequired` and `ariaHasPopup` set through `ElementInternals` (unused events on the Mac), a text field's value set by script, and a change to an ancestor of the focus
- NVDA is unchanged
- The README (Focus stayed on the same element, Shadow DOM, Changes under the VoiceOver cursor) describes it
- Updated tests: `TestE2ENVDAPropertyStateChange` (VoiceOver's feed per case; a switch, an `ElementInternals` toggle button, tree item, unnotified states, live text and a focus ancestor), `TestE2EShadowDOMChanges` (a checked toggle, a component's `ElementInternals` `ariaExpanded`); new test: `TestE2EVoiceOverPropertyCursorChange`

## [0.374.0] - 2026-12-19

### Added
- VoiceOver follows focus, state changes and live regions inside web components' shadow roots (Lit, Shoelace, Ionic, Salesforce LWC), as NVDA has since 0.368.0. Chromium builds one accessibility tree from the flat tree for every platform: its focus is the element inside the shadow root, not the host, and `BrowserAccessibilityManagerMac` posts `NSAccessibilityFocusedUIElementChangedNotification`, value changed, `kAXExpandedChangedNotification` and `kAXLiveRegionChangedNotification` for it as for the light DOM, so:
  - `preset.VoiceOverFocus` returns the inner element for `ComponentFocus`, and VoiceOver speaks it from the moment focus reaches the host, never the host first: "More", "collapsed", "button"; a field's "Name", "edit text", "Your full name" (its description as custom content); its hint after the pause
  - a focus move inside one root is VoiceOver's focus moving too (`shadowVO`), its cursor following
  - a change in place of the inner element is heard: "More", "expanded", "button", the control read again, cut off by live text given with it as in the light DOM (`noteChangeVOFor`); a new name from an `aria-labelledby` target or `<label>` ("Unmute"), too (`aria-current` stays NVDA's alone)
  - a shadow root's live regions reach VoiceOver's live region rules ("Saved"), reveals by CSS, a popover or `<details>` included: the page side no longer marks a shadow root's records NVDA's alone (`liveRecord.NVDA` removed)
  - an editable combo box inside a component gets VoiceOver's selected-children behaviour (`preset.VoiceOverEditableComboBox` on the inner element, its controlled popup read from it)
- Typing in a field inside a component is echoed as in the light DOM ("a", "b", "b" for Backspace; an editable combo box's "c" after its popup, Enter's value after the reread): `voiceOverCaretJS` goes through the inner element, and `voEchoAfterChange` runs after `shadowVO`
- A script's change that sets no attribute (`input.checked = true`, a range's value, `ElementInternals` ARIA such as `ariaExpanded`) to the focused element stays NVDA's alone inside a shadow root, as in the light DOM: VoiceOver says nothing (an existing gap, left as a follow-up); a real key press that toggles it is still heard by both
- Kept as before, as Chromium posts nothing VoiceOver hears for them: a description change (DESCRIPTION_CHANGED is among the Mac manager's unused events) and the item selected in the list the focus controls (NVDA's `event_selection`)
- NVDA is unchanged
- The README (Shadow DOM, under the live regions) describes it
- Updated tests: `TestE2EShadowDOMChanges` (VoiceOver's speech per step, open and closed roots), `TestVoiceOverLiveSpoken`, `TestLiveRevealed`; new tests: `TestVoiceOverComponentFocus`, `TestE2EShadowDOMEditableComboBox`

## [0.373.1] - 2026-12-19

### Fixed
- NVDA's edit echoes work in a text field inside a shadow root, open or closed, as in the light DOM: Backspace speaks the character it deleted ("b"), Control+Backspace the word, the caret keys the character, word or line at the caret, Delete and Control+Delete what is now there, and auto select detection the selection change. Chromium's focus there is the inner field (`AXObjectCacheImpl::FocusedNode`, the document's `FocusedElement()`), which NVDA's scripts read, but the simulation read the field from `document.activeElement`, the host, and so said nothing. The field is now read through the shadow roots the focused element hosts (the page side's `inner`, which knows closed roots), inside the focused iframe as before. The VoiceOver commands that read the focused field read the same inner field now; VoiceOver's focus itself stays on the host (`preset.VoiceOverFocus`), and its description of the item with keyboard focus still describes the host. VoiceOver's typing echo still needs its own fix to hear the inner field
- New test: `TestE2EShadowDOMEditing`

## [0.373.0] - 2026-12-19

### Added
- `Mode: browser.ModeMCP` runs on Codex as well as Claude (any other provider is refused: "ModeMCP needs Agent.Provider Claude or Codex"). Requires aclio-go v0.20.0, whose Codex runs can have MCP servers. With Codex, the browser server is Codex's own (`CodexOpts.MCPServers`, passed as `-c mcp_servers.browser.…`), with only `observe`, `act` and `finish` enabled and approved, a 120 s startup and 900 s tool timeout (Claude's), `--ignore-user-config` (none of the user's own Codex servers), a read-only sandbox and `--skip-git-repo-check`. Codex starts the server with a cleared environment, so the names of `Agent.Env`'s variables are passed on to it (`env_vars`), and of `DISPLAY`, `WAYLAND_DISPLAY`, `XAUTHORITY`, `XDG_RUNTIME_DIR`, `DBUS_SESSION_BUS_ADDRESS`, `PLAYWRIGHT_BROWSERS_PATH`, `PLAYWRIGHT_DRIVER_PATH`, `PLAYWRIGHT_NODEJS_PATH`, `PLAYWRIGHT_CLI_PATH` and `LD_LIBRARY_PATH` when set. The prompt is unchanged: Codex names the tools `mcp__browser__*` too. `Result.Turns` counts the acts, and the cost and tokens are the run's, as with Claude
- Differences from Claude: Codex's shell may read files anywhere on the machine (it can't write), where Claude may only Read and Grep its working dir; the server's configuration (preset name, start URLs, directories, options) is on Codex's command line, so it shows in the process list

### Changed
- In turn mode, every Codex turn runs with `--ignore-user-config` (`codex.RunOpts.IgnoreUserConfig`): the user's `~/.codex/config.toml` and its MCP servers, which started each turn though the agent couldn't use them, are no longer loaded, and a request's `CodexOpts.MCPServers` are dropped, as Claude's tools are fixed. This also skips the user's default model, reasoning effort and profiles: set `Agent.Model` when the model matters
- The README (MCP mode, the agent's fixed tools, Testing) and `ModeMCP`'s and `runMCP`'s doc comments describe it
- New tests: `TestMCPRequestCodex`, `TestMCPRequestClaude`, `TestMCPRequestOtherProvider`, `TestE2EModeMCPCodex` (also needs `ACLIO_BROWSER_CODEX_E2E=1` and a `codex` login). Updated test: `TestLockDown`

## [0.372.0] - 2026-12-19

### Added
- NVDA hears a script's change to the focused control that sets no attribute and dispatches no event, as Chromium raises its events from the accessibility tree whatever changed it (`BrowserAccessibilityManagerWin::FireGeneratedEvent`: `CHECKED_STATE_CHANGED`, `SELECTED_VALUE_CHANGED`, `RANGE_VALUE_CHANGED`, `SELECTED_CHANGED`) and NVDA's `event_stateChange` / `event_valueChange` speak them for the focus:
  - a checkbox's or radio's `.checked` (a keydown handler toggling it: "checked", "not checked") and `.indeterminate` ("half checked")
  - a `<select>`'s `.value` / `.selectedIndex` (also `select.options.selectedIndex`) and an option's `.selected` (the new option)
  - `form.reset()` restoring a control's state ("not checked")
  - a range's `.value`, `.valueAsNumber`, `stepUp()` / `stepDown()` (the new value)
  - ARIA set through `ElementInternals` (`ariaExpanded`: "expanded", `ariaChecked`, `ariaPressed`, `ariaValueNow`, every `aria*` property) on a custom element, in a shadow root too
- The page side wraps those setters (and `attachInternals`, to know an `ElementInternals`' element) and queues the change for NVDA alone (`recordNVDA`) when it touches NVDA's focus (`deepFocused`), its active descendant or an ancestor of either; the same-element diff says only what changed. A text field's value set by script stays silent (`EditableTextWithAutoSelectDetection.event_valueChange`)
- VoiceOver is unchanged
- The README (Focus stayed on the same element) describes it
- New test: `TestE2ENVDAPropertyStateChange`

## [0.371.1] - 2026-12-19

### Fixed
- Requires aclio-go v0.18.0. No API changes here. With Codex, every turn after the first resumes the thread in the read-only sandbox (`codex.SandboxReadOnly`), and aclio-go passed the sandbox to `codex exec resume` as `--sandbox`, a flag it doesn't have: a Codex task's second turn failed at once with exit status 2. aclio-go now passes it as `-c sandbox_mode="read-only"`
- With Codex, `Result.InputTokens` and `OutputTokens` count each turn once: `codex exec resume` reports the thread's running total, so summing the turns counted every earlier turn again. A Codex turn's `InputTokens` now leaves out its cached and cache-write tokens, as a Claude turn's does
- With Codex, `Result.CostUSD` is the task's cost, priced at LiteLLM's prices from Codex's session files (aclio-go reads them; an `--ephemeral` run keeps none, and costs 0); it was always 0

## [0.371.0] - 2026-12-19

### Added
- VoiceOver hears Chrome's own spell checker's markers, which the simulation worked out for NVDA alone: on macOS Chromium puts a `MarkerType::kSpelling` marker in the attributed string it hands VoiceOver as `NSAccessibilityMarkedMisspelledTextAttribute`, as it does a `spelling-error` highlight (`ax_platform_node_cocoa.mm`, `addTextAnnotationsIn:to:`). The same runs NVDA gets (`spellRuns`, `withSpelling`), with the same fields, timing and `spellcheck="false"`, now reach:
  - VO+T: "16 point, misspelled" on a checked contenteditable's text, "13.3333 point, misspelled" on a default `<textarea>`'s text
  - the misspelled word find command (VO+Command+E, Shift for the previous) and Quick Nav's E, by the field's text in VoiceOver's buffer
  - the "When encountering a misspelled word" setting: "misspelled" before the word (Speak Attributes), "(sound: misspelled tone)" (Play Tone) in VO+L / P / S / W, VO+A and VO+arrows, and in the caret's echo in a rich text editor and, newly, in an `<input>` or `<textarea>` (VO+L in a `<textarea>` holding "teh cat": "misspelled teh cat"). VO+L / P / S / W in a text field now mark a rich text editor's page highlights too. Do Nothing (the default) adds nothing
- Grammar markers stay out for VoiceOver (Chromium hands it none). Chrome's spelling marker under a page grammar highlight is still misspelled for VoiceOver (Chromium serialises each document marker on its own); NVDA reads neither there, as before
- `BrowserSpellcheckOff` (`session.SetBrowserSpellcheck`) turns the markers off for VoiceOver too
- NVDA is unchanged
- The README (`BrowserSpellcheckOff`, VO+T, When encountering a misspelled word, Chrome's spell checker), `preset.Preset`'s doc, `agent/SCREEN_READER.md` and the agent's spell-check-off guide describe it
- New tests: `TestVoiceOverEchoMisspelled`, `TestVoSpellingRunsChrome`. Updated tests: `TestE2EVoiceOverTextCommands`, `TestWithSpelling`

## [0.370.1] - 2026-12-19

### Fixed
- Both readers speak the click that asked for a permission or showed a notification before the permission prompt or the notification. The page queues the click's focus first, as Chrome moves focus before the click's handler runs, but the prompt and the notification come through bindings on their own goroutines (`permissionRequested`, `toastShown`), which could take the announcer before it read the queue: the focus was then spoken after them, and VoiceOver's hint was the page button's ("inside of HTML content") instead of the prompt's. A binding from the active tab now reads what its page queued first (`catchUpBinding`)
- `TestE2ENotifications` failed this way on slower machines (the location prompt, VoiceOver)

## [0.370.0] - 2026-12-19

### Added
- NVDA hears two changes to the focused element (and its active descendant) that were silent while focus stayed put:
  - A new `aria-current`, such as a keydown handler marking the already-focused nav link or pagination button with `aria-current="page"`: Chromium sends `ARIA_CURRENT_CHANGED` as `IA2_EVENT_OBJECT_ATTRIBUTE_CHANGED`, and ia2Web's `event_IA2AttributeChange` says "current page" for the focus; nothing when it is removed. The page side now watches `aria-current` for NVDA alone (`NVDA_WATCH`)
  - A new name taken from a related element: the text of its `aria-labelledby` target or of its `<label>` changing ("Mute" / "Unmute" labelled by a span, a label gaining "(required)"). Chromium sends `EVENT_OBJECT_NAMECHANGE` for any name not from contents, and NVDA's `event_nameChange` speaks it. A new observer, beside the `aria-describedby` one, queues it (`record` in the top document, `recordNVDA` inside a shadow root)
- VoiceOver says the new name too (Chromium on the Mac posts `NSAccessibilityTitleChangedNotification` for every source of a name; inside a shadow root it is NVDA's alone, as the attribute watcher), but nothing for `aria-current` (`ARIA_CURRENT_CHANGED` posts no Mac notification)
- The name observer also watches attributes inside the targets (`hidden`, `class`, `style`, `aria-hidden`, `aria-label`), as Chromium's name changes with them
- The README (Focus stayed on the same element) describes it
- New test: `TestE2ENVDACurrentAndLabelChange`

## [0.369.0] - 2026-12-19

### Added
- VoiceOver hears alerts and live-region content revealed by CSS, a popover or `<details>` (a `class` taken away, such as Bootstrap's `d-none` or an `.is-hidden`; `style.display` / `style.visibility` set; `showPopover()`; a `<details>` opened), as it hears a `hidden` removal. To Chromium both are the same tree change (`ax_event_generator.cc`, `OnIgnoredChanged`), and `BrowserAccessibilityManagerMac::FireGeneratedEvent` posts `kAXLiveRegionCreatedNotification` then `kAXLiveRegionChangedNotification` for the ALERT, `kAXLiveRegionChangedNotification` for a region's change, so:
  - an alert revealed that way is `(sound: alert)` and its text
  - content revealed inside a region is its added text when `aria-relevant` has additions, the whole text of an atomic region (as remembered: the same text again is silent)
  - a region revealed already filled is silent, an atomic one's text remembered
  - `aria-busy`, `aria-live="off"`, content still hidden, web announcements off, a silenced region and the `aria-modal` pruning apply as always
- The page side marks a reveal NVDA's alone (`liveRecord.NVDA`) only inside a shadow root, as every record from one: those stay NVDA's alone
- NVDA is unchanged
- The README (NVDA's live region rules, revealed by CSS) describes it
- Updated tests: `TestVoiceOverLiveSpoken`, `TestVoiceOverLiveMemory`, `TestLiveRevealed`, `TestE2ELiveRegionNVDARules`

## [0.368.0] - 2026-12-19

### Added
- NVDA hears changes inside shadow DOM (web components: Lit, Shoelace, Ionic, Salesforce LWC). Chromium builds its accessibility tree from the flat tree, so to real NVDA a shadow root's content is the page's like any other; until now the page side watched only the document, which never sees a mutation inside a shadow root, and took the host (`document.activeElement`) as the focus:
  - The page side wraps `Element.prototype.attachShadow` (closed roots included) and finds the open roots already there and those the parser makes. Each root gets the document's observers that NVDA hears through, with the same callbacks and options: state changes of the focus and its ancestors, its `aria-describedby` text, the selection in what it controls, live regions, range values
  - NVDA's focus is the element focus is on inside the host's shadow roots (`FocusedElement.NVDAFocus`, marked `ComponentFocus`), so NVDA says the focused control ("More", "button", "collapsed"), its state changes ("expanded"), its description's new text and the item selected in the list it controls, as it does in the light DOM. Each root's own `focusin` listener catches a focus move inside one root, which fires none on the document
  - A polite or assertive region inside a root speaks by NVDA's live region rules; a region around the component is found from a change inside it (the batch's ancestor walk and parents cross from a root to its host)
  - ARIA set through `ElementInternals` changes no attribute, so it still isn't heard
- VoiceOver is unchanged: records from shadow roots are NVDA's alone (`liveRecord.NVDA`, `recordNVDA`), and its focus stays on the host
- The README (Shadow DOM, under the live regions) describes it
- New test: `TestE2EShadowDOMChanges` (an open and a closed root)

## [0.367.0] - 2026-12-19

### Added
- NVDA hears alerts and live-region content revealed by CSS, a popover or `<details>`: an element that goes from not rendered to rendered with no `hidden`, `aria-hidden` or `role` change (a `class` taken away, such as Bootstrap's `d-none`; `style.display` / `style.visibility` set; `showPopover()`; a `<details>` opened). To Chromium that is the tree change a `hidden` removal is (`ax_event_generator.cc`, `OnIgnoredChanged`: ALERT when an alert becomes unignored, the visibility:hidden→visible case), so:
  - an alert revealed that way is NVDA's alert event (IAccessible `event_alert`: "alert", its text, its focusable parts; not when empty or with focus in it)
  - content revealed inside an active `aria-live` / `status` / `log` region is text inserted into its parent for nvdaHelper's `ia2LiveRegions`, under the same rules as any insertion
  - content still hidden, an `aria-busy` region root and identical text stay silent
- The page side watches `class`, `style` and `open` too, and popovers through `beforetoggle` / `toggle`, and keeps the outermost elements not rendered in or around each live area as last seen, as records carry only old attribute values. Such a reveal is a batch record of its own (`reveal`), marked NVDA's alone (`liveRecord.NVDA`)
- VoiceOver is unchanged: it leaves these records out, so what it says and remembers stays as before
- The README (NVDA's live region rules) describes it
- Updated tests: `TestLiveRevealed`, `TestNVDALiveAlerts`, `TestNVDALiveSpoken`, `TestVoiceOverLiveSpoken`, `TestE2ELiveRegionNVDARules`

## [0.366.0] - 2026-12-18

### Added
- VoiceOver's trackpad gestures rotor clicks as it turns (Apple, "Use the trackpad gestures rotor", vo28035: "As you 'turn' the rotor, VoiceOver speaks each setting and plays a clicking sound"): with Trackpad Commander on, `twoFingerRotateClockwise` / `twoFingerRotateCounterclockwise` play `(sound: rotor click)` before the rotor list's name (low confidence on the name)
  - Apple says it of the gesture only: VO+Command+ArrowRight / ArrowLeft play no sound before the name
  - It is a sound effect: "Mute sound effects" (`VoiceOverMuteSounds`) silences it, VO+Z doesn't repeat it, and it is never marked cut off
- NVDA is unchanged: gestures never reach it
- The README (Sounds, Trackpad Commander) describes it
- Updated tests: `TestVOTrackpadCommands`, `TestE2EVoiceOverTrackpadCommander`

## [0.365.0] - 2026-12-18

### Added
- VoiceOver's "Toggle Web Navigation DOM or Group" (Apple, "Navigate webpages by DOM or group mode", vo2711: press "VO-H-H to display the Commands menu", type "dom", choose it), a Web command with no key (`preset.VoiceOverToggleWebNavigationCommand`):
  - The Commands menu lists it under Web by its description alone; Return runs it. A User command set can name it and give it a VO key, an Option key, a Quick Nav key or a modified trackpad gesture (Apple's vo28035: you "can assign" it to a gesture), and keyboard help then describes it
  - It flips "Navigate webpages by" between DOM order and grouping items on the tab for the session, the cursor's next key walking the page the new way (a cursor on a group of information goes on from its first item in DOM order). VoiceOver says "Groups, web navigation" (medium-low confidence: Kevin Yank's recording) or "DOM, web navigation" (low confidence, by analogy); it cuts off its speech and drops a waiting hint, as other VO commands do
  - An activity's NavigateBy, or one chosen with VO+X, applies again when it comes into force on a page change, as its other settings do

### Changed
- Navigating by grouping items, a list of more than one item is one stop, said "list", "3 items", which VO+ArrowRight / VO+ArrowLeft step over (Apple, vo2711: "If a webpage contains lists, interact with the list to navigate the list items", "You don't need to interact with groups that contain only one item", and VoiceOver "indicates the number of items in the list and when it has reached the end of the list"). Until now the cursor walked into every list:
  - VO+Shift+ArrowDown interacts with it, onto its first item; VO+ArrowRight / VO+ArrowLeft then keep to its items, and VO+ArrowRight on its last says "end of list", the cursor staying (low confidence on the words: the bookend grouping's)
  - A single-item list is walked into as before; DOM order is unchanged
- NVDA is unchanged: VO keys, gestures and the Commands menu never reach it
- The README (Grouping items, `VoiceOverNavigateBy`, the User command set, the Commands menu), `agent/SCREEN_READER.md` and the agent's prompt (`agent/render.go`) describe it
- Updated tests: `TestVoiceOverKeys`, `TestVoiceOverCommandNames`, `TestVoiceOverUserCommands`, `TestValidateCustom`, `TestE2EVoiceOverNavigateGroupingItems`, `TestE2EVoiceOverHelpMenus`, `TestE2EVoiceOverUserCommands`, `TestE2EVoiceOverTrackpadCommander`

## [0.364.0] - 2026-12-18

### Changed
- VoiceOver's Web Rotor has Frames on by default, as Apple's "Use the trackpad gestures rotor" (vo28035) says: on webpages the lists "vary based on the items you selected in the Web Rotor tab… By default, they include Links, Headings, Form Controls, Tables, Landmarks, and Frames" (high confidence; `preset.VoiceOverRotorDefault`). Until now Frames was off, as Mozilla bug 1662155 has it:
  - The default lists are Headings, Links, Window Spots, Form Controls, Tables, Landmarks, Frames, Web Spots, Articles; Apple gives no order, so Frames follows Landmarks and the others keep their place. Window Spots, Web Spots and Articles stay, Apple's "include" not being exhaustive
  - VO+U, VO+Command+ArrowLeft / ArrowRight, Arrow Quick Nav's Left+Up / Left+Down and the gestures rotor go through Frames, "No items in", "Frames menu" on a page without frames; the webpage summary and VO+Shift+I count "N frames" after landmarks on a page with frames
  - `preset.VoiceOverRotorListsAll` lists Frames once, among the defaults
- NVDA is unchanged: its Elements List is separate
- The README (`VoiceOverWebRotor`, the rotor's lists), `agent/SCREEN_READER.md` and the agent's prompt (`agent/render.go`) describe it
- Updated tests: `TestVoRotorEnabled`, `TestE2EVoiceOverRotor`, `TestE2EVoiceOverWebRotor`

## [0.363.0] - 2026-12-18

### Changed
- VoiceOver's webpage summary ("Speak webpage summary") and VO+Shift+I / VO+Shift+| ("Read webpage statistics") say the same sentence, worded as Apple's example in VoiceOver Utility › Web › General and the 10.9 guide ("The Apple - Accessibility page has 14 headers 52 links 8 window spots 1 form control"); medium confidence: one example, worded the same in two guides (`session/pageload.go`, `voPageSummary`):
  - "The <title> page has", the title as spoken on load, or without one the address as VO+Fn+F2 says it (`windowTitleJS`), then a count for every list the rotor has (`voRotor`, the Web Rotor setting), in its order, separated by spaces. Until now the summary counted only headings and links, and VO+Shift+I a fixed five lists, both joined with commas
  - Headings are "header" / "headers", every other list its rotor name in lower case, singular for 1 ("1 link", "8 window spots", "5 static text"), from one table (`voSummaryWords`)
  - A list with no items is left out (no more "0 tables"); with none counted the sentence is "The Shop page has", and with no lists in the rotor nothing is said
  - Window Spots (the user's web spots and the auto web spots) and Web Spots are counted, as are the optional lists the rotor has
  - Window Spots now sits just after Links in the default rotor (Headings, Links, Window Spots, Form Controls, Tables, Landmarks, Web Spots, Articles), where Apple's example has it, so the default summary reads "… 52 links 8 window spots 1 form control" (low confidence for the place)
- NVDA is unchanged: these are VoiceOver's own utterances
- The README (Page load, Web Rotor, VO+Shift+I), `agent/SCREEN_READER.md` and the agent's prompts (`agent/render.go`) describe it
- Updated tests: `TestVoPageSummary`, `TestVoPageStatistics`, `TestE2EVoiceOverPageLoad`, `TestE2EVoiceOverRotor`, `TestE2EVoiceOverWebRotor`

## [0.362.0] - 2026-12-18

### Added
- NVDA's multi-press global commands work while a JavaScript dialog (alert, confirm, prompt, beforeunload) is open, as NVDA's `globalCommands` scripts work over any window (`session/jsdialog.go`). Until now they changed nothing and the result said they weren't simulated:
  - NVDA+T pressed three times copies the dialog's title, "Copied to clipboard: 127.0.0.1:8080 says" (`script_title`, `api.copyToClip(title, notify=True)`)
  - NVDA+Control+X copies the last speech, "Copied to clipboard: …", or says "Nothing to copy" (`script_copyLastSpokenInformation`)
  - NVDA+X pressed twice opens the "Last spoken information" window, and NVDA+Shift+Up arrow pressed four times the prompt field's selection in an "NVDA Message" window (`ui.browseableMessage`), over the dialog. The window has the keys (`jsDialogMessageKey`: its document, buttons, NVDA+B, NVDA+C and the review cursor, as over the page); Escape or Close gives focus back to the dialog's control, NVDA saying the dialog, then the control, as focus returns (`eventHandler.doPreGainFocus`)
  - The page is frozen, so NVDA writes the clipboard itself (`writeClipboard`): the session's clipboard (NVDA+C, Chrome's Paste) has the text at once, the page's system clipboard once the dialog closes (`syncClipboard`). The same holds in the Open and Color dialogs
- VoiceOver is unchanged: it hears none of NVDA's windows, and its keys in the dialog (`jsDialogVOKey`) are as before
- The README's JavaScript dialogs and Browseable messages paragraphs describe it
- Updated tests: `TestE2EJavaScriptDialogs` (the four commands in a prompt, Escape and Close back in it), `TestE2EBrowseableMessages` (the window over an alert), `TestJSDialogTitle` (NVDA+T's presses copying the title)

## [0.361.0] - 2026-12-18

### Added
- NVDA's message window (NVDA+X, NVDA+F or NVDA+K pressed twice, NVDA+Shift+Up arrow pressed four times; `session/browseable.go`) takes browse mode's full text-reading keys in its document, as NVDA's `cursorManager` has them. Until now only Up / Down arrow and Control+Home / End read it, and other keys said "that key does nothing there":
  - Left / Right arrow by character (by symbol name), Control+Left / Right arrow by word (browse mode's words, `wordUnitOf`, within the line), Home / End the line's first and last character, Control+Up / Down arrow and Page Up / Down by line, Alt+Up / Down arrow by sentence (`_caretMovementScriptHelper`). There is no character between two lines, and no move past the end, as in NVDA's virtual buffer
  - Shift with all of them, and Control+A, select, saying "… selected" / "… unselected" (`_selectionMovementScriptHelper`, `speakSelectionChange`); moving the caret drops the selection, "… unselected"
  - Control+C copies the selection to the session clipboard as a virtual buffer copies it (paragraphs without their line feeds, joined with CRLF; `_get_clipboardText`) ("Copied to clipboard: …"), or says "No selection" (`script_copyToClipboard`). Alt+C and the Copy button still copy the whole message ("Copied to clipboard")
  - NVDA+Shift+Up arrow reports the selection ("… selected", spelled pressed twice) instead of always "No selection"; NVDA+Up arrow spells its line pressed twice. NVDA+Down arrow (say all) moves the review cursor to the caret's line without leaving object review (`api.setReviewPosition`)
  - The review cursor's document review reads the message's text there: NVDA+Numpad7 / Numpad1 no longer skip it on the document or its lines (`review.getDocumentPosition`), the caret moving takes the review cursor to it, switching object review to document review (`review.handleCaretMove`), and NVDA+F10 selects in it. On the window's buttons document review is still skipped
  - The keys are recog.go's (the content recognition Result's), shared now: `cursorManagerKey`, `recogCaretMove`, `recogSelect` work on any result and `docCaret`, and `newTextResult` makes one of plain text with its own word unit
- NVDA's Log Viewer (NVDA+F1; `session/devinfo.go`) takes an edit's caret keys with NVDA's editable text echo (`editableText.py`). Until now only Up / Down arrow and Control+Home / End moved its caret, and other keys weren't simulated:
  - Left / Right arrow and Home / End read the character at the caret ("blank" on a line's end), Control+Left / Right arrow the word (ICU's, `winWordUnit`, a line feed a word of its own), Control+Up / Down arrow the paragraph (a line); Up / Down arrow and Page Up / Down (a page of lines) keep the caret's column
  - Shift with them, and Control+A, select ("… selected" / "… unselected"); moving the caret drops the selection, "… unselected" (auto select detection)
  - Control+C copies the selection with nothing said, as NVDA says nothing copying in a native edit. NVDA+Shift+Up arrow reports the selection
  - Object review reads the edit at its caret and selection, and follows the caret
- VoiceOver is unchanged: it hears none of NVDA's windows
- The README's Browseable messages, Log Viewer and Outside the page sections describe it
- New tests: `TestTextResultUnits`, `TestMessageClipboardText`. Updated tests: `TestE2EBrowseableMessages` (the caret keys, selection, copy and document review in the window), `TestE2EBrowseableGlobals` (the selection reported, say all from the cursor), `TestE2ENVDADevInfo` (the Log Viewer's caret keys, selection and silent copy), `TestE2EReviewEverywhere` (document review in a message window, skipped on its buttons), `TestReviewCommands`, `TestSelectionMessage`

## [0.360.1] - 2026-12-18

### Fixed
- VoiceOver's Commands menu (VO+H+H) and keyboard help (VO+K) now use the categories and words of Apple's [web commands table](https://support.apple.com/guide/voiceover/vo27972/mac) (`preset/voiceover_commands.go`'s `voiceOverCommandTable`):
  - VO+Command+Y / VO+Command+Shift+Y ("Move to the next column" / "Move to the previous column") are under Web, not Navigation. Apple's [navigation table](https://support.apple.com/guide/voiceover/cpvokys04/mac) doesn't list them
  - VO+B is worded as Apple words it: "Read from the beginning of a webpage to the current location", not "…the webpage…". The old description is now in `voiceOverCommandAliases`, so a User command set naming it still validates and runs VO+B
  - VO+Q ("Turn single-key Quick Nav on or off") is listed under Web as well as General, since both of Apple's tables list it. A User command set naming it runs the General entry, the first one, and keyboard help gives General's description
  - Nothing else VoiceOver says changes. NVDA is unchanged
- The README's help-menu paragraph says so
- Updated tests: `TestVoiceOverKeys`, `TestVoiceOverCommandNames`, `TestE2EVoiceOverHelpMenus` (the Commands menu's Web category)

## [0.360.0] - 2026-12-18

### Added
- VoiceOver Utility's Commands > Quick Nav options ([Apple](https://support.apple.com/guide/voiceover/commands-category-voe7adb19917/mac)), as preset settings (`session/voquicknav.go`). Until now each was fixed in code. Apple states no default for any of them; each default is the behaviour before (low confidence), so the defaults change nothing:
  - "Always allow typing in text fields" ("Type text instead of entering commands when the VoiceOver cursor is focused on a text area"): `preset.Preset.VoiceOverQuickNavTypingOff`, `session.SetVoiceOverQuickNavTyping`. On by default. Off, while single-key Quick Nav is on, a character key in a focused text field is its Quick Nav key and doesn't reach the field ([AppleVis](https://applevis.com/bugs/mac/cannot-use-first-letter-navigation-tables-single-key-quick-nav-when-always-allow-typing): "single key quicknav might activate and try to move the cursor to a different element"), and the `type` action goes through `typeThroughVoiceOverKeys`. Once VoiceOver interacts with the field (VO+Shift+ArrowDown), keys type again. Keyboard help, the Commands menu and a User command set's Quick Nav keys follow it (`voTypesInField` replaces `inTextField` wherever single-key Quick Nav yielded to a text field)
  - "Left and right arrow keys": `preset.Preset.VoiceOverQuickNavLeftRight`, `session.SetVoiceOverQuickNavLeftRight`. `arrow`, the default, toggles arrow-key Quick Nav; `single` toggles single-key Quick Nav; `both` turns both on when both are off, otherwise both off (low confidence); `nothing` leaves the arrows to the page while arrow-key Quick Nav is off, and does nothing while it is on. The Commands menu's and keyboard help's entry for `ArrowLeft+ArrowRight` follows it (low confidence in the words). Validated by `preset.Validate`
  - "When toggling Quick Nav": `preset.Preset.VoiceOverQuickNavToggleTone`, `session.SetVoiceOverQuickNavToggleTone`. Speak by default. Play Tone has VO+Q, VO+Shift+Q and `ArrowLeft+ArrowRight` play `(sound: quick nav on)` / `(sound: quick nav off)` in place of "Single-Key Quick Nav on" / "Quick Nav on" and their "off". The sound names are low confidence, in `voWords`. "Mute sound effects" (`VoiceOverMuteSounds`) mutes them
  - Activities don't carry them: Apple's list of the settings an activity includes is Verbosity, Voices, Navigation and Hot Spots
  - NVDA is unchanged: VO keys and Quick Nav keys never reach it, and with Quick Nav off, or in its modes that take the keys (`nvdaModeTakesKeys`), keys go where they went before
- The README's Quick Nav section and the agent's prompt describe them (the prompt only when a preset changes one)
- New tests: `TestValidateVoiceOverQuickNav`. Updated tests: `TestVoiceOverKeys` (Left+Right under each choice, the tone, a text field with typing not always allowed), `TestVoiceOverQuickNavCommands` (the Commands menu's Left+Right), `TestVoiceOverQuickNavLeavesKey`, `TestVoiceOverCommandsInPrompt`, `TestE2EVoiceOverSingleKeyQuickNav` (a text field with typing not always allowed, then interacting with it), `TestE2EVoiceOverArrowQuickNav` (Left+Right's choices, the tone, muted), `TestE2EVoiceOverUserCommands` (a user Quick Nav key in a text field)

## [0.359.0] - 2026-12-18

### Added
- VoiceOver's NumPad Commander (`session/vonumpad.go`). Until now VO+Clear said nothing, and the result said NumPad Commander isn't simulated. Apple: VO-Clear turns "the option to control VoiceOver with numeric keypad keys on or off", "only available if your keyboard has a designated Clear key" ([general commands](https://support.apple.com/guide/voiceover/cpvokys01/mac); [VoiceOver Utility > Commanders > NumPad](https://support.apple.com/guide/voiceover/cpvounum/mac)):
  - VO+Clear (`VO+NumLock`, the Mac keypad's Clear key by its code) turns it on or off for the session, saying "NumPad Commander on" / "NumPad Commander off" (low confidence: Apple prints no words; in `voWords`, as "Trackpad Commander on" is). It is off by default
  - While it is on, Playwright's keypad keys (`Numpad0` … `Numpad9`, `NumpadAdd`, `NumpadSubtract`, `NumpadMultiply`, `NumpadDivide`, `NumpadDecimal`, `NumpadEnter`, `NumpadEqual`, `Clear` / `NumLock`), alone, with Command, Option, Control or Shift, or with `Numpad0` held (`Numpad0+Numpad4`), have Apple's default assignments from the [NumPad Commander chart](https://help.apple.com/voiceover/vo/en/VONumPad.html) (`voNumPadCommands`). Most run an existing VO key's handler, as `session/votrackpad.go` does for gestures, where VoiceOver is (its menus, Find field and scrolling too): Numpad8 / 2 / 4 / 6 move the VoiceOver cursor, Numpad5 performs the default action, Numpad9 / 7 start / stop interacting, Numpad1 the Item Chooser, NumpadAdd the shortcut menu, NumpadSubtract the Help menu, Clear the Dock, `=` the menu bar, `/` the Window Chooser, `*` the desktop (the keys that leave the browser keep their answer), NumpadDecimal Escape. Command reads text (sentences, words, lines, underline / italic / bold, Find, select, text attributes), Option positions, Control+5 clicks, Shift links the cursors and reads tables, and Keypad 0 held finds tables, images, controls, headings, links, visited links, web spots, auto web spots and opens the web rotor. Unassigned keys, modifiers held together, and the commands the session lacks (Option's screen grid, Command's characters, Shift's parent row and headers) do nothing, and the result says so. The result starts "NumPad Commander, <key> (<command>): "
  - The keypad keys go to VoiceOver alone, in every NVDA mode as with the VO lock: they cut its speech off, reach neither NVDA nor the page, and type no digits. NVDA+ keys stay NVDA's. A User command set's VO key doesn't change what a keypad key runs
  - Keyboard help (VO+K) says a keypad key's name ("Keypad 8", "Command-Keypad 7", "Keypad 0-Keypad 4") and command, and the Commands menu (VO+H+H) lists the assignments in a "NumPad Commander" category after General (and Quick Nav), Return running one, while it is on (low confidence in the key names and the category)
  - NVDA is unchanged while NumPad Commander is off, the default: its numpad review and object navigation keys work as before. While it is on, NVDA no longer hears them (the README says so)
- The README describes it
- New tests: `TestVONumPadCommands`, `TestE2EVoiceOverNumPadCommander`. Updated tests: `TestVoiceOverKeys` (VO+Clear and VO+NumLock toggle NumPad Commander), `TestE2EVoiceOverHelpMenus` (VO+Clear on, keyboard help on the keypad, the Commands menu's NumPad Commander category, VO+NumLock off)

## [0.358.0] - 2026-12-18

### Added
- VoiceOver meets a web notification with `requireInteraction: true` as a macOS alert (`session/voalert.go`), no longer as a banner. Chrome shows a notification that never times out as an alert (`IsAlertNotificationMac`; its other case, a progress notification, a page can't make). Apple, [Work with notifications](https://support.apple.com/guide/voiceover/vo082d92ca69/mac): "VoiceOver says Notification Alert while the VoiceOver cursor automatically moves to the notification; the cursor remains there until you take an action or navigate elsewhere":
  - VoiceOver says "Notification Alert", then the banner's items ("Google Chrome", the title, the site, the body), cutting nothing off. The site falls back to its eTLD+1 past 19 characters (`kMaxDomainLengthAlert`) rather than 28. Its cursor moves onto the notification, outside the page, and its hint after the pause names the actions ("Actions available", "Close", "Options"). The action during which it came reports that the cursor is on it
  - VO+Command+Space opens the Actions menu ("Actions", "Close"), which works as an item's. Close takes the alert away and fires the page's `close` event on its `Notification`; a service worker registration's `showNotification` has none to fire. Options (macOS's menu) isn't simulated. VO+Fn+F3 and VO+Fn+F4 describe it, VO+Shift+N reads its hint, and its other commands do nothing there. No VO key reaches the page
  - A VoiceOver navigation key (VO+arrows, VO+Home / End / Page Up / Page Down, VO+Shift+Fn+F4, VO+Command+Fn+F4, VO+Shift+Fn+F5, VO+Command+Fn+F5, Quick Nav's arrows and letters) takes the cursor back into the page, where it was, and does what it does from there. So does keyboard focus moving, or a new document
  - VO+N's Notifications menu lists the alert until it is closed (from VoiceOver, or by the page's `close()`), not for a banner's five seconds
  - Low confidence: the words after "Notification Alert", the hint and the actions. They are in one table, `alertWords`
  - NVDA's toast is unchanged
- The page shim sends each notification's id and `requireInteraction` to Go, and `close()` tells Go the page closed it. The README and the agent instructions describe it
- New test: `TestBannerSpeechAlert`. Updated test: `TestE2ENotifications` (an alert's speech, cursor, Actions menu, VO+Fn+F3 / F4, VO+N, VO+ArrowLeft back into the page, closed by the page and by VoiceOver)

## [0.357.0] - 2026-12-18

### Added
- VoiceOver reaches Chrome's Mac menu bar with VO+M (`session/vomenubar.go`). Until now VO+M said nothing, and the result said it left the browser. Apple: VO-M "Move to the menu bar"; [Use menus](https://support.apple.com/guide/voiceover/vo27974/mac):
  - VO+M lands on the Apple menu: VoiceOver says "menu bar", "Apple", "menu bar item". The menus are Chrome's (`chrome/browser/ui/cocoa/main_menu_builder.mm`) after the Apple menu: Chrome, File, Edit, View, History, Bookmarks, Profiles, Tab, Window and Help. Their items are the English `IDS_*_MAC` strings ("…" for "...", "Google Chrome" for the product name), with their key equivalents from `accelerators_cocoa.mm` and the builder. They are in one table, `macMenuBarItems`. Left out: separators, the Option-key alternates, hidden items, items a feature, device or AppKit adds, History's recently visited pages and the bookmarks
  - ArrowLeft / ArrowRight move across the menus, wrapping. ArrowDown or VO+Space opens a menu and says its first item the way the context menu's items are said (`voChromeMenuItemSpeech`): its title, its key equivalent as VoiceOver reads it, "menu item", then "submenu" for an item that opens one ("New Tab", "Command-T", "menu item"). ArrowUp / ArrowDown move through the enabled items, wrapping. Dimmed items are skipped: Back and Forward with no page to go to, Reopen Closed Tab with no closed tab, the Recently Closed header, and Stop
  - Type-select works as in the context menu. ArrowRight, Return, Space or VO+Space opens a submenu (Edit's Find, Spelling and Grammar, Substitutions, Transformations, Speech; View's Developer); ArrowLeft or Escape closes it. ArrowRight / ArrowLeft on another item open the next / previous menu. Escape closes a menu, then leaves the bar, saying nothing more
  - Choosing New Tab, Reopen Closed Tab, a recently closed tab in History (listed by address), Open Location… (the address bar, as Command+L), Close Tab, Find…, Find Next, Find Previous, Reload This Page, Home, Back, Forward, Select Next Tab or Select Previous Tab runs Chrome's command, as its key does. The other items close the bar, and the result says they aren't simulated and what Chrome, or macOS for the Apple menu, would do
  - VO+M pressed again right after VO+M is VO-M-M: it goes to the status menus, which leave the browser (not simulated, as before). Pressed later, VO+M goes back to the Apple menu
  - Every key goes to the bar, as with the context menu, and reaches neither NVDA nor the page. NVDA hears only what a chosen command does, and is otherwise unchanged
  - Low confidence: VoiceOver's words ("menu bar", "menu bar item", "submenu", "Apple", the spoken key equivalents such as "Command-T"), the Apple and Profiles menus' items, and "Settings…" (AppKit's title for "Preferences…"). They are in `chromeUIWords` and the table
- The README and the agent instructions describe it; the Commands menu's comment no longer counts VO+M among the keys that leave the browser
- New tests: `TestE2EVoiceOverMenuBar`, `TestVoiceOverMenuBarItems`, `TestVoiceOverMenuBarSpeech`. Updated tests: `TestVoiceOverKeysOrientation` (VO+M opens the bar, VO+M twice the status menus), `TestE2EVoiceOverReportCommands` (VO+M says "menu bar", "Apple", "menu bar item"; Escape leaves it)

## [0.356.0] - 2026-12-18

### Added
- VoiceOver hears Chrome's download bubble as on macOS (`session/downloads.go`); NVDA's alert speech, F6 order and Alt+Shift+A are unchanged:
  - As the bubble shows inactive (as NVDA hears its alert), VoiceOver says the grd's `is_macosx` `IDS_SHOW_BUBBLE_INACTIVE_DESCRIPTION`, "This dialog is not currently focused. Press Command-Shift-Option A to focus this dialog." (`downloadWords.inactiveMac`), and lists it in VO+N's Notifications menu. `ViewAccessibility::AnnounceText` announces at `kHigh` (`AnnounceAlert`), which `AXPlatformNodeMac::AnnounceTextAs` hands to `PostAnnouncementNotification` with `is_polite` false: `NSAccessibilityPriorityHigh`, so it cuts off what VoiceOver was saying, unlike the find bar's polite count (high confidence on the legacy route, medium-high overall, medium-low in its order). "Enable Web Announcements" off silences it, as it does the find bar's count (low confidence that the setting covers Chrome's own interface)
  - Command+Shift+Option+A (`Meta+Alt+Shift+a`, `Command+Shift+Option+A`: `IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY`, `global_keyboard_shortcuts_mac.mm`'s `GetShortcutsNotPresentInMainMenu`; `browserkeys.go`) focuses the bubble as Alt+Shift+A does, the page getting the keydown first (a handler cancelling it stops Chrome) and NVDA's speech not hearing it; with no bubble open without focus it does nothing
  - Focus entering the bubble (that key, F6, Alt+Shift+A) is spoken as the permission bubble's views dialog: "Recent download history", "dialog", then the focused row's button ("report.csv 8 B • Done", "button", the "•" at VoiceOver's punctuation level); with "Automatically speak text in dialog boxes" off, the button alone. Tab, Shift+Tab and the arrow keys say each control; VO+ArrowRight / VO+ArrowLeft move VoiceOver's cursor over the controls, focus following, the boundary sound at either end (VO+Space isn't simulated, no VO key reaches the page); Escape and Shift+F6 have VoiceOver speak the page's focus again (`voFocusBack`)
  - The action results name Command+Shift+Option+A and the Mac's announcement
- The README and the agent instructions describe it
- Updated tests: `TestDownloadWords`, `TestBrowserKey`, `TestE2EChromeDownloadBubble` (VoiceOver's announcement and Notifications menu, its speech on F6, Tab, VO+ArrowLeft / VO+ArrowRight, Escape, and Command+Shift+Option+A)

## [0.355.0] - 2026-12-18

### Added
- VoiceOver's cursor leaves the web area for Chrome's window (`session/vowindow.go`), as every item's hint already promised ("To exit this web area, press Control-Option-Shift-Up Arrow."). Apple: "To exit an area or group, press VO-Shift-Up Arrow", "press VO-Shift-Escape to jump to the top level of the app you're in", "Stop interacting with an item: VO-Shift-Up Arrow":
  - VO+Shift+ArrowUp at the page's top level (it said "VoiceOver isn't interacting with a group or a control: nothing happened."), and VO+Shift+Escape from anywhere in the page (it went to the top of the page), unwinding every level at once, play `(sound: stop interacting)` and say "out of HTML content", then the web area: "<title>", "HTML content"
  - In the window VO+ArrowRight / VO+ArrowLeft (VO+Shift+ArrowRight / ArrowLeft, arrow-key Quick Nav's Right / Left, flickRight / flickLeft) move among the tab strip, the toolbar and the web area (low confidence in the order, one table: `voWindowParts`), `(sound: boundary)` at either end
  - VO+Shift+ArrowDown interacts with the tab strip ("tab group": NSAccessibilityTabGroupRole) or the toolbar ("toolbar"), from Chromium's `ax_platform_node_cocoa.mm`. Tabs are "<title>", "selected" for the active one, "tab", "1 of 2"; the toolbar's controls are NVDA's (#492): "Back" ("dimmed" with no page to go back to), "Forward", "Reload", "Address and search bar", the address, "edit text", Downloads once there are downloads, "Chrome", "menu pop-up", "button". VO+Shift+ArrowUp stops ("out of toolbar")
  - VO+Space activates a tab (heard as a tab switch), presses Back, Forward or Reload (their commands, as `pressToolbarButton` runs them), and focuses the address bar (`sayChromeFieldVO`), the cursor staying there with VO keys working; Downloads and the app menu button (Chrome's NSMenu on a Mac) aren't simulated. Keyboard focus follows the cursor onto an enabled button (Chrome's toolbar has focus there) and into the address bar; the buttons' tooltips are help tags (hint, VO+Shift+H)
  - VO+Shift+ArrowDown on the web area goes back into the page (`(sound: interact)`), its cursor where it was, as focus going back to the page does
  - Hints there: "You are currently on a toolbar, inside of <window title>.", "inside of a toolbar" for its controls, "inside of a tab group" for a tab, with their instructions and no web area exit; the web area's is "You are currently on HTML content, inside of <window title>.", "To enter the web area, press Control-Option-Shift-Down Arrow." (`preset.VoiceOverWindowHint`)
  - The page's other VO commands (the rotor, find, VO+A, …) answer there as in Chrome's address bar: not simulated in Chrome's own interface. The wording beyond Chromium's roles and names is low confidence (`chromeUIWords`, `preset/hints.go`)
  - NVDA is unchanged: it hears none of the cursor's moves or the toolbar's focus moves (a tab switch or load VO+Space sets off is heard as any is), and its toolbar keys (F10, Alt, Shift+Alt+T) work as before
- The README and the agent instructions describe it
- New tests: `TestE2EVoiceOverChromeWindow`, `TestVoiceOverWindowHint`. Updated tests: `TestE2EVoiceOverActivate` (VO+Shift+Escape reaches the window, VO+Shift+ArrowDown comes back), `TestE2EVoiceOverActionsMenu` (VO+Shift+ArrowUp at the top level leaves the web area)

## [0.354.0] - 2026-12-18

### Added
- NVDA's Advanced panel has its Microsoft UI Automation group's "Use UIA with Microsoft Edge and other Chromium based browsers when available:" combo box (`UIAInChromiumCombo`, `[UIA] allowInChromium`), before the Annotations group as in NVDA: Default (Only when necessary), Only when necessary, Yes, No, in context `advanced.uiaWithChromium`, its label split in half by a newline as NVDA's is and its access key C (shared with the categories list's "&Categories:"). It is a `preset.NVDAInertSetting` (`NVDAAllowUIAInChromium`, default 0): enabled with the warning box, set back by Restore defaults, saved by OK, NVDA+Control+C and configuration profiles, reverted by NVDA+Control+R
  - Default, Only when necessary and No have NVDA read Chrome through IAccessible2 (`_isUIAWindowHelper`), as the simulation does. Yes would have it use UI Automation, which isn't simulated: OK's result says so (`uiaInChromiumNote`)
- The README describes it; its "Left out" sentence names the UI Automation group's other controls
- Updated tests: `TestSettingsPanel`, `TestSettingsPanelInert`, `TestSettingsPanelTabOrder`, `TestNVDADefaultsConfigSpec` (`preset`), `TestE2ENVDASettingsPanels`. End-to-end tests whose Tab counts grew by one for the new combo box: `TestE2ENVDAConfigurationRevert` (`session/nvdaconfig_e2e_test.go`, 4 to 5), and `TestE2EReportDetails` and `TestE2EReportAriaDescription` through `uncheckAnnotation` (`session/nvdasettings_e2e_test.go`, 3 to 4)

## [0.353.0] - 2026-12-18

### Added
- NVDA reaches Chrome's toolbar and app menu on Windows (`session/chromeui.go`, `session/browserkeys.go`). Until now the page got these keys instead of Chrome. Chrome's documented shortcuts (medium confidence; the page gets their keydown first and can cancel it, as with Chrome's other keys it doesn't reserve):
  - Alt pressed and released alone, and F10 (`IDC_FOCUS_MENU_BAR`), focus the app menu button. NVDA reads it as a focus change: "Chrome", "menu button", "sub Menu" (views' `kPopUpButton` with a menu popup), "Customize and control Google Chrome" (its tooltip, as its description)
  - Shift+Alt+T (`IDC_FOCUS_TOOLBAR`) focuses the toolbar's first enabled control
  - The toolbar is Back, Forward (both skipped while disabled), Reload, the address bar, Downloads (once there are downloads) and the app menu button. ArrowLeft / ArrowRight and Tab / Shift+Tab go round it, Home / End go to the first / last, and moving onto the address bar focuses it as Control+L does. Enter or Space presses a button: Back, Forward and Reload run their commands, Downloads isn't simulated, and Chrome (ArrowDown too) opens the app menu. Escape gives focus back to the page, which NVDA reads as focus returning to the document. The page gets none of the keys pressed there
  - Alt+F and Alt+E (`IDC_SHOW_APP_MENU`) open the app menu, a views menu read as the context menu is: focus enters it on "New tab Ctrl plus T", "t", and a submenu's item says "sub Menu". The items are New tab, New window, New Incognito window, History, Downloads, Bookmarks and lists, Print..., Find..., More tools, Help, Settings and Exit (low confidence: the chromium reference holds no `IDS_` strings; `appMenuItems`)
  - New tab and Find... run Control+T's and Control+F's commands. History opens its submenu (ArrowRight or Enter; ArrowLeft or Escape close it), which lists History Ctrl+H and the session's recently closed tabs; Enter on a tab reopens it as Control+Shift+T does. The other items close the menu, and the result says they aren't simulated. Escape closes the menu, focus going back where it was: the app menu button, the address bar, the find bar or the page
  - F10 then Enter says "Chrome", …, then "New tab Ctrl plus T", "t". Escape says the button again, and Escape again reads the page
  - NVDA's object navigation finds the toolbar's buttons in Chrome's tool bar: Back, Forward ("unavailable" with no page to go to), Reload, the address bar, Downloads, then "Chrome", the last object (the address bar was the last before). With the toolbar focused, NVDA+NumpadMinus focuses a button. NVDA's report commands report the focused button
  - The names and tooltips are in `chromeUIWords` (`IDS_ACCNAME_BACK` / `IDS_TOOLTIP_BACK` and the like), at low to medium confidence
  - VoiceOver is unchanged: these are Windows keys, and on a Mac Chrome has a menu bar instead, which isn't simulated. VoiceOver says what it said for the keys and nothing of the toolbar or the menu. `Option` (or `Opt`) pressed alone is now the Mac's Option key: pressed as Alt, said "option" with VoiceOver's modifier announcement on, and none of Chrome's Windows keys, as `Option+F` already was (it types "ƒ")
- The README and the agent instructions describe it
- New test: `TestE2EChromeAppMenu`. Updated tests: `TestBrowserKey` (the new keys; F10 and Alt+F are now browser keys), `TestChromeUI` (the toolbar and the app menu), `TestParseKey` (`Option` alone), `TestE2EAddressBar` (the tool bar's new objects), `TestE2EToggleKeys` (`Option` for VoiceOver's "option"; Alt alone focuses the button), `TestE2ESpeechCutOff` (Escape after Alt alone)

## [0.352.0] - 2026-12-18

### Added
- NVDA hears Chrome's download bubble on Windows (`session/downloads.go`). A download the page starts (an `<a download>` link, a `Content-Disposition: attachment` response, a `blob:` URL) is heard through CDP (`Browser.setDownloadBehavior` with `eventsEnabled` on a browser session of the session's own, `Browser.downloadWillBegin`, `Browser.downloadProgress`). Chrome shows the bubble's partial view without moving focus and announces `IDS_SHOW_BUBBLE_INACTIVE_DESCRIPTION` (`DownloadToolbarUIController::OnBubbleAnchorAssembled`, `AnnounceText`). NVDA speaks it as IAccessible `event_alert` does: "This dialog is not currently focused. Press Alt-Shift A to focus this dialog.", "alert" (not asleep; not again for a download that begins while the bubble is open)
  - The bubble stays open while a screen reader runs (`GetAutoCloseDelay` returns `TimeDelta::Max()` under `kScreenReader`); a click in the page or Escape closes it (`BubbleCloser`)
  - The action's result names the file, its size and state, and the Downloads toolbar button's tooltip, its accessible name: "1 download in progress" (`IDS_DOWNLOAD_BUBBLE_TOOLTIP_IN_PROGRESS_COUNT`), then "New download available" (`IDS_TOOLTIP_DOWNLOAD_ICON_NEW_DOWNLOAD`). NVDA's object navigation finds the button in Chrome's tool bar
  - F6 or Shift+F6 (from the page, the address bar or the permission prompt) and Alt+Shift+A focus the bubble: NVDA says "Recent download history", "dialog", then the row's button (file name and status line, "report.csv 8 B • Done"). Tab, Shift+Tab and the arrow keys go round the rows' buttons and quick actions ("Show report.csv in folder", "Open report.csv"; "Pause …", "Cancel …" in progress), which NVDA's object navigation reads too. Escape closes it; F6 goes on to the prompt or the address bar, Shift+F6 back to the page, the bubble closing. Pressing its buttons isn't simulated
  - The status line follows Chrome's: "↓ 4/8 KB • 10 seconds left", the time left estimated from successive CDP progress events ("Resuming..." before a rate is known). CDP reports an interrupted download as canceled too, so a failed one reads "Canceled" (the result says "canceled or failed"). In a persistent context the files go to a directory of the session's, removed as it ends
  - The strings are Chrome's English Windows ones from `generated_resources.grd`, in one table (`downloadWords`)
  - VoiceOver's feed is unchanged: the Mac's bubble isn't modelled, so VoiceOver hears nothing of a download or of the bubble
- The README and the agent instructions describe it
- New tests: `TestDownloadWords`, `TestDownloadState`, `TestE2EChromeDownloadBubble`

## [0.351.0] - 2026-12-18

### Fixed
- A VoiceOver heading search finding nothing with the VoiceOver cursor on no heading (on text after the last heading, say) says "Heading not found" in place of the not-found sound, as Mozilla bug 1790435 quotes VoiceOver on macOS 13 for VO+Command+H (medium confidence): VO+Command+H / VO+Command+Shift+H and single-key Quick Nav's H / Shift+H; the rotor's Headings list moved through with VO+Command+ArrowDown / ArrowUp (which said nothing), VO+ArrowDown / ArrowUp off a table and arrow-key Quick Nav's Up / Down follow by analogy, as the bug quotes no words for the rotor (lower confidence). The cursor and focus stay, and the action's result says so
  - It is VoiceOver's own speech (`sayVOOwn`): left alone by the punctuation level, repeated by VO+Z, and said with "Mute sound effects" on. The wording is `voWords["findNone"]` ("%s not found"); `voFindNone`, `voSayNone` and `voOnItem` in `session/voiceover.go`
  - On the last heading VO+Command+H still says "Last heading", "heading level N", then its name. Searching backwards from the first heading while on it, the heading levels (Quick Nav's 1–6), VO+Command+M and the other find commands keep the sound: their words weren't recorded. NVDA is unchanged
- The README and the agent instructions say so
- Updated tests: `TestE2EVoiceOverFindCommands`, `TestE2EVoiceOverSingleKeyQuickNav`, `TestE2EVoiceOverRotor`, `TestE2EVoiceOverCursorTable` (VO+ArrowUp off a table with no heading above). New test: `TestVoNoneWords`

## [0.350.0] - 2026-12-18

### Fixed
- VoiceOver reads Chrome's unlabeled-image prompt and role. With a screen reader running, Chrome's renderer always runs its image annotator (`AXImageAnnotator`, `ax_annotators_manager.cc`, `ax_image_annotator.cc`; Google's image descriptions off, the default). CDP's tree doesn't carry what the browser adds, so the session now works it out per frame (`session/voimage.go`). An image qualifies when it isn't ignored, its name is blank or trivial (fewer than 3 codepoints left once Chrome's image stopwords, copied from `ax_image_stopwords.cc`, and words of 2 or fewer Latin or Devanagari codepoints are dropped, splitting on ASCII digits, spaces and Chrome's punctuation: `alt="the"`, `alt="Logo"`, `alt="a1b"`; not `alt="IMG_2041.jpg"`, which leaves "IMG", nor `alt="Graphic"`) but not `alt=""`, its box is at least 16x16 CSS px, it has a src, and its document's origin (the window's, `origin`) is http, https, file or data (an opaque origin, as a `data:` page or a sandboxed frame has, is not; an `about:blank` or `srcdoc` frame has its parent's). Whatever holds it, a link included, it is still an image of its own:
  - The first image to qualify in a frame takes its eligible slot for good (Chrome's `first_unlabeled_image_id_`, kept per tab and frame): it stays the eligible one when script later gives it alt text or removes it, and no other takes its place. Chrome adds "To get missing image descriptions, open the context menu." to its name (after ". " when it has one), so under Navigate Images' default ("With Descriptions") the VoiceOver cursor now lands on it, where it skipped it. VO+ArrowRight on a 20x20 `<img src="/a.png">` says "To get missing image descriptions, open the context menu.", "Unlabeled graphic", then its hint
  - Every other one is silently eligible: no prompt, still skipped under "With Descriptions", said by its file name and "Unlabeled graphic" under "Always" (low confidence on that pair)
  - Both are "Unlabeled graphic" (not lowercased, ahead of an `aria-roledescription`) where VoiceOver said "image": focus speech, the cursor, the rotor's Images list, VO+Command+G, Quick Nav's G and i, the hint ("You are currently on an Unlabeled graphic, …") and VO+Fn+F3
  - A link or document that holds exactly one such image (at most three levels down, no other node with a name; `FindExactlyOneInnerImageInMaxDepthThree`; a link named by `aria-label` isn't one) has the image's status too, as Chrome sets it on the container. VoiceOver says "Unlabeled graphic" for it in place of "link" (`accessibilityRoleDescription` looks at the status alone), after the image's name with the prompt
  - The facts the tree lacks (src, box, `alt=""`, origin) of all candidate images are read in one call
  - The words are in one place (`voUnlabeledImageWords` in `preset/announce.go`): the prompt at medium confidence (heard with NVDA and Chrome 143; the Mac string wasn't read), the role at medium-high. The status is carried on `FocusedElement.VoiceOverImageAnnotation` and `BrowseField.VoiceOverImageAnnotation`, never set in NVDA's paths. NVDA is unchanged. Chrome's "Get Image Descriptions from Google" context-menu item is not simulated
- The README (the VoiceOver cursor's Navigate Images and the role words), `agent/SCREEN_READER.md` and `voweb.go` describe it
- `voPage`'s image without alt text (the VoiceOver e2e tests' page) is now 10x10, so it stays the image those tests skip
- `TestE2EVoiceOverSingleKeyQuickNav`'s image is now `alt="Acme Logo"` (was `Logo`). Its gif data URL is truncated, so the image is broken and laid out at its alt text's size (about 49.78x18, not 1x1). A broken image counts at that box's size, as in Chrome (`GetRelativeBounds` against 16x16), so with `Logo` it is a real unlabeled image
- New tests: `TestVoiceOverUnlabeledImage`, `TestVoImageAnnotations`, `TestVoImageSnapshotDecode`, `TestE2EVoiceOverUnlabeledImage`, `TestE2EVoiceOverUnlabeledImageNamedLinkAndSrcdoc`

## [0.349.0] - 2026-12-18

### Fixed
- VoiceOver says a link keyboard focus reaches with its state words, then "link", then its name, as real VoiceOver does (macOS 26.7.3, Chrome 158 and Safari 26.6.2 agree): Tab onto `<a href>Edit<span class="sr"> Revenue</span></a>` says "link", "Edit Revenue", and onto a nav's current page link "current page", "link", "Dashboards", where it said the name first. The VoiceOver cursor reaching a link (VO+arrows, the find commands, the rotor, Quick Nav, and the focus change when focus follows it) still says the name first, "Read more", "link"
  - `preset.VoiceOverOptions.Cursor` marks speech for the VoiceOver cursor, and `preset.VoiceOverOptions.HeadingRoleFirst` (set by `voSayLast`) says a heading's role words first; `voRoleFirst` in `preset/announce.go` puts a link's states and role first otherwise. The session sets it for its cursor's own words (`voCursorAnnounce`) and while the cursor moves focus (`voCursorFocus`, `voJump`)
  - A Custom order for links in "Additional options" still wins. Other roles weren't heard said role first and keep their order; NVDA is unchanged
- VO+Command+L with the VoiceOver cursor on the page's last link says "Last link", then the link as the cursor reads it, and VO+Command+H on the last heading "Last heading", then the heading role first ("heading level 1", then the name, as recorded), as real VoiceOver does, where both played the not-found sound. The cursor and focus stay. Single-key Quick Nav's L and H, which are these commands, do the same (`voFindLast`, `voSayLast` in `session/voiceover.go`)
  - Not recorded, so unchanged (the sound): searching backwards past the first item, the cursor past the last item, and the other find commands.
- The README, the agent instructions and the doc comments say so
- Updated tests: `TestAnnounceRoles`, `TestAnnounceContextDiff`, `TestAnnounceVisitedCurrentToggle`, `TestAnnounceNVDAFieldProperties`, `TestE2EBrowseSamePageLink`, `TestE2EFieldProperties`, `TestE2EFocusEnteredTableCell`, `TestE2EVoiceOverHints`, `TestE2EVoiceOverCursor`, `TestE2ESleepMode`, `TestE2ESrOnlyText`, `TestAnnounceVoiceOverLandmarks`, `TestE2EVoiceOverLandmarkOnFocus`, `TestE2EVoiceOverFindCommands` (now with "Last heading" and "Last link"). New tests: `TestAnnounceVoiceOverLinkOrder`, `TestAnnounceVoiceOverHeadingRoleFirst`, `TestE2EVoiceOverLinkOrder`

## [0.348.0] - 2026-12-18

### Changed
- NVDA processes its own text in its default language, `speech.getCurrentLanguage()`, as NVDA does. That is the synthesizer's voice's language while "Trust voice's language when processing characters and symbols" is on (`trustVoiceLanguage`, on by default), else NVDA's language. Before, it was always NVDA's locale. OneCore's voice is its default one (`_getDefaultVoice`): the first in NVDA's language, which `OneCoreVoiceLanguages` must list, else the Windows language's, English (United States). eSpeak NG's is NVDA's language (its driver starts with `getLanguage()`), no longer always "en". No speech has none, so it is NVDA's language (`session/language.go`, `speechLanguageOf`). The default language is used for:
  - symbols of text without a language of its own, or whose root is the default language's (`speak`'s LangChangeCommand handling, `textLanguage`, `localeFor`): a live region's `Q&A` under the test locale "xx" says "Q and A" with only English voices, and "Q UND A" with the setting off
  - spelling and character descriptions (`getSpellingSpeech`): typed-character echo, the spelling commands, moving by character, a word of one character, a selected character, input help's spelled character and text recognition results
  - the Punctuation/symbol pronunciation dialog, which opens on the default language's symbols (`SpeechSymbolsDialog`), so under a German NVDA with only English voices it edits English's, the symbols the text is processed with
  - a keyboard shortcut's key names (`shortcutKeys._getKeySpeech`, carried in the settings by `preset.SetNVDASpeechLocale`), input help's symbols (`inputCore`) and review_currentSymbol's fallback
  - MathCAT: its language changes only when it differs from `toXmlLang(getCurrentLanguage())`, so under eSpeak NG with an English NVDA MathCAT's "en" is no change
- NVDA's wording (roles, states, messages, "blank", "cap") stays in its locale's catalogue. So does a line's indentation, as `getIndentationSpeech` uses NVDA's language
- With an English NVDA nothing changes. Under a German NVDA, `lang="de"` text still says "German (not supported)" (in NVDA's language) without a German voice. With `OneCoreVoiceLanguages` `["de-DE"]` it is NVDA's default language and nothing is reported
- `trustVoiceLanguage` is a real setting, `NVDASettings.TrustVoiceLanguage`, no longer the inert `NVDATrustVoiceLanguage`. Its Speech panel check box, configuration save and revert, and profiles are as before
- VoiceOver is unchanged ("Detect Languages" is its own)
- The README's "In a locale" (a new "NVDA's default language") and "Text in another language", and the agent's locale guide, say so
- Updated tests: `TestE2ENVDALocale` (the voice's language and the locale's), `TestMathSSMLSpeech` (`mathSSMLSpeech` takes NVDA's default language), the inert-settings defaults. New tests: `TestSpeechLanguageOf`, `TestSpeechLocale`, `TestE2EGermanNVDAVoice`

## [0.347.0] - 2026-12-18

### Fixed
- VoiceOver reads a tree's items as the rows of an outline, as real VoiceOver with Chrome does (measured on macOS 27.2.1 with Folders > Sales (Q1, Q2), Marketing (Ads, Events), Finance). Before, the tree was spoken like any other container
  - Expanding or collapsing a tree item says "row *N* expanded" / "row *N* collapsed" in place of "expanded" / "collapsed", *N* being its place among the tree's visible rows, counted from 1: Marketing is "row 4" with Sales open. Chromium posts `NSAccessibilityRowExpandedNotification` / `NSAccessibilityRowCollapsedNotification` for a tree item or row (`BrowserAccessibilityManagerMac::FireGeneratedEvent`), and VoiceOver says its `AXIndex` plus 1 (`treeItemRowIndex`). A row of a treegrid, grid or table says its row number the same way (its `GetTableRowRowIndex`); its focus speech is unchanged
  - A top-level item's position is its place among its siblings of the tree's visible rows: "Marketing, collapsed, outline row, 2 of 5" with Sales open, where it said "2 of 3". A nested item says no position ("Q1, outline row"). An item with `aria-posinset` or `aria-setsize` keeps Chromium's numbers
  - The tree, its groups and the parent item aren't said as focus moves into or within the tree: Tab onto Sales says "Sales, collapsed, outline row, 1 of 3", not "Folders, outline, …", and ArrowDown onto Q1 "Q1, outline row", not "Sales, outline row, group, Q1, …"
  - Focus moving from an item to one of its ancestor items (ArrowLeft from Q1 or Q2 to Sales) says nothing, and no hint, unless the same key press also collapsed or expanded that ancestor: then "row *N* collapsed" / "row *N* expanded". Sales focused from Marketing is read as before
  - The session gives the focused element its row number and its tree's count of visible tree items from Chromium's accessibility tree (`FocusedElement.VoiceOverRow` / `VoiceOverTreeRows`, not in the JSON; `session/voutline.go`), and each context item its node id (`ContextItem.NodeID`, not in the JSON)
  - NVDA's speech is unchanged
- The README's VoiceOver rules describe tree items
- Updated test: `TestE2ENVDAPosition` (a flat tree no longer says "Files, outline"). New tests: `TestAnnounceOutlineRows`, `TestVoOutlineRows`, `TestVoTableRows`, `TestOutlineContainer`, `TestE2EVoiceOverOutlineRows`

## [0.346.0] - 2026-12-18

### Changed
- VoiceOver says the focused control again, the new state word then its name and role, when a checkbox or menu item checkbox goes to or from `aria-checked="mixed"` (Blink reads "mixed" as false on a switch, radio or menu item radio), or a radio button, `menuitemcheckbox` or `menuitemradio` is checked or unchecked in place (VO+Space, Space, a script), where it said only the bare state word. Chromium posts `CHECKED_STATE_CHANGED` as `NSAccessibilityValueChangedNotification` for every role but a list box option (`BrowserAccessibilityManagerMac::FireGeneratedEvent`, `browser_accessibility_manager_mac.mm`). That is the notification real VoiceOver (macOS 27.2.1) with Chrome answers this way for a checkbox, switch and toggle button (0.342.0) (`voToggleChanged`, `voToggleWords`):
  - "mixed", "Select all", "checkbox"; "selected", "Express", "radio button", and "unselected" for a radio unchecked while focused; "checked", "Show grid", "menu item"; a menu item radio "selected", "Small", "menu item", unchecked "Small", "menu item". The position ("2 of 3") isn't said again
  - Medium-low confidence: inferred from Chromium's code, not recorded with real VoiceOver
  - An option, row, tree item and combo box, and a toggle button going to or from `aria-pressed="mixed"`, are unchanged
  - The VoiceOver cursor's change speech (`voCursorStateSpeech`) gives the same words for an item under the cursor
- NVDA is unchanged
- The README's "Focus stayed on the same element" and the `Announce` doc comment say so
- Updated tests: `TestVoiceOverSaysControlAgain`, `TestAnnounceSameElement`, `TestAnnounceUnnotifiedChanges`, `TestVoCursorStateSpeech`, `TestE2EVoiceOverStateChangeSaysControl`

## [0.345.0] - 2026-12-18

### Added
- VoiceOver's image recognition menu, VO+Shift+R, new in macOS 27, which fell through to "not simulated" ([AFB](https://afb.org/watchos-macos-features-27): "Additional options are available by pressing VO-Shift-R. That will bring up an image recognition menu… A list of options, including Image Description and Screen Description"; [AppleVis](https://www.applevis.com/blog/macos-golden-gate-new-features-changes-improvements-bugs-blind-low-vision-users) adds asking about an image). It opens as the Actions menu does (`session/vorecognition.go`):
  - VoiceOver says the menu's name and first item, "Image Recognition", "Image Description". ArrowUp / ArrowDown move through Image Description, Screen Description and Ask About Image, typing filters, Return or Space runs the selected item, Escape or Fn+Tab closes. Keys go to the menu, reaching neither the page nor NVDA, in every NVDA mode, and cut VoiceOver's speech off as other VO keys do
  - Image Description is VO+Shift+L: the same speech and result
  - Screen Description and Ask About Image need a vision model the simulation lacks: they say nothing, and the result says they aren't simulated and what real VoiceOver does (describe the whole screen, answer a typed question about the image, with Apple Intelligence)
  - Low confidence: Apple prints neither the menu's title nor what it says as it opens (`voWords`)
- VO+Shift+R is in the Interaction commands (`voiceOverCommandTable`, "Open the image recognition menu", low confidence), so keyboard help (VO+K), the Commands menu (VO+H+H) and a User command set name it

### Changed
- VO+Shift+L's result says that real VoiceOver describes the image with Apple Intelligence (Apple's [VoiceOver Recognition](https://support.apple.com/guide/voiceover/voiceover-recognition-category-vocbaf20181f/mac); less detailed with On-Device Mode on; Apple doesn't say whether the alt text is left out or read too), and the simulation substitutes the accessible name. Its speech is unchanged
- NVDA is unchanged: VO keys never reach it, and its feed stays empty for them
- The README's interaction commands and the agent instructions describe both keys
- New test: `TestE2EVoiceOverImageRecognitionMenu`. Updated: `TestVoiceOverKeys`, `TestParseKeyVoiceOver`, `TestValidateCustom`, `TestE2EVoiceOverActivate`, `TestE2EVoiceOverHelpMenus`, `TestE2EVoiceOverActionsMenu`

## [0.344.1] - 2026-12-18

### Fixed
- NVDA says "text frame" for a focused `<code>`, `<em>`, `<strong>`, `<sub>` or `<sup>` (or `role="code"`, `"emphasis"`, `"strong"`, `"subscript"`, `"superscript"`), as it does for a `<dt>` or `<time>`: Chromium gives them IA2_ROLE_TEXT_FRAME (`ComputeIA2Role` in `ax_platform_node_win.cc`), which NVDA's `IAccessibleHandler` makes `Role.TEXTFRAME` over their MSAA role (ROLE_SYSTEM_TEXT, ROLE_SYSTEM_GROUPING for sub and sup). `<code tabindex="0">Hello</code>` focused says "Hello", "text frame", where the simulation said "Hello" alone; so do NVDA+Tab and object review with simple review mode off. As a focus ancestor and in browse mode they stay layout, and formatting words such as "superscript" are unchanged. `nvdaRoles` and `chromiumRoles` (NVDA+F1) no longer disagree
- A row group (`<thead>`, `<tbody>`, `<tfoot>`, `role="rowgroup"`) is a grouping to NVDA, Chromium's ROLE_SYSTEM_GROUPING with no IA2 role: layout when unnamed, "grouping" when named, like a `<dd>`
- VoiceOver is unchanged
- The README's Roles notes say so. Tests: `TestAnnounceNVDARoles`, `TestAnnounceNVDAContext`, `TestNVDAReportFocus`, `TestNVDABrowseEnter` and `TestE2ENVDAChromiumRoles` (a focused `<code>`, VoiceOver's feed checked unchanged)

## [0.344.0] - 2026-12-18

### Changed
- NVDA's word unit segments as NVDA does, Thai and Chinese no longer read a character at a time. It is NVDA's `WordSegmenter` (`textUtils/_wordSeg`), as the Document Navigation panel's Word Segmentation Standard picks it (`session/wordseg.go`). Browse mode's Control+ArrowLeft / ArrowRight, Shift+Control+ArrowLeft / ArrowRight, the review cursor's Numpad4 / 5 / 6 in document review and object review of a window's text all use it; object review of a page object takes ICU's (Chromium's IAccessibleText word, `IA2TextTextInfo`), the setting playing no part:
  - ICU's words (`IcuWordSegmentationStrategy`, the default) are now ICU's own: UAX #29 with ICU's word rules and its dictionary break engines, ported to Go in the new `wordseg` package with ICU 78.3's dictionaries (`wordseg.ICUWordBounds`). Thai, Lao, Khmer and Burmese are read a dictionary word at a time: "สวัสดีครับ" is "สวัสดี", "ครับ" (ICU's maximal matching). So are ideographs and kana: "我们是中国人" is "我们", "是", "中国人" and "日本語のテキスト" is "日本語", "の", "テキスト" (cjdict's costs). They were one character a word. The port gives the same segments as ICU 78.3 (Node's `Intl.Segmenter`) on 8,200 test lines in all these scripts. English is as before ("Hello, world." is "Hello", "comma", "world", "dot")
  - NVDA's Chinese segmenter, cppjieba (`ChineseWordSegmentationStrategy`), is ported too (`wordseg.JiebaWordEnds`): MixSegment's dictionary path and HMM, with the dictionaries NVDA installs. Its words end where cppjieba says, a space a word of its own. NVDA loads it at start and on NVDA+Control+R (`textUtils._wordSeg.initialize`) when the standard is Chinese or its language is Chinese, and when the Document Navigation panel saves Chinese (`DocumentNavigationPanel.postSave`); the simulated NVDA is English by default. So Chinese text takes ICU's words until one of those, and cppjieba stays loaded after. Then Chinese takes cppjieba's words for every line, and Automatic for a line with ideographs and no kana: "我们是中国人" is "我们", "是", "中国", "人"
  - The Word Segmentation Standard is no longer inert. Unicode (ICU) always takes ICU's words. Legacy (Uniscribe) is Windows' own breaker (`ScriptBreak` through nvdaHelper), native code with no port, so it isn't simulated. It is saved, words follow ICU, and closing the dialog with OK says so
  - Object review of a Chrome object takes ICU's words whatever the setting (`IA2TextTextInfo` asks Chrome for its word), as does a window's edit field: NVDA's `EditTextInfo` is pinned to Uniscribe
- Chromium's word in a focused field (`chromeWordAt`: Control+ArrowLeft / ArrowRight, Control+Backspace) is cut from ICU's dictionary segments, as Blink's `BREAK_WORD` iterator does: "ภาษาไทย" is "ภาษา" and "ไทย", "中国" one word (`ax_text_utils_unittest.cc`). NVDA's setting plays no part there
- VoiceOver is unchanged: its echoes and VO+W have their own word logic
- The README's reading keys, review keys, focus mode words and Document Navigation panel describe it, and its licence section names the dictionaries (`wordseg/dict/`, with their README and licences)
- New tests: `TestICUWordBounds`, `TestJiebaWordEnds`, `TestNVDAWordSegmentationStandard`, `TestSettingsPanelWordSegmentation`. Updated: `TestNVDAWordOffsets`, `TestChromeWordAt`, `TestE2EBrowseWordSegmentation` (Thai, Chinese, and the panel saving Chinese), `TestE2EDocumentFormattingSettings` (the standard is no longer among the inert settings)

## [0.343.0] - 2026-12-17

### Fixed
- NVDA's browse mode reads a named graphic inside a link, button, heading or other single-line field as NVDA's Chromium buffer has it, a field of its own whose alt is its text (gecko_ia2 renders the field's children unless its name is explicit, a graphic's name as its text): `<a href="#q"><img alt="Quarterly report"> Quarterly report</a>` reads "Quarterly report", "graphic", "Quarterly report", "same page", "link" on Tab and K (as recorded with NVDA 2026.3.2 and Chrome 158), and "same page", "link", "graphic", "Quarterly report", "Quarterly report" by line (from NVDA's speech code, not recorded). It was "Quarterly report", "Quarterly report Quarterly report", "same page", "link", and by line "same page", "link", "Quarterly report", without the graphic. With "report graphics" off the alt is read without its role. A link holding only an image reads as before ("Quarterly report", "same page", "link"). The pieces are `BrowseField.ContentParts`
- On quick navigation and focus, a field whose name is its content (a link, button, heading, tab, menu item, graphic) no longer says a name taken from its contents apart from its text: NVDA's buffer adds the name as an attribute only when it isn't the content. An explicit name (`aria-label`, …) is said as before
- VoiceOver's speech is unchanged
- The README describes graphics inside a field
- NVDA Find reads a graphic link from the match on and drops the graphic's pieces (`session/find.go`)
- New tests: `TestNVDABrowseGraphicInLink`, `TestE2EGraphicInLink`, `TestE2EGraphicInLinkFind`

## [0.342.0] - 2026-12-17

### Fixed
- VoiceOver says the focused control again when its checked, pressed or expanded state changes, as real VoiceOver (macOS 27.2.1) with Chrome does, where it said only the state word, and nothing when a toggle button was released. Chromium posts these changes as two notifications (`BrowserAccessibilityManagerMac::FireGeneratedEvent`, `browser_accessibility_manager_mac.mm`), one rule each:
  - A checkbox's, switch's or toggle button's checked or pressed state (`CHECKED_STATE_CHANGED`, `NSAccessibilityValueChangedNotification`): the new state word, then the name and role (`voToggleWords`). Space on `aria-pressed` says "selected", "Bold", "toggle button", released "Bold", "toggle button"; a switch "on", "Dark mode", "switch"; a checkbox "checked", "Remember me", "checkbox", in British English "ticked", "Remember me", "tick box". A control set to Custom says its name and type in its order
  - Expanding or collapsing anything but a row, tree item or combo box (`EXPANDED` / `COLLAPSED`, `kAXExpandedChangedNotification`, also for `aria-expanded="true"` given where there was none): the control as on focus, without its context (`voExpandedReread`): "Filter details", "expanded", "button"
  - Not measured, and still the bare state word: "mixed", a radio button, a menu item checkbox or radio (since 0.346.0 these say the control again too, inferred from Chromium), a row or tree item (`NSAccessibilityRowExpanded/CollapsedNotification`), a combo box. Other state changes (`invalid`, a value) are said as before. NVDA is unchanged
  - The VoiceOver cursor's change speech (`voCursorStateSpeech`) gives the same words for an item under the cursor
- The README's "Focus stayed on the same element", the agent instructions and the `Announce` doc comment say so
- Updated tests: `TestAnnounceCustomOrder`, `TestAnnounceSameElement`, `TestAnnounceUnnotifiedChanges`, `TestAnnounceVisitedCurrentToggle`, `TestVoCursorStateSpeech`, `TestE2EVoiceOverCursorChanges`, `TestE2EMenuStartFocus`, `TestE2EVoiceOverReportCommands`, `TestE2ELiveRegionBeforeStateChange`, `TestE2EVoiceOverMenuButtonOpens`. New tests: `TestVoiceOverSaysControlAgain`, `TestE2EVoiceOverStateChangeSaysControl`

## [0.341.0] - 2026-12-17

### Added
- VoiceOver's speech settings in the rotor, VO+Command+Shift+ArrowLeft / ArrowRight / ArrowUp / ArrowDown, which fell through to "not simulated" (Apple's [Change the VoiceOver voice](https://support.apple.com/guide/voiceover/unac009/mac), the macOS 10.13 changed commands and the 10.8 guide). The settings are Voice, Rate, Pitch, Volume and Intonation, VoiceOver's alone, for the session (`session/vospeech.go`):
  - Left / Right say the setting and its value, "Rate 50 percent" as in Apple's "Pitch 50 percent". The first press says the setting adjusted last (Rate in a fresh session); the next ones, with no other key or action between, go to the next / previous setting, round
  - Up / Down change the setting by 10 within 0 to 100 and say the new value ("60 percent"). At a limit VoiceOver plays "(sound: boundary)" and says nothing. Voice has one voice, "Samantha", so Up / Down there play the boundary sound
  - Low confidence: the settings' order, the step, the voice's name and the silence at a limit
  - The feed is text, so no other speech changes: the result says the setting changed and the speech text is unaffected. The keys cut VoiceOver's speech off and drop a waiting hint, as other VO keys do, and reach neither the page nor NVDA, in every NVDA mode
  - NVDA is unchanged: its synth settings ring (NVDA+Control+arrows) is apart, and it says nothing for these keys. VO+Command+arrows without Shift stay the web rotor's
- The four keys are in the General commands (`voiceOverCommandTable`), in Apple's 10.13 words ("Cycle through speech settings (such as voice, rate, or pitch) in the rotor", "Increase or decrease the current speech setting (such as voice, rate, or pitch) in the rotor"), so keyboard help (VO+K), the Commands menu (VO+H+H) and a User command set name them
- The README's VoiceOver keys describe them
- New tests: `TestVoiceOverSpeechRotor`, `TestE2EVoiceOverSpeechRotor`

## [0.340.0] - 2026-12-17

### Fixed
- VoiceOver is heard saying only the live text when the change that expands or collapses the focused element also gives live region text, as real VoiceOver with Chrome does (measured, macOS 27.2.1): its speech for the change ("expanded") is marked cut off. So a "Reasoning" disclosure in a `role="log"` that inserts its paragraph says "Checked travel, payroll and software spend by quarter.", where it said "expanded" first, and a button that fills a separate polite region says only that region's text.
  - The announcer marks VoiceOver's speech for an expanded state changed in place (`noteChangeVO`); the first VoiceOver item of a live batch given within 20 ms of it (`voLiveChangeWindow`, `liveCutsChangeVO`; an unmeasured bound, only live text given in the same task was measured) cuts that speech off, polite or assertive
  - An expanded change with no live text is said as before. Not measured, so as before: checked or pressed changes with live text, a row or tree item's expansion (Chromium posts other notifications for it), live text given later (an async fetch), and an editable combo box's expansion. NVDA is unchanged
- The README's live region order and VoiceOver cut-off speech rules describe it
- Updated test: `TestE2ELiveRegionBeforeStateChange` (VoiceOver's "expanded" is cut off with live text in a log, in a separate region and 5 ms later; a collapse with no live text is new)

## [0.339.0] - 2026-12-17

### Fixed
- NVDA's browse mode reads a link, button, heading, graphic, tab or menu item with an explicit name (`aria-label`, `aria-labelledby`) by that name alone, in place of its text: `<a href="#" aria-label="Read more about exports">Read more</a>` is "Read more about exports, same page, link" on `k` and "same page, link, Read more about exports" by line. Quick navigation said both ("Read more, Read more about exports, same page, link"), and by line, say all and the Elements List had the text alone. NVDA's Chromium buffer (gecko_ia2) doesn't render the children of a name-is-content field whose name is explicit and renders the name as its text, so the text isn't in the buffer at all. The by-line reading follows from NVDA's source; it hasn't been recorded against real NVDA. A link or button named by its text reads as it did. VoiceOver is unchanged
- The rule is in `browseField` (`session/vbuf.go`) through `preset.NVDANameIsContent`, and in `NVDABrowseEnter` for fields built without the session
- Updated tests: `TestNVDABrowseEnter` (new link and button cases), `TestE2EIconFontNames`, `TestE2EQuickNavGraphicImageMap` (a `role="img"` with an `aria-label` reads its label, not its text); new `TestE2ENVDAExplicitNameIsContent`

## [0.338.0] - 2026-12-17

### Fixed
- VoiceOver's focus speech says the landmark focus moves into after the element, not before it, as real VoiceOver with Chrome does (recorded on macOS 27.2.1 with Chrome 158). Tabbing from nothing focused into a field in `main` says "Note", "edit text", "main", where it said "main", "Note", "edit text"
  - **Which landmark:** only the innermost landmark of the new focus, as its name and role ("Date", "button", "Filters", "region"), and only when it isn't the landmark the VoiceOver cursor was in. Leaving a named region (or a dialog) for a button in a toolbar in `main` says "Region", "button", "main", where it said "Filters toolbar", "toolbar" first and no "main". Moving within `main` says nothing. A landmark is `banner`, `complementary`, `contentinfo`, `main`, `navigation`, `search`, or a named `form` or `region` (`preset.VoiceOverLandmark`, now also used by the rotor); an unnamed form or region isn't said
  - **Against the VoiceOver cursor, not the previous focus:** the session keeps the containers of the cursor's item (`voCursor.context` in `session/voiceover.go`), set as the cursor moves and as it follows focus, kept when focus is lost and cleared when a page loads onto the web area. After a blur, focusing a field in `main` again says no "main"; nor does Tab after reading into `main` with the cursor. A VO key moving the cursor onto a focusable item compares with the item it came from. `preset.AnnounceAtWith` and `preset.AnnounceEachSinceAtWith` take the cursor's containers; `preset.AnnounceWith` takes the cursor to have followed focus to the previous element
  - **A toolbar** entered isn't said
  - **A group, tab list or log** entered (a fieldset "Delivery group", "Report views tab group", "Chat messages log", as recorded on macOS 26.7.3) is said after the element, its name then its role, the innermost first (`voGroupAfterItem`); a group in a list box and the date, time or media element Chrome's focus is inside keep their place
  - **A dialog** entered is said before the element with its count of items, "Delete dashboard", "dialog", "with 2 items", "Cancel", "button", the items as the VoiceOver cursor counts a group's (`ContextItem.DialogItems`, not in the JSON, read by `dialogSizes` in `session/voiceover.go`). How VoiceOver counts a dialog's items wasn't measured: low confidence
  - Not measured, so low confidence: `complementary`, `contentinfo`, `form` and `search` landmarks, landmarks nested more than one level deep, lists and tables entered on focus (unchanged, still before the element). Real VoiceOver said "link Home" for a link in a navigation, which is unchanged ("Home", "link")
  - NVDA's speech is unchanged
- The README's VoiceOver focus speech section, the agent's screen reader guide (`agent/SCREEN_READER.md`) and the doc comments describe it
- Updated tests: `TestAnnounceFull`, `TestAnnounceCustomOrder`, `TestAnnounceContextDiff`, `TestNVDAReportFocus` (VoiceOver's expectation), `TestE2EAnnouncerFocusRegression`, `TestE2ENVDAModeKeepsVoiceOverOn`, `TestE2EBrowseModeSwitching`, `TestE2ESleepMode`, `TestE2EFieldProperties`, `TestE2EVoiceOverHints`, `TestE2EVoiceOverRotorKeys`, `TestE2EVoiceOverReportCommands`, `TestE2EVoiceOverNavigationFocusableGroups`, and the native `<select>` transcripts (`testdata/select.golden`, `testdata/select_linux.golden`). New tests: `TestAnnounceVoiceOverLandmarks`, `TestE2EVoiceOverLandmarkOnFocus`

## [0.337.0] - 2026-12-17

### Fixed
- NVDA no longer puts a space between a link's text and the visually hidden (`sr-only`) text after it. For `<a href="#a">Edit<span class="sr-only">revenue</span></a>`, and for the same with the space before the span or inside it, Tab and `k` said "Edit revenue · same page · link"; they now say "Editrevenue · same page · link", the text real NVDA 2026.3.2 with Chrome 158 has (its speech of the capitalised case showed "EditRevenue" · same page · link). A visible `Edit <span>revenue</span>` still says "Edit revenue":
  - A link's, button's, heading's (any field read as one piece) text in NVDA's buffer is now Chrome's hypertext (`nvdaTextOf` in `session/vbuf.go`; Chromium's `AXPlatformNodeBase::UpdateComputedHypertext`, which gecko_ia2 copies verbatim): each text child's text as Chrome gives it, nothing added between them, through ignored nodes; only a child that is a block to NVDA (its display not inline, inline-block or inline-flex) and a line break are apart from the text around them. White space is collapsed and trimmed once, for the whole. The out-of-flow span's neighbouring space is dropped by layout, so nothing is left between the words. It was `textOf`, which joined every piece with a space. The same goes for the selected item of a list box or tree. An editable field's text is unchanged
  - Such a field has no name in NVDA's buffer (gecko_ia2 adds the name only when the name isn't the content), so a name computed from its content that differs from the text in its spaces alone ("Edit revenue") is the text there, not said a second time
  - The issue's own `Edit<span class="sr-only">Revenue</span>` is in the buffer as "EditRevenue", which NVDA's builtin speech dictionary splits at the capital, so it is still said "Edit Revenue", as real NVDA's synthesizer hears it (its Speech Viewer shows the text before the dictionary). A button `Delete<span class="sr-only"> row</span>` is "Deleterow · button"
  - VoiceOver is unchanged: it reads the accessible name, "Edit revenue", as real VoiceOver did
- The README's virtual buffer section says how a field's text is built
- New tests: `TestNVDATextOf`, `TestE2ESrOnlyText`

## [0.336.1] - 2026-12-17

### Fixed
- VoiceOver says "blank" after the role word of an empty text field named only by its placeholder, as real VoiceOver does with Chrome 158 and Safari 26.6.2 (macOS 26.7.3): Tab onto `<input placeholder="Search dashboards">` now says "Search dashboards", "edit text", "blank". Chromium on macOS never exposes a name from the placeholder (NameFrom kPlaceholder) as the field's title, only as `AXPlaceholderValue` (`ax_platform_node_cocoa.mm`), so VoiceOver gets a field with no title
  - `isBlankTextField` counts a name from `placeholder` or `aria-placeholder` (`placeholderNamed`) as no name, whatever the placeholder; a labelled field, with or without a placeholder, still says no "blank". NVDA is unchanged
  - Fields named only by `title` or `aria-label` aren't measured and stay without "blank"
- The README, `agent/SCREEN_READER.md` and the `voBlankWord` and `isBlankTextField` comments give the new rule
- Updated test: `TestAnnounceRoles` (an unnamed field with a placeholder now says "blank"). New `TestAnnounceRoles` cases: a field named by its placeholder or `aria-placeholder`, one with a value, and the two labelled fields of the issue; new `TestE2EPlaceholderBlank` (the three fields of the issue, in Chromium)

## [0.336.0] - 2026-12-17

### Fixed
- VoiceOver says a menu (or menu bar) that focus enters after its item, as real VoiceOver with Chrome does: the item keeps its position, and the menu has no count of menu items. Opening a menu button's menu says "Rename", "menu item", "1 of 3", "menu", "Actions", where it said "Rename", "menu item", "menu", "Actions", "3 items" (recorded on macOS 26.7.3 with Chrome 158 and measured on macOS 27.2.1; a dialog's menu named like the dialog says "Export to CSV", "menu item", "1 of 2", "menu", "Revenue by region" after the dialog). A menu bar follows the same rule, not measured. A native `<select>`'s dropdown keeps its count ("menu", "4 items"). NVDA is unchanged
- VoiceOver says no "expanded" after a menu button moves focus into its menu. Chromium fires the focus event before the other elements' events it holds back (`BrowserAccessibilityManager::OnAccessibilityEvents`), so the cursor has followed focus to the menu item when the button's expanded notification arrives: a state change of the item the VoiceOver cursor was on is no longer said once focus moved away in the same step with cursor tracking on (`voCursorMovedOff`). With tracking off the cursor stays on the button and "expanded" is still said (not measured)
- The README's VoiceOver focus speech and cursor change rules describe them
- Updated tests: `TestAnnounceContextDiff`, `TestE2EFocusEnteredMenuBar`, `TestE2ENVDAPosition`. New tests: `TestVoCursorMovedOff`, `TestE2EVoiceOverMenuButtonOpens`

### Removed
- `ContextItem.MenuItems`: VoiceOver no longer says a menu's count of menu items as focus enters it

## [0.335.0] - 2026-12-17

### Fixed
- VoiceOver bookends landmarks under its default Grouping behavior (Standard), as real VoiceOver (macOS 27.2.1) with Chrome did with default settings. VO+ArrowRight through a `<nav aria-label="Primary">` said "Primary", "navigation", then its content, then went straight on to the next item; it now stops on "end of Primary navigation" after the landmark's last item, a stop of its own:
  - A landmark is a banner, complementary, content information, main, navigation or search, and a form or region only with a name (`voLandmarkNode` in `session/vonav.go`, the rotor's Landmarks rule). A named `<section>` gets "end of Filters region"; an unnamed one, no landmark, gets no stop. An unnamed landmark says its role alone, "end of navigation"
  - The end stops are built into the VO+ArrowRight / VO+ArrowLeft walk (`voWalkStops`), innermost first for nested landmarks. The cursor on one is on the landmark (`voCursor.endOf`), so VO+ArrowLeft goes back to its last item and VO+ArrowRight on past it. Going left, nested landmarks and the end of `<main>` weren't measured: they follow the same rule (low confidence)
  - The hint on a landmark the cursor stops on is "You are currently in a navigation.", alone: VoiceOver reads the landmark through, so there is no "inside of …" container, no "To enter this navigation, press Control-Option-Shift-Down Arrow." and no way out of the web area (`voiceOverInLandmark` in `preset/hints.go`; the session sets `FocusedElement.VoiceOverLandmark`, not in the JSON). A Quick Nav or rotor jump to a landmark has the same hint. Lists, tables and other groups keep theirs
  - The key's result tells the agent it is on a landmark it reads through, or on a landmark's end
  - Bookend, Announce and Ignore groups are unchanged, as is NVDA
- The README's VO+ArrowRight / VO+ArrowLeft, Grouping behavior and hints sections, and the agent's screen reader guide, describe it
- New tests: `TestVoWalkStops`, `TestVoiceOverLandmarkHint`, `TestE2EVoiceOverLandmarkEnds`

## [0.334.1] - 2026-12-17

### Fixed
- VoiceOver no longer speaks a live region whose children are all replaced by equal copies (a parent re-render) when the region's original markup had white space between them. For a `role="log"` written as indented HTML holding "Which region grew most?" and "Europe grew 12 percent compared with last quarter.", the first `replaceChildren` with equal `<p>`s said both; it is now silent every time, as real VoiceOver with Chrome and Safari is. The replacement's removed and added text is compared as rendered (`voRendered` in `session/livevoiceover.go`): runs of HTML white space (space, tab, line feed, carriage return, form feed) are one space and the ends are trimmed, as Blink's `SimplifyWhiteSpace(IsHTMLSpace)` does. Chromium leaves white-space-only text nodes out of the accessibility tree, so the removed line breaks were never heard. A no-break space, a thin space and the other Unicode spaces still count, so a repeat an app forces with one is still spoken. NVDA's speech is unchanged: it still reads the re-render
- VoiceOver no longer speaks a region's text nodes replaced by one with the same rendered text: setting `textContent` to "Hello world" on a region holding "Hello" and " world" said "Hello world" and is now silent, as the same text set again already was
- The README's live region rules say how replaced text is compared
- Updated test: `TestE2ELiveRegionNVDARules` ("same text, one node" is silent for VoiceOver too)
- New tests: `TestVoiceOverLiveSpoken` (an indented region's re-render, with and without a no-break space, and `voRendered`), and `TestE2ELiveRegionRules` cases "indented messages remounted, twice" and "indented messages remounted with an NBSP"

## [0.334.0] - 2026-12-17

### Fixed
- VoiceOver reads a grid's (or tree grid's) active row or cell, moved with `aria-activedescendant` while the grid keeps DOM focus, as real VoiceOver with Chrome does: as a focused row or cell, not with the table navigation wording. Chromium's `BrowserAccessibilityManagerMac::FireGeneratedEvent` has no special case for a grid's `ACTIVE_DESCENDANT_CHANGED`, so VoiceOver gets a focus change to the new row or cell
  - A row says its name and "row": "Monthly costs", "row", where it said "Monthly costs"
  - A cell says its text, then its column number and its row's name: "12 people", "column 2, row Quarterly board pack", where it said "12 people", "Recipients", "row 4 of 4, column 2 of 3". No column header text, even for a sorted or described header, and no "of" counts
  - The table's name, its role word and its size, columns first ("Scheduled exports", "table", "3 columns, 4 rows"), follow unless the focus before (or the active descendant) was a cell of the same grid: on tabbing into the grid, on every row-to-row move and on row to cell, not on cell to cell or cell to row
  - Tabbing into the grid says the row or cell first and nothing before it: no "main", and not the grid's own announcement
  - Not measured, so best guesses: a row with no name, a cell with its own row header, a tree grid (said with its own role word, "tree grid"), focus coming from a cell of another table (said with the new grid's context), "Speak column and row numbers" off (the column number left out, the row's name kept). An active row or column header, a grid whose cells take real focus (roving tabindex), the VoiceOver cursor and its table commands keep their wording. NVDA is unchanged
- The README's VoiceOver tables describe it
- Updated tests: `TestAnnounceVoiceOverActiveDescendantCell`, `TestAnnounceVoiceOverRowColumnNumbersOff`, `TestE2EFocusGridCells`. New test: `TestE2EVoiceOverActiveDescendantGrid`, with rows wrapped in an unnamed div and without

## [0.333.0] - 2026-12-17

### Added
- VoiceOver remembers, for each atomic live region element (`role="status"`, `aria-atomic="true"`; not alerts), the last non-empty text it saw there, and says nothing for a change that leaves the region's text that text, as real VoiceOver with Chrome does: a status region cleared, then given "Saved" again in a later task, says "Saved" once with VoiceOver and every time with NVDA, which keeps no such memory and is unchanged. Measured with real VoiceOver (macOS 27.2.1) and Chrome; Chromium only posts `kAXLiveRegionChangedNotification` (`browser_accessibility_manager_mac.mm`), so the silence is VoiceOver's
  - The memory is per document and per element (`announcer.voSeen`, by the region root's node id), so the same text in another region is spoken and a remounted region starts with none. It includes the text a region held when inserted (or revealed) already filled, though that isn't spoken. Only other non-empty text in the same element replaces it; clearing the region, time, other regions' messages and focus speech don't
  - The comparison is exact (`voSeenText`): case, punctuation, a no-break or thin space all make other text; white space layout collapses doesn't
  - `liveSaid` (`session/livenvda.go`) drops the repeats and returns the memory; `voiceOverLiveRegions` (`session/livevoiceover.go`) gives each entry's region text and the atomic regions inserted filled. The page's batch now also keeps the records that insert or reveal a region spoken whole (`aria-atomic="true"`, or `role="status"`), and those that remove one (`regionsIn` in the announcer script), so a region inserted filled is seen
  - Alerts, non-atomic regions, regions present when the page loads, and VoiceOver with web announcements off or the region silenced aren't measured: alerts and non-atomic regions repeat as before, the memory of a removed region is dropped, and the memory moves on whether VoiceOver speaks or not (low confidence)
- The README's live region rules describe the memory
- Updated test: `TestE2ELiveRegionRules` ("clear then set the text it was inserted with" is now silent for VoiceOver). New tests: `TestVoiceOverLiveMemory`, and new `TestE2ELiveRegionRules` cases ("clear then set the same text, twice", "same text in another region", "different text in between", "another region's message in between", "exact comparison", "remount starts with no memory", "inserted filled remembers its text", "non-atomic region repeats")

## [0.332.0] - 2026-12-17

### Fixed
- VoiceOver says a table's size when a VO find command lands its cursor on one, as real VoiceOver with Chrome does: VO+Command+T onto `<table><caption>Revenue by quarter</caption>…` says "Revenue by quarter", "table", "3 columns, 3 rows", where it said no size. Find commands (VO+Command+T and the like, the Quick Nav letters) land with `voMoveTo`, which speaks the browse buffer's object (`objectElement`); in VoiceOver's buffer that now carries a table's, grid's or tree grid's row and column counts, as focus speech does. NVDA is unchanged (it says a table's size only for a query)
- VoiceOver says a table's size columns first, "3 columns, 4 rows", not "4 rows, 3 columns", as recorded with real VoiceOver on macOS 26.7.3 with Chrome 158 and Safari 26.6.2: on focus entering a table or grid, on landing on one, with table item grouping and for VO-Shift-T-T (`tableSizeVoiceOver`, `preset.VoiceOverTableSize`). NVDA's "with 3 rows and 2 columns" is unchanged
- The README's VoiceOver tables, the agent instructions and the doc comments say so
- Updated tests: `TestVoiceOverRowCount`, the VoiceOver table tests in `preset/table_voiceover_test.go`, `TestE2EVoiceOverGridCells`, `TestE2EVoiceOverCursorTable`, `TestE2EFocusGridCells`, `TestE2EFocusEnteredTableCell`, `TestE2EVoiceOverRowColumnNumbersOff`, `TestE2EVoiceOverNavigationSettings` and the other VoiceOver table e2e tests. New test: `TestE2EVoiceOverFindTableSize`

## [0.331.1] - 2026-12-17

### Fixed
- VoiceOver reads an editable combo box whose list box popup is driven by `aria-activedescendant` (the ARIA 1.2 pattern) as real VoiceOver with Chrome does (macOS 26.7.3, Chrome 158). Chromium on macOS posts such a combo box's (`kTextFieldWithComboBox`: an `<input>` or `<textarea>` with `role="combobox"`, `<input list>`) active descendant as `NSAccessibilitySelectedChildrenChangedNotification` on the combo box, not as a focus change (`BrowserAccessibilityManagerMac::FireGeneratedEvent`), and the emulation read every active descendant change as a focus move. On Tab, `c`, ArrowDown twice and Enter:
  - **ArrowDown:** the option's name and position only, "Canada", "1 of 4", where it said "Canada", "selected", "1 of 4"
  - **Enter** (the active descendant removed as the combo box collapses): the combo box read again, value first, then the state change and the value's echo: "Chile", "Country", "list box pop-up", "collapsed", "combo box", "collapsed", "Chile", where it said "Chile", "collapsed"
  - **Typing `c`** (the popup expanding): "expanded", then the popup the combo box controls (its first `aria-controls` target, Chromium's `AXLinkedUIElements`): its role, name and, for a list box, its count of options, before the typed character's echo: "expanded", "list box", "Countries", "4 items", "c", where it said "c", "expanded"
  - `preset.VoiceOverEditableComboBox` tells such a combo box (not a native `<select>`, nor one with a popup Chrome draws); `preset.VoiceOverComboBoxChange` the change VoiceOver speaks before its echo. The session collects the controlled popup on `FocusedElement.VoiceOverPopup` (not in the JSON) once, when the combo box newly expands (its options counted with one `Accessibility.queryAXTree` call), and puts VoiceOver's echo of the key after its speech for that change (`voEchoAfterChange` in `session/voiceover_editing.go`)
  - Only the recorded sequence is real VoiceOver's wording: the active descendant going away while the list stays open (typing after ArrowDown), and Escape, get no reread (low confidence). A `contenteditable` combo box is not one of these (Chromium gives it a focus change)
  - A list box, tree or grid with its own `aria-activedescendant` still gets a focus change and says "selected"; NVDA's speech is unchanged
- The README's "Focus stayed on the same element" describes it
- New tests: `TestAnnounceVoiceOverEditableComboBox`, `TestE2EVoiceOverEditableComboBox`

## [0.331.0] - 2026-12-17

### Fixed
- NVDA reads an editable combo box whose list box popup is outside it and driven by `aria-activedescendant` (ARIA 1.2's pattern) as real NVDA does with Chrome, in focus mode. For Tab, `c`, ArrowDown twice and Enter on a "Country" combo box with a "Countries" list box after it, it said "… combo box, collapsed, has auto complete, blank", "c, expanded", "Canada, 1 of 4, c", "Chile, 2 of 4, c" and "collapsed, Chile". It now says "… combo box, collapsed, has auto complete, editable, blank", "c, expanded", "Countries, list, Canada, 1 of 4", "Chile, 2 of 4" and "Country, combo box, collapsed, has auto complete, editable, Chile"
  - A focusable editable combo box says "editable", after "has auto complete" (`statesNVDA` in `preset/announce_nvda.go`). Chromium sets `IA2_STATE_EDITABLE` on it, and NVDA's `_processPositiveStates` drops `EDITABLE` only on an `EDITABLETEXT` or an object that isn't focusable. An `<input list>` (a `<datalist>`) says it too, in focus and browse mode. The file chooser's native Windows combo box doesn't: it is an MSAA object with no IA2 states (`AXState.Win32`)
  - An active descendant outside the focused element keeps its own ancestors past those it shares with the focused element (`ActiveDescendant.OutsideContext`, filled in `addAX` in `session/snapshot.go`). NVDA says the ones it enters, as Chromium gives it the active descendant as its focus (`BrowserAccessibilityManager::GetFocus`) and `api.setFocusObject` compares the new focus's ancestors with the old ones. So the popup's list box is said with the first option and not with the next ones. `Context` is still only the ancestors inside the focused element, so VoiceOver's speech is unchanged
  - A key in the field that sets, moves or removes its active descendant no longer reads the caret's line: that gives NVDA a focus event, and its caret script then speaks nothing (`EditableText._hasCaretMoved`). This was already done for Chrome's own popups (`pressInFieldNVDA` in `session/editing.go`). Arrowing in a combo box with no popup still reads the line
  - When the active descendant goes, Chromium puts the focus back on the element, and NVDA reads it whole: name, role, states and value, entering the ancestors past where the option's line met them (none for a popup under the same ones, "main landmark" for one after it), also when the list box is hidden with `aria-activedescendant` left set (Chromium's `GetActiveDescendant` gives the element itself for an invisible or ignored one). Before, only the changed states and the new value were said. A native `<select>` closing its popup reads as before
- A list box whose options are inside it (`role="listbox"` with `aria-activedescendant`) reads as before
- The README's list of NVDA state words has "editable"
- Updated tests: `TestE2EDatalistSuggestions` and `TestE2ECollapseOrExpand` (the combo box's "editable"), and `TestE2ELiveRegionAfterActiveDescendant` (the list box announced with its first option). New tests: `TestAnnounceNVDAComboBoxPopup`, `TestE2EActiveDescendantComboBox` (with the combo box in `<main>` and its list box hidden with the attribute left)

## [0.330.3] - 2026-12-17

### Changed
- The README and the agent's screen reader guide (`agent/SCREEN_READER.md`) name the native `<select>` menu among the macOS pop-ups that aren't simulated. On a Mac, ArrowUp, ArrowDown and Space on a closed `<select>` open Chrome's native menu and leave the value as it is (for a Small / Medium / Large `<select>` on Medium, VoiceOver would hear the menu's opening speech, "menu, 3 items, Medium, checkmark"); it changes only when an option is chosen there. The simulation changes the value on the arrow keys, as Chrome on Windows does, so NVDA hears what it hears there, but VoiceOver's speech for that `<select>` driven by the arrow keys ("Large") isn't what a Mac user hears. Behaviour is unchanged
- The README's `NativeSelectMenus` section and `session/selectmenu.go`'s comment no longer say Enter, Home / End and Page Up / Page Down open the Mac menu: from Blink's `LayoutThemeMac` (`PopsMenuByArrowKeys`, not `PopsMenuByReturnKey`) and `MenuListSelectType`, ArrowUp / ArrowDown, Space, F4, Alt+arrows and a click open it, and the other keys do nothing there
- Updated test: `TestScreenReaderGuideFollowsPreset`

## [0.330.2] - 2026-12-17

### Fixed
- NVDA speaks live region text before its speech for the focused element changed in place by the same change of the page, as real NVDA with Chrome does. Before, a disclosure in a `role="log"` that sets `aria-expanded` and inserts a paragraph into the log said "expanded", "Checked travel, payroll and software spend by quarter."; now it says the paragraph, then "expanded". The same goes for a button that fills a separate `aria-live` region ("Shown now", "expanded"). Real NVDA gets the two by different routes. nvdaHelper's in-process hook in Chrome (`ia2LiveRegions.cpp`, `nvdaControllerInternal_reportLiveRegion`) puts the live text on NVDA's event queue at once. The state change (`EVENT_OBJECT_STATECHANGE`) waits in the win event limiter until the next core pump, where `IAccessibleHandler.pumpAll` queues it behind the text (`core.py`)
  - Each queue entry's time can now be read (`stamp`). After a focus entry that changed the focus in place and that NVDA said something of (`announceFocus` or `changeNVDA`), the announcer marks where that speech starts (`noteChangeNVDA` in `session/interrupt.go`). A live batch the page gave within 10 ms of it (NVDA's `PUMP_MAX_DELAY`; medium confidence) puts NVDA's items in at the mark, keeping their order (`liveBeforeChange`). The mark is forgotten when focus moves or is lost, or when the announcements are taken
  - A value change of the focused element is reordered the same way: a collapsed native `<select>`'s ArrowDown says "Showing Bananas", "Bananas" (`select.golden`), and a file input says "Chosen: …" before "cv dot txt" after a file is chosen
  - A new active descendant (a combobox's ArrowDown), or one that went away (a select popup closing, which gives the focus back to the select), is a focus event for NVDA, which pumps it at once (`internalWinEventHandler.py`): it is not marked, and live text stays after its speech. Closing a select popup says "Dates", "collapsed", "Showing Dates" as before. This holds with the emulated select popup (the default); with `Opts.NativeSelectMenus` (Chromium's own dropdown, `select_linux.golden`) the announcer has no popup or active descendant to see the close by, so the close is still marked and the live text comes first
  - A live region update alone, a state change alone, a focus move, NVDA's alert events, say all and VoiceOver are unchanged
- The README's NVDA live region rules describe the order
- New tests: `TestE2ELiveRegionBeforeStateChange`, `TestE2ELiveRegionAfterActiveDescendant`, `TestE2ESelectPopupCloseNotMarked`

## [0.330.1] - 2026-12-17

### Fixed
- NVDA calls a button with `aria-haspopup="dialog"` a "button", not a "menu button", as real NVDA with Chrome does: Tab onto `<button aria-haspopup="dialog" aria-expanded="false">More actions</button>` says "More actions", "button", "collapsed", "opens dialog", on focus and in browse mode (by line, quick navigation). Blink's `AXObject::ButtonRoleType` makes a button `kPopUpButton` (`ROLE_SYSTEM_BUTTONMENU`, NVDA's MENUBUTTON) only for a popup other than a dialog, as screen readers take the button menu role as a tip to leave the virtual buffer; a dialog popup stays `kButton` (`ROLE_SYSTEM_PUSHBUTTON`, NVDA's BUTTON). `roleOfNVDA` follows it (`popUpButtonNVDA` in `preset/announce_nvda.go`), and so does NVDA+F1's accRole (`session/devinfo.go`). `menu`, `true`, `listbox`, `tree` and `grid` stay "menu button"; VoiceOver is unchanged
- The README's NVDA roles say so
- Updated tests: `TestAnnounceNVDARoles`, `TestE2ENVDADevInfo`. New tests: `TestNVDAButtonPopupRoles`, `TestE2EDialogPopupButtonNVDA`

## [0.330.0] - 2026-12-17

### Fixed
- NVDA says a named tab panel's name and "property page" when a focus change or a quick navigation key takes the browse mode cursor into it, as real NVDA with Chrome does: Tab from a tab into its focusable panel (`aria-labelledby` the tab) says "(sound: browse mode)", "Details", "property page", "Details content.", where it said only "Details content.". A tab panel stays layout in browse mode, named or not, as NVDA's `getPresentationCategory` has it (`PROPERTYPAGE` is in neither its single-line nor its container roles), not a container as the issue supposed: NVDA's name and role come from `getControlFieldSpeech`'s special case for a named grouping, property page, landmark or region on focus and quick navigation, which comes before any category check
  - `preset.NVDABrowseEnter` applies that case to a layout property page too, not only to a container; `preset.NVDAAnnouncedOnFocus` tells such a field. NVDA's buffer (`stackOf`, `speakNode`, `speakNodeWhole`) keeps a named tab panel among the fields the cursor enters, so it is announced on Tab and by quick navigation
  - By line it still says nothing entering or leaving the panel (no "out of property page"), and an unnamed tab panel says nothing ever, as NVDA's source has it
  - VoiceOver's buffer and speech are unchanged: `NVDABrowseCategory` and `VoiceOverBufferCategory` are untouched
  - The README's browse mode "What it says" describes it
- New test: `TestE2EBrowseTabPanel`; new cases in `TestNVDABrowseEnter`

## [0.329.1] - 2026-12-17

### Fixed
- NVDA says a modal dialog once when focus enters its own browse mode document. A dialog with an aria description ("Delete dashboard", "dialog", "This can't be undone.") was said twice before the focus: once as focus entering it (`browseFocus` in `session/browse.go`), then again by the focus's container transition, which kept the described dialog among its containers. The transition now starts inside the dialog, as NVDA's new tree interceptor speaks the focus once. An alert dialog's text is still read once
- Closing a modal dialog in browse mode, NVDA speaks the line at the page's browse cursor (still on the opener) in caret order, then the focus: "button", "Delete dashboard...", "Delete dashboard...", "button". This is the page's tree interceptor gaining focus again (`event_treeInterceptor_gainFocus`), as was already done coming back from a `role="document"`. Back to an outer dialog's document it is the same. VoiceOver's speech is unchanged
- A dialog's parent document is taken from the focus's own tree (the nearest dialog above its root, else the page), kept in `docParent`, reset on another document and kept per tab, so going back to an outer dialog is told from entering an unrelated or sibling one
- New tests: `TestE2EModalDialogBrowse`, `TestE2EModalDialogNestedBrowse`, `TestE2EModalDialogNestedToOtherBrowse`, `TestE2EModalDialogNestedSiblingBrowse`

## [0.329.0] - 2026-12-17

### Fixed
- VoiceOver reads a native single-choice `<select>`'s open dropdown as the native macOS menu Chrome shows on a Mac, not as Linux's list box. Medium-low confidence overall (one Chrome 79 recording in [mui/material-ui#19563](https://github.com/mui/material-ui/issues/19563), plus [TetraLogical](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)). The words and their sources are in one table, `voSelectMenuWords` in `preset/announce.go`:
  - **Opening:** "menu", the count of menu items, then the highlighted item: "menu, 6 items, Apples, checkmark" ("menu 4 items tick" in the recording). It was "expanded, Apples, selected, 1 of 6". The count is the options plus the group labels, not the `<hr>` separators (low confidence)
  - **Each option:** its text, then "checkmark" only for the `<select>`'s current value ("tick" in en-GB). (A disabled option is never highlighted by this dropdown, so "dimmed" does not come up; its word is from [Carbon](https://v10.carbondesignsystem.com/components/select/accessibility/).) There is no "selected" and no "N of M", and no "menu item": Chromium reverted exposing the options as menu items ([issue 40773609](https://issues.chromium.org/issues/40773609)). It was "Bananas, selected, 2 of 6"
  - **Closing** (Enter, Escape, Tab, Alt+arrows): "Closing menu", then the `<select>` as on focus: "Closing menu, Dates, Fruit, menu pop-up, collapsed, button". It was "Dates, collapsed"
- The page's side and NVDA's speech are unchanged. The session gives the menu data to VoiceOver alone (`ActiveDescendant.VoiceOverSelectMenu`, not in the JSON)
- The README's `NativeSelectMenus` section quotes the new wording
- Updated tests: `TestE2ENativeSelect` (VoiceOver's lines of `select.golden`; NVDA's are byte-identical), new `TestAnnounceSelectMenu`

## [0.328.0] - 2026-12-17

### Fixed
- NVDA's quick navigation, focus reads in browse mode (Tab, the Elements List), `<` and `,` and gesture-bound quick navigation no longer say "out of …" for the containers the cursor left: `d` from a named `<section>` ("Filters", a region) to the next landmark says "Related", "complementary landmark", not "out of region" first, and leaving a list, figure, grouping or table that way is silent too. NVDA's `getTextInfoSpeech` speaks the exits of the fields no longer in the stack only `if reason not in [OutputReason.FOCUS, OutputReason.QUICKNAV]` (its comment: "hearing 'out of list', etc. isn't useful when tabbing or using quick navigation"). The containers entered are still announced, and so are those the text read leaves ("end_relative"). The rule is in one place, `focusFrom` in `session/browse.go`
- Moving by line out of a named region still says "out of region", and out of a named form "out of form": gecko_ia2 makes a named region `Role.REGION` ("region" isn't in `aria.landmarkRoles`) and a named form `Role.FORM`, neither `Role.LANDMARK`, so `speakExitForLine` holds. Read from NVDA's and Chromium's source, not heard: medium-high confidence
- VoiceOver is unchanged
- The README describes it
- New tests: `TestE2EBrowseLandmarkExits` (the issue's landmarks by D and by line), `NVDABrowseExit` cases for landmarks and a named region in `TestNVDABrowseEnter`'s exit table, a quick-navigation case in `TestVbufLines`. Updated tests (no "out of …" on quick navigation or a focus read): `TestE2EContainerKeys`, `TestE2EBrowseUnnamedFormContainerKeys`, `TestE2ENVDAWindowsRoles`, `TestE2ENVDAChromiumRoles`, `TestE2ENVDACustomQuickNav`, `TestE2ERareQuickNav`

## [0.327.0] - 2026-12-17

### Fixed
- VoiceOver hears Chrome's form popups: a `<datalist>`'s suggestions and the date, time, month, week and `datetime-local` inputs' pickers (`session/formpopup.go`). It was cut off on the premise that on a Mac Chrome draws them as macOS popups of its own; the suggestions are Chrome's own Views popup and the pickers Blink's page popups (`calendar_picker.js`, `time_picker.js`), as on Windows, and Chrome makes the highlighted row the platform focus there too (`AXPlatformNode::SetPopupFocusOverride`; Blink's `AXNodeObject::ChooserPopup`; it even builds the row's text for VoiceOver, `GetVoiceOverStringFromSuggestion`). [TetraLogical](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html) has VoiceOver with Chrome open a `datalist`'s suggestions and arrow through them
  - `preset.VoiceOverFocus` takes `FocusedElement.NVDAPopup`, so VoiceOver speaks each newly highlighted row as focus speech from NVDA's row data: entering the suggestions "list box", "3 items", "Apple", "selected", "1 of 3", each later row "Banana Yellow", "selected", "2 of 3"; a calendar day "table", "Monday, January 15, 2024", "selected" ("current date" on today); a time column "Hours", "list box", "12 items", "09", "selected", "9 of 12". The popup's list box carries its count of rows (`ContextItem.ListItems`, which a list box now says as a list does; only the popups set it)
  - A popup row has no hint; a calendar or time move is no longer heard as the field's value changing ("Month Month", "1", "stepper", …)
  - Closing a popup VoiceOver speaks the field again with its new value, its containers not entered again ("Fruit", "Banana", "list box pop-up", "combo box"), then its hint
  - Low confidence for the wording: no recording of VoiceOver in these popups was found. It is kept in one table, `voPopupRow` in `preset/announce.go`
  - The VoiceOver cursor stays on the field while a popup is open; a character typed with the suggestions open is still echoed first ("x"), then the field is spoken again; `popupFocusNVDA` speaks VoiceOver's part with `shadowVO`
  - The colour input's chooser is left out: on a Mac it is the native colour panel. NVDA's speech and keys are unchanged
  - The README's form popups paragraph describes it
- Updated tests: `TestE2EDatalistSuggestions`, `TestE2EDatePickerPopup` and `TestE2EMonthWeekPickerPopup` (VoiceOver's expectations; NVDA's as they were). New test: `TestAnnounceVoiceOverPopupRow`

## [0.326.0] - 2026-12-17

### Fixed
- NVDA no longer re-reads a log's last message when messages are appended to a `role="log"` (`aria-relevant="additions"`) whose markup has white space between its children. Before, appending "And by product?" and "Laptops lead." to an indented log that held "Here is revenue." said "Here is revenue. And by product? Laptops lead.". Real NVDA with Chrome says only the new messages, and so does the emulation now. The hypertext the emulation reports as Chromium's (`nvdaHypertext` in `session/livenvda.go`) kept white space alone between any two children. Its space after the old message was text, so Chromium's inserted-range guess (`liveInserted`) went back to that message. It now leaves that white space out where Blink does, by a port of `CanIgnoreSpace` and `CanIgnoreSpaceNextTo` (`ax_object_cache_impl.cc`): next to a block, an inline-block or form control, a `<br>`, a cell, other white space, a comment, or something not laid out (`display:none` or `contents`). It is still kept between inline elements and images (`<b>a</b> <i>b</i>` is "a b"). A detached element's display is its tag's default. It is kept next to a video, an audio with controls and an image input too. VoiceOver's speech is unchanged.
- An atomic region's and an added element's text (`nvdaObjText`) are built from the same hypertext, and leave the same white space out

### Changed
- The README's NVDA live region rules say which white space is in Chromium's hypertext
- New tests: `TestNVDAHypertextSpaces`, and two cases in `TestE2ELiveRegionRules`

## [0.325.1] - 2026-12-17

### Fixed
- NVDA switches to focus mode by itself when focus lands on a `grid` or `treegrid` that keeps DOM focus and points at its active row, cell or header with `aria-activedescendant`, as real NVDA does: Chromium fires its focus event for the active descendant (`GetActiveDescendant`), so NVDA's `shouldPassThrough` decides on the row or cell (`TABLEROW`, `TABLECELL`, the header roles, a tree grid's `TREEVIEWITEM`), all in `ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES`. The arrows then reach the grid and NVDA reads the active row or cell. It stayed in browse mode, deciding on the grid (`TABLE`)
- One resolver, `nvdaFocusObjectOf` in `preset/browse_nvda.go`, gives NVDA's focus object to the focus change's pass-through decision (`NVDAShouldPassThrough`), Escape (`NVDAEscapeGoesToPage`: Escape on an active grid cell reaches the page, NVDA staying in focus mode) and Alt+Arrow (`NVDAExpandableControl`, and Alt+ArrowDown's collapsed check, `NVDACollapsedControl`: a tree grid's collapsed active row switches to focus mode, as NVDA's `_collapseOrExpandControl_scriptHelper` reads the states of its focus object). The descendant's own read-only and disabled states apply, and NVDA walks up from it (a `toolbar`'s active button switches). A missing, hidden or ignored active descendant leaves the container deciding, as Chromium falls back to it. Activation (Enter or Space in browse mode) still decides on the container
- The active descendant moving while NVDA is in browse mode and the element keeps focus is a focus change NVDA decides pass-through on, as its `event_gainFocus` does
- The issue's recording has no "row 4" on the first cell after the rows: NVDA says a cell's row number when it isn't the last one it said in that table (`speech.getPropertiesSpeech`), and rows in a rowgroup have none to NVDA, so from a fresh start the emulation says it ("Quarterly board pack, row 4, Name, column 1"); the recording's NVDA had most likely said that row before. Medium confidence
- VoiceOver is unchanged
- New tests: `TestNVDAShouldPassThroughActiveDescendant`, `TestNVDAExpandableControlActiveDescendant`, `TestNVDACollapsedControlActiveDescendant`, `TestE2ENVDAActiveDescendantGridPassThrough`, `TestE2ENVDAExpandActiveDescendantRow`; `TestNVDAEscapeGoesToPage` has active descendant cases

## [0.325.0] - 2026-12-17

### Added
- The month, week and `datetime-local` inputs' pickers (Blink's page popups: `month_picker.js`, `calendar_picker.js`, `datetimelocal_picker.js`), emulated in the page with Chromium (`session/formpopup.go`) and heard by NVDA in focus mode as the date and time pickers are: Alt+ArrowDown, F4 or Space on the input, or Enter / Space on its "Show month picker" / "Show week picker" / "Show local date and time picker" button, opens it; each move key puts the value into the input (`input` when it changes; even an unmoved key fills an empty input); Enter commits it (`change` when the value changed), Escape puts the first value back, then closes it
  - Month: a grid of months; ArrowLeft / ArrowRight by a month, ArrowUp / ArrowDown by four (a row), Page Up / Page Down by a year, Home / End to January / December (of the year before / after from there), the nearest month within min / max that way. NVDA says "table", "January 2024", "selected" (Blink's `formatMonth`, the medium month format: Intl's long month and year)
  - Week: the calendar selecting whole weeks; every arrow by a week, Page Up / Page Down the month (the week at the same place among its Mondays, `ensureSelectionIsWithinCurrentMonth`; with a min, nothing, as for a date), Home / End to the week of the month's first / last day (`nextHome` / `nextEnd`). NVDA says "table", "Week 03, 2024, starting on Monday, January 15, 2024", "selected" (Blink's `formatWeek`: `IDS_AX_CALENDAR_WEEK_DESCRIPTION` of "Week $2, $1" and the Monday's `Day.format`, which has the weekday, unlike the string's translator example)
  - `datetime-local`: the calendar (its days as a date's) and the time columns (as a time's), the value the date, "T", the time; it opens on the time column of the input's focused field (`focusedFieldIndex - 3`), else on the grid; Tab / Shift+Tab move between the grid and the columns (its Clear and Today buttons between them aren't simulated, low confidence); Escape puts both back. NVDA says the grid's days as for a date ("table", "Monday, January 15, 2024", "selected") and the columns as for a time ("Hours", "list", "09", "9 of 12")
- The session arms the picker button of a `DateTime` input (month, week, `datetime-local`) for Enter, and passes a `datetime-local`'s focused field for the column it opens on (`pickerButtonFocused`, `armPickerButton`)
- Confidence: medium, as for the date picker (behaviour and names from Blink's source, NVDA's wording from its focus speech). Not simulated: right-to-left arrows, a non-default step, the month picker's Japanese imperial era, the calendar's table coordinates
- Unchanged: VoiceOver (`preset.VoiceOverFocus` still leaves `NVDAPopup` out), which hears only the value changes; the date, time and `<datalist>` popups
- The README's form popups paragraph and the comment in `session/formpopup.go` describe them
- New test: `TestE2EMonthWeekPickerPopup`

## [0.324.2] - 2026-12-16

### Fixed
- VoiceOver's focus speech entering a `role="menu"` says the item first, then the menu: its role, its name if any and its count of menu items (`menuitem`, `menuitemcheckbox` and `menuitemradio`, its nested menus' apart: "6 items", "1 item"), and leaves out the item's "N of M". ARIA-AT's [VoiceOver with Chrome navigation menu button report](https://aria-at.w3.org/report/1205/targets/187) records opening the menu as "W3C Home Page menu item menu WAI-ARIA Quick Links 6 items You are currently on a menu item."; Safari says the menu first ([report](https://aria-at.w3.org/report/163639/targets/364)), so the order is Chrome's. Medium-low confidence (one Chrome recording). It was "menu", the item, then its position ("menu, Facts, collapsed, submenu, 2 of 2"), with no count
- A `role="menubar"` entered follows the same rule ("View, collapsed, menu item, menu bar, Main, 3 items"; low confidence: no recording of one). A menu and a menu bar entered at once are said the innermost first. The rule is in one place, `voMenuAfterItem` in `preset/announce.go`; the session counts the menu items (`ContextItem.MenuItems`, not in the JSON)
- Every other container entered (lists, landmarks, tables, groups, dialogs) is still said before the item: there is no Chrome recording of one. The rotor, the Item Chooser and the VoiceOver cursor are unchanged
- NVDA's speech is unchanged
- The README and the agent's prompt (`agent/SCREEN_READER.md`) describe the order
- Updated tests: `TestAnnounceRoles`, `TestAnnounceContextDiff` (new menu cases), `TestE2EFocusEnteredMenuBar` (VoiceOver's expectations; NVDA's as they were), `TestE2ENVDAPosition` (VoiceOver's menu item)

## [0.324.1] - 2026-12-16

### Fixed
- VoiceOver's hint after a pause, and VO+Shift+N, now use the wording heard in recordings of VoiceOver itself (`preset/hints.go`; each string's source and confidence is in its comment):
  - A toggle button (`aria-pressed`) says "To select or deselect this checkbox, press Control-Option-Space." ("You are currently on a toggle button. To select or deselect this checkbox, …": VoiceOver 12.4 with Chrome 111 in [w3c/aria-at#925](https://github.com/w3c/aria-at/issues/925), [ARIA-AT's toggle button report](https://aria-at.w3.org/report/2424/targets/162), Safari in [Adrian Roselli](http://adrianroselli.com/2021/10/switch-role-support.html); high confidence). It was "To click this button, …"
  - A disabled item says "This item is dimmed." in place of its instructions ("You are currently on a button. This item is dimmed.": aria-at#925, Chrome 111). Recorded for a button; any other item that would have instructions has it too, a group excepted (low confidence). It had the instructions
  - A menu item, a menu item checkbox or radio (all said "menu item") says "To choose this menu item, press Control-Option-Space." ([ARIA-AT's navigation menu button report](https://aria-at.w3.org/report/1205/targets/187), Safari's [transcript](https://op.europa.eu/en/web/accessibility/transcript-screen-readers-macos)). A "submenu" has the same instructions: it is still an AXMenuItem, but no source has it (low confidence). Menu items had none
  - A radio button says its place after its role, "You are currently on a radio button, 1 of 3, …", and "To select this option, press Control-Option-Space." ([w3c/aria#1404](https://github.com/w3c/aria/issues/1404), [ARIA-AT](https://aria-at.w3.org/report/2346/targets/183); Safari, medium confidence for Chrome). It was "To select this radio button, …", with no place. No other role says its place: none is recorded
  - The article is "an" before a vowel sound: "You are currently on an image, …", "an edit text" ([Kevin Yank](https://kevinyank.com/posts/test-screen-reader-accessibility-with-voiceover-on-mac/), Safari). It was always "a"
  - A group container takes an article: "inside of a list", "inside of a table", "inside of a menu bar" ([EPUBLib #412](https://github.com/vocaro/EPUBLib/pull/412), [#508](https://github.com/vocaro/EPUBLib/pull/508)). The web area stays "inside of HTML content", Chrome's role description for it (Safari's is "web content"). The Chrome 111 recordings above have no ", inside of …" clause at all: it is kept, with medium-low confidence, in one constant (`voiceOverInside`)
  - An item whose container is the web area ends its instructions with "To exit this web area, press Control-Option-Shift-Up Arrow.", as an item of its own, also when it has no instructions (Kevin Yank, Safari: "You are currently on an image, inside of web content. To exit this web area, …"; medium-low confidence for Chrome). It comes before the access key and the help tag (low confidence)
  - A switch says the checkbox's sentence, "To select or deselect this checkbox, press Control-Option-Space." (Roselli; [Ionic](https://github.com/ionic-team/ionic-framework/wiki/Accessibility)). The "…this switch…" it said had no source
- With "Speak instructions for using the item in the VoiceOver cursor" off (`Preset.VoiceOverInstructionsOff`) the web area's exit is left out with the instructions; the hint is still the help tag alone
- The agent's prompt (`agent/SCREEN_READER.md`) and the README give the new wording
- NVDA is unchanged: it has no hints
- Updated tests: `TestVoiceOverInstructions`, `TestVoiceOverHintLocation`, `TestVoiceOverHintOnlyOnLanding`, `TestVoiceOverHelpTagDescriptions`, `TestVoiceOverHintAccessKey`, `TestVoiceOverInstructionsOff`, `TestVoAsGroupHint`, `TestVoiceOverHintsInPrompt`, the native `<select>` golden files, and the browser tests that build hints with `onIn` / `onPage`

## [0.324.0] - 2026-12-16

### Fixed
- VoiceOver's hint for a group says "To enter this <role>, press Control-Option-Shift-Down Arrow." ("To enter this table", "To enter this list", "To enter this navigation", "To enter this frame", …), as AppleVis recorded it on macOS Sequoia 15.3 ("You are currently on a table. To enter this table, press Control, Option, Shift, Down Arrow.") and egghead for Safari ("To enter the web area, press Control-Option-Shift-Down Arrow."). It was "To start interacting with the items in this <role>, …", which no source has. Medium-low confidence: the recordings are of a native table and Safari's web area, not Chrome. The location sentence and the slider's, stepper's and splitter's "To begin interacting with this …" are unchanged
- With `VoiceOverHelpTags` set to "speak notification" the hint says "this item has a help tag" in place of the help tag (AppleVis), as speech: VoiceOver's own wording, which the punctuation level leaves as it is; "Mute sound effects" (`VoiceOverMuteSounds`) keeps it and VO+Z repeats it. It was the guessed sound `(sound: help tag)`. `preset.VoiceOverHelpTagSound` is now `preset.VoiceOverHelpTagNotification` (the old name stays as a deprecated alias), and the agent prompt names the new words
- NVDA is unchanged (it has no hints)

## [0.323.0] - 2026-12-16

### Added
- VoiceOver Utility's Verbosity > Announcements > "Speak text under mouse after delay" (Apple, [cpvouverbann](https://support.apple.com/guide/voiceover/cpvouverbann/mac): "Have VoiceOver wait for several seconds before speaking the text that's under the pointer"): a `hover` that leaves the pointer on an item, with the Mouse pointer setting "ignores" (the default) or "follows", makes VoiceOver say the item as VO+Fn+F5 describes it (`voSpeakUnderMouse`, `voPointerItem`, `voSpeak`): `hover("h1")` says "<heading text>", "heading level 1", in every NVDA mode, where a hover said nothing for VoiceOver. The VoiceOver cursor and keyboard focus stay where they were; "moves" already says the item, moving the cursor. Apple states no default: it is taken as on, since a High Sierra setup guide has users uncheck it so VoiceOver stays quiet as the mouse moves (medium-low confidence)
- The item said last under the mouse in the tab, hovered again, says nothing, and so does a hover over only a web area (the page's, or a child frame's blank part), which forgets the last item (both low confidence). Apple's delay is no timer: the speech is cut off by VoiceOver's own rules, as any of its speech (a VoiceOver key, a cursor move)
- `Preset.VoiceOverSpeakUnderMouseOff` and `session.SetVoiceOverSpeakUnderMouse` turn it off, a hover then silent for VoiceOver as before. The README (the preset block, the Announcements list and the Mouse pointer setting), the agent's prompt (`agent/SCREEN_READER.md`, and `voiceOverAnnounceDiffGuide` with the setting off) describe it
- Unchanged: NVDA, whose mouse tracking (`mouseMovedLocked`), `reportObjectRoleOnMouseEnter` and audio coordinates hear the hover as before; VoiceOver's hover speech cuts off only VoiceOver's
- Extended tests: `TestE2EVoiceOverNavigationSettings` (the hover with Mouse pointer Ignores and Follows, again, after a key, and with the setting off), `TestE2EVoiceOverReportCommands`, `TestE2ENVDASettingsPanels`, `TestE2ENVDACustomGlobalGestures`, `TestValidateCustom` and `TestVoiceOverAnnounceSettingsInPrompt`

## [0.322.0] - 2026-12-16

### Added
- VoiceOver's "Speak instructions for using the item in the VoiceOver cursor" on its own (Apple's Hints tab, cpvouverbhint: "Have VoiceOver automatically read instructions, if available, for the item", separate from "When an item has a help tag"): `Preset.VoiceOverInstructionsOff` and `session.SetVoiceOverInstructions` / `session.VoiceOverInstructions` (`session/hints.go`). Off, the hint after the pause holds only the item's help tag as `Preset.VoiceOverHelpTags` has it: `<button title="Saves the draft">Save</button>` gives `Save · button · Saves the draft` with Speak Help, `Save · button · (sound: help tag)` with Speak Notification and `Save · button` with Do Nothing; an item with no help tag has no hint. The location sentence ("You are currently on a button, inside of HTML content."), the instructions and "Access key available: S" are left out with the instructions (Apple doesn't say the location and the access key are instructions: low confidence)
- `preset.VoiceOverInstructionlessHint`, `preset.VoiceOverHint` without the instructions
- The agent's prompt says when the instructions are off (`voiceOverHintsDiffGuide`)

### Changed
- `Preset.VoiceOverHintsOff` is documented as both options off at once, as before: older presets behave the same. VO+Shift+N still reads the whole hint and VO+Shift+H the help tag whatever the setting
- Unchanged: NVDA, which has no hints. VoiceOver Activities' `Hints` is still `!VoiceOverHintsOff`
- New test: `TestVoiceOverInstructionsOff`; extended tests: `TestVoiceOverHelpTagDescriptions`, `TestVoiceOverHintLocation`, `TestVoiceOverHintOnlyOnLanding`, `TestVoiceOverHintAccessKey`, `TestVoiceOverHintsInPrompt`, `TestValidateCustom`, `TestE2EVoiceOverHints` and `TestE2EVoiceOverCursorHints`

## [0.321.2] - 2026-12-16

### Fixed
- VoiceOver names the activity a website puts in force, as Apple's "Use VoiceOver activities on Mac" (vo35752) says: "If you switch to or open an app or website that you associated an activity with, VoiceOver identifies the activity (if verbosity is set to Medium or High)" (the 10.8 and 10.7 guides alike), where the switch said nothing. When the active tab's page moves onto one of an activity's websites (a page load, a navigation, a tab switch, or a reload ending a VO+X choice; `voSyncActivity`, `voPageActivity`), VoiceOver alone says the activity's `Name` with its own wording (`sayVOOwn`): `goTo` onto a "Mail" activity's site says "Mail", "<title>", "HTML content". The name before the title is low confidence (Apple gives no order); the name as the wording is medium confidence, as for VO+X
- Leaving the site for VoiceOver's own settings, the same activity staying in force, a VO+X choice still in force on its page, and `session.SetVoiceOverActivities` (configuration) still say nothing
- The speech verbosity is read through `voSpeechVerbosity` (`voSiteActivitySaid`): the name is said at High (the default) and Medium, not at Low. The level in force after the switch counts, so an activity that sets `SpeechVerbosity: low` itself isn't named (low confidence). Low now differs from High in this alone: the result of selecting Low or Medium on the Verbosity rotor (`voSpeechVerbosityNote`), `session/voverbosity.go`'s comments, the preset's `VoiceOverSpeechVerbosity` docs, the README's Verbosity rotor and Activities paragraphs and the agent's prompt (`agent/render.go`, `agent/SCREEN_READER.md`, `voiceOverTextDiffGuide` for a Low preset, `voiceOverActivitiesGuide`) say so, where they said the switch is silent
- Unchanged: NVDA, whose configuration profiles (`session/profiles.go`) stay silent and separate; the name goes in VoiceOver's feed only
- Extended tests: `TestE2EVoiceOverActivities` (the name said entering the site and on the reload, nothing extra leaving it, nothing at Low, the name at Medium, NVDA's speech the same on and off the site), `TestVoiceOverActivitySwitch`, `TestSetVoiceOverActivities`, `TestVoiceOverActivityRotorOutlives` and `TestVoiceOverActivitiesInPrompt`

## [0.321.1] - 2026-12-16

### Fixed
- NVDA counts a key pressed twice or three times only within one batch of actions (`Perform`), as NVDA counts a repeat only when the same script runs again within `keyboard.multiPressTimeout`, 500 ms by default (`scriptHandler.executeScript`, `getLastScriptRepeatCount`): `Perform` forgets NVDA's last key and repeat count when a batch starts (`resetRepeats`), where the same key pressed in the agent's next turn, seconds later, counted as a repeat. NVDA+Up arrow at the end of one turn and again in the next reads the line twice, where it spelled it (and gave character descriptions a turn later); NVDA+T over three turns never copies the title. NVDA+Tab, NVDA+C, NVDA+F, NVDA+K, NVDA+X (the "Last spoken information" window), NVDA+F10 (copy), NVDA+F12, NVDA+NumpadDecimal, NVDA+Control+Escape, NVDA+Control+R (pressed three times, factory defaults), NVDA+Shift+Backspace, the review keys (the current symbol too) and NVDA+Numpad5 change alike, as does every other NVDA command that reads the repeat count, as do the report commands in NVDA's own windows and JavaScript dialogs. Presses in one batch, `ActionDelay` apart, still repeat; the multiple key press timeout stays inert
- The agent's prompt (`agent/render.go`, `agent/SCREEN_READER.md`) says a key pressed twice or three times counts only in the same list of actions, and that the same key in a later turn is a first press
- Unchanged: VoiceOver, whose repeats (VO-W-W, `resetVORepeats`, `voCountRepeat`) are counted as before
- Extended tests: `TestE2ERepeatedPresses`, `TestE2ENavigatorRepeats`, `TestE2EReviewEverywhere`, `TestE2EGlobalInfoCommands`, `TestE2ELastSpeech`, `TestE2ESelection`, `TestE2EElementsList`, `TestE2ENVDACustomGlobalGesturesReports`, `TestE2ENVDALinePartGestures`, `TestE2ENVDAConfigurationRevert`, `TestE2ENVDAConfigurationRevertSynth`, `TestE2EFormattingTwice`, `TestE2EBrowseableGlobals` and `TestE2EVoiceOverReportCommands`, the repeated presses in one batch

## [0.321.0] - 2026-12-15

### Added
- `voiceOverCommandTable` (`preset/voiceover_commands.go`) lists commands the simulation already did, in Apple's words: Text ([cpvokys06](https://support.apple.com/guide/voiceover/cpvokys06/mac)) "Spell the word at the cursor alphabetically" (VO+W+W), "Spell the word at the cursor phonetically" (VO+W+W+W), "Read the character at the cursor phonetically" (VO+C+C), "Read the total number of lines and the number of visible lines" (VO+Fn+F3+F3); Interaction ([cpvokys07](https://support.apple.com/guide/voiceover/cpvokys07/mac)) "Double-click the mouse" (VO+Shift+Space+Space), "Read the row header in a table" (VO+R), "Read the contents of a table row from the location of the VoiceOver cursor to the end of the row" (VO+R+R), "Read the column header in a table" (VO+C), "Read the contents of a table column from the location of the VoiceOver cursor to the bottom of the column" (VO+C+C), "Read row and column numbers in a table" (VO+Shift+T), "Read the number of columns and rows (the dimensions) in a table" (VO+Shift+T+T); General ([cpvokys01](https://support.apple.com/guide/voiceover/cpvokys01/mac)) "Read the battery status of your Mac" (VO+Fn+F7+F7) and "Read the network status of your Mac" (VO+Fn+F7+F7+F7), both still saying nothing. The Commands menu (VO+H+H) lists them, keyboard help (VO+K) describes them, written pressed twice or three times too (`voDoubleCommand`, `voPresses`), and a User command set (`Preset.VoiceOverCommands`) can assign them
- A table command assigned in a User command set runs only on a table cell (off one it says nothing), and an assigned Text row for VO+C or VO+C+C reads the character even on a cell, as the name says.
- Apple's window and object keys (cpvokys07) in the table under Interaction: "Resize a window" (VO+~, VO-Tilde; `VO+Shift+Backquote` and VO+Shift+` are the same key), "Move a window" (VO+`, VO-Accent, "also called Grave Accent"), "Resize an object" (VO+Command+~) and "Move an object" (VO+Command+`). Keyboard help names them "Control-Option-Tilde", "Control-Option-Grave Accent", …
- `preset.VoiceOverCommandAliases`: the descriptions commands had before (below), each with the command it names. `preset.VoiceOverCommandNames` and `preset.Validate` accept them, and the session runs them (`voCommandNamed`), so a User command set naming "Open the rotor", "Move to next item" or "Jump to hot spot 3" validates and runs as before

### Changed
- On a table cell keyboard help describes VO+C as "Read the column header in a table" and VO+C+C as the column's contents (`voCommandDocIn`, `voDoubleCommandIn`, `voTableCommands`, `session/vohelp.go`), where it said "Read the current character"; elsewhere VO+C stays "Read the current character" and VO+C+C is "Read the character at the cursor phonetically". VO+R and VO+Shift+T, moved from Navigation to Interaction, are described as Apple's interaction table describes them ("Read the row header" and "Read the row and column numbers" before)
- VO+~, VO+`, VO+Command+~ and VO+Command+` (`voOrientationKey`, `voWindowObjectKeys`, `session/voorient.go`) are handled as VO+Command+Escape is: VoiceOver says nothing, its cursor stays, the key reaches neither the page nor NVDA, it cuts VoiceOver's speech off and drops a waiting hint, and the result says resizing or moving Chrome's window or an object by VoiceOver isn't simulated, where they used to fall through to the generic "VoiceOver command not simulated" result
- The table's descriptions follow Apple's current tables. Navigation ([cpvokys04](https://support.apple.com/guide/voiceover/cpvokys04/mac)): VO+ArrowRight / ArrowLeft "Move the VoiceOver cursor to the right" / "…to the left" ("Move to next item" / "Move to previous item"); VO+U "Open the VoiceOver rotor" ("Open the rotor"); VO+Home, VO+End, VO+Shift+Home and VO+Shift+End "Move to the top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary" and Apple's matching rows; VO+Command+Home / End "Move to the top of a window, the first item in the Dock, or the first item on your desktop, depending on your location" / "Move to the lower-right corner of a window, the last item in the Dock, or the last item on your desktop, depending on your location"; VO+J "Jump to a linked item (for example, from a message in the Mail messages list to the message preview)"; the hot spot keys "Set or remove a hot spot", "Jump to a hot spot", "Hear a description of a hot spot", "Toggles watching a hot spot for changes" ("… hot spot 1" before); VO+Command+Shift+} / { "Create a window spot" / "Remove a window spot" and VO+Command+] / [ "Move to the next window spot (only spots you created)" / "Move to the previous window spot (only spots you created)", now under Navigation, not Web ("Create a web spot", "Move to the next web spot", …). Interaction: VO+Shift+ArrowLeft / ArrowRight "Navigate without automatically interacting with a group on a webpage", now under Interaction ("Move to previous item without interacting with groups", …). Web ([vo27972](https://support.apple.com/guide/voiceover/vo27972/mac)): VO+A "Read from the current location on a webpage to the end of the page", now under Web ("Read from the VoiceOver cursor to the end"); VO+Shift+U "Read a link address (URL)" ("Read the link address"); VO+Shift+I and VO+Shift+| "Read webpage statistics" ("Hear webpage statistics"); VO+Command+= "Turn the grouping of items within a table on or off" ("Turn table item grouping on or off"). What the keys do is unchanged. The agent's prompt quotes "Move the VoiceOver cursor to the right"
- Unchanged: NVDA, which VO keys never reach
- Extended tests: `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestVoiceOverKeysOrientation`, `TestVoiceOverCommandNames`, `TestValidateCustom`, `TestVoiceOverCommandsInPrompt`, `TestE2EVoiceOverHelpMenus`, `TestE2EVoiceOverReportCommands`, `TestE2EVoiceOverUserCommands` and `TestE2EVoiceOverCursorTable`

## [0.320.1] - 2026-12-15

### Fixed
- NVDA's text paragraph regular expression (`virtualBuffers.textParagraphRegex`, P and Shift+P, the Advanced panel's "Regular expression for text paragraph navigation" and `preset.Validate`) matches as Python's `re` does (`browseMode._quickNavScript`'s `re.compile`): `preset.CompileNVDATextParagraphRegex` rewrites `\w`, `\W`, `\b` and `\B`, in and out of character classes, to `re`'s word characters (letters, Nd, Nl, No and `_`, no marks) before `regexp2` compiles it (`pyWordPattern`, `pyReWordChars`, shared with the speech dictionaries), where it used `regexp2`'s .NET word characters (L, Mn, Nd, Pc). By NVDA's default pattern (`(?<=\w)(?<!\d)…`) "كتابٌ." (ending in a vowel mark) no longer ends a sentence, and "Chapter Ⅻ." and "x²." do; a custom pattern's `\w`, `\W`, `\b` and `\B` change alike. The README names what still differs from `re` (`\N{NAME}`, `\x{…}`, `\p{…}`, `\Z`)
- Unchanged: VoiceOver, which has no text paragraph setting
- Extended tests: `TestNVDADefaultsConfigSpec`

## [0.320.0] - 2026-12-15

### Added
- `NVDASettings.SpeechDictsUseModernRegex` (`preset/settings_nvda.go`): NVDA's `featureFlag.speechDictsUseModernRegex` (`featureFlag(optionsEnum="BoolFlag", behaviorOfDefault="disabled")`), `""`/`DEFAULT`, `DISABLED` or `ENABLED`, Default in `preset.NVDADefaults()` and behaving as Disabled (`preset.NVDASpeechDictsUseModernRegex`), checked by `preset.Validate`. NVDA+Control+C saves it, NVDA+Control+R reverts it, and a configuration profile can override it, as the Advanced panel's other settings
- The Advanced panel's Speech group has NVDA's "Use modern regular expression engine for speech dictionary entries:" FeatureFlagCombo (Default (Disabled), Disabled, Enabled) after "Trim leading silence in speech audio" (NVDA's SAPI 4 WASAPI combo before it is still left out); Restore defaults sets it back to Default and OK saves it

### Changed
- NVDA's user speech dictionaries match text in the regular expression engine NVDA picks per entry type (`speechDictHandler.types._selectRegexEngine`): the word types (Whole word, Part of word, Start of word, End of word) in the `regex` module's VERSION1, regular expressions in Python's `re` unless the flag is Enabled (then VERSION1), Unix shell-style wildcards always in `re`. `regexp2`'s own `\w` is .NET's (L, Mn, Nd, Pc, its `\b` also counting U+200C and U+200D), so `\w`, `\W`, `\b` and `\B` are rewritten before compiling (`pyWordPattern`, `preset/speechdict_word_nvda.go`): `re`'s word characters are letters, Nd, Nl, No and `_` (no marks); VERSION1's Alphabetic, every mark (Mn, Mc, Me), Nd, Pc and Join_Control. A `\w+` → "X" regular expression entry turns "אָב" into "XָX" by default and into "X" with the flag Enabled, where it always gave "X"; a whole word entry "रा" no longer matches inside "राम" (ा, U+093E, a spacing mark, is a word character to VERSION1), and "x²" is one word to a regular expression by default. The entry dialog's OK and `preset.Validate` compile with the flag's engine; the compiled-entry cache (`speechDictCache`) is keyed on the entry and the flag. `preset.NVDASpeechDictEntryError` takes the flag. The dictionaries rewrite all NVDA speaks of the page (focus, browse mode, say all, typing echo, review)
- Known differences from the `regex` module: only `\w`, `\W`, `\b` and `\B` follow VERSION1, so nested sets and set operations (`[[a-z]--[aeiou]]`, `[\w&&\d]`), the property forms `regexp2` lacks (`\p{Script=Hebrew}`, `\p{Alphabetic}`, refused by validation) and full case folding with ignore-case ("ß" vs "SS") still differ, for the word types and for regular expressions with the flag Enabled. NVDA picks an entry's engine once, when it is created or loaded, so toggling the flag changes only later entries until the dictionaries reload; here the flag applies at the next utterance
- Unchanged: VoiceOver, which never applies NVDA's speech dictionaries (its pronunciations are `Preset.VoiceOverPronunciations`)
- Extended tests: `TestNVDASpeechDicts`, `TestNVDADefaultsConfigSpec`, `TestValidateNVDASettings`, `TestSettingsPanel`, `TestSettingsPanelTabOrder`, `TestSettingsPanelInert`, `TestE2ENVDASettingsPanels` and `TestE2ENVDAConfigurationRevert`

## [0.319.0] - 2026-12-15

### Added
- VO+Command+Escape ("Close the current window or the selected desktop in Mission Control", [cpvokys07](https://support.apple.com/guide/voiceover/cpvokys07/mac), after "Create a custom label" in Apple's order) in `voiceOverCommandTable` (`preset/voiceover_commands.go`): keyboard help (VO+K) says "Control-Option-Command-Escape", "Close the current window or the selected desktop in Mission Control", the Commands menu (VO+H+H) lists it under Interaction (21 items), and a User command set (`Preset.VoiceOverCommands`) can name it

### Changed
- Pressing VO+Command+Escape (`voOrientationKey`, `session/voorient.go`, beside VO+Shift+Fn+F2 and VO+Shift+Z) says nothing; VoiceOver's cursor stays, and the key reaches neither the page nor NVDA. The result says it would close Chrome's only window, ending the session, which isn't simulated, where it used to fall through to the generic "isn't simulated" path. It cuts VoiceOver's speech off and drops a waiting hint, as any VO key does. Escape alone (closing VoiceOver's menus, the find field, scrolling) is unchanged
- Unchanged: NVDA, which VO keys never reach
- Extended tests: `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestVoiceOverKeysOrientation`, `TestE2EVoiceOverHelpMenus` and `TestE2EVoiceOverReportCommands`

## [0.318.0] - 2026-12-15

### Added
- `Preset.VoiceOverSizeUnits` (`preset.VoiceOverSizeUnits`, `preset/voiceover_announcements.go`): VoiceOver Utility's Verbosity > Announcements > "Speak size and position in" ("Choose how you want to hear size and position: Inches, Millimetres, or Points", [Announcements tab](https://support.apple.com/guide/voiceover/announcements-tab-cpvouverbann/mac)), `"inches"`, `"millimeters"` or `"points"`, listed in VoiceOver Utility's order by `VoiceOverSizeUnitsSettings` and checked by `preset.Validate`. Apple doesn't print the default: its own example and users' reports use inches, so `""` is Inches (medium-low confidence). Set with `session.SetVoiceOverSizeUnits`; an activity carries it too (`VoiceOverActivity.SizeUnits`, a Verbosity setting). The agent's prompt names a unit other than inches

### Changed
- VO+Fn+F4 twice in a text item says Apple's sentence (VO-Fn-F4-F4, [cpvokys03](https://support.apple.com/guide/voiceover/cpvokys03/mac): "Insertion point is two inches right, five inches down from top-left corner of edit text"): "Insertion point is 1 inch right, 0.39 inches down from top-left corner of edit text", where it used to say "line 2, column 2". The distances are the caret's offset from the top left of the item's box (`insertionPointJS`: a collapsed Range's rectangle in an editable element, a mirror of the field's box and text in an `<input>` or `<textarea>`), the last words its role as VoiceOver speaks it ("edit text", "search text field", "secure edit text"). The result no longer says Apple doesn't document the words
- VO+Fn+F5 twice and three times (the pointer), VO+Fn+Command+F3 (and F3+F3) and VO+Fn+Command+F2 (and F2+F2) say their sizes and positions with a unit, in the "Speak size and position in" unit: "width 3 inches, height 1 inch", "x 2 inches, y 5 inches" by default, "width 200 points, height 40 points" in points, "width 70.6 millimeters, …" in millimetres, where they used to say bare points ("width 200, height 40"). A CSS pixel is a macOS point (zoom 100%), 72 to the inch, 25.4 millimetres to the inch, inches to two decimals, millimeters to one, points whole, trailing zeros dropped (as real VoiceOver speaks "0.39 inches", "1.7 millimeters"), singular for exactly 1 (low confidence, kept in `voWords` and `voLength`). The screen section and overlap words are unchanged
- Unchanged: NVDA, which VO keys never reach; its location reports (NVDA+Delete, `session/globalinfo.go`) keep their percentages
- Extended tests: `TestValidateVoiceOverAnnouncements`, `TestValidateCustom`, `TestVoiceOverActivityFor`, `TestVoiceOverActivitySwitch`, `TestVoiceOverKeysOrientation`, `TestVoiceOverAnnounceSettingsInPrompt` and `TestE2EVoiceOverReportCommands`

## [0.317.0] - 2026-12-15

### Added
- `preset.ContextItem.NVDAPosInSet` / `NVDASetSize` (not in the JSON): an ancestor's position as Chromium gives it to NVDA (IA2 `groupPosition`: `GetPosInSet` / `GetSetSize`, non-zero for an item-like role, `IsItemLike`). The session fills it in for the focused element's and the active descendant's ancestors (`contextPositions` in `session/snapshot.go`, Chromium's set computation of `session/orderedset.go`), leaving out the ones NVDA never presents (list items, options, tree items, menu items, rows)

### Changed
- NVDA says the position of an ancestor it presents as focus enters it ("3 of 10"), as `getObjectSpeech` with OutputReason.FOCUSENTERED keeps `positionInfo_indexInGroup` and `positionInfo_similarItemsInGroup` (`_objectSpeech_calculateAllowedProps` removes only the level) and `getPropertiesSpeech` says them after `aria-current` and details when 0 < index <= total, with `ReportPositionInfo` (reportObjectPositionInformation) alone: tabbing to a link in an article with aria-posinset="3" aria-setsize="10" in a feed says "News, grouping, Post, article, 3 of 10, Read, link", where it used to say no position; a comment in a group says its place among the group's comments, and a lone comment "1 of 1" (Chromium's `ComputeSetSizePosInSetAndCache` needs no set for a comment). `ReportArticles` doesn't matter (NVDA uses it only for browse mode). Ancestors NVDA doesn't present (list items, tree items, rows) stay silent
- Unchanged: VoiceOver, whose context speech (`preset/announce.go`) doesn't read the new fields
- Extended tests: `TestAnnounceNVDAContext`, `TestE2EFocusEnteredStates` and `TestE2ENVDAWindowsRoles`

## [0.316.1] - 2026-12-15

### Fixed
- NVDA treats a disabled item as not selectable, as Chromium does (`AXNodeData::IsSelectable` needs an item that isn't disabled, and `STATE_SYSTEM_SELECTABLE` follows it) and as NVDA's `processAndLabelStates` needs SELECTABLE for both rules (`statesNVDA`). A focused disabled option, tree item, row, cell or header with aria-selected="false" (or an option with none) says "Name, unavailable", no longer "…, unavailable, not selected". A disabled selected list item, tree item, menu item, row or check box keeps "selected" on focus ("unavailable, selected"), where it used to be dropped. Enabled items are unchanged
- NVDA's browse mode (`NVDABrowseEnter` and `NVDABrowseCell`, grid cells included: by line, character or word, say all, quick navigation) reads states with the say-all reason (`nvdaSayAll`: OutputReason CARET, SAYALL or QUICKNAV), not focus's, so it never says "not selected" (`_processNegativeStates` says it only for FOCUS, or a CHANGE on the focus). An option of a read-only list box entered by character used to say "list item, not selected"; it now says "list item". Its other states are unchanged
- Unchanged: VoiceOver, whose states come from `preset/announce.go`
- Extended tests: `TestAnnounceNVDASilentStates`, `TestAnnounceNVDAActiveDescendant`, `TestAnnounceNVDADescendantContext`, `TestNVDAReportFocusQueryStates`, `TestAnnounceAllNotSelected`, `TestNVDABrowseEnter`, `TestNVDABrowseDetail` and `TestNVDABrowseCell`

## [0.316.0] - 2026-12-15

### Added
- `preset.NVDAKeyboardShortcuts` (`preset/shortcutkeys_nvda.go`): a keyboard shortcut string (Chromium's `accKeyboardShortcut`, aria-keyshortcuts) as NVDA's `speech/shortcutKeys.getKeyboardShortcutsSpeech` speaks it before symbol processing. It splits the shortcuts on two spaces (`SHORTCUT_KEY_LIST_SEPARATOR`), then splits each one on ", " or " " when sequential ("Alt, F, L, Y 1", `_splitSequentialShortcut`) or on " + " or "+" (`_splitShortcut`, a trailing "+" being the last key: "Control+Shift++"). It names each one-character key by its symbol whatever the symbol level (`_getKeySpeech` and `processSpeechSymbol`: NVDA's language's symbols, the user's symbols ahead of them and cldr.dic's only with `CLDRSymbols`), keeps longer key names ("Control", "PageDown") as they are and joins the pieces with their separators again
- `preset.NVDALocaleUserSymbols`: the user's symbol entries (`NVDAUserSymbol`) as `nvdalocale` takes them, shared by `NVDAKeyboardShortcuts` and `session`'s user symbols
- `preset.NVDAEnglishSymbols` and `preset.NVDABrailleSymbol`: NVDA's English single-character symbol names and braille pattern names, moved from `session` (where `nvdaSymbols` and `brailleSymbol` now refer to them) so that the preset can name keys in NVDA's own English

### Changed
- NVDA speaks an element's keyboard shortcut through `NVDAKeyboardShortcuts` on focus and NVDA+Tab (`announceElementNVDAWith`), for a list focus enters (FOCUSENTERED: still only lists), in browse mode (`NVDABrowseEnter`) and on Shift+Numpad2 (`reportFocusObjectAccelerator`, `speakKeyboardShortcuts`). `aria-keyshortcuts="Shift+?"` used to be heard as "Shift plus" at the default symbol level ("?", "," and "!" are level all) and "?" alone not at all. They are now "Shift plus question" and "question". "Control+S" is unchanged. `ReportKeyboardShortcuts` still turns them off
- Unchanged: VoiceOver, which reads `AXKeyShortcutsValue` as written (`appendKeyShortcutsVoiceOver`)
- New test: `TestNVDAKeyboardShortcuts`. Extended tests: `TestAnnounceNVDARoles`, `TestAnnounceNVDAContext`, `TestNVDAReportFocus`, `TestNVDABrowseEnter`, `TestE2EFieldProperties` and `TestE2EGlobalInfoCommands`

## [0.315.0] - 2026-12-15

### Added
- `NVDASettings.OneCoreVoiceLanguages`: the languages of the Windows OneCore voices installed besides English (United States)'s, as Windows names their locales ("fr-FR", "de-DE"; OneCore's `availableLanguages`). `preset.Validate` refuses one that isn't a language's locale name, or one given twice. They are Windows', not nvda.ini: NVDA+Control+R and factory defaults keep them, and a configuration profile can't override them. The agent's prompt names them
- eSpeak NG's languages (`session/language.go`, from the list of the espeak-ng NVDA pins, https://github.com/nvaccess/espeak-ng/blob/c6c19ba855410c788a0afbd9b517b9ae66f19986/docs/languages.md), as NVDA's espeak driver makes a voice of each

### Changed
- "<language> (not supported)" (and `beep`'s name and beep, and NVDA+Alt+C's `reportCaretLanguage`) follows the synthesizer NVDA speaks with, as `SynthDriver.languageIsSupported` compares the language's root with its voices' languages: Windows OneCore voices support English plus `OneCoreVoiceLanguages`, eSpeak NG almost every language (a `lang="fr"` passage just switches voice; Chinese is `cmn`, `yue` and `hak`, so `zh` isn't), No speech none (silent, but `beep`'s beep is heard). It used to be English whatever the synthesizer. With the defaults nothing changes: "French (not supported)" as before. `reportLanguage` still says "French"; `languageName` and the dialect handling are unchanged
- The Select Synthesizer dialog's eSpeak NG switches NVDA's synthesizer (it used to keep OneCore, as if Cancel had been pressed): its languages and its default language ("en", NVDA's own, for dialect switching and symbol replacement) are simulated; its voices, variants and Inflection aren't, so the synth settings ring, the Speech panel's voice controls and the voice dictionary stay OneCore's, the result saying so. SAPI 5 still isn't simulated: OK keeps the synthesizer NVDA speaks with (no longer named as OneCore whatever it was)
- Unchanged: VoiceOver, whose language handling (`session/volanguage.go`) reads no `NVDASettings`
- New tests: `TestE2ESynthLanguages`, `TestNVDAOneCoreVoiceLanguagesInPrompt`; extended: `TestValidateNVDASettings`, `TestSettingsPanel`

## [0.314.0] - 2026-12-15

### Added
- VoiceOver's Activities (Apple's Activities category of VoiceOver Utility, cpvouactivities: "Select the checkbox for the settings (such as Verbosity or Voices) you want to include in the activity", "Apps and Websites: Choose apps and websites to associate with an activity"): `Preset.VoiceOverActivities` and `session.SetVoiceOverActivities` (`session/voactivity.go`). Each `preset.VoiceOverActivity` has a name, its websites (an origin matches every page of it, a URL with a path or query is a prefix) and the settings it includes, each the plain field it names, left out when zero: Verbosity > Text (punctuation, a custom group allowed, typing echo, capitals, deleting, links, text attributes and the rest), Speech (speech verbosity), Hints (hints, help tags, phonetic characters), Voices' Detect Languages and Web > Navigation
  - While the active tab's top document is on an activity's website (as a page loads, the page navigates or the tab changes), its settings apply over the session's own, saying nothing; leaving the site gives them back. `session.VoiceOverActivity` names the one in force
  - VO+X ("Open the Activity Chooser", Apple's interaction commands, cpvokys07) opens a menu like the Hot Spot Chooser: "Default" (VoiceOver's own settings) and the activities; Enter or Space uses one until the page changes (another URL or a reload). VO+X+X ("Switch to the previous activity"), X again with the chooser open or written as one key, goes back to the activity in force before. Apple prints no words for them: "Activity Chooser", "Default" and the activity's name are low confidence, kept in `voWords`
  - Keyboard help (VO+K) and the Commands menu (Interaction) give Apple's descriptions; the agent's prompt says which activity is in force on which sites when a preset defines activities
- `preset.Validate` refuses an empty, padded, duplicate or "Default" activity name, a website that isn't an http(s) or file URL with a host or is given twice, an activity including no setting and an unknown setting (`validateVoiceOverActivities`)
- `preset.VoiceOverActivityFor`, `preset.VoiceOverActivityWebsiteMatches`, `VoiceOverActivity.Included` and `preset.VoiceOverActivityDefault`

### Changed
- VO+X opens the Activity Chooser instead of answering that VoiceOver has no command for it
- Unchanged: NVDA. VO keys never reach it, and its configuration profiles (`session/profiles.go`, `NVDASettings.Profiles`) are separate from VoiceOver's activities
- New tests: `TestE2EVoiceOverActivities`, `TestVoiceOverActivitySwitch`, `TestSetVoiceOverActivities`, `TestVoiceOverActivityFor` and `TestVoiceOverActivitiesInPrompt`; extended tests: `TestValidateCustom`, `TestVoiceOverKeys`, `TestE2EVoiceOverActivate` and `TestE2EVoiceOverHelpMenus`

## [0.313.0] - 2026-12-15

### Added
- VoiceOver's User command set (Apple's "Customize key commands and trackpad gestures", vo14096: VoiceOver Utility > Commands > "Command set", "Built-in: Use the default VoiceOver commands" or "User: Use your custom VoiceOver commands"): `Preset.VoiceOverCommands` and `session.SetVoiceOverCommands` (`session/vocommands.go`). nil is Built-in. Each `preset.VoiceOverCommandAssignment` names a command by its Commands menu description (`preset.VoiceOverCommandNames`: "Open the rotor", or a find target, "Find the next heading") and gives it an input of the Command Assignments browser's kinds:
  - `key` ("Listen for key"), a VO key (`VO+Shift+Y`): it runs its command instead of the key's default
  - `optionKey` ("Option Key"), an Option-key command (`Option+J`), run while VO+Shift+K has turned Option-key commands on
  - `quickNav` ("Quick Nav"), a character key for single-key Quick Nav or an arrow (or two together) for arrow-key Quick Nav: it overrides or extends `voSingleKeys`, the find letters and the arrows' commands (Apple's Quick Nav page, vo27943: "view and change the default single-key assignments, and add your own"); Left+Right stays the toggle
  - `trackpad` ("Trackpad"), a modifier and a gesture (`Command+flickRight`); the `voGesture` action takes a `modifier` (`action.VOGestureModifiers`: Command, Option, Shift, Control) to make it. The standard gestures can't be changed; like a standard gesture, a user gesture is refused while a VoiceOver menu, the rotor, the Find or label field, keyboard help or scrolling has the keys
  - A command runs as its built-in key does where the VoiceOver cursor is, with its words and sounds; the result names the input and the command
- `preset.Validate` refuses an unknown command, input, key or gesture, a standard gesture reassigned (no modifier, or the VO rotations) and an input given twice (`validateVoiceOverCommands`, beside `validateVoiceOverWeb`)
- Keyboard help (VO+K) describes the user's VO keys, Quick Nav keys and, while on, Option-key commands; the Commands menu (VO+H+H) lists the user's VO keys and Option-key commands under their commands' categories, a replaced built-in VO key left out, and its Quick Nav category the user's Quick Nav keys
- The agent's prompt names the User command set's inputs when a preset sets it
- `preset.VoiceOverCommandTable` (the Commands menu's commands, moved from `session/vohelp.go`'s `voCommandTable`), `preset.VoiceOverFindTargets` and `preset.VoiceOverQuickNavTargets`

### Changed
- VO+Shift+K ("Turn the option to control VoiceOver with Option keys on or off", Apple's general commands, cpvokys01) turns Option-key commands on or off for the session, saying "Option key commands on" / "Option key commands off" (Apple prints no words for it: low confidence, kept in `voWords`), instead of saying nothing and reporting that it leaves the browser: it is no longer one of `voOSKeys`, and the not-simulated message's key list names it. With no Option-key command assigned, Option keys reach the page as before
- Unchanged: NVDA. VO keys and Quick Nav keys never reach it, an Option key reaches it as before unless an assigned Option-key command is on, and its own gestures, `NVDASettings.Gestures`, are separate
- New tests: `TestVoiceOverUserCommands`, `TestVoiceOverCommandNames`, `TestVoiceOverCommandsInPrompt` and `TestE2EVoiceOverUserCommands`; extended tests: `TestValidateCustom`, `TestVOGestures`, `TestVoiceOverKeysOrientation` and `TestE2EVoiceOverReportCommands`

## [0.312.0] - 2026-12-15

### Changed
- The simulated VoiceOver stays on whatever mode the simulated NVDA is in. VoiceOver is a separate program, and a Mac has no NVDA: on a page load Chromium posts `kAXLoadCompleteNotification`, and VoiceOver "responds to this notification by changing focus" ([`browser_accessibility_manager_mac.mm`](https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/platform/browser_accessibility_manager_mac.mm)). Before this change, every mode but `Focus` turned VoiceOver off. The Blind preset's page load puts NVDA in browse mode, so VoiceOver was silent after every `goTo`, link or reload, and each VO key answered "VoiceOver is off". Now, in `Browse`, `Native selection`, `Review`, `One-key pass-through`, `Input help` and `Sleep`:
  - VoiceOver's focus speech, live regions, `ariaNotify`, hints and help tags, dialogs (JavaScript, file chooser, permission prompt), notifications, Caps Lock and modifier announcements, cursor-item changes and hot spots are recorded, as in focus mode
  - its page load is recorded too: "<title>", "HTML content", the `VoiceOverPageLoading` progress, `VoiceOverSpeakSummary` and `VoiceOverAutoSpeak`
  - in browse mode, a focus change NVDA speaks in its browse mode wording is also said by VoiceOver in its own words, including one NVDA makes itself (`sayFocusVO`)
  - VO keys and Trackpad Commander gestures work in every mode, still reaching neither NVDA nor the page: in browse mode VO+ArrowRight moves and speaks VoiceOver's cursor, and NVDA's browse cursor stays where it was
  - VoiceOver's editing echo works wherever keys reach the field (focus mode, sleep, review from focus mode), for `type` as for `press`
- Asleep, NVDA still says nothing: `NVDAModeSleep` silences NVDA alone, and VoiceOver says its share
- Waking NVDA (NVDA+Shift+S) announces the focus for NVDA alone: VoiceOver is not told when NVDA wakes, and heard the focus while NVDA slept; on a rich text editor it also reads the line at the caret, as gaining focus does
- Where a key is both NVDA's and VoiceOver's, NVDA still wins. While NVDA's mode looks at the keys itself (browse mode, native selection, input help, one-key pass-through, review from browse mode: the new `nvdaModeTakesKeys`), Quick Nav's letters, arrows and arrow chords, fast searching and Escape wait, and do what they do for NVDA. VO keys, and the keys VoiceOver's open menus, rotor, Find field, label field, keyboard help, scrolling and VO lock take, go to VoiceOver first in every mode
- Unchanged: NVDA. Its feed, cut-offs, modes, browse mode keys, page load, `NVDA+X` last speech and repeat counts are as before; only VoiceOver's feed gains items, with one caveat: in browse mode, when VoiceOver's cursor lands on something focusable (a Trackpad Commander gesture or a VO key), it focuses it, and NVDA speaks that focus change (e.g. flickLeft in browse mode now gives NVDA `(sound: focus mode)`, `Note`, `edit`, `blank`; before, NVDA said nothing for it)
- `preset.DescribeAnnouncement` no longer opens with "VoiceOver is off because NVDA's mode is set to …"; it is the same in every mode
- The `nvdaChangeMode` schema description, the `action.NVDAMode` docs, the agent's prompt (`agent/render.go`, `agent/SCREEN_READER.md`) and the README (VoiceOver's keys, page load, NVDA's mode, sleep mode, key precedence, rotor) say VoiceOver stays on in every mode
- `preset.Blind()` still leaves out `Sleep`, for a different reason: it would leave the persona's NVDA feed empty until NVDA wakes. The old reason, that it would leave no speech at all, no longer holds
- Tests: `TestNVDAModeTurnsVoiceOverOff` became `TestNVDAModeKeepsVoiceOverOn`, `TestE2ENVDAModeTurnsVoiceOverOff` became `TestE2ENVDAModeKeepsVoiceOverOn`, `TestE2EVoiceOverOffInBrowseMode` became `TestE2EVoiceOverOnInBrowseMode` and `TestE2EVoiceOverKeysOff` became `TestE2EVoiceOverKeysInBrowseMode`. These tests now assert the new behaviour: `TestDescribeAnnouncementEveryNVDAMode`, `TestReviewMode`, `TestSleepMode`, `TestCapsLockTyping`, `TestE2EVoiceOverHints`, `TestE2EJavaScriptDialogs`, `TestE2EAriaNotify`, `TestE2EFileChooser`, `TestE2EFrames`, `TestE2EVoiceOverTrackpadCommander`, `TestE2ENotifications`, `TestE2EPageLoad`, `TestE2EVoiceOverPageLoadProgress`, `TestE2EBrowserKeys`, `TestE2EBrowseModeSwitching`, `TestE2ETabSwitchNVDA`, `TestE2ESleepMode`, `TestE2EChromeFindBar`, `TestE2EAddressBar`, `TestE2EBrowseSamePageLink`, `TestE2EVoiceOverFindCommands`, `TestE2EVoiceOverReportCommands`, `TestE2EChromeContextMenu`, `TestE2EBrowseCursorScrollsIntoView` and `TestE2EVoiceOverHelpMenus`. New test: `TestE2EWakeOnRichEditorReadsLine`

### Removed
- The result strings "VoiceOver is off because NVDA's mode is … : the VO key did nothing" (VO keys, the JavaScript dialog's and the permission prompt's VO keys, Trackpad Commander gestures) and `session`'s `voiceOverOn`
- VoiceOver's screen curtain no longer goes off "with VoiceOver" (`voCurtainOff`, `voCurtainOffAfter`, `TestVOCurtainOffWithVoiceOver`): VoiceOver is never off now

## [0.311.0] - 2026-12-15

### Changed
- NVDA's synthesizer and its settings are a configuration profile's, as the rest of `config.conf`'s speech section is (it isn't one of `BASE_ONLY_SECTIONS`; NVDA 2027.1's #21162): `speech.synth` and OneCore's voice, rate, rate boost, pitch, volume and natural pause after punctuation (`session/profiles.go`)
  - NVDA+Control+arrows (the synth settings ring), the Speech panel and the Select Synthesizer dialog write them into the profile being edited, only where the value differs (`AggregatedSection.__setitem__`, the synthesizer's `saveSettings`)
  - Activating or deactivating a profile (by hand, `app:chrome`, `sayAll`) saves the outgoing values and switches to the stack's synthesizer, or loads its settings, the ring staying on its setting (`handlePreConfigProfileSwitch`, `handlePostConfigProfileSwitch`): the voice dictionary applied (`NVDASettings.VoiceDictionaries`) follows the profile's voice, and a profile set to No speech silences NVDA while it is active
  - Say all enters its `sayAll` trigger before it starts reading, so a say all profile set to No speech stalls it, silent (No speech reaches no index); the key that stops it finds the profile gone. Its result says it was the profile's No speech
  - NVDA+Control+C saves the normal configuration's synthesizer and settings as nvda.ini's and each profile's to its file; NVDA+Control+R (factory defaults too) drops the profiles' unsaved ones
  - The README's and `agent/SCREEN_READER.md`'s "unlike NVDA" exception is gone
- Unchanged: VoiceOver, which has no profiles and doesn't hear NVDA's synthesizer
- New tests: `TestConfigProfilesSynth` and `TestE2ENVDAProfileSynth`

## [0.310.0] - 2026-12-15

### Added
- VoiceOver's screen curtain and visual-panel general commands, from Apple's general commands table (cpvokys01), before "VoiceOver command not simulated" (`session/vovisual.go`):
  - VO+Shift+Fn+F11 ("Turn the screen curtain on or off") toggles a per-session screen-curtain flag; the key again turns it off, as does VoiceOver going off, i.e. NVDA leaving focus mode (Apple's screen curtain page, vo2726). The result says the curtain is now on or off and has no audible effect; the page is untouched
  - VO+Fn+Command+F11 ("Temporarily hide or show the VoiceOver cursor and the caption or braille panels"), VO+Fn+Command+F10 ("Hide or show the caption panel only"), VO+Shift+Fn+F10 ("Resize or move the caption panel"), VO+Fn+Command+F9 ("Hide or show the braille panel only"), VO+Shift+Fn+F9 ("Resize or move the braille panel") and VO+Fn+F10 ("Tile visuals"): the result says they change only what is shown on the screen
  - VO+Clear ("Turn the option to control VoiceOver with NumPad keys on or off (only if your keyboard has a Clear key)"), also written `VO+NumLock` (the Mac keypad Clear key's code): the result says NumPad Commander needs a keyboard with a Clear key and isn't simulated
  - Fn with a number key stands in for F9 and F10 (`VO+Fn+0` is VO+Fn+F10), as for the other function keys
  - Apple prints no words VoiceOver speaks for them, so VoiceOver says nothing (low confidence). Like every VO key they cut VoiceOver's speech off, drop a waiting hint, and reach neither the page nor NVDA
- Keyboard help (VO+K) describes each in Apple's words, and the Commands menu (VO+H+H) lists them under General; the not-simulated message's key list, and the README's VoiceOver keys and Trackpad Commander paragraphs, name them

### Changed
- Trackpad Commander's three-finger triple-tap toggles the same screen curtain as VO+Shift+Fn+F11, saying nothing, and its result says the curtain is now on or off (it used to only cut speech off)
- Unchanged: NVDA, its screen curtain (NVDA+Control+Escape) and its `ScreenCurtain*` settings, which the VoiceOver curtain doesn't touch; NVDA's feed stays empty for these keys
- Added test: `TestVOCurtainOffWithVoiceOver`; extended tests: `TestVoiceOverKeys`, `TestVOTrackpadCommands` and `TestE2EVoiceOverHelpMenus`

## [0.309.0] - 2026-12-15

### Added
- NVDA's Input Gestures dialog (`InputGesturesDialog`, `session/gesturesdialog.go`): the NVDA menu's Preferences > Input gestures... and the `activateInputGesturesDialog` script open it instead of saying it isn't simulated, so the agent can bind a key mid-session as a blind user does. Its behaviour and wording come from `gui/inputGestures.py`
  - "Input Gestures": the "Filter by:" edit, the tree (focused as it opens), "Add", "Change", "Remove", "Reset to factory defaults", OK and Cancel. The tree lists the scripts `NVDASettings.Gestures` binds, browse mode's unbound quick navigation and `preset.NVDAGlobalScripts`, under NVDA's categories ("Browse mode", "Document formatting", …), each script by its description ("moves to the next article"), its gestures as "j (keyboard, all layouts)"; read as NVDA reads a tree view item
  - The filter: an AND of words, ignoring case, a category read "Browse mode (1 result)", the categories expanded when 10 or fewer scripts are listed. Add, Change and Remove are enabled as `_refreshButtonState` enables them
  - NVDA 2026.3's Delete (removes a gesture) and context menu (Enter, the Applications key, Shift+F10: "Add", "Change", "Remove")
  - Add waits for the next key that isn't a modifier on its own, before any of NVDA's commands, then pops up the menu of its ids ("j (desktop keyboard)", "j (keyboard, all layouts)"; Escape takes the first). A key the script has already: "Gesture already assigned", and NVDA waits again
  - Reset to factory defaults asks ("Reset gestures", No the default) and clears the gestures at once
  - OK saves the changes to `NVDASettings.Gestures`, read from the next key on as a preset's bindings are; Cancel drops them
- A layout's gesture the dialog writes (`kb(desktop):j`) works in that keyboard layout only, before an every-layout one; ids normalized as NVDA writes them (`kb:alt+j+nvda`) are read too. A preset still gives `kb:` ids only
- `preset.NVDAScriptCategory`: a bindable script's category in the dialog
- Unchanged: VoiceOver, which reads no `NVDASettings`
- New tests: `TestInputGesturesDialog` and `TestE2EInputGesturesDialog`

### Changed
- `activateInputGesturesDialog` ("Shows the NVDA input gestures dialog") is one of `preset.NVDAGlobalScripts`, bindable with `NVDASettings.Gestures`; `preset.Validate` no longer refuses it
- NVDA+Control+R and factory defaults keep `NVDASettings.Gestures`, as NVDA reloads `gestures.ini` as it is (`loadUserGestureMap`); they used to put back the saved configuration's

## [0.308.0] - 2026-12-15

### Added
- NVDA's magnifier, braille, touch support and reload plugins keys say NVDA's own feedback, in browse, focus and review mode and in NVDA+R's Result, instead of "NVDA command not simulated" (`session/magnifier.go`). The wording comes from NVDA's catalogue through `nvdalocale`
  - NVDA+Shift+W (`toggleMagnifier`): "Magnifier enabled" / "Magnifier disabled"; under the screen curtain "Cannot enable magnifier. Please disable screen curtain first." (`MagnifierStartError`). The curtain turning on stops a running magnifier silently, and turning it off starts it again
  - NVDA+Shift+= / NVDA+Shift+- (`zoom`): "2.5x" (`ZoomLevel.zoomMessage`), in steps of 50 percent from 1.0x to 50.0x. Zooming in with the magnifier off starts it
  - NVDA+Alt+arrows and NVDA+Shift+Alt+arrows (`pan`): silent while the view moves, "left edge" and the like when it can't (`PAN_ACTION_TO_EDGE_MESSAGES`). The view is kept within the screen and centred on NVDA's system focus position until a pan
  - NVDA+Shift+I (`toggleFilter`): "Color filter Grayscale", Inverted, Normal
  - NVDA+Shift+L (`startSpotlight`): "Showing entire screen", "The screen overview is already active", and "Back to normal view" about 3 seconds on
  - With the magnifier off: "Cannot pan left when Magnifier is not active." and the like (`magnifierIsActiveVerify`)
  - NVDA+Control+T (`braille_toggleTether`): "Braille tethered to focus" and the like, blocked with the braille mode on speech output; NVDA+Alt+T (`toggleBrailleMode`): "Braille mode display speech output"; NVDA+Alt+K (`toggleBrailleAutoScroll`): "Automatic scrolling enabled", "disabled" only while the enabling call still waits (4 seconds; no display ever scrolls); NVDA+Alt+L / NVDA+Alt+J: "Scroll rate 50"
  - NVDA+Control+Alt+T (`toggleTouchSupport`): "Touch interaction not supported" (no touch screen); NVDA+Control+F3 (`reloadPlugins`): "Plugins reloaded"
- NVDA+Control+C and NVDA+Control+R (and the NVDA menu's save, revert and factory reset) save and revert `magnifier.enabled`, `zoom` and `filter` and `braille.tetherTo`, `mode` and `autoScrollRate`; a reset restarts the magnifier silently if the configuration has it enabled, unless the screen curtain is on
- NVDA+Control+Z (Python console), NVDA+Alt+R and NVDA+Alt+Tab (Remote Access) and NVDA+Control+A (Select Braille Display) stay unsimulated, but each result names its key and what it would open
- The README's magnifier, braille, touch and plugins paragraphs, and its "Bound, but not simulated" paragraph
- Not simulated: the magnifier's mouse, review cursor and navigator object tracking; the other magnifier views; the braille display's output
- Unchanged: VoiceOver; sleep mode passes the keys to the page, and input help only describes them
- New tests: `TestMagnifierAndBrailleKeys` and `TestE2ENVDAMagnifierAndBrailleKeys`

### Changed
- `preset.Validate`'s reasons for refusing the magnifier's tracking toggles and the other braille scripts now say "the magnifier's tracking isn't simulated" and "braille's other settings aren't simulated"

## [0.307.0] - 2026-12-15

### Added
- VoiceOver's alert earcon: just before what an assertive live region says (`role="alert"` or `aria-live="assertive"`, the politeness VoiceOver reads; content inserted already filled, revealed, given the role or updated), VoiceOver plays "(sound: alert)", a new `voSoundAlert` item in its feed alone. A polite region, even a `role="alert"` one made polite with `aria-live="polite"`, gets none. Patrick H. Lauke's live-region tests (VoiceOver on macOS 14.4.1 with Chrome 124 and with Safari 17.4.1) record `aria-live="assertive"` and `role="alert"` as "prefixed with earcon"; medium confidence that it plays, low on its name, which Apple doesn't give
  - It is a sound like VoiceOver's others: not speech, so VO+Z doesn't repeat it and VO-N doesn't list it, never marked cut off and cuts nothing off; `VoiceOverMuteSounds` ("Mute sound effects") drops it
  - It plays only when VoiceOver speaks the alert: not with web announcements off, a region silenced by "Toggle announcements for web region", a region outside the active `aria-modal` dialog, or VoiceOver off (NVDA not in focus mode)
  - When both readers say the alert it stays one item for both, the sound VoiceOver's alone before it; during a say all it comes before VoiceOver's copy
- The README's live-region and Sounds paragraphs and the agent's prompt (`agent/SCREEN_READER.md`) describe the earcon
- Unchanged: NVDA's live speech, its order and its feed
- Extended tests: `TestMuteVOSounds`, `TestCutOffVOSkipsSounds`, `TestE2ELiveRegionRules`, `TestE2ELiveRegionAlertAndOrder`, `TestE2ELiveRegionTabsAndFrames` and `TestE2ELiveRegionNVDARules`

## [0.306.0] - 2026-12-15

### Added
- Chrome's browser-drawn form popups, emulated in the page with Chromium (`session/formpopup.go`) and heard by NVDA in focus mode as Chrome's own: the highlighted row is NVDA's focus, spoken as a focus change (the list or table entered, the row's name, states and position)
  - `<datalist>` suggestions (Chrome's autofill popup): ArrowDown / ArrowUp (Alt+ArrowDown too) in a text-like `<input list>` opens it on the options its text filters, first row highlighted ("list", "Apple", "1 of 3"); the arrows move round the rows, Page Up / Page Down to the first and last; Enter fills the field (`input`, `change`) and closes it, Tab fills it and moves on, Escape closes it; rows are named as Chrome names them (value, then a differing label)
  - The date input's calendar and the time input's time picker (Blink's `calendar_picker.js`, `time_picker.js`), opened by Alt+ArrowDown, F4, Space, or Enter / Space on the "Show date picker" / "Show time picker" button: days by the arrows, Page Up / Page Down and Home / End ("table", "Monday, January 15, 2024", "selected"), time columns Hours / Minutes / Seconds / Milliseconds / AM/PM built from the step and the input's min (`granularityForColumn`), opening on the input's focused field's column, in the input's own language ("Hours", "list", "09", "9 of 12"); Page Up / Page Down change the month then take the nearest day within max, and do nothing with a min from 1970-01-02 on (Chrome compares a month with it); each move puts the value in (`input`), Enter closes it (`change`), Escape restores the first value then closes
  - The colour input's Windows "Color" dialog (`session/colorchooser.go`), held like the file chooser: OK, Cancel and the Red:, Green:, Blue: fields, Tab order, typing echo, Enter / OK choose (`input`, `change`), Escape / Cancel leave the input alone; NVDA+T and NVDA's report commands work in it
- `preset.FocusedElement.NVDAPopup`: the highlighted popup row, NVDA's focus over `NVDAFocus`; `VoiceOverFocus` leaves it out
- The README's form popups paragraph, for both readers
- Confidence: NVDA's wording comes from its focus speech (medium); row names, picker labels and the day format from Chromium's and Blink's source (medium-high); the field's focus speech after the suggestions close and the Color dialog's strings (Windows UI text) are low
- Not simulated: the month, week and `datetime-local` pickers, refiltering suggestions as you type, the calendar's table coordinates, the Color dialog's colour boxes, matrix and Hue / Sat / Lum fields
- Unchanged: VoiceOver, which hears none of the popups or the dialog (Chrome on a Mac shows its own, not simulated); a value a popup puts in is heard only as the value change it hears today. Firefox is left alone
- New tests: `TestE2EDatalistSuggestions`, `TestE2EDatePickerPopup` and `TestE2EColorChooser`

## [0.305.0] - 2026-12-15

### Added
- NVDA's mouse audio coordinates (`mouseHandler.playAudioCoordinates`), as two new `preset.NVDASettings` fields, both off by default as in NVDA's `[mouse]` section: `AudioCoordinatesOnMouseMove` (`audioCoordinatesOnMouseMove`) and `AudioCoordinatesDetectBrightness` (`audioCoordinates_detectBrightness`)
  - With `AudioCoordinatesOnMouseMove` on, a pointer move beeps before NVDA's mouse speech (`executeMouseMoveEvent` plays it before `event_mouseMove`): a 40 ms `tones.beep`, recorded as "(sound: audio coordinates 697 Hz, left 80, right 4)"
  - The pitch comes from the pointer's height on the screen: 220 Hz (`audioCoordinates_minPitch`) at the bottom up to 880 Hz (`maxPitch`) at the top. The left and right volumes (`int(85 * …)`) come from its place across. Both use screen pixels, kept on the screen, from the page's place on the simulated screen, its frame and its device pixel ratio
  - With `AudioCoordinatesDetectBrightness` on, the volumes are scaled by the grey of the page's pixel `blurFactor` (3) up and left of the pointer. The grey uses `screenBitmap.rgbPixelBrightness`'s weights. A black pixel gives `minVolume` (0.1) and a white one `maxVolume` (1.0). The pixel comes from Playwright's screenshot, and one outside the viewport is taken at the viewport's nearest edge
  - The beep is a tone, not speech: it plays in every speech mode, and the mouse speech's `cancelSpeech` doesn't cut it off (`cancellable`). It doesn't play while NVDA sleeps
  - It plays on the hover action with mouse tracking on, and on NVDA+Numpad Slash (`moveMouseToNavigatorObject`) even with tracking off, because that script runs `executeMouseMoveEvent` itself. The clicks and NVDA+Numpad Star don't move the pointer, so they don't beep
- The Mouse panel's "Play audio coordinates when mouse moves" and "Brightness controls audio coordinates volume" check boxes set the new fields. NVDA+Control+C and NVDA+Control+R save and revert them with the other settings, and a configuration profile can override them
- `toggleMouseAudioCoordinates` ("Toggles beeps that report mouse coordinates as the mouse moves") can be bound in `NVDASettings.Gestures`. It says "Mouse audio coordinates on" / "Mouse audio coordinates off"
- The README's mouse settings, the mouse and the `Gestures` paragraphs are updated
- The agent's prompt explains the beep, and the brightness volume, when a preset turns them on (two new `nvdaSettingDiffs` entries in `agent/render.go`)
- Unchanged: VoiceOver, which reads no `NVDASettings` and hears no beep
- Extended tests: `TestSettingKeysGlobalGestures`, `TestSettingsPanel`, `TestSettingsPanelInert`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestE2EMouseTracking`, `TestE2EMouseNavigator` and `TestE2ENVDASettingsPanels`; new test: `TestNVDAAudioCoordinatesSettingsInPrompt`

### Removed
- `preset.NVDAAudioCoordinatesOnMouseMove` and `preset.NVDAAudioCoordinatesBrightness`, the inert settings. Use `NVDASettings.AudioCoordinatesOnMouseMove` and `AudioCoordinatesDetectBrightness` instead
- `preset.Validate` no longer refuses `toggleMouseAudioCoordinates` ("its setting isn't simulated")

## [0.304.0] - 2026-12-15

### Added
- Two new `preset.NVDASettings` fields for NVDA's `[screenCurtain]` section, both on by default and base-only (no profile overrides them). `ScreenCurtainWarnOnLoad` (`warnOnLoad`): enabling the curtain asks first with the warning dialog. `ScreenCurtainPlayToggleSounds` (`playToggleSounds`): enabling and disabling it play "(sound: screen curtain on)" / "(sound: screen curtain off)". The screen curtain reads them, the warning dialog's Yes stores its check box in `ScreenCurtainWarnOnLoad`, and NVDA+Control+C / NVDA+Control+R save and revert both with the other settings. A preset can now start with the warning or the sounds off; with the sounds off, the curtain toggles silently and still says its messages
- Two new `preset.NVDAInertSettings`, both base-only: `NVDALoggingLevel` (`general.loggingLevel`, the `LoggingLevel` index, info by default) and `NVDAAllowUsageStats` (`update.allowUsageStats`, off)
- The controls of NVDA's Privacy and Security settings panel (`PrivacyAndSecuritySettingsPanel`), in NVDA's order and with its labels:
  - The "Screen Curtain" group: "Make screen black (immediate effect)", "Always show a warning when enabling Screen Curtain" and "Play sound when toggling Screen Curtain"
  - The "General" group: "Logging level:" (disabled, info, debug warning, input/output, debug, debug (unredacted)) and "Allow NV Access to gather NVDA usage statistics"
- "Make screen black" acts at once when toggled (`_ensureScreenCurtainEnableState`):
  - Checked with `warnOnLoad` on, it opens the warning dialog over the settings dialog, as NVDA+Control+Escape does. Yes stores the dialog's check box, reloads the panel's own check box and turns the curtain on; No unchecks the box
  - Otherwise it turns the curtain on or off straight away, temporarily, with its sound (when the sounds are on) and no message
  - OK writes `screenCurtain.enabled` only if the box was toggled. Cancel puts the curtain back as it was (`onDiscard`)
- OK asks before setting the logging level above info: a "Warning" message box, or "High risk logging level" for debug (unredacted), with the asterisk sound and focus on Yes. No keeps the old level and still saves the other settings
- `activatePrivacyAndSecuritySettings` ("Shows NVDA's privacy and security settings") can be bound in `NVDASettings.Gestures` and opens the dialog on this panel
- The README covers the panel, the screen curtain, the saved configuration and the new fields
- Unchanged: VoiceOver, which hears none of the screen curtain
- Extended tests: `TestSettingsPanel` (new helper `testPrivacyPanel`), `TestSettingsPanelTabOrder`, `TestSettingsPanelInert`, `TestSettingKeysGlobalGestures`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestE2ENVDASettingsPanels`, `TestE2EGlobalInfoCommands` and `TestE2ENVDAConfigurationRevert`
- Not simulated: NVDA+Control+Escape while the Privacy and Security panel's warning dialog is open (NVDA opens the script's own second dialog; here the panel's is read again)

### Removed
- `preset.Validate` no longer refuses `activatePrivacyAndSecuritySettings` ("its settings panel's settings aren't simulated")
- The screen curtain's session-only `warnOnLoad`, now `ScreenCurtainWarnOnLoad`

## [0.303.0] - 2026-12-15

### Added
- VoiceOver's hint for a switch (`role="switch"`), after "You are currently on a switch, inside of HTML content." as a pause on it and VO+Shift+N say it: "To select or deselect this switch, press Control-Option-Space." Chromium (`ax_platform_node_cocoa.mm`) gives VoiceOver a switch as `NSAccessibilityCheckBoxRole` with the subrole `AXSwitch` and the role description "switch", so it has the checkbox's instruction with its role word; Apple publishes no hint texts, only that VO-Space selects or clicks a control (low confidence on the wording)
- Unchanged: NVDA, which has no hints, the location sentence, help tags, the Hints settings and `VoiceOverControlSwitch`
- `TestVoiceOverInstructions` and `TestE2EVoiceOverHints` cover it; the README's hints paragraph lists it

## [0.302.0] - 2026-12-15

### Added
- NVDA's configuration profiles (`config.conf`'s profile stack): a new `preset.NVDASettings` field, `Profiles` (none by default), each a `preset.NVDAProfile` with a `Name`, its `Settings`, the settings it overrides (`Override`, by field name or inert setting key; `preset.NVDAProfileKeys`, `preset.IsNVDAProfileKey`) and its `Triggers` (`preset.NVDATriggerChrome`, "app:chrome", the current application; `preset.NVDATriggerSayAll`, "sayAll"). `preset.Validate` refuses an empty name ("You must choose a name for this profile."), a character a file name can't have, a name twice ignoring case ("That profile already exists. Please choose a different name."), an unknown or repeated key (the speech dictionaries, user symbols, gestures, math and NVDA's base-only sections, such as General's language, can't be in a profile), an unknown trigger or one two profiles share, nested profiles, and settings that wouldn't be valid over the normal configuration. Also `preset.ApplyNVDAProfile`, `preset.NVDAProfileDiff`, `preset.NVDAFilterFileName` (`api.filterFileName`) and `preset.SortNVDAProfileNames`
- The profile stack, as `ConfigManager` builds it: the normal configuration at the bottom, a manually activated profile on top, a triggered one under it (else on top); a setting is the topmost active profile's. A key that changes a setting (NVDA+2 to NVDA+7, NVDA+P, NVDA+U, …) or the settings dialog's OK writes into the profile on top (the synthesizer and its settings ring, unlike NVDA, stay the normal configuration's), only where the value differs (`AggregatedSection.__setitem__`), and the settings dialog's title names it ("NVDA Settings: Speech (Reading)"), except on the panels of base-only sections (General, Magnifier, Add-on Store, Remote Access, Math, Privacy and Security). `session.NVDASettings` are the effective settings; `session.SetNVDASettings` takes the profiles and enters Chrome's trigger
- The triggers: "app:chrome" is entered as the preset sets the settings and again as focus comes back to the page from NVDA's own windows, which suspend triggers while they have the focus (`shouldConfigProfileTriggersBeSuspended`); "sayAll" is entered as say all starts and exited as it stops: NVDA+Down arrow and Numpad plus, the table say all keys, say all in a field and on a recognition result, `AutoSayAllOnPageLoad`, and the review cursor's say all
- NVDA's Configuration Profiles dialog (`gui/configProfiles.py`'s `ProfilesDialog`), no longer "not simulated": NVDA+Control+P (`activateConfigProfilesDialog`) and the NVDA menu's Configuration profiles... open it, a singleton window of NVDA's own on the settings dialog's machinery (global commands work in it):
  - "Configuration Profiles": the profile list, "(normal configuration)" then the profiles sorted ignoring case, with their states ("Reading (editing, manual)", `getProfileDisplay`), the edited one selected; the arrows, Home and End choose, F2 renames, Delete deletes
  - Manual activate / Manual deactivate (the default button), &New, &Rename, &Delete, &Triggers..., the "Temporarily d&isable all triggers" check box and Close (Escape), which disables or enables the triggers as the check box says
  - `NewProfileDialog`, "New Profile": "Profile name:" and "Use this profile for:" (Manual activation, "Current application (chrome)", Say all, filling in the name), with its "Warning" (trigger already used), "Error" (empty or existing name) and "Manual Activation" boxes
  - "Rename Profile" ("A profile cannot have an empty name."), "Confirm Deletion" ("The profile {name} will be permanently deleted. This action cannot be undone.", OK and Cancel, Cancel the default) and `TriggersDialog`, "Profile Triggers" (the "Triggers" list, the "Profile" choice, Close)
  - The settings dialog's machinery has an unlabelled list box, OK/Cancel message boxes (Escape is Cancel) and a radio box that acts as its choice changes
- NVDA+Control+C saves the normal configuration and each profile's changes to its file (`save()`'s dirty profiles); NVDA+Control+R (factory defaults too) empties the stack and drops the profiles' unsaved changes (`config.conf.reset`), the profiles and their triggers staying
- `reportActiveConfigurationProfile` says "{profileName} configuration profile active" for the profile being edited, "normal configuration profile active" otherwise
- `toggleConfigProfileTriggers` ("Toggles disabling of all configuration profile triggers. Disabling remains in effect until NVDA is restarted") can be bound in `NVDASettings.Gestures`: "Configuration profile triggers disabled" takes the triggered profiles off, "Configuration profile triggers enabled" applies none by itself
- README (settings, NVDA's saved configuration, NVDA's configuration profiles, the NVDA menu, `Gestures`) and the agent's screen reader guide describe them
- Unchanged: VoiceOver, which doesn't read `NVDASettings`
- `TestConfigProfilesStack` and `TestProfilesDialog` cover it; `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestSettingKeysGlobalGestures`, `TestNVDAConfigurationKeys`, `TestSayAllSpeechMode`, `TestE2ENVDAMenu` and `TestE2ENVDACustomGlobalGesturesReports` check more

### Removed
- `preset.Validate`'s refusal of `toggleConfigProfileTriggers` ("configuration profiles aren't simulated")
- NVDA+Control+P's and the NVDA menu's Configuration profiles... "not simulated" results
- `reportActiveConfigurationProfile`'s fixed "normal configuration profile active"

## [0.301.0] - 2026-12-15

### Added
- The Speech panel's Synthesizer group and the synthesizer's own settings (`SpeechSettingsPanel`, `VoiceSettingsPanel.updateDriverSettings`), no longer left out: NVDA+Control+V opens on the Synthesizer group's read-only edit ("Synthesizer grouping edit read only multi line Windows One Core voices", `getSynth().description`; Enter in it opens the Select Synthesizer dialog, `_enterTriggersOnChangeSynth`), then its "Change..." button (Alt+H), then OneCore's settings on a Windows 11: "Voice:" (a combo box of its voices), "Rate:", "Pitch:" and "Volume:" (sliders, 0 to 100, step 1, page 10), "Rate boost" and "Natural pause after punctuation" (check boxes; the latter on, not in the ring, changing nothing said), before Automatic language switching. They are the synth settings ring's values: the panel shows what the ring left and a change applies at once (`DriverSettingChanger`), OK keeping it, Cancel loading it back from the configuration (`onDiscard`'s `loadSettings`, with what NVDA+Control+C saved or NVDA+Control+R loaded while the dialog was open); NVDA+Control+C and NVDA+Control+R save and revert them with the ring
- NVDA's Select Synthesizer dialog (`SynthesizerSelectionDialog`), no longer "not simulated": NVDA+Control+S (`activateSynthesizerDialog`; blocked while a modal message box waits) opens it on its own, the Speech panel's Change... and Enter in its edit modal over the settings dialog. Titled "Select Synthesizer", its focused "Synthesizer:" combo box lists `getSynthList`'s drivers on a stock install (eSpeak NG, Microsoft Speech API version 5 (32 bit), Microsoft Speech API version 5 (64 bit), Windows OneCore voices, No speech), on the one NVDA speaks with. OK switches NVDA's synthesizer at once (`setSynth`; the settings dialog's Cancel doesn't undo it), which NVDA+Control+C saves and NVDA+Control+R reverts (`speech.synth`; factory defaults OneCore); over the settings dialog the Speech panel then shows the new description and its voice panel is made anew (`refreshGui`), focus back on the control that opened it. It runs on the settings dialog's machinery: NVDA's global commands, report commands, input help and sleep work there
- The No speech synthesizer (`silence`): nothing NVDA speaks is recorded while it is chosen, its sounds and beeps still are, and VoiceOver is unchanged; the synth settings ring has no settings ("No settings", unheard), the Speech panel no driver settings, the voice dictionary is "silence.dic"; say all stalls, as No speech reaches no index. eSpeak NG and the two SAPI 5 drivers aren't simulated: choosing one, OK keeps OneCore and the result says so
- Unchanged: VoiceOver, which doesn't read `NVDASettings` or NVDA's synthesizer
- `TestSettingsPanel`, `TestSettingsPanelTabOrder`, `TestSettingsPanelInert`, `TestNVDAConfigurationKeys`, `TestSettingKeysGlobalGestures`, `TestE2ENVDASettingsPanels`, `TestE2ESynthSettingsRing`, `TestE2EGlobalInfoCommands` and the new `TestE2ENVDAConfigurationRevertSynth` cover it; the README's input help, synth ring, saved configuration, speech dictionaries, settings dialog and "Bound, but not simulated" paragraphs and `agent/SCREEN_READER.md` are updated

### Removed
- NVDA+Control+S's "NVDA command not simulated" result

## [0.300.0] - 2026-12-14

### Added
- NVDA's user symbol pronunciations (`characterProcessing`'s user symbols, `symbols-<locale>.dic`): a new `preset.NVDASettings` field, `UserSymbols` (empty by default), by NVDA's code for the locale (`"en"` for NVDA's own English), each entry a `preset.NVDAUserSymbol`: its symbol (a character, a longer text, or a complex symbol's identifier, "! sentence ending"), and any of its replacement, level (`none`, `some`, `most`, `all`, the new `preset.NVDASymbolChar`) and preserve (the new `preset.NVDASymbolPreserve`: `never`, `always`, `norep`), a field left `""` taking the built-in symbol's. `SpeechSymbolProcessor` puts them first among its sources, field by field, ahead of the locale's `symbols.dic` and `cldr.dic` and English's, in all of NVDA's speech (browse and focus mode, say all, review, typing echo, input help, spelled characters): `{Symbol: "#", Level: "none"}` reads "#1" "number 1" at every level. A symbol only the user has is new (a character's runs are counted, a longer one matched before the built-in characters), dropped without a replacement. A locale's entries apply to its processor alone (`nvdalocale.SymbolsLocale`); English's aren't a fallback for other locales. `preset.Validate` refuses an empty locale or symbol, a symbol twice, a tab or line break the file can't hold, and an unknown level or preserve
- NVDA's Punctuation/symbol pronunciation dialog (`SpeechSymbolsDialog`, `AddSymbolDialog`), no longer "not simulated": the NVDA menu's Preferences > Punctuation/symbol pronunciation... and the script `activateSpeechSymbolsDialog` (which `Gestures` now binds; "Shows the NVDA symbol pronunciation dialog"; blocked while a modal message box waits) open it on the symbols of the language NVDA speaks in, titled "Symbol Pronunciation (English)", on the settings dialog's controls and NVDA's window handling: its "Filter by:" edit, its "Symbols" list (columns Symbol, Replacement, Level, Preserve; every computed symbol, focus on the first), the "Change selected symbol" group's "Replacement", "Level" and "Send actual symbol to synthesizer", "Add" ("Add Symbol", "Symbol:", `Symbol "%s" is already present.` titled "Error") and "Remove" (and Delete) for a symbol the user added. OK writes the changed fields (`updateSymbol`, `deleteSymbol`) to `UserSymbols` at once; Cancel drops them. Opening it already open goes back to it
- `nvdalocale.WithUserSymbols`, `nvdalocale.Symbols`, `nvdalocale.SymbolsLocale` and `nvdalocale.UserSymbol`: a loaded locale's symbols with user symbols ahead of them, listed as the processor computed them (with `symbols.dic`'s display names); `nvdalocale.PreserveNever`, `PreserveAlways` and `PreserveNorep`
- NVDA+Control+C doesn't save the user symbols and NVDA+Control+R (factory defaults too) keeps them: they are NVDA's `symbols-<locale>.dic` files, which the dialog's OK writes, not `nvda.ini` (`core.resetConfiguration` only reloads `characterProcessing`)
- Unchanged: VoiceOver, whose punctuation (`Preset.VoiceOverPunctuation`) doesn't read `NVDASettings`
- `TestUserSymbolsPrecedence`, `TestUserSymbolsList`, `TestSymbolsDialog`, `TestE2ENVDASymbolsDialog` and nvdalocale's `TestUserSymbols` cover it; `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestSettingKeysGlobalGestures` and `TestE2ENVDAConfigurationRevert` take it; the README's symbol level, saved configuration, `Gestures` and NVDA menu paragraphs are updated

### Removed
- `preset.Validate`'s refusal of `activateSpeechSymbolsDialog`

## [0.299.0] - 2026-12-14

### Added
- NVDA's speech dictionary dialogs (`gui/speechDict.py`), no longer "not simulated": the NVDA menu's Preferences > Speech dictionaries > Default dictionary..., Voice dictionary... and Temporary dictionary..., and the scripts `activateDefaultDictionaryDialog`, `activateVoiceDictionaryDialog` and `activateTemporaryDictionaryDialog` (which `Gestures` now binds; "Shows the NVDA default dictionary dialog", …; blocked while a modal message box waits, "Action unavailable while a dialog requires a response") open the dictionary's dialog over its entries (`NVDASettings.DefaultDictionary`, `VoiceDictionaries[the ring's voice]`, `TemporaryDictionary`). They run on the settings dialog's controls, focus and message boxes, as NVDA's other windows: keys go to them, NVDA's global commands that don't look at the page, NVDA+N, NVDA+Q, the report commands, input help and sleep work there. Opening one already open goes back to it; one alongside another of NVDA's windows isn't simulated
  - `DictionaryDialog`: titled by the definition's displayName ("Default Dictionary", "Temporary dictionary", "Voice dictionary (oneCore-<voice>.dic)"); focus on its "&Dictionary entries" report list, an item read as NVDA reads a list view item (its columns Comment, Pattern, Replacement, case ("on"/"off") and Type, the empty ones left out, "; " between them, headed while table headers are reported for columns); the arrows, Home and End move the selection, Enter edits, Delete removes; the "&Add", "&Edit", "&Remove" and "Remove all" buttons ("Are you sure you want to remove all the entries in this dictionary?", No the default); OK applies the list, so the next utterance goes through it, Cancel drops it. While it is open NVDA's speech dictionary processing is off (`globalVars.speechDictionaryProcessing`): no dictionary applies, the builtin one included
  - `DictionaryEntryDialog`: "Add Dictionary Entry" / "Edit Dictionary Entry", with "&Pattern", "&Replacement" and "&Comment" edits, "Case &sensitive" and the "&Type" radio box (Anywhere, Whole word, Part of word, Start of word, End of word, Regular expression, Unix shell-style wildcards), focus on Pattern; OK's errors under "Dictionary Entry Error" ("A pattern is required.", `Regular Expression error in the pattern field: "{error}".`, `… in the replacement field: …`), focus going back to the field at fault; an added entry is the list's last, selected
  - The settings dialog's machinery has a report list and a radio box; Alt with a radio button's access key chooses it, and a lone button's presses it
  - `preset.NVDASpeechDictEntryError`: what the entry dialog's OK finds wrong, and in which field
- Unchanged: VoiceOver, which doesn't read `NVDASettings`; its pronunciations stay `Preset.VoiceOverPronunciations`
- `TestSpeechDictDialog` and `TestE2ENVDASpeechDictDialogs` cover it; `TestValidateNVDASettings` and `TestSettingKeysGlobalGestures` take the three scripts; the README's speech dictionaries, `Gestures` and NVDA menu paragraphs are updated

### Removed
- `preset.Validate`'s refusal of `activateDefaultDictionaryDialog`, `activateVoiceDictionaryDialog` and `activateTemporaryDictionaryDialog`

## [0.298.0] - 2026-12-14

### Added
- NVDA's user speech dictionaries (`speechDictHandler`): NVDA runs every utterance through the temporary dictionary, the voice's, then the default one (`speechDictHandler.processText`), before its builtin dictionary and the symbols, in all its speech: browse and focus mode, say all, review, typing echo, input help, its messages and spelled characters. Their entries are new `preset.NVDASettings` fields, empty by default: `TemporaryDictionary`, `VoiceDictionaries` (by voice, one of the new `preset.NVDAOneCoreVoices`; the synth settings ring's voice picks the one applied, as NVDA loads `oneCore-<voice>.dic` for it) and `DefaultDictionary`
  - an entry (`preset.NVDASpeechDictEntry`, `SpeechDictEntry`) has a pattern, a replacement, a comment, case sensitive (off by default, as NVDA's entry dialog) and one of NVDA's seven types (`EntryType`: anywhere, regular expression, whole word, part of word, start of word, end of word, Unix shell-style wildcards), matched as `SpeechDictEntry.__post_init__` builds it (`fnmatch.translate` for wildcards, its end anchor removed); a regular expression's replacement is `re.sub`'s template (`\1`, `\g<name>`), other replacements are literal. They run on `regexp2`, which reads Python's syntax for all but a few constructs Known differences from Python's `re`: `\Z`, a lazy pattern that could match empty or non-empty at the same spot, and `\w` taking combining marks (as the `regex` module's VERSION1 does for the word types, but not `re` for regular expressions and wildcards); numbered backreferences are renumbered to Python's
  - `preset.Validate` refuses what NVDA's entry dialog does (an empty pattern, "A pattern is required.", a regular expression that doesn't compile, a replacement with a bad group reference), an unknown type and an unknown voice
- The Speech panel's "Speech dictionaries" check list is a real setting, `NVDASettings.UseDefaultDictionary` and `UseVoiceDictionary` (`speech.speechDictionaries`, both on by default), no longer the inert `NVDASpeechDictionaries`: an unchecked dictionary isn't applied; the temporary one always is. NVDA+Control+C and NVDA+Control+R save and revert it; the entries, NVDA's `.dic` files rather than `nvda.ini`, are neither saved nor reverted, and factory defaults keep them (`core.resetConfiguration` doesn't reload them)
- Unchanged: NVDA's dictionary dialogs, still not simulated: `Gestures` still refuses `activateDefaultDictionaryDialog`, `activateVoiceDictionaryDialog` and `activateTemporaryDictionaryDialog`, saying the preset's fields hold the entries. VoiceOver, whose pronunciations stay `Preset.VoiceOverPronunciations`
- `TestNVDASpeechDicts`, `TestSpeakSymbolsBuiltinDict`, `TestSpeakSymbols`, `TestSettingsPanel`, `TestSettingsPanelInert`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestE2ESymbolLevel`, `TestE2ENVDASettingsPanels` and `TestE2ENVDAConfigurationRevert` cover it; the README's speech dictionaries, symbol level, saved configuration, Speech panel and `Gestures` paragraphs are updated

### Removed
- `preset.NVDASpeechDictionaries`, the inert setting the check list was: use `NVDASettings.UseDefaultDictionary` and `UseVoiceDictionary`

## [0.297.0] - 2026-12-14

### Added
- NVDA's Advanced settings panel has three more of `AdvancedPanelControls`' controls (`gui/settingsDialogs.py`), in its order, with its labels, after the Annotations group: each disabled until the warning box is checked, reset by Restore defaults and saved by `onSave`'s rule (`advancedSaves`), backed by a new `preset.NVDASettings` field with `config/configSpec.py`'s default, validated, and saved and reverted with NVDA+Control+C / NVDA+Control+R:
  - the Speech group's "Attempt to cancel speech for expired focus events:" (Default (Yes), Yes, No; `CancelExpiredFocusSpeech`, `featureFlag.cancelExpiredFocusSpeech`, 0). With No, `speech.manager._shouldCancelExpiredFocusEvents()` is false and NVDA attaches no `FocusLossCancellableSpeechCommand`: the focus speech of elements focus passed through in one batch (the page moving focus twice, NVDA's own focus, focus lost to the document) is no longer marked cut off. Keys, Shift, menus and `event_selection` cut off as before
  - the Virtual Buffers group's "Load Chromium virtual buffer when document busy." (a FeatureFlagCombo: Default (Enabled), Disabled, Enabled; `LoadChromiumVBufOnBusyState`, `virtualBuffers.loadChromiumVBufOnBusyState`). Disabled, `chromium.Document._get_treeInterceptorClass` adds BUSY to the states that keep a document from `ChromeVBuf`: a top document busy to NVDA as its first focus comes (`session/pageload.go`) gets no browse mode document, NVDA staying in focus mode, silently, and saying "<title> document busy". Chromium exposes `STATE_SYSTEM_BUSY` on a document only while it has no children (`ax_platform_node_win.cc`, crbug 1292018), and Blink's root web area is busy only while it loads (`aria-busy` on `<html>` or `<body>` doesn't reach it, checked through CDP), so a loaded page, or one with content, still gets browse mode
  - last, the "Regular expression for text paragraph navigation" edit box (`TextParagraphRegex`, `virtualBuffers.textParagraphRegex`; "" or `preset.NVDADefaultTextParagraphRegex`, `configDefaults.DEFAULT_TEXT_PARAGRAPH_REGEX`, its lookahead's no-break space included), which P and Shift+P now use instead of a hard-coded pattern. The panel has a new kind of control for it, an editable single-line edit: Tab selects its text ("selected …"), typing replaces it, Backspace deletes, Up and Down arrow read it. As `AdvancedPanel.isValid` does, OK with a pattern that doesn't compile shows "Invalid configuration", "Failed to compile text paragraph regular expression: …" for that option, and keeps the dialog open; `preset.Validate` refuses it too. The pattern runs on `regexp2`, so the error after the colon is its wording, not Python's
- Trim leading silence in speech audio (Speech group), Caret movement timeout (in ms) (Editable Text group, 0 to 2000) and Report transparent color values (Document Formatting group) as `preset.NVDAInertSettings` (`NVDATrimLeadingSilence`, `NVDACaretMoveTimeout`, `NVDAReportTransparentColor`): they hold a value but change nothing in Chrome (`colors.RGB.fromString` drops the alpha of CSS `rgba()`)
- The edit box reads blank text as "blank" and Backspace over its selected text spells the last character, as NVDA does; Python named groups `(?P<n>…)` compile as .NET's (`\N{NAME}` is still refused, `\x{00A0}` still read)
- Unchanged: VoiceOver, which doesn't read `NVDASettings`
- `TestSettingsPanel`, `TestSettingsPanelTabOrder`, `TestSettingsPanelInert`, `TestCancelsSpeechSettings`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestE2ENVDASettingsPanels`, `TestE2ESpeechCutOff`, `TestE2ERareQuickNav`, `TestE2EBusyState`, `TestE2EPageLoad` and `TestE2ENVDAConfigurationRevert` cover it; the README's settings, cut-off speech, P and page load paragraphs are updated

## [0.296.0] - 2026-12-14

### Added
- VoiceOver's "Toggle announcements for web region" (Apple, https://support.apple.com/guide/voiceover/by-web-announcements-vo34654/mac and https://support.apple.com/guide/voiceover/vo15627/mac: "Turn off Enable Web Announcements to silence announcements from a single area of a webpage or from the entire page"). Apple binds no key to it (https://support.apple.com/guide/voiceover/vo27972/mac), so it is in the Commands menu's Web category (VO+H+H), listed by its description alone, and Return runs it:
  - with the VoiceOver cursor on or in a live region (`aria-live` polite or assertive, or role alert, status, log, marquee or timer) it silences that region for VoiceOver; anywhere else ("leave the VoiceOver cursor on the web area") the whole page, `ariaNotify` included ("Some web announcements are not associated with live regions"). Run again, it turns it back on ("Select the command again to re-enable it")
  - a silenced region (and any region inside it) is as with "Enable Web Announcements" off, for it alone: VoiceOver says nothing for it, cuts nothing off and VO+N doesn't list it; busy regions are still tracked
  - "VoiceOver remembers your choice for that website": for the session, by origin; the page by origin alone, a region by its `id`, else its path of tags, so a reload or another page of the site keeps it
  - Apple prints no words for it: VoiceOver says "Announcements off for region" / "on" (or "for page"), low confidence, in `voWords`; the action's result says what was toggled
  - a silenced status under the VoiceOver cursor or a silenced watched hot spot counts as not live, so the cursor speaks it, as with the global switch off; Chrome's find bar count keeps to the global switch alone
  - with the cursor on a region's text that the page replaced since, the command still finds the region; if the item is gone and no region is known it does nothing rather than silencing the page
  - the page script computes region keys once per parent per batch (no quadratic cost for many id-less siblings)
- The Web Rotor's "Live Regions" list (`preset.VoiceOverRotorLiveRegions`, chosen with `Preset.VoiceOverWebRotor`): the page's live regions, each by its name, else its text, and its role word; Return jumps to one. Apple: "Live Regions are one specific type of web announcement that you can access through the rotor in VoiceOver Utility". Whether it is in the default list isn't documented, so the default is unchanged (low confidence)
- The agent's guide tells it about the command and that its result says what was silenced
- Unchanged: NVDA, which speaks every live region and `ariaNotify` call as before
- `TestVoiceOverLiveSpoken`, `TestWebOrigin`, `TestVoiceOverKeys`, `TestVoRotorEnabled` and the new `TestE2EVoiceOverWebRegionAnnouncements` and `TestE2EVoiceOverWebRegionCursorTextReplaced` cover it

### Changed
- "Enable Web Announcements" is on by default as Apple states ("Web Announcements are turned on by default"); the docs (`session/voweb.go`, `preset.Preset`, README) said Apple gave no default

## [0.295.1] - 2026-12-14

### Fixed
- VoiceOver's single-key Quick Nav (VO+Q): `m` goes to the next item of the same type as the VoiceOver cursor's, Shift+M to the previous one, matched as the find command VO+Command+S ("the same kind") matches it, and its not-found message says "item of the same type". It ran the find command's heading of the same level. Medium confidence: the community table (blindcarefoundation.org) and the California Department of Education's Quick Nav page (https://srt.csb-cde.ca.gov/voiceover/mac/mac-12.0-quicknav.html) both give M as "Item of the Same Type"; Apple prints only B and 1 as examples
- Keyboard help and the Commands menu's Quick Nav category say "Find the next item of the same type, M" (and Shift-M, the previous)
- Unchanged: VO+Command+M, Apple's "heading of the same level", and NVDA, which Quick Nav keys never reach
- `TestVoiceOverQuickNavCommands` and `TestE2EVoiceOverSingleKeyQuickNav` (M from a link to the next link, past a heading) cover it; the README's Quick Nav paragraph is updated

## [0.295.0] - 2026-12-14

### Added
- NVDA 2027.2's four line part scripts, which NVDA binds no key to, can be bound with `NVDASettings.Gestures` (`globalCommands.py`'s `_readLineHelper` and `_reviewLineHelper` with `_LinePart.START` and `END`; all `speakOnDemand`, so they speak in on-demand speech mode too):
  - `readLineStartToCaret` and `readCaretToLineEnd` (`SCRCAT_SYSTEMCARET`): the line at the caret from its start up to the caret (the character at the caret left out, `info.end = caret.end`) or from the caret to its end (that character included, `info.start = caret.start`). In browse mode the browse mode cursor's line cut at its offset, with its fields and containers, as NVDA+Up arrow reads it; in a text field its line as laid out cut at its caret (its selection's active end, Chromium's caret offset); in a rich text editor its line with its fields. With no text caret Chromium gives caret offset 0 (`get_caretOffset`'s `S_FALSE`), so before it is "blank" and after it the focus's first line
  - `review_readFromLineStart` and `review_readToLineEnd` (`SCRCAT_TEXTREVIEW`): the same from the review cursor, which stays, on the page and in Chrome's window
  - spoken as `speakTextInfo` with unit LINE and reason CARET: "blank" for an empty part, its leading white space as its indentation (an inference from unit LINE); pressed twice spelled in its language, three times with character descriptions; the cursor doesn't move
  - input help says NVDA's descriptions word for word ("Reads text from the beginning of the line up to the caret position. Pressing this key twice spells this text. Pressing three times spells this text using character descriptions.", and the other three)
  - a cut inside a link or button reads the cut part of its text with the field still announced (e.g. "Visit, same page, link, ex"); in a rich editor a caret inside a link counts the link's text before it
- Unchanged: VoiceOver, and NVDA+Up arrow and Numpad 8
- `TestValidateNVDASettings`, `TestSettingKeysGlobalGestures`, `TestInputHelp`, `TestE2ENVDALinePartGestures`, `TestE2ENVDALinePartInLink`, `TestE2ENVDALinePartRichLink` and `TestE2ENVDALinePartRichLinkNodes` cover it

## [0.294.0] - 2026-12-14

### Changed
- VoiceOver's per-control Custom verbosity (Verbosity > Speech > "Additional options", the preset's `VoiceOverControlVerbosity`) takes the parts of VoiceOver's own list, as AppleVis's verbosity guide for macOS Sequoia 15.3 (https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover) gives them, reordered with Command-Up and Down Arrow: name, status, content and type (`preset.VoiceOverSpeechParts`; medium confidence: one user guide, Apple only says Custom lets you "customize or reorder the information"). It took invented names: name, value, status, role, position, description
  - type (`preset.VoiceOverPartType`) is the role word ("checkbox"). With Type off a checkbox with status, name says "checked", "Agree", with no "checkbox", as AppleVis's "Allow VoiceOver to be controlled with AppleScript, checked"
  - status is the state words (checked/unchecked, selected, expanded/collapsed, required, invalid data, dimmed, visited) and now "clickable", which went with the role (AppleVis: "dimmed, visited, clickable, etc."; low confidence beyond those three). Type off keeps "clickable"
  - content (`preset.VoiceOverPartContent`) is the value, or an empty field's placeholder, of a link, text field or text area alone ("This option only applies for links, text areas, and text fields"). Another control's value (a `<select>`'s, a slider's) stays where VoiceOver's default speech puts it, before or after the name, and content is ignored for it; before, any control's value moved with the order
  - the position in a set ("1 of 2"), the description and key shortcuts aren't parts of VoiceOver's list: they are always said, after the ordered parts, in VoiceOver's default order. Before, an order could move or drop them
  - "role" and "value" are kept as aliases of type and content (`preset.VoiceOverPartRole` and `preset.VoiceOverPartValue`, deprecated; `preset.CanonicalVoiceOverPart` and `preset.CanonicalVoiceOverOrder`), so older presets still validate and speak as their new names. "position" and "description" fail `preset.Validate`, saying they aren't parts of VoiceOver's list and are always said; `preset.VoiceOverPartPosition` and `preset.VoiceOverPartDescription` are removed
  - validation's rule is "Order must include name or type", an alias counting as its part (also for a part listed twice), and its messages list name, status, content, type
- The Verbosity rotor's result and the agent's prompt name the order by the new part names (an alias as its part: "checkbox (status, name, type)"), and say position, description and key shortcuts follow. The rotor and Item Chooser list name and type in the order, as before
- Unchanged: Medium and Low are kept but speak as at High (AppleVis only says "Most output is spoken" / "Little to no unnecessary output is spoken"), and NVDA, which doesn't read these settings; the merged feed still pairs the items both say (a new `TestMergeFeeds` case without a type)
- `TestAnnounceCustomOrder`, `TestValidateCustom`, `TestMergeFeeds`, `TestVoiceOverTextVerbosityInPrompt` and `TestE2EVoiceOverVerbosityRotor` cover it. The README (preset fields, Verbosity rotor paragraph) and the agent guide are updated

## [0.293.3] - 2026-12-14

### Fixed
- VoiceOver's "When deleting text" at Speak says "delete" before the deleted text ("delete", "c" for Backspace over "c"), as AppleVis's verbosity guide for macOS Sequoia 15.3 gives it ("'Delete' followed by the character name, so deleting 'f' produces 'Delete f'"; medium confidence: one user guide, Apple prints no words). It said the deleted text alone, as Change Pitch does. The word is in `voWords`, VoiceOver's own, so the punctuation, number and phonetic settings leave it alone; the deleted text goes through them as before ("delete", "cap B"; "delete", "c charlie"). It applies wherever deletion is echoed: page fields, the VO+F Find field and a `prompt()` field. The agent's prompt names it when a preset sets Deleting to Speak
- Unchanged: Change Pitch (the default) says the deleted text alone (a pitch can't be written down), Play Tone, Do Nothing, password fields (silent on deletion), and NVDA
- `VoiceOverRepeatedSpacesCount`'s comment and the README note AppleVis's observation for Speak Count ("Two Space", which "should say Two Spaces"); low confidence, so "4 spaces" keeps its plural
- `TestVoiceOverEcho`, `TestVoiceOverTextVerbosityInPrompt` and `TestE2EVoiceOverVerbosityRotor` cover it

## [0.293.2] - 2026-12-14

### Fixed
- VoiceOver's "When number of rows change under VoiceOver cursor" at Speak Update says how the row count of the table under the cursor changed, "2 rows added" or "3 rows removed", from the table's previous count, as AppleVis's verbosity guide for macOS Sequoia 15.3 gives it ("5 rows added", "2 rows removed"; medium confidence; Chromium's row count changed notification carries no text). It said the new total, "5 rows". One row is "1 row added" / "1 row removed", a guess (low confidence). The words are in `voWords`, VoiceOver's own, so the punctuation and number settings leave them alone
- Unchanged: Play Tone ("(sound: rows tone)"), Do Nothing, and NVDA
- `TestVoCursorRowsAndStatusSpeech` and `TestE2EVoiceOverCursorChanges` cover it ("2 rows added" there: the count VoiceOver last heard of is kept, and a row inserted without a row count change is not in it)

## [0.293.1] - 2026-12-14

### Fixed
- NVDA's browse mode has an unnamed `<form>` as a container, as Chromium gives every kForm node the IA2 attribute `xml-roles:form` (the comment in `ax_platform_node_win.cc`'s `IA2Role`: "every kForm node carries the "form" xml-roles attribute"; Blink's `GetRoleStringForSerialization` for a landmark, `ui::IsLandmark` including kForm) while an unnamed one's role is `IA2_ROLE_SECTION`, and gecko_ia2's `_normalizeControlField` keeps "form" as its landmark attribute (it is `xmlRoles[0]`). It was layout. Read from the code, not heard: medium-high confidence
  - by line and in say all: "section" entering it and "out of section" leaving it (by character or word too), as `getControlFieldSpeech` speaks the role of a container that isn't Role.LANDMARK
  - D stops on it ("section"; gecko_ia2's landmark search matches the word "form" in xml-roles, no name needed), and the Elements List's Landmarks lists it as "form" (`_getLabelForProperties`)
  - NVDA+F1 shows `xml-roles:form` for every form
  - with `ReportLandmarks` off it is layout again (D and the Elements List still find it, as gecko_ia2's search doesn't read the setting)
  - `<` goes to the form from inside it and `,` leaves it ("out of section"), as `getEnclosingContainerRange` takes any field with a landmark attribute, also with `ReportLandmarks` off
  - focus entering it says "form landmark" before the field ("form landmark", "Email", "edit"; `_get_landmark` gives roleText "form landmark", so it is a presentable focus ancestor), also in focus mode; with `ReportLandmarks` off it says nothing
- Unchanged: a named form ("Prefs", "form"), an unnamed `role="region"` (kSectionWithoutName, no xml-roles), and VoiceOver (its buffer keeps an unnamed form as layout; its "form" in focus speech and hints)
- `TestNVDABrowseEnter`, `TestNVDABrowseDetail`, `TestNVDAElementsListLabel`, `TestDevInfoLines`, `TestAnnounceNVDAUnnamedFormFocus`, `TestE2EBrowseUnnamedForm` and `TestE2EBrowseUnnamedFormContainerKeys` cover it; `testdata/select.golden` has "form landmark" for its unnamed form

## [0.293.0] - 2026-12-14

### Added
- NVDA has roles for the ARIA DPUB `doc-*` roles and for captions, as Chromium gives them on Windows (`MSAARole`, `ComputeIA2Role` in `ax_platform_node_win.cc`) and `IAccessibleHandler` maps them; they were silent on focus and layout in browse mode:
  - `doc-noteref`, `doc-backlink`, `doc-biblioref`, `doc-glossref`: links (ROLE_SYSTEM_LINK; linked only with an href): "1", "link" on focus, states first in browse mode, found by K, V, U and block-of-links, listed under the Elements List's Links
  - `doc-biblioentry`, `doc-endnote`: list items (ROLE_SYSTEM_LISTITEM), found by I
  - `doc-footnote`: "foot note" (IA2_ROLE_FOOTNOTE), a marker in browse mode, not found by I
  - `doc-pagebreak`: separator (S); `doc-cover`: graphic (G); `doc-subtitle`: heading (IA2_ROLE_HEADING, H; Chromium gives it no level)
  - `doc-tip`, `doc-notice`: "note"; `doc-pagefooter`, `doc-pageheader`: "footer", "header" (layout in browse mode)
  - `doc-acknowledgments`, `doc-afterword`, `doc-appendix`, `doc-bibliography`, `doc-chapter`, `doc-conclusion`, `doc-credits`, `doc-endnotes`, `doc-epilogue`, `doc-errata`, `doc-foreword`, `doc-glossary`, `doc-index`, `doc-introduction`, `doc-pagelist`, `doc-part`, `doc-preface`, `doc-prologue`, `doc-toc`: IA2_ROLE_LANDMARK with no landmark attribute, said "landmark" alone: on focus, entering it (with `ReportLandmarks`), in browse mode a container (no exit by line, "out of landmark" by word or character; layout with `ReportLandmarks` off), found by D ("One", "landmark"), its name alone in the Elements List's Landmarks
  - `doc-abstract`, `doc-colophon`, `doc-credit`, `doc-dedication`, `doc-epigraph`, `doc-example`, `doc-pullquote`, `doc-qna`: IA2_ROLE_SECTION, still silent
  - `<figcaption>` and a table's `<caption>`: "caption" (IA2_ROLE_CAPTION), a container in browse mode with `ReportFigures` ("caption", "out of caption"), layout without it
- NVDA's quick navigation (H, 1–9, K, V, U, I, G, S, D) matches by NVDA's role for the element, not its ARIA role (`preset.NVDABrowseRole`), as gecko_ia2 searches the role Chromium gives the buffer
- NVDA+F1 reports Chromium's roles for the DPUB roles (ROLE_SYSTEM_LINK, IA2_ROLE_LANDMARK, IA2_ROLE_FOOTNOTE, …), a DPUB link's URL as its accValue and link-target (and LINKED only with an href), and CAPTION for a `<figcaption>`
- VoiceOver is unchanged: its `doc-*` words, its figure handling and its buffer's reading of these elements (`preset.VoiceOverBufferCategory`)
- `TestAnnounceNVDARoles`, `TestAnnounceNVDAContext`, `TestNVDABrowseEnter`, `TestNVDAElementsListLabel`, `TestDevInfoLines` and `TestE2ENVDAChromiumRoles` cover them; `TestE2ERareQuickNav` expects "caption" in its figure

## [0.292.0] - 2026-12-14

### Added
- VoiceOver's Commands menu (VO+H+H) has a Quick Nav category, after General, while Quick Nav is on, as Apple's Use Quick Nav (vo27943) says: "When Quick Nav is on, the Quick Nav arrow-key and single-key commands are included in the Commands menu". With arrow-key Quick Nav on it lists the arrows in Apple's words where it gives them ("Move around the screen, Right Arrow", "Perform the default action on the item in the VoiceOver cursor, Down Arrow-Up Arrow", "Start interacting with an item, Right Arrow-Down Arrow", "Stop interacting with an item, Left Arrow-Down Arrow", "Go to the previous category, Left Arrow-Up Arrow", "Go to the next category, Right Arrow-Up Arrow", "Navigate items in the current category, Down Arrow"), Shift+Left / Right over groups and Left+Right the toggle; with single-key Quick Nav on, each letter and heading level 1–6, next and previous, worded as the find commands ("Find the next heading, H", "Find the previous button, Shift-B", "Find the next heading level 1, 1"). Return runs an entry as its key does (a letter from a text field too); typing filters as before. Off, the category is absent. Apple prints neither the category's name nor the items' words: low confidence (`voQuickNavArrowCommands`, `voSingleKeyCommands`)
- Keyboard help (VO+K) describes the Quick Nav keys the same way while Quick Nav is on ("H", "Find the next heading"; "Down Arrow-Up Arrow", "Perform the default action on the item in the VoiceOver cursor"); off, it still says only their names. NVDA is unchanged
- `TestVoiceOverQuickNavCommands`; `TestE2EVoiceOverHelpMenus` covers the category, Return and keyboard help

## [0.291.0] - 2026-12-14

### Added
- VoiceOver's open Find field takes VO+ArrowUp / VO+ArrowDown as it takes plain ArrowUp / ArrowDown: they step through its past searches, each said by its text alone and put in the field, "(sound: boundary)" past either end, the field left open (Return finds it, Command+Backspace deletes it), and the VoiceOver cursor no longer moves. Apple's navigation commands (cpvokys04) bind "While finding text, cycle through search item history" to VO-Up Arrow or Down Arrow; the wording stays low confidence. Other VO keys keep their commands while the field is open; NVDA and its own Find history are unchanged

## [0.290.0] - 2026-12-14

### Added
- VoiceOver says "clickable" for an element Chromium gives the Press action only because it is clickable (`AXNodeData::IsClickable()`: a click, mousedown or mouseup listener of its own, a `<div tabindex="0" onclick>`), after its text and role, before its position and description ("Open settings", "clickable"): as focus lands on it or on it as an active descendant, as the VoiceOver cursor does, with VO+Fn+F3 and VO+A. Never for a link, button, form control or a disabled element, nor a descendant of a clickable element (Blink's `kClickAncestor`); a `<label>`, a slider and a non-text-field element in editable content count, as Chromium gives them Press. NVDA is unchanged (its "clickable" stays browse mode's, `ReportClickable`; in the merged feed the word is VoiceOver's alone); the rotor, the Item Chooser and "out of …" leave it out. Chromium's `internalAccessibilityActionNames` adds Press for `HasImplicitAction` (`ax_platform_node_cocoa.mm`); James Craig (Apple) calls the word intentional (Mozilla bug 1679991); AppleVis and axs-chrome-discuss users hear it with Chrome. Apple prints neither the word nor its place: low confidence on the place (`preset.VoiceOverClickableWord`)
- VO+Command+Space's Actions menu lists Press for such an element, which clicks it as VO+Space does
- `preset.FocusedElement.VoiceOverClickable` and `preset.ActiveDescendant.VoiceOverClickable` (not in the JSON), which the session sets from the element's own listeners (`DOMDebugger.getEventListeners`, `voClickable`) with Blink's rule (`AXNodeObject::IsClickable`, `AXObject::Action`)

## [0.289.0] - 2026-12-14

### Changed
- NVDA's word unit is NVDA's own (`session/wordseg.go`): `OffsetsTextInfo._getWordOffsets` with the default Word Segmentation Standard (Automatic), i.e. ICU's `calculateWordOffsets`: UAX #29 word boundaries (`github.com/rivo/uniseg`), the spaces after a word kept with it, NUL and U+00A0 taken as spaces; in browse mode clipped to the field the cursor is in (`VirtualBufferTextInfo._getWordOffsets`, the line without screen layout). Words were runs between spaces. Punctuation is now a word of its own: on "Hello, world." Control+ArrowRight from the line's start says "comma", "world", "dot" (was "world."); "e-mail" is "e", "dash", "mail"; "don't" and "example.com" stay one word. ICU's dictionary segmentation (Thai, Lao, Khmer, Burmese, ideographs) and NVDA's Chinese segmenter (cppjieba) are left out: there UAX #29 breaks between characters
- A word whose text (stripped) is one character is spelled, as `getTextInfoSpeech` does (`_getTextInfoSpeech_considerSpelling`): "comma", not ",", in its language, without the character unit's delayed description
- Browse mode's Control+ArrowRight / ArrowLeft, the review cursor's Numpad4 / 5 / 6 (document and object review, and screen review of a window's text, a JavaScript dialog's "Delete?" now "Delete", "question") and Shift+Control+ArrowRight / ArrowLeft use it: forward to the end of the word, back to the start of the word before (`OffsetsTextInfo.move`), a line's end going on to the next line's start
- In a focused field, Control+ArrowRight / ArrowLeft read the word Chromium gives NVDA at the caret (`IA2_TEXT_BOUNDARY_WORD`, `kWordStart`; Blink's `AXObject::GetWordBoundariesForText`): from one word start to the next, a line break alone; a word starts at each ICU word segment with a letter, number or underscore and at each run of punctuation, spaces stay with the word before: "Hello, world." is "Hello", ", ", "world", "." and "e-mail" is "e", "-", "mail" (was "e-mail"); a one-character word is spelled ("comma"). Control+Backspace reads the word before the caret the same way. Chrome's ICU breaks "example.com" at the dot, UAX #29 doesn't
- VoiceOver's word movement (`vonav.go`, `votext.go`, `voiceover_editing.go`, `vocontrol.go`) and a JavaScript dialog's field's word keys are unchanged
- `TestNVDAWordOffsets`, `TestWordSpelledAt`, `TestChromeWordAt`, `TestE2EBrowseWordSegmentation`; `TestSelectionWords` and `TestCaretUnits` cover the new boundaries, `TestE2EDetailMoves` ("first", then "dot") and `TestE2EJavaScriptDialogs` expect NVDA's words

## [0.288.0] - 2026-12-14

### Added
- VoiceOver's focus speech says an entered list's count of list items after "list" ("list", "3 items"; "1 item" for one), as the VoiceOver cursor already says a list group; "list" alone when the count isn't known. TetraLogical's VoiceOver on macOS results record `<ul>` / `<ol>` as "list, X items", though not specifically as focus enters them: medium-low confidence
- `preset.ContextItem.ListItems` (not in the JSON): a list's count of list items, which the session fills (`listSizes`) with the list items the VoiceOver cursor counts (`voListItemCount`); the count is kept per list until the page changes inside it, or a list item is shown or hidden (including `visibility:hidden`) (`listChanged`), so Tab within a large list does not read its subtree again

### Changed
- NVDA's focus speech is unchanged (no list item counts). `TestAnnounceContextDiff` and `TestE2EVoiceOverNavigationFocusableGroups` expect the count

## [0.287.0] - 2026-12-14

### Added
- NVDA's "Count repeated symbols from" setting (`speech.symbolRepeatAnnounceThreshold`, configSpec `integer(default=4, min=0, max=100)`): `preset.NVDASettings.SymbolRepeatAnnounceThreshold` (0 is NVDA's default, 4; 1 to 100; `preset.NVDASymbolRepeatAnnounceOff`, -1, is NVDA's 0, off) and `preset.NVDASymbolRepeatAnnounceThresholdOf`. `preset.Validate` takes configSpec's range; NVDA+Control+C saves it and NVDA+Control+R goes back to it with the rest of the settings; the agent is told when a preset changes it
- The Speech panel's spin box "Count repeated symbols from (0 = off)" (0 to 100), after "E&xtra dictionaries for character and symbol processing:" and before "&Delayed descriptions for characters on cursor movement" (`_appendRepeatedSymbolsThreshold`); OK at 1 is refused with "Count repeated symbols from must be 0 (off), or 2 or more." (option "Count repeated symbols from (0 = off)"), before the speech modes are checked (`VoiceSettingsPanel.isValid`)

### Fixed
- NVDA's symbol processing (`session/symbollevel.go` `processSymbols`, `nvdalocale.ProcessSymbols` / `compileSymbols`) matches any run of two or more of one character symbol, CLDR's included, after the complex symbols and before the multi-character and single ones, as `SpeechSymbolProcessor` does: a run at or above the threshold is a count ("4 star"); a shorter one, or any with the threshold off, is each character processed on its own, without its context (`_regexpRepl`). At the default level `some`, "Loading..." is "Loading dot dot dot" (was "Loading...", the `...` symbol), and the General panel's "Change..." button "Change dot dot dot"; with the threshold 0 "****" is "star star star star", with 2 "!!" is "2 bang" at `all`. "Hello...." is still "multiple dots"
- VoiceOver's punctuation is unchanged; an item both readers say whose NVDA text now changes is split as before, VoiceOver's text kept
- `TestProcessSymbols` (session and nvdalocale), `TestSpeakSymbols`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestSettingsPanel`, `TestSettingsPanelTabOrder`, `TestSettingsPanelInert` and `TestNVDAReadingSettingsInPrompt` cover it

## [0.286.0] - 2026-12-14

### Added
- VoiceOver Utility's Speech > Pronunciation substitutions, simulated in `session/vopronunciation.go`: `preset.Preset.VoiceOverPronunciations` (`session.SetVoiceOverPronunciations`), each a `preset.VoiceOverPronunciation` with a `Text` ("Words, acronyms, or symbols for which you have specified a pronunciation"), its `Substitution` ("Pronunciations you specified") and `IgnoreCase` ("Ignore capitalization"); the Application is always Google Chrome / All Apps, so it has none. In the page's text VoiceOver reads (the VoiceOver cursor's items' name and text, VO+A, VO+L / VO+P / VO+S, VO+W's word, focus speech's name and value, live regions, a field's echoed words and text), each whole-word match of a `Text` (case-sensitive unless `IgnoreCase`; a symbol wherever it is, set off by spaces next to a word) is said as its `Substitution`, before the punctuation level (`voiceOverSpeech`). Whole-word matching is medium confidence (Apple doesn't say). VoiceOver's own wording (role words, states, hints, counts, the VO+F7 date) and a single character named alone (VO+C, VO+W's spelling, a typed character's echo) keep theirs. Apple lists none of its default entries ("certain emoticons, numbers, and abbreviations"), so none is shipped
- `preset.Validate` refuses an empty `Text`, a duplicate `Text` (ignoring case when either entry does) and an empty `Substitution`
- `preset.Announcement.VoiceOverText` (not in the JSON): marks the page's text in VoiceOver's items, where Detect Languages marks it (`voPageMark`), and in a field's echo
- The agent's prompt names the substitutions when a preset sets them
- `TestE2EVoiceOverPronunciation`, `TestVoiceOverPronounce`, `TestSpeakVoiceOverPronunciations`, `TestVoiceOverPageTextMarks`, `TestValidateVoiceOverPronunciations`, `TestVoiceOverPronunciationInPrompt`

### Changed
- NVDA's speech, symbols and dictionaries are unchanged; without substitutions VoiceOver's speech is as before. `TestVoiceOverLanguageMarks` expects `voInLang`'s page text marks

## [0.285.0] - 2026-12-14

### Added
- VoiceOver Utility's Speech > Voices > "Detect Languages" ("When VoiceOver recognizes the language of the text that it's reading, it automatically switches to a voice for that language"), simulated in `session/volanguage.go`. Chromium gives VoiceOver each element's language as `AXLanguage` (`browser_accessibility_cocoa.mm`, from Blink's `AXObject::Language`); the text's language is found as for NVDA except that only `lang` counts, not `xml:lang` (its nearest `lang`, else its document's), compared by its root with VoiceOver's own (`Preset.Language`'s, English); text with no `lang` gets no marker, an assumption (low confidence). Where VoiceOver reads the page's text (the VoiceOver cursor's items, VO+A, VO+L / VO+P / VO+S / VO+W, focus speech's name and value, live regions), its feed has, before text in another language, "(voice: French)", and "(voice: English)" as it switches back for its own wording or English text. Apple prints no words for the switch: the marker is low confidence, its wording in `voWords`. It isn't speech: VO+Z doesn't repeat it, VO+Shift+C doesn't copy it, the punctuation level leaves it, it is never cut off, a muted VoiceOver has none; "Mute sound effects" keeps it
- `preset.Preset.VoiceOverDetectLanguagesOff` (`session.SetVoiceOverDetectLanguages`): turns it off, no markers. On by default (Apple states none; low-medium confidence); the agent is told when a preset turns it off
- `preset.Announcement.VoiceOverLang`, the language of VoiceOver's text; live region batches carry `lang` and their document's language facts
- `TestE2EVoiceOverDetectLanguages`, `TestVoiceOverDetectLanguagesMarkers`, `TestVoiceOverDetectLanguagesNotSpeech`, `TestVoiceOverLanguageMarks`, `TestVoiceOverDetectLanguagesInPrompt`

### Changed
- NVDA's language switching, symbols and "(not supported)" reports are unchanged; `TestNVDALiveSpoken` and `TestVoiceOverLiveSpoken` name `liveSpoken`'s fields

## [0.284.0] - 2026-12-14

### Added
- `preset.BrowseField.BufferDetails`: a field's aria-details kinds as NVDA's page buffer records them, which browse mode speaks; `AXState.Details` now holds Chrome's `details-roles` entries (`*`, comment, definition, doc-endnote, doc-footnote, popover), sorted and each once
- `TestVbufDetails`; a "comment before its button" case in `TestE2EFieldProperties`

### Fixed
- NVDA's "has details" wording for aria-details follows how NVDA builds it, one way for object speech and another for browse mode:
  - object speech (focus, focus mode, NVDA+Tab, the mouse, focus-entered ancestors) says one item per entry of Chrome's `details-roles` (`AXPlatformNodeBase::ComputeDetailsRoles`), in its order, none dropped (`chromium.py`'s `supportedAriaDetailsRoles`, `getPropertiesSpeech`): a plain div, a comment and a footnote are "has details", "has comment", "has foot note" (was "has comment", "has foot note", "has details"), a definition and a plain div "has details", "has details" (was one). A group or region counts as a comment only with one within 4 levels (8 children each), as Chrome's `DescendantHasComment`; an element with a `popover` attribute is Chrome's "popover"
  - browse mode (reading, say all, quick navigation, NVDA+ArrowUp, table cells) follows NVDA's page buffer (`gecko_ia2.cpp`'s `fillVBufAriaDetails`, `gecko_ia2.py`'s `_normalizeDetailsRole`): a target after the element gives its own IA2 role, "has comment" or "has foot note" ("has details" for any other, a group or region holding a comment included); a target before it is "has details" alone, as the buffer reads a `role` attribute it never sets, and one around or inside it gives its role and "has details" ("has comment has details" for a comment); each once. Medium-high confidence, read from the C++, said in `vbuf.bufferDetails` and the README
- `ReportDetails` still gates object speech only; VoiceOver, which says nothing of aria-details, is unchanged
- `TestAnnounceNVDAFieldProperties`, `TestNVDABrowseEnterFieldProperties`, `TestNVDAReportDetails` and `TestAnnounceNVDAContext` expect the new order and the buffer's kinds

## [0.283.0] - 2026-12-13

### Added
- Chrome's own spell checker, emulated for NVDA (`session/spellcheck.go`). On Windows Chrome spell-checks editable text by default, and Chromium hands its markers to NVDA as the IA2 text attribute `invalid:spelling` (`browser_accessibility.cc`'s `GetSpellingAndGrammarAttributes`, a native text field's gathered onto the field), which NVDA reads as `invalid-spelling` (`IAccessible/__init__.py`). Until now only the page's CSS `spelling-error` highlights were reported, so a plain `<input>` or `<textarea>` never had a spelling error. The markers can't be read from the page or CDP, so the simulation sets them as Chrome would:
  - the words: Hunspell's en_US dictionary (SCOWL's), standing in for the Windows spell checker Chrome uses there by default (whose words differ a little; Hunspell's en-US dictionary is only Chrome's fallback), embedded in `session/spelldict/` with its licence (SCOWL's copyright notice and Ispell's BSD licence), checked by its affix and case rules; English whatever the page's `lang`; a word with a digit or another script's letter isn't checked
  - the fields: `<textarea>`, contenteditable, and text, search, URL, telephone and e-mail `<input>`s whose inherited `spellcheck` is on (Chrome's default; `spellcheck="false"` turns it off); never a password, read-only or disabled field
  - the timing: a field is checked once focus has been in it; the word the last edit left the caret at the end of waits until the caret leaves it (once it has left, the edit is forgotten, so coming back to the word keeps its marker). An input's markers go when it loses focus, a textarea's and contenteditable's stay
  - The markers go through the same marker pipeline as the highlights, so `ReportSpellingErrors`, `SpellingErrorReport` and `AlertForSpellingErrors` apply unchanged: typing "teh " in a `<textarea>` plays "(sound: text error)" (`_reportErrorInPreviousWord`); moving onto it by character or word, reading its line (arrows, NVDA+ArrowUp, browse mode) says "spelling error" ("out of spelling error" leaving it by character or word), and NVDA+F reports it. Moving by paragraph reports none, as NVDA's `getTextInfoSpeech` leaves spelling errors out there
- `preset.Preset.BrowserSpellcheckOff` (`session.SetBrowserSpellcheck`): turns the emulation off, as turning off Chrome's spell check does. On by default, as in Chrome, and separate from `NVDASettings`; the agent is told when a preset turns it off
- `TestE2EBrowserSpellcheck`, `TestSpelledRight`, `TestSpellWords`, `TestSpellRuns` and `TestWithSpelling`
- VoiceOver is unchanged: the markers are fed to NVDA alone. On a Mac Chromium would pass them to VoiceOver as misspelled text too, but its "When encountering a misspelled word" setting and VO+T still report only the page's `spelling-error` highlights. The README and `agent/SCREEN_READER.md` say so

### Changed
- Tests whose fields hold text Chrome would mark (German, "ab", "xy", "Thre") turn the emulation off; `TestE2EVoiceOverEditingEcho` keeps it on, and NVDA there now plays the error sound as Enter ends "onea", while VoiceOver's expectations are unchanged

## [0.282.0] - 2026-12-13

### Added
- VoiceOver Utility's Verbosity > Announcements > "Automatically speak text in dialog boxes" ("Hear labels and other text in dialogs"; taken as on by default, as before) can be turned off, as `preset.Preset.VoiceOverDialogTextOff` and `session.SetVoiceOverDialogText`, applied by `run.go` with the other Announcements settings. Off, a JavaScript dialog, the file chooser's Open dialog (and its "File not found" box) and Chrome's permission prompt say, as they open, only the focused control in its focus wording ("OK", "button"; `prompt()`'s field "Name?", "Ann", "edit text"; File name), leaving out the dialog's title, "dialog" and its message (`sayJSDialogVO`, `sayPermPromptVO`); VO+ArrowRight / VO+ArrowLeft still reach them. Apple prints no words for off: medium-low confidence, said in the code and the README. NVDA's dialog speech doesn't change
- The agent's prompt says when a preset turns the setting off
- "Dialog text off" cases in `TestE2EJavaScriptDialogs`, `TestE2EFileChooser` and `TestE2ENotifications`; `TestVoiceOverAnnounceSettingsInPrompt` and `TestValidateCustom` cover the setting

## [0.281.0] - 2026-12-13

### Added
- VoiceOver Utility's Sound > "Mute sound effects" ("Turn off VoiceOver sound effects. This option doesn't affect VoiceOver speech or the audio of other apps", Apple's VoiceOver User Guide; off by default), as `preset.Preset.VoiceOverMuteSounds` and `session.SetVoiceOverMuteSounds`, applied by `run.go` with the other VoiceOver settings. On, every one of VoiceOver's `(sound: …)` items is left out of its feed (`muteVoiceOverSounds`, in `speakUtterances` after `speakVoiceOverSymbols` splits the tones standing in a text item): the boundary, not found, blank area, interact, stop interacting and secure character sounds, the page loading tone, and the tones the Verbosity "Play Tone" options play (link, attribute, delete, capital, misspelled, spaces, indentation, status, progress, rows) and the "speak notification" help tag sound. Apple doesn't say whether the tones count as sound effects: low confidence, kept in one place (`voSoundEffect`). VoiceOver's speech, NVDA's sounds and beeps, and the three-finger double-tap mute (speech only) don't change; action results say "VoiceOver says nothing" where they would name a sound (`voSoundPhrase`)
- The agent's prompt says when a preset mutes VoiceOver's sound effects; the README's "Sounds" bullet describes the setting
- `TestMuteVOSounds`, `TestVoiceOverMuteSoundsInPrompt`; a "sound effects muted" case in `TestE2EVoiceOverNavigationSettings` (VO+ArrowRight past the last item says nothing); `TestValidateCustom` sets the switch

## [0.280.0] - 2026-12-13

### Added
- VoiceOver reads Chrome's permission prompt and announces web notifications, as on macOS (`session/notifications.go`); until now it heard neither, and its keys acted on the page while the prompt had focus. Only while VoiceOver is on (NVDA in focus mode); NVDA's speech, keys, F6 order and `ReportHelpBalloons` don't change
  - The prompt: Chrome's bubble is a views dialog on macOS, which `ax_platform_node_cocoa.mm` hands to VoiceOver as it does the JavaScript dialogs, so it takes their path (`sayPermPromptVO`): with "Automatically speak text in dialog boxes" on, VoiceOver says, as it opens, its accessible title (the same `permissionWords` string NVDA gets, the site as Chrome prints it through VoiceOver's punctuation level, not NVDA's symbols), `voWords["jsDialog"]` ("dialog"), its text, then the focused button in its focus wording ("Allow", "button"; "Allow while visiting the site", "button" for the one-time prompts). Tab and Shift+Tab are spoken as its focus changes. VO+ArrowRight / VO+ArrowLeft move its cursor over the title, the text and the buttons, focus following onto a button (both readers hear the focus change), the boundary sound at either end; VO+Space presses the button under the cursor; every other VO key does nothing while the prompt has focus, and none reaches the page (`permPromptVOKey`, ahead of VoiceOver's other keys). Closing the prompt, VoiceOver speaks the page's focus again, as after a JavaScript dialog
  - The notification: on a Mac Chrome hands it to Notification Center as a banner, and VoiceOver says "the name of the app (such as Mail) and a brief description", its cursor staying put (Apple, "Use notifications with VoiceOver"): "Google Chrome", the title, the site (Chrome's Mac subtitle: the origin without the scheme, its eTLD+1 when longer than 28 characters, `kMaxDomainLengthBanner` in Chromium's `notification_utils.cc`; an IDN host is shown decoded to Unicode, except with strong right-to-left characters, and its eTLD+1 stays punycode; `bannerSubtitle`) and the body. It cuts nothing off, and neither `VoiceOverWebAnnouncementsOff` nor `ReportHelpBalloons` silences it. The order and joining are low confidence, in one table next to `toastWords` (`bannerWords`). VO+N's Notifications menu lists the banners still shown (about five seconds), newest first, before the announcements. Alert-style notifications ("Notification Alert", the cursor moving to it) aren't simulated, nor is Chrome's 19-character alert subtitle limit (`kMaxDomainLengthAlert`): macOS shows `requireInteraction: true` and progress notifications as alerts (`IsAlertNotificationMac`), but they are spoken and listed under VO+N as five-second banners; the README says so
- `TestBannerSpeech`; `TestE2ENotifications` covers VoiceOver: the prompt read as it opens, Tab, VO+ArrowRight / VO+ArrowLeft, VO+Space on Allow, Escape, the banner in VoiceOver's feed (also with web announcements and Report notifications off) and listed under VO+N

### Changed
- `golang.org/x/net` is a direct dependency (its `publicsuffix`, for the banner's eTLD+1)

## [0.279.0] - 2026-12-13

### Added
- NVDA's review cursor and object navigation outside the page (`session/winreview.go`). NVDA's `script_review_*`, `script_navigatorObject_*`, `script_review_activate` and `script_navigatorObject_moveFocus` are global commands tied to no browse mode document, so they work in any foreground window; until now the simulation answered them "not simulated" everywhere but the page (`jsDialogKeyLocked`, `jsDialogReport`, `chromeUINVDAKey`, `elementsListKey`, and NVDA's windows, which kept only `windowGlobalKeys`). Each window now has an object tree for the navigator, its objects spoken as the page's are (`preset.AnnounceNVDA` moving to one, `preset.NVDAReportFocus` for NVDA+Numpad5):
  - a JavaScript dialog or the Open dialog: the dialog, its static text (the message, not in a prompt; the "File not found" box's) and its controls, as NVDA+B reads them. From OK in a `confirm()`, NVDA+Numpad8 says "<site> says", "dialog", "Delete?", NVDA+Numpad2 goes to the message, which Numpad7 / 8 / 9 read
  - NVDA's own windows (message windows, Log Viewer, Elements List, settings dialog and its message boxes, Find dialog and "0 matches" box, menu, Exit dialog, "Factory Defaults Restored" box, screen curtain warning), as `foreground.go` reads them
  - Chrome's UI: Chrome's window ("<title> - Google Chrome", "window") with its tool bar and address bar, the find bar's field while open, and its client pane with the page's document; Chrome's context menu and permission prompt as popups of their own
  - Object review reads the navigator object's text (`NVDAObjectTextInfo`'s `basicText`, a field's own text from its caret); document review falls back to it and NVDA+Numpad7 / 1 skip it, as `review.getPositionForCurrentMode` and `nextMode` do without a tree interceptor; screen review is blank. The navigator follows focus between the window's controls (`followFocus`), and goes back to the page's focus when the window closes. NVDA+NumpadEnter says "Activate" and clicks the object, which focuses a control and presses a button, check box, radio button or menu item; NVDA+Shift+NumpadMinus focuses it; NVDA+Shift+F says "No formatting information"; NVDA+F9 / F10 mark and copy (F10 selects the range in an editable field, as its own TextInfo can; other objects say "Can't select text, press twice to copy"); NVDA+Alt+Home / End go to the focused field's selection. NVDA+B in these windows now moves the navigator object to each object read
- Object navigation above the page's document: NVDA+Numpad8 from the document goes on to Chrome's client pane (simple review mode off) and its window, whose children are the tool bar (with the address bar) and the client pane; "No containing object" at the window (the desktop isn't simulated). The README no longer says Chrome's window objects aren't simulated
- NVDA's roles `window` and `pane` in the preset (Role.WINDOW, Role.PANE; PANE among `silentRolesOnFocus`)
- New cases in `TestE2EJavaScriptDialogs`, `TestE2EFileChooser`, `TestE2EElementsList`, `TestE2EAddressBar` and `TestE2EChromeFindBar`
- VoiceOver is unchanged: these are NVDA keys VoiceOver never hears, and its cursor in JavaScript dialogs (`jsDialogVOKey`) is as it was

## [0.278.0] - 2026-12-13

### Added
- Web notifications and Chrome's permission prompts, as NVDA hears them on Windows (`session/notifications.go`). While a preset announces, a script in every document replaces the page's `Notification` (constructor, `permission`, `requestPermission`), `navigator.permissions.query` (its state for notifications, geolocation, camera and microphone), `ServiceWorkerRegistration.prototype.showNotification`, `navigator.geolocation`'s `getCurrentPosition` / `watchPosition` / `clearWatch` and `navigator.mediaDevices.getUserMedia`. Until now nothing handled them: a page's request settled however Playwright's context did, and the agent heard nothing
  - The permission prompt: a request opens Chrome's permission bubble, which takes focus, and NVDA reads it as a views dialog ("http: slash slash 127.0.0.1:8080 wants to: Show notifications", "dialog", "Show notifications", "Allow", "button"). Tab and Shift+Tab go between Allow and Block, Enter or Space press the focused one, Escape closes it unanswered (the page's promise settles "default"). F6 and Shift+F6 go round the panes with it while it is open (forward: the page, the prompt, the address bar), so F6 reaches it again. Allow or Block is remembered per origin for the session; requests made while one is open wait for it; cross-origin frames and insecure contexts are denied with no prompt; the tab navigating or closing closes its prompt (from Go). The location, camera and microphone prompts are Chrome's one-time prompts: "Allow while visiting the site", "Allow this time" (granted like Allow, and remembered per origin until the last top-level tab of the origin navigates to another origin or closes, as Chrome's one-time grants end; then it asks again) and "Never allow". The action that opened a prompt reports it has focus. Allowed geolocation, camera or microphone is granted to the origin (`GrantPermissions`). The strings come from Chromium's `chrome/app/generated_resources.grd` and `components/permissions_strings.grdp` (cited from source.chromium.org: the chromium reference holds only `ui/`), medium confidence, in `permissionWords`
  - The toast: with notifications allowed, each notification is spoken as NVDA speaks a Windows toast (`Toast_win10`, `Notification.event_alert`: `speakObject` with reason FOCUS): its title, "window", then its body ("New message", "window", "Ann: lunch?"), the body only with Report object descriptions on. It is spoken in focus and browse mode and asleep (the toast isn't Chrome's), under the speech mode. The wording is low confidence, in `toastWords`
  - VoiceOver hears neither the prompt nor the toast, and its keys work on the page as before: a choice made to keep VoiceOver's behaviour unchanged (on a Mac it would read Chrome's bubble and announce the notification). The README and `agent/SCREEN_READER.md` say so
- `preset.NVDASettings.ReportHelpBalloons` (NVDA's `presentation.reportHelpBalloons`, on by default): off, NVDA says nothing of a notification. The Object Presentation panel's "Report notifications" check box, inert until now, sets it, and the agent is told when a preset turns it off
- `TestE2ENotifications`, `TestPermissionWords` and `TestToastSpeech`; `TestSettingsPanel` covers the check box

### Removed
- `preset.NVDAReportHelpBalloons`, the inert setting: it is `NVDASettings.ReportHelpBalloons` now

## [0.277.1] - 2026-12-13

### Fixed
- Requires aclio-go v0.17.1: an agent run resuming a session is charged its own cost, not the session's running total. Claude Code reports a resumed run's cost as the session's running total but its tokens as the run's own, and aclio-go took both as the run's own, so a resumed run (a browser agent going on with its session) cost the whole session so far

## [0.277.0] - 2026-12-12

### Added
- MCP mode (opt-in): `Request.Mode = browser.ModeMCP` runs a task as one agent run with browser tools instead of turn by turn. The tools are an MCP server that owns the browser, opening it, the start URLs and the screen reader as the turn loop does and closing them when the run ends: `observe` (the page state, as a turn shows it), `act` (a batch of actions in the preset's schema, each through `preset.Check`, answered with each action's outcome and the page state after) and `finish` (ends the task, with `answer`). The agent may otherwise only Read and Grep its working directory, and the CLI loads no other MCP server (strict MCP config). Claude only. The server is the caller's own executable started again by the CLI: `browser.ServeMCPIfAsked(resolve)` serves the tools when called first thing in `main`, `resolve` finding the task's preset by name (`browser.BuiltinPreset` by default). `Request.MCPPrompt` overrides its prompt, `agent.DefaultMCPPrompt` (rendered by `agent.RenderMCP`); `agent.MCPPageState` and `agent.MCPActResult` render the tools' answers. `Result.Turns` counts the acts. In ten runs of a pricing lookup on a live site (blind, motor and default presets, Sonnet), MCP mode and turns both answered correctly every time, at about the same cost
- `TestMCPProtocol`, `TestMCPToolWithoutBrowser`, `TestRenderMCP` and `TestModeChecked`

### Changed
- The turn loop's screen-reader setup is `startScreenReader`, shared with MCP mode; it does the same as before, in the same order

## [0.276.2] - 2026-12-12

### Fixed
- NVDA's Enter or Space in browse mode on text right in `<body>` or `<html>` no longer crashes the process with a nil pointer dereference in `markFocused`. That text's object is the document root, which NVDA neither passes through on nor activates (`_activateNVDAObject` stops at `rootNVDAObject`), so nothing is activated, as in NVDA: no focus mode and no click on the body. The agent is now told so: Enter or Space with nothing to activate returns "NVDA had nothing to activate under its reading cursor.", and Elements List Activate in the same case returns "NVDA closed its Elements List, but had nothing to activate.", where both used to claim an activation. `markFocused` does nothing without an element, so a caret move with automatic pass-through over such text can't crash either
- A panic in an action no longer takes the whole process down (it couldn't be recovered in the goroutine `performHeld` runs the action in while a JavaScript dialog may open): the action fails, its reason the panic's value and stack, and the actions after it aren't attempted, as for any failed action
- `TestE2EBrowseBodyText` (Enter and Space on body and `<html>` text, and caret moves over it with automatic pass-through, the body focusable or not), `TestPerformPanicFails` (a panicking action with and without a dialog gate) and `TestMarkFocusedNil` cover it

## [0.276.1] - 2026-12-12

### Changed
- Requires aclio-go v0.17.0

### Fixed
- The agent's tools stay fixed with aclio-go's new MCP servers: a request's `MCPServers` (on the request or its `ClaudeOpts`) are dropped and `StrictMCPConfig` is set, so no MCP server is started for the agent, neither the caller's nor the user's or the project's own, and Claude still gets only Read and Grep in its working directory. A Codex request's are dropped too, as aclio-go refuses them for Codex. `TestLockDown` covers it, and the README says so

## [0.276.0] - 2026-12-12

### Added
- VO+Shift+M ("Open a shortcut menu") now opens Chrome's own context menu for VoiceOver, as AXShowMenu does on the Mac (Chromium's `kShowContextMenu`). Until now it only sent the page's `contextmenu` event, so a VoiceOver user reaching for Copy Link Address heard nothing when the page didn't cancel it
  - After the `contextmenu` event at the item under the VoiceOver cursor, when the page doesn't cancel it, Chrome opens the menu `chromeui.go` builds for that item (not for keyboard focus): a link's, a text field's, a selection's or the page's. It is the Mac's NSMenu: Mac titles in title case ("Open Link in New Tab", "Copy Link Address", "Back", "Reload", "View Page Source", "Inspect", "Paste and Match Style", "…" for "..."), no access letters, and no key equivalents. Chrome's Mac context menus show none (`menu_controller.mm` sets one only with `GetForceShowAcceleratorForItemAt`), so VoiceOver reads no "Command-[" or "Command-R"
  - VoiceOver says "menu" and the first enabled item, each item as its title then "menu item". ArrowUp / ArrowDown move between the enabled items, wrapping. Letters typed close together (within a second, or in one `type` action) build a prefix and select the first enabled item starting with it (incremental type-select, low confidence on AppKit's exact timing). Return or Space chooses, and the items do what NVDA's do (Open Link in New Tab opens a background tab). Escape closes the menu, focus back where it was, VoiceOver saying nothing more. Every key goes to the menu, reaching neither NVDA nor the page; clicks, `goTo` and the tab actions close it silently
  - A selection elsewhere does not make the selection's menu: AXShowMenu puts the menu at the item's centre, so the selection's menu opens only when the selection covers that point (the Applications key still opens it for any selection)
  - A page that cancels `contextmenu` still gets no Chrome menu, and the result now says so
  - The Mac titles are Chromium's (`generated_resources.grd`'s `use_titlecase` block, `IDS_CONTENT_CONTEXT_EMOJI` in `ui_strings.grd`); only "Search with Google Lens" and VoiceOver's "menu" / "menu item" are low confidence. They are kept in `chromeMenus` (a `mac` title per item) and `chromeUIWords`. The Mac's own items (Look Up, Writing Direction, the text services) and a popup button's or select's AXShowMenu (which opens it instead) aren't simulated
  - NVDA doesn't change: its menu for the Applications key and Shift+F10 speaks as before ("Back Alt plus Left Arrow", "b"), VO+Shift+M stays a VO key it never hears, and it hears only what a chosen item does to the page
- `TestChromeUI` (the Mac titles, VoiceOver's item speech, wrapping, `closeChromeUI` closing VoiceOver's menu) and the new `TestE2EChromeContextMenuVoiceOver` (VO+Shift+M on a link, the arrows, type-select, Escape, Return on Open Link in New Tab, a page cancelling `contextmenu`) cover it. The README and `agent/SCREEN_READER.md` are updated

## [0.275.1] - 2026-12-12

### Changed
- Requires aclio-go v0.16.0. No API changes here. In the agent's log, a turn's `[cache]` line now gives that turn's own 1-hour and 5-minute cache writes (`1h=`, `5m=`, adding up to its `cache_write=`), with the session's split beside them (`session_1h=`, `session_5m=`) when a conversation is resumed

## [0.275.0] - 2026-12-12

### Added
- `agent.SubsequentRequest.ResumeTotals`: for a turn that resumes the conversation by `SessionID` in a fresh CLI call (not on a session), the previous turn's `Result.SessionTotals`. A Claude call that resumes a session reports the session's running totals, its earlier turns included, so adding up those turns' `Result` cost and tokens counted each earlier turn again; with `ResumeTotals`, the turn's `Result` reports its own cost and tokens, and its `Result.SessionTotals` the session's, for the next turn. nil leaves the `Result` as Claude reports it. Ignored with `Session` (whose turns report their own already) and by Codex
- `TestSubsequentResumeTotals`

### Changed
- Requires aclio-go v0.15.0

## [0.274.0] - 2026-12-12

### Fixed
- `Command+` / `Cmd+` keys reach NVDA as the Windows key (`commandAsMeta` before `nvdaKey` in `session/perform.go`), so in browse mode Command+T, Command+L, Command+Shift+T and Command+Shift+G reach Chrome instead of quick navigation (Command+Shift+T was "previous table"); before, `gestureID` dropped Command. NVDA input help names `Command+h` "windows plus h", as it names `Meta+h`. VoiceOver is unchanged

## [0.273.0] - 2026-12-12

### Fixed
- Command+ArrowLeft / ArrowRight in Chrome's find bar or address bar move the caret to the line's start or end, as the focused text field takes Chrome's delayed shortcuts first, where `press` went back or forward and closed the bar (`pressBrowserKey` in `session/browserkeys.go`); `TestE2EChromeBarsCommandArrows` covers it

## [0.272.0] - 2026-12-12

### Added
- Command+Shift+T (`Meta+Shift+t`, `Command+Shift+T`, `Cmd+Shift+t`) reopens the tab closed last, as Chrome for Mac does (IDC_RESTORE_TAB in `accelerators_cocoa.mm`), where `press` handed it to the page as a plain key; it does what Control+Shift+T does and is reserved as it is, so the page can't cancel it (`macBrowserKey` in `session/browserkeys.go`). The Mac's other keys for the address bar and find bar (Command+L, Command+T, Command+F, Command+G / Command+Shift+G), and VoiceOver reading both bars, were already in place
- `TestBrowserKey` matches Command+Shift+T as a reserved restore-tab key. The README's Chrome's Mac keys section and `agent/SCREEN_READER.md` are updated

## [0.271.0] - 2026-12-12

### Added
- VoiceOver reads the file chooser's simulated "Open" dialog (`session/filechooser.go`), as it reads the JavaScript dialogs, VoiceOver Utility's "Automatically speak text in dialog boxes" ("Hear labels and other text in dialogs") taken as on. Until now its feed said nothing of it while NVDA read it, and a VoiceOver user on a Mac hears Chrome's open panel during an upload
  - As it opens (VoiceOver on, NVDA in focus mode) VoiceOver says "Open", "dialog" (`voWords["jsDialog"]`), then File name in its focus wording ("File name:", "list box pop-up", "combo box", its hint after the pause). Tab and Shift+Tab speak each control ("Open", "button"; "Cancel", "button"); typing, Backspace, Delete, the caret and selection keys are echoed as in `prompt()`'s field (`voiceOverEdit`, `voiceOverEcho`); the "File not found" message box is said as a dialog with its text, then its OK button, and closing it the Open dialog and File name again. VO+ArrowRight / VO+ArrowLeft go over the title (the box's text while it is open) and the controls, keyboard focus following onto a control, and VO+Space presses the button it is on (`jsVOItems`, `jsDialogVOKey`: Open picks the file, a missing one opening the box; OK closes the box; Cancel closes the dialog). Closing it, VoiceOver speaks the page's focus again (`voDescribeFocus`), then hears the page's `change` / `input` reaction as any change. VoiceOver's lone modifier and Caps Lock announcements work there too
  - Chrome's NSOpenPanel on a Mac (its sidebar and column browser are macOS UI, outside Chromium's accessibility tree) isn't simulated: the dialog stays the Windows-style one, so VoiceOver's wording for it is low confidence, with the dialog's own strings table
  - NVDA's speech, keys and the dialog's behaviour don't change
- `TestFileChooser` (VoiceOver's opening, Tab, cursor, typing echo, message box and VO+Space) and `TestE2EFileChooser` (VoiceOver's speech opening the dialog, typing a name, Tab and Shift+Tab, a missing file, the upload, Escape, VO+ArrowRight; off in browse mode) cover it; the "VoiceOver silent" expectations are gone, NVDA's unchanged. The README's "The file chooser" and `agent/SCREEN_READER.md` are updated

### Fixed
- Select all (Control+A / Meta+A) in a one-line field of the dialog family names the right window: "The Open dialog: the field's text is selected." in the file chooser, and "Chrome's address bar: the field's text is selected." / "Chrome's find bar: …" in Chrome's address bar and find bar, where the address bar and find bar said "The JavaScript dialog: …" (`session/jsdialog.go`)

## [0.270.2] - 2026-12-12

### Fixed
- NVDA leaves out a description equal to the element's name on focus and object speech, as its source does, where the simulation repeated it: `<button aria-label="Close" aria-describedby="tip">` whose tooltip reads "Close" is "Close", "button", where the simulation said "Close", "button", "Close"
  - `speech.getObjectPropertiesSpeech` drops the description when it equals the name (Python's `==`) for every reason but `OutputReason.CHANGE` ("prevent duplicate speech due to description matching name"): focus, focus entering an ancestor, NVDA+Tab, NVDA+Numpad5, object navigation and NVDA+B's say all (`announceElementNVDAWith`, `focusEnteredNVDA` in `preset/announce_nvda.go`). It applies to `aria-describedby`, `title` and an `aria-description` read with `reportAriaDescription` alike, which the `descriptionFrom` branch sets before the check. Chromium doesn't drop it: Blink's `AXNodeObject::Description` takes `aria-describedby` and `aria-description` without comparing them with the name
  - A description changing to the name's text is still spoken (`event_descriptionChange`, CHANGE). The mouse's object speech still says an `aria-description` equal to the name: `_objectSpeech_calculateAllowedProps` leaves the name out for `OutputReason.MOUSE`, so the check never matches. Browse mode is unchanged (`getControlFieldSpeech` has no such check). VoiceOver is unchanged: it says the description, or gives a title as its help tag
- `TestAnnounceNVDADescriptionChange` has focus on, and a change to, a description equal to the name; `TestNVDAReportFocus` NVDA+Tab, focus and an entered ancestor; `TestNVDAReportAriaDescription` an `aria-description` equal to the name on focus, NVDA+Tab, an ancestor and the mouse; `TestE2EFocusGridCells` a button whose `aria-describedby` text equals its label, then changes and changes back. The README's NVDA Order, Properties and Changes bullets and `agent/SCREEN_READER.md` are updated

## [0.270.1] - 2026-12-12

### Fixed
- NVDA says no "selected" as focus lands on a selected grid cell, column header or row header that is the only selected item of its grid, as its source does, where the simulation always said it: in a single-selection ARIA data grid, focusing the selected cell says "Ann", "row 2", "Name", "column 1"
  - `speech.getObjectPropertiesSpeech`, for focus only, drops SELECTED and SELECTABLE from a selectable, focusable, selected object whose `selectionContainer` has exactly one item selected (`getSelectedItemsCount(2) == 1`). A cell's selectionContainer is its table (IAccessible's `_get_selectionContainer`), and its count is what Chromium answers: `accSelection`, the table's selected unignored direct children, normally its rows (`AXPlatformNodeWin::get_accSelection`), else, with none, IAccessibleTable2's `nSelectedCells`, every selected cell of its row × column grid (`get_nSelectedChildren`). A gridcell is always focusable to NVDA (ia2Web), and so is an active-descendant header (`IsLikelyARIAActiveDescendant`); a disabled one isn't selectable (no SELECTABLE state), so it keeps "selected"
  - The session reads the count for the focus and its active descendant when they are a selected cell or header (`FocusedElement.NVDASelectedCells` / `ActiveDescendant.NVDASelectedCells`, not in the JSON), the selection read fresh from the table's `aria-selected` nodes (Blink's selected state for a cell or row), against its cached grid (`selectedCellCount` in `session/tables.go`); `statesNVDA` drops "selected" when it is 1
  - With two or more selected, or the count unknown, focus still says "selected"; so do NVDA+Tab, say all and a selection change. A tab has no selectionContainer and keeps "selected". VoiceOver is unchanged: it says "selected" for the cell
- `TestAnnounceNVDAGridCell` has a single selected cell, two selected cells, a disabled cell, a header and an active descendant cell; `TestNVDAReportFocusQueryStates` a query on the only selected cell; `TestE2EFocusGridCells` a grid with one `aria-selected="true"` cell focused, then a second selected, and a grid whose cells say `aria-selected="TRUE"` and `"True"`. The README's States bullet and `agent/SCREEN_READER.md` are updated

## [0.270.0] - 2026-12-11

### Added
- The Mac's text editing keys edit as on a Mac on any host, and VoiceOver echoes them, as a blind Mac user edits text with VoiceOver and Chrome ([Mac keyboard shortcuts](https://support.apple.com/en-us/102650)); before, they did so only on a Mac test host, and on Linux Option+ArrowLeft went back a page
  - `Option+` / `Opt+` is the Mac's Option key (`parseKey`'s `option`, Alt's physical key, pressed as Alt). It is none of Chrome's Windows Alt keys: `Alt+ArrowLeft` / `Alt+ArrowRight` still go back / forward, as before
  - In a focused input, textarea or `contenteditable`, Option+ArrowUp / ArrowDown move to the paragraph's start / end (`MoveBackward` + `MoveToBeginningOfParagraph`, `MoveParagraphForwardAndModifySelection`, …), Option+Delete deletes the word after the caret (`DeleteWordForward`), Option+ArrowLeft / ArrowRight move by word, Command (Meta)+ArrowLeft / ArrowRight to the line's start or end, Command+ArrowUp / ArrowDown to the document's, Shift with each selects to there, Option+Backspace deletes the word before the caret, Command+Backspace the text to the line's start (with Shift too: Shift+Option+Backspace, Shift+Option+Delete and Shift+Meta+Backspace delete as without it), and Command+A selects all. Not covered: the Mac's other editing keys (Control+A / E / K and the like, Fn keys). The key is sent with macOS's editing command in CDP `Input.dispatchKeyEvent`'s `commands` (`MoveWordLeft`, `MoveToLeftEndOfLineAndModifySelection`, `MoveToEndOfDocument`, `DeleteWordBackward`, `DeleteToBeginningOfLine`, `SelectAll`, …, Playwright's `macEditingCommands` names), which Chromium runs as the keydown's default action, so a page's keydown calling `preventDefault` cancels it (`session/maceditkeys.go`). Outside an editable element they are pressed as before: Command+ArrowLeft / ArrowRight go back / forward
  - VoiceOver echoes them with its existing rules: the word passed for an Option move, the text passed for Command+ArrowLeft / ArrowRight, the line arrived on for Command or Option+ArrowUp / ArrowDown when the caret went to another line (else the text passed), the text deleted for Option+Backspace, Option+Delete and Command+Backspace, and the text then "selected" or "unselected" for a selection (`voiceOverKeyEchoes`, `voiceOverKeyMoves`, `voiceOverKeyByWord` and `voiceOverSelectAll` no longer depend on the host). Apple prints no words for these echoes: the confidence notes of the other keys' echoes hold
  - NVDA is unchanged: it runs on Windows and has no Option or Command key, so it neither echoes these keys nor reports the selection they change (its auto select detection takes the new selection silently); Option+ArrowUp / ArrowDown aren't its sentence moves
- `TestE2EVoiceOverEditingEcho` drops its host switch and presses the Mac keys on any host; `TestE2EBrowserKeys` checks the caret Command+ArrowLeft and Option+ArrowRight move in a field, a page cancelling the move, and Command+A selecting all; `TestVoiceOverKeyEchoes`, `TestVoiceOverKeyMoves`, `TestVoiceOverKeyByWord` and `TestBrowserKey` have the Mac keys, and the new `TestMacEditingCommand` checks the commands. The README's Chrome's Mac keys and VoiceOver in an editable field sections and `agent/SCREEN_READER.md` are updated

## [0.269.2] - 2026-12-11

### Fixed
- NVDA says its own role words where Chromium's Windows mapping differs from the ARIA role, as its source does, where the simulation said another word or one NVDA doesn't
  - A progress bar with no value (a `<progress>` without `value`, `role="progressbar"` without `aria-valuenow` or `aria-valuetext`) is a "busy indicator": Chromium gives it STATE_SYSTEM_MIXED (`MSAAState`'s kProgressIndicator case) and `controlTypes.transformRoleStates` makes it `Role.BUSY_INDICATOR`, its INDETERMINATE state unspoken. Focusing `<div role="progressbar" aria-label="Loading" tabindex="0">` says "Loading", "busy indicator", where the simulation said "progress bar"; so do NVDA+Tab, object navigation, browse mode by line and say all (single-line, a blank in its value's place: gecko_ia2's EMPTY_TEXT_NODE) and NVDA+B. NVDA+F1 reports BUSY_INDICATOR (`preset.NVDARoleName`), INDETERMINATE. Its value changes stay NVDA's progress bar updates (the ProgressBar overlay is keyed on ROLE_SYSTEM_PROGRESSBAR; `preset.NVDAProgressValue`), and BUSY_INDICATOR and APPLICATION are among the roles whose value NVDA never speaks (`silentValuesForRoles`). With a value it is a progress bar as before; a `<meter>` always is (`busyIndicatorNVDA`, `progressBarNVDA` in `preset/announce_nvda.go`)
  - A `<dd>` (`role="definition"`) is a grouping, Chromium's ROLE_SYSTEM_GROUPING with no IA2 role: unnamed, it is layout, so Tab to a link inside one no longer says "definition" first
  - An `<img usemap>` with its `<map>` is an "image map", Chromium's IA2_ROLE_IMAGE_MAP for an image with children (`IsImageWithMap`), NVDA's `Role.IMAGEMAP`: focus entering one of its area links says "Floor plan", "image map", "Kitchen", "link"; NVDA+F1 reports IMAGEMAP and IA2_ROLE_IMAGE_MAP. In browse mode it is layout (gecko_ia2 renders neither a graphic nor its name: its role attribute is the IA2 role), only its area links read, and G no longer finds it (gecko_ia2's graphic search takes ROLE_SYSTEM_GRAPHIC). The session marks it with `AXState.ImageMap` (not in the JSON), in NVDA's buffer and on focus
  - A focused `<dt>` or `<time>` (IA2_ROLE_TEXT_FRAME) is a "text frame", as an `<abbr>` was; unfocused it stays layout
  - VoiceOver is unchanged: "progress indicator", "definition", "image", "term", its buffer and its quick navigation
- `TestAnnounceNVDARoles`, `TestAnnounceNVDAContext`, `TestNVDABrowseEnter`, `TestNVDAProgressValue`, `TestDevInfoStates` and `TestDevInfoLines` have cases for each role; `TestE2ENVDADevInfo` has a busy indicator and an image map; the new `TestE2ENVDAChromiumRoles` and `TestE2EQuickNavGraphicImageMap` cover focus and browse mode. The README's NVDA Roles and Quick navigation bullets are updated

## [0.269.1] - 2026-12-11

### Fixed
- NVDA presents an ARIA treegrid as a table, as its own source does, where the simulation had it as a tree view showing its selected item
  - Focus, NVDA+Tab and object navigation: a treegrid is "table" (ia2Web's `Treegrid` overlay, `Role.TABLE`, for Chromium's ROLE_SYSTEM_OUTLINE with xml-roles treegrid), its size said only on NVDA+Tab (rowCount and columnCount are for a query). A row whose table is a treegrid, directly or through a row group, is a tree view item (Chromium's ROLE_SYSTEM_OUTLINEITEM, `IsInTreeGrid`): its role isn't said when it is named, its level comes first when it changed (`oldTreeLevel`), and it is no focus ancestor NVDA presents. Tab onto an APG treegrid row says "Files", "table", "level 1", "src 4 KB", "expanded", "1 of 2"; a cell in it says its place. Active descendant rows and ancestor rows' state changes follow the same role (`roleOfNVDA`, `treeGridRowNVDA`, `descendantNVDA` in `preset/`)
  - Browse mode: the treegrid is no longer rendered as its selected item (gecko_ia2 makes it ROLE_SYSTEM_TABLE before `renderSelectedItemOnly`): it is a table container with its size ("table", "with 4 rows and 2 columns"), its cells with their places, "out of table", T and Control+Alt+arrows; F still skips it. A row's field (`BrowseField.InTreeGrid`) says "expanded" or "collapsed" and "level N" as the cursor enters it, without its role (`speech.getControlFieldSpeech`'s TREEVIEWITEM case)
  - NVDA+F1 reports TABLE with the class `NVDAObjects.IAccessible.ia2Web.Treegrid` for a treegrid and TREEVIEWITEM for its rows (`preset.NVDARoleName`, `FocusedElement.InTreeGrid` for buffer objects)
  - VoiceOver is unchanged: its "tree grid" and "outline row", and its buffer keeping a treegrid as one item
- `TestAnnounceNVDARoles`, `TestAnnounceNVDAContext`, `TestAnnounceNVDATreeLevel`, `TestAnnounceNVDAGridCell`, `TestNVDABrowseEnter`, `TestNVDABrowseCell` and `TestDevInfoLines` have treegrid cases; `TestE2EFocusGridCells`, `TestE2EBrowseTableCells` and `TestE2ENVDADevInfo` have a treegrid page. The README's browse mode and NVDA Roles sections and `agent/SCREEN_READER.md` are updated

## [0.269.0] - 2026-12-11

### Added
- VoiceOver's Trackpad Commander pauses and mutes its speech, as Apple's [VoiceOver gestures on Mac](https://support.apple.com/guide/voiceover/vo27992/mac) gives them, where both gestures only cut VoiceOver off before
  - `twoFingerTap` ("Pause or resume speaking") pauses what VoiceOver said so far in the batch, marked cut off (`VoiceOverCutOff`); a second `twoFingerTap` before VoiceOver says anything new resumes it, unmarked. New VoiceOver speech, anything else cutting VoiceOver off (a VO key, Control, a typed key, focus moving, an assertive live region, a high-priority ariaNotify), a wait or the end of the actions drops the paused speech. It is the counterpart of NVDA's Shift pause on VoiceOver's own state (`pauseVO`, `endPauseVO`, `session/interrupt.go`, reusing `speechPause`); the pause is taken before the tap's own cut, which neither cancels the pause it resumes nor hides what it pauses
  - `threeFingerDoubleTap` ("Mute or unmute VoiceOver") mutes VoiceOver's speech until a second one: its spoken items are left out of its feed (`speakUtterances`), an item both readers speak keeping NVDA's share, and muted speech isn't VO-Z's last phrase. Its sound effects still play: Apple doesn't say whether the mute silences them too (VoiceOver Utility mutes them with a separate setting), so this is low confidence
  - Apple prints no words for either: VoiceOver says nothing, and the action's result says what changed ("VoiceOver's speech is paused" / "resumed", "muted" / "unmuted"). Neither gesture reaches NVDA or the page. NVDA's Shift pause and resume and its cut-off marking are unchanged
- `TestE2EVoiceOverTrackpadCommander` now pauses and resumes, pauses and drops, and mutes and unmutes VoiceOver's speech; `TestVOTrackpadCommands` expects the new kinds. The README's Trackpad Commander bullet and `agent/SCREEN_READER.md` are updated

## [0.268.0] - 2026-12-11

### Added
- VoiceOver's "While a webpage loads" (VoiceOver Utility › Web › General): Speak Progress, Play Tone or Do Nothing, as the new `Preset.VoiceOverPageLoading` (`session.SetVoiceOverPageLoading`, validated in `preset/voiceover_web.go`). Until now VoiceOver said nothing until load-complete, though Apple: "By default, VoiceOver speaks the percentage of the webpage that is loaded"
  - At the default, the active tab's top document taking over a second to load (`goTo`, a link, a reload, back or forward) has VoiceOver, on (NVDA in focus mode), say "<N> percent loaded" about once a second from the navigation's start, before "<title>", "HTML content" (`voLoadProgress`, `session/pageload.go`). Each utterance is VoiceOver's alone, cut off (`VoiceOverCutOff`) by the next and by the load's own speech. Chromium hands VoiceOver the progress as `AXLoadingProgress` and `AXLoaded` on the root web area (`ax_platform_node_cocoa.mm`); users report "90% loaded" (medium-low confidence on the wording, kept in `voWords`); the sampling rate isn't published (low confidence)
  - Actions end once the page has loaded, so the progress is rebuilt from the page's Navigation, Paint and Resource Timing (and the wrapped fetch and XHR starts), which the page's load entry now carries (`loadTiming`): an approximation of Blink's `ProgressTracker` (10% at the start, 10% at commit, 10% at DOMContentLoaded, 10% at the first contentful paint, up to 50% for the tracked requests done of those started: high-priority ones, taken from Resource Timing, with a fetch or XHR still pending at the load event known from start times noted by wrappers in announcerJS and counted as unfinished, that start before the page has parsed and painted; 90% at most until then, then 100%)
  - Play Tone plays "(sound: page loading tone)" instead (low confidence on the name); Do Nothing keeps the behaviour before. A load of a second or less, one that started in a background tab, and one where the page focuses an element say nothing extra. NVDA's page load speech and feed are unchanged
- `TestE2EVoiceOverPageLoadProgress` (a page whose image takes 2.5 s, at each setting, and a fast page), `TestVoLoadProgress`, `TestVoiceOverPageLoadingInPrompt` and the preset validation tests cover it. The agent's prompt names Play Tone and Do Nothing when a preset sets them; the README's Page load bullet and Preset field list and `agent/SCREEN_READER.md` are updated

## [0.267.2] - 2026-12-11

### Fixed
- NVDA+B in focus mode reads the page's document root with its text content, as NVDA's `speech.getObjectSpeech` does for say all over objects (reason SAYALL): it drops an object's text only for a browse mode document's root while browse mode is on (`not obj.treeInterceptor.passThrough`). "<title> document" is now followed by the root's selection, "selected …" (`getPreselectedTextSpeech`), or else its line at the caret (`getTextInfoSpeech` by line, reason CARET: Chromium's root hypertext, the first line, "blank" when blank, an embedded object character alone speaking as nothing), where the simulation read the root without it in every mode (a known gap)
  - `session/foreground.go` adds the text, built by `docTextSpeech` (split out of `sayDocText` in `session/doctext.go`, which focus lost, page load, tab return and NVDA+Tab use), to the root's own speech in focus mode and review mode entered from it, so it is cut off with the root, kept as NVDA+X's last speech in beeps mode (one beep) and dropped in off mode. Browse mode, the editable (designMode) top document, NVDA's own windows and JavaScript dialogs are unchanged. VoiceOver is unchanged: NVDA+B never reaches the page
- `TestE2ESpeakForeground` now expects the root's line after "Greet document" in focus mode and review mode from it, "selected there" with a selection, a focus-mode cut-off and beeps mode's last speech, and none in browse mode or review mode from it; the Shop page's focus-mode read is checked exactly. The README's NVDA+B paragraph and `agent/SCREEN_READER.md` are updated

## [0.267.1] - 2026-12-11

### Fixed
- Windows OCR's automatic refresh of NVDA+R's Result speaks only the text inserted, as NVDA's LiveText does with its default diff, where it spoke every whole line not in the old result: "busy" when "Status: idle" becomes "Status: busy", nothing when "Items: 4" becomes "Items: 5" (a one-character insert, dropped as a typed character), a new line whole
  - `recogNewLines` (`session/recog.go`) is `diffHandler.DiffMatchPatch.diff`: a character diff of the old and new text, as `fast_diff_match_patch.diff` runs it with its defaults (Google diff-match-patch's `diff_main` with no time limit and line mode, then `diff_cleanupSemantic`; ported to Go in `session/chardiff.go`, no new dependency), of which only the inserted pieces are kept, a newline added to each lacking one, split as `str.splitlines` splits, lines empty or only spaces left out. `recogLiveText` still drops a single line of one character (stripped), as `LiveText._monitor` does
  - NVDA's `terminals.diffAlgo` setting isn't simulated; its default, auto, is the character diff. VoiceOver is unchanged: NVDA+R is NVDA's own
- New cases in `TestRecogLiveText` (a line changed in part, a one-character change, a new line, a reordering) and the new `TestDMPDiff` (diff-match-patch's own test vectors) and `TestPySplitLines` cover it; `TestE2ENVDAOcrSettings` now expects "see you" when "Bob: hello" becomes "Bob: see you". The README's OCR paragraph and `agent/SCREEN_READER.md` are updated

## [0.267.0] - 2026-12-11

### Added
- Chrome's Mac keys for its address bar and find bar, and VoiceOver's speech of both fields. Until now Command+L, Command+T, Command+F and Command+G went to the page as plain keys and VoiceOver heard nothing of either field, though a blind Mac user in Chrome uses these keys all the time
  - `press` performs Command+L (`Meta+l`, as Control+L), Command+T (as Control+T, reserved), Command+F (as Control+F) and Command+G / Command+Shift+G (as F3 / Shift+F3), Chrome's documented Mac shortcuts (support.google.com/chrome/answer/157179), in `macBrowserKey` (`session/browserkeys.go`). The page can cancel Command+L, Command+F and Command+G, as it can Control+L and Control+F. VoiceOver's own keys still come first: fast searching's Command+letter outside a text field, the rotor, its Find field, keyboard help and the VO lock
  - VoiceOver, on in focus mode, hears the address bar and the find bar's field as macOS hands it Chrome's views Textfields (`ax_platform_node_cocoa.mm`), as it hears the JavaScript `prompt()` field: focus landing there says the name, the text and the role, then its echo of the selection ("Address and search bar", the address, "edit text", the address, "selected"; "Find", the last search, "edit text", …; `sayChromeFieldVO`, medium-low confidence in the order, which follows the `prompt()` field's). Typing, deleting and the caret keys are echoed there as in `prompt()` (`jsFieldKey` no longer silences VoiceOver for these fields), with its typing echo, Deleting Text, capitals and punctuation settings; Command+L / Command+F (or Control+L / Control+F) with the field focused echo the selection made again
  - The match count is spoken by VoiceOver too, the words NVDA hears ("1 of 3", "No results"): Chrome's label is a `kStatus` view whose `SetResult` calls `AnnouncePolitely`, which on macOS is a medium-priority `NSAccessibilityAnnouncementRequestedNotification` (`ax_platform_node_mac.mm`), so it is queued after the typing echo, cuts nothing off and is kept for VO-N. It is silenced with `VoiceOverWebAnnouncementsOff` (low confidence: the label is browser UI, not web content; chosen so one setting silences all of VoiceOver's announcements)
  - Focus back in the page (Escape, F6 / Shift+F6) is spoken by VoiceOver as when a JavaScript dialog closes (`voFocusBack`, `voDescribeFocus`); the load Enter sets off is heard as any load. VoiceOver's cursor commands while either field has focus do nothing, and the result says so (`voChromeFieldKey`); the VO lock toggle, VO+N, VO+K and VO+H still work there (`voGlobalKey`), and Command+A selects all in both fields; Quick Nav's single keys and fast searching leave the fields' typing alone (`inTextField`)
- NVDA's speech, keys and focus in the address bar and find bar don't change; Command+L, Command+F and Command+G reaching Chrome make it hear what Control+L, Control+F and F3 make it hear. The context menu stays NVDA's alone
- `TestBrowserKey`, `TestChromeUI`, `TestE2EAddressBar` (Command+L, typing, Backspace, an arrow, a VO key, Command+L again, Shift+F6, a cancelled Command+L, Command+T) and `TestE2EChromeFindBar` (Command+F, typing, Command+G, Command+Shift+G, a VO key, web announcements off, Escape) cover it; `TestE2EVoiceOverNavigationSettings` now presses Command+E, not Command+T, in a text field. The README's Chrome keys, address bar and find bar paragraphs and `agent/SCREEN_READER.md` are updated

## [0.266.0] - 2026-12-11

### Added
- NVDA+B (`speakForeground`, "Reads all controls in the active window", `speakOnDemand`) reads the foreground window's objects with say all over objects, as NVDA's `script_speakForeground` does (`sayAll.SayAllHandler.readObjects(api.getForegroundObject(), startedFromScript=True)`). Until now it did nothing but say it wasn't simulated, though blind users rely on it to read a whole dialog
  - `session/foreground.go` walks the window as `_ObjectsReader.walk` does: the window, then its descendants depth first through `simpleFirstChild` / `simpleNext` (review.go's simple walk, whatever simple review mode is). Each object is spoken as NVDA speaks one for `OutputReason.SAYALL` (new `preset.NVDASayAllObject`: focus speech's properties, an edit's line instead of its value, no table size, no "focused" and no "not selected", a math object's role left out), through symbol processing and the speech mode; NVDA+X repeats the last object's speech
  - As each object's speech starts, the navigator object moves to it (the `CallbackCommand`), so the next key cuts it off, as any say all, the navigator object on the last object reached (NVDA+Numpad5 says it); a key in the same batch, before any of it was heard, leaves it where it was. In off and beeps speech mode the first object's speech is dropped (one beep) and the walk stalls, nothing moved; in on-demand mode it speaks. An object with nothing to speak stops the walk, as NVDA's callback is only prefixed to non-empty speech
  - On a page the walk starts at the document root: the simulation has no objects for Chrome's frame (toolbars, tabs), which object navigation leaves out too, and the result says so. In NVDA's own windows (settings dialog and its message boxes, message windows and Log Viewer, Elements List, Find dialog and "0 matches" box, Exit dialog, "Factory Defaults Restored" box, screen curtain warning) and Windows' Open dialog it reads the window, then its controls in tab order, each after its containers, a message box's text as an object of its own; the navigator object isn't simulated there. In a JavaScript dialog it reads the dialog's own objects (Chrome keeps the browser window as the foreground object, whose other objects the simulation doesn't have: the result says so), and a key after it in the same batch cuts it off there too
  - A list or tree item's level goes first only when it differs from the last one said, and a table cell says its row and column as they changed (`oldTreeLevel`, `oldRowNumber`, `oldColumnNumber`), carried from object to object and on to the focus speech after it
  - While NVDA's menu is open, NVDA reads its hidden main frame (a popup menu never becomes the foreground window), which the simulation has no objects for: nothing is read, and the result says so
  - In focus mode NVDA would read the page's document root with its line at the caret; the simulation reads the root without text content in every mode (a known gap)
- VoiceOver doesn't change: NVDA+B is NVDA's own key and never reaches the page
- `TestNVDASayAllObject`, `TestSpeakForegroundWindows` and `TestE2ESpeakForeground` (a page's objects, the navigator object, NVDA+X, a cut-off, focus mode, on-demand, off and beeps modes, the settings dialog, the "0 matches" box, a confirm dialog, the Open dialog) cover it; `TestE2EGlobalInfoCommands` now expects NVDA+B to read the page. The README's global information keys and "Bound, but not simulated" text and `agent/SCREEN_READER.md` are updated

## [0.265.0] - 2026-12-11

### Fixed
- VoiceOver says an inline `<svg>` that keeps Chromium's own role (CDP's internal role `SvgRoot`: one with accessible children, a `<text>` or an `<a>`; Blink already exposes a childless one as an image) as a graphic, "Map", "graphic", where it said the name with no role word, and counts it as an image: Chromium gives `kSvgRoot` `NSAccessibilityImageRole` (`+nativeRoleFromAXRole:` in `ax_platform_node_cocoa.mm`), but `accessibilityRoleDescription` leaves only `kImage` to AppKit's "image", so its role word is `IDS_AX_ROLE_GRAPHIC` (`GetLocalizedStringForRoleDescription`; medium confidence, from the source, not a recording; TetraLogical's "image" for an `<svg>` is of one Blink makes an image, not an `SvgRoot`)
  - `"SvgRoot": "graphic"` in `voChromeRoleWords` (`preset/announce.go`), so focus speech, the cursor, the rotor, the Item Chooser and the hint ("You are currently on a graphic, inside of HTML content.") say "graphic"
  - VoiceOver's image checks take it in (`voIsImage` in `session/voiceover.go`): Navigate Images (an unlabelled one is skipped by default, "graphic" under "always", none under "never"), the rotor's Images list, Quick Nav's G and i, VO+Command+G and VO+Shift+L. One with links or controls in it is a graphic with them as its items (low confidence); an `aria-hidden` one stays silent
  - NVDA is unchanged: its speech, browse mode buffer and quick navigation don't use the role
- `TestE2EVoiceOverSvgImage` (labelled, titled, unlabelled, `<text>`, `aria-hidden` and link-holding `<svg>`s under each Navigate Images setting, the Images list, VO+Command+G, Quick Nav, VO+Shift+L, NVDA's feed unchanged) and new cases in `TestAnnounceRoles`, `TestVoiceOverItem` and `TestVoiceOverRoleWords` cover it; the README's VoiceOver cursor and wording paragraphs are updated

## [0.264.0] - 2026-12-11

### Added
- NVDA's browse mode cursor scrolls the page to where it lands, as NVDA's `BrowseModeDocumentTreeInterceptor._set_selection` does on every collapsed caret move whose reason isn't focus: the object at the caret's start (`info.NVDAObjectAtStart`), unless it is the document's root, gets `scrollIntoView()`, which is IA2 `scrollTo(IA2_SCROLL_TYPE_ANYWHERE)` (`NVDAObjects/IAccessible`, failures only logged) and Chromium's `ScrollToNode(ScrollType::Anywhere)`, scrolling only when it isn't in view (`ax_platform_node_win.cc`). Until now only the VoiceOver cursor scrolled, so a page loading content as it scrolls (an `IntersectionObserver`, infinite scroll, scroll-driven UI) never reacted to the agent's arrows or quick navigation, as it would to a blind NVDA user's
  - `nvdaScrollToCaret` (`session/browse.go`) scrolls the nearest buffer node with a DOM node at the cursor's line and offset (the document's root skipped) with `DOM.scrollIntoViewIfNeeded`, best effort, the call VoiceOver's `voScrollToBufNode` makes. It runs after the movement keys (at the document's edge too, as NVDA's caret scripts set the selection there), quick navigation and the keys bound to NVDA's other quick navigation scripts, the container keys, table navigation, NVDA+F3 / NVDA+Shift+F3 and the Find dialog's match, the Elements List's "Move to"
  - Not for a selection (Shift with a movement key: `not info.isCollapsed`), a move by focus (Tab, focus entering the document: reason FOCUS, Chrome scrolls focus itself), activation (Enter / Space; a same-page link's target is Blink's own scroll, `session/scrollanchor.go`), sleep mode, a mode with no browse mode document, or say all (NVDA's say all moves the caret with `updateCaret`, which only stores the offsets, not `_set_selection`)
  - NVDA says nothing of it (`programmaticScrollMayFireEvent` is False for Chrome); what the page does in response is heard as any page change, and the next key reads the buffer as it then is. NVDA+R and the mouse-position commands work on the viewport the cursor brought into view
- VoiceOver doesn't change: it is off outside focus mode, and back there hears the page's reaction only as any page change, its own cursor and scrolling unchanged
- `TestE2EBrowseCursorScrollsIntoView` covers it (ArrowDown and H to sections below the fold scroll the page, a live region their observer fills is heard and in the buffer, an item it loads is read; Shift+ArrowDown doesn't scroll). The README's browse mode and content recognition text and `agent/SCREEN_READER.md` are updated

## [0.263.1] - 2026-12-11

### Fixed
- VoiceOver's position ("N of M", `posInSet` / `setSize`) for an item with `aria-posinset` or `aria-setsize` is now Chromium's, as NVDA's is: Chromium on macOS lists `AXARIAPosInSet` / `AXARIASetSize` for an item-like role only when it has the matching attribute (any non-empty `aria-posinset` or `aria-setsize`: Blink reads it loosely and clamps, never drops, a bad value), and both return its ordered set computation (`GetPosInSet` / `GetSetSize` in `ax_platform_node_cocoa.mm`, `internalAccessibilityAttributeNames`). Until now the raw attribute stood, with the DOM count for the other number: `aria-posinset="6" aria-setsize="5"` was "6 of 5" (now "6 of 6"), `aria-setsize="10"` alone on the third of options each wrapped in a `<div>` "1 of 10" (now "3 of 10"), and `aria-posinset="4"` alone on a lone option "4 of 1" (now "4 of 4"). That VoiceOver reads both numbers even when only one attribute is listed is inferred from Chromium's comment ("its ARIA code path"), medium confidence (`ariaPosition` in `session/snapshot.go`). Focus, the active descendant, and the VoiceOver cursor, rotor and Item Chooser (which read elements the same way) get it, reusing the numbers already worked out for NVDA, so nothing more is fetched
  - NVDA reads `aria-posinset` and `aria-setsize` the same way (`noteSetAttrs`): loosely, so `aria-setsize="7a"` is 7, with `aria-posinset` below 1 as 1 and `aria-setsize` below 1 as -1, as Blink's `AriaIntAttribute` does, instead of dropping them
  - Without these attributes VoiceOver keeps its own count of the items, taken from the DOM as before (options each wrapped in a `<div>` "1 of 1", a menu's items per kind, a flattened tree's siblings, a `<dl>`'s `<dt>`s): Chromium leaves the attributes out for plain items on purpose ("Exposing computed values for plain HTML items (e.g. <li>) causes VoiceOver to use its ARIA code path instead of its native children-counting logic"), so giving VoiceOver Chromium's numbers everywhere would be wrong
  - NVDA changes only there. `TestOrderedSetVoiceOverAria` and new cases in `TestE2ENVDAPosition` cover it; the README's VoiceOver wording section and the comments in `preset/state.go` and `session/orderedset.go` are updated

## [0.263.0] - 2026-12-11

### Added
- `NVDASettings.Gestures` binds NVDA's mouse wheel scripts, mouseScrollUp, mouseScrollDown, mouseScrollLeft and mouseScrollRight (`globalCommands.py`, `SCRCAT_MOUSE`, no key by default), so an agent can trigger scroll-driven loading as an NVDA user with such a binding would. Until now validation rejected them as an "unknown script"
  - Each turns the mouse wheel one notch where the pointer is, the point the hover action and NVDA+Numpad Slash leave (`mouseHandler.scrollMouseWheel` with ±`WHEEL_DELTA`): a CDP `Input.dispatchMouseEvent` of type `mouseWheel` there, `deltaY` 100 down and −100 up, `deltaX` 100 right and −100 left (NVDA injects ±120, Chromium on Windows makes a notch 100 px with its default 3 lines; it turns Windows' vertical wheel round). NVDA says nothing itself, as its injected wheel event is ignored and the pointer doesn't move; what the page does (a scroll listener filling a live region) is heard as any page change. The action's result says whether the page scrolled there, or that nothing did
  - Input help says their descriptions word for word ("Scroll down at the mouse position"); none is `speakOnDemand`
- activateBrailleSettingsDialog ("Shows NVDA's braille settings") and activateInputCompositionDialog ("Shows NVDA's input composition settings") are bindable too: they open NVDA's settings dialog on the Braille or Input Composition panel, none of whose controls is simulated, focus on the categories list, as NVDA+Control+W's Magnifier panel

### Changed
- Binding NVDA's other unassigned global scripts fails with why they aren't simulated instead of "unknown script": activateDefaultDictionaryDialog, activateVoiceDictionaryDialog and activateTemporaryDictionaryDialog ("speech dictionaries aren't simulated"), activateSpeechSymbolsDialog ("the symbol pronunciation dialog isn't simulated"), activateInputGesturesDialog ("the Input Gestures dialog isn't simulated"), activateAddonsManager ("the Add-on Store isn't simulated"), startWxInspectionTool and openUserConfigurationDirectory ("NVDA's developer tools aren't simulated")
- VoiceOver doesn't change: the bindings are NVDA's only, and VoiceOver hears a wheel's effect on the page only as any page change
- `TestValidateNVDASettings`, `TestSettingKeysGlobalGestures`, `TestInputHelp`, `TestE2ENVDACustomGlobalGestures` (J bound to mouseScrollDown on a tall page with a scroll listener: the page scrolls, its live region is heard, NVDA says nothing of its own, input help says the description) and `TestE2ENVDACustomGlobalGesturesReports` (the Braille and Input Composition panels) cover it; the README and `agent/SCREEN_READER.md` are updated

## [0.262.1] - 2026-12-11

### Fixed
- NVDA+F3 and NVDA+Shift+F3 finding nothing no longer open NVDA's "0 matches" message box: NVDA says "No next occurrence" or "No previous occurrence", as NVDA 2027.2 does (changes.md, #7422: `script_findNext` / `script_findPrevious` call `doFindText(..., shouldUseNotFoundDialog=False)`, whose not-found branch is a `ui.message`). Before, a blind user heard "0 matches dialog text … not found OK button", had to dismiss a box real NVDA never opens, and the keys that followed went to it
  - `doFind` (`session/find.go`) picks the message box or `ui.message` by `fromDialog` (as NVDA's `shouldUseNotFoundDialog`): NVDA+F3 / NVDA+Shift+F3 leave the cursor and the mode alone, open no window, speak the message through `nvdalocale` (English when a locale lacks it), and the result says NVDA found nothing and the cursor stayed. The text and its case sensitivity are still remembered, and the history updated while Keep search history is on. The Find dialog's OK (Enter) keeps the "0 matches" box as before
  - The scripts aren't `speakOnDemand`: in on-demand speech mode the message is silent, in beeps mode one beep. With skim reading in say all it is still spoken and say all goes on from the cursor (`TestE2ESkimReading`), as `doFindText`'s not-found branch doesn't look at `willSayAllResume`
  - VoiceOver is unaffected: these keys are NVDA browse mode scripts, and VoiceOver hears none of NVDA's speech. Chrome's find bar is unchanged
- `TestE2EFind` now expects the messages (NVDA+T then reporting the page's title, the next key reaching the document), reaches the "0 matches" box through the dialog's Enter, and covers on-demand and beeps modes. The `session/find.go` doc comment, the README's Find section, the agent's guide (`agent/render.go`) and `agent/SCREEN_READER.md` are updated

## [0.262.0] - 2026-12-11

### Added
- VoiceOver's Web › Navigation "Always allow keyboard commands to navigate websites" (Apple: "Some websites use keyboard commands for specific purposes, such as using an arrow key to jump to another item, which causes the commands to be unavailable for navigating text on the website"). Until now Quick Nav always took its keys: with arrow-key Quick Nav on, ArrowDown in a list box, grid, menu, tree or `role="application"` never reached the page
  - With the setting off (taken as the default: Apple states none, and its wording makes it an opt-in; low confidence), Quick Nav leaves a key to the page while focus (or the widget holding the active descendant) is in a widget that handles it itself: every Quick Nav key, letters too, in a `role="application"` (Chromium's `AXWebApplication` subrole), and the single arrows (Shift+Left / Shift+Right too) in a list box, grid, tree grid, tree, menu, menu bar, tab list, radio group, slider, spin button or combo box. Apple doesn't say how VoiceOver tells such a site, so the roles are an inference, low confidence, kept in one table (`voKeyWidgetRoles`, `session/voweb.go`). The key reaches NVDA and the page as with Quick Nav off, VoiceOver's speech not cut off: ArrowDown in a list box moves its selection and both readers say the new option, while ArrowRight on a paragraph still moves the VoiceOver cursor. Two arrows together and VO keys stay VoiceOver's
  - With it on, Quick Nav takes its keys everywhere, as before ("websites that use keyboard commands may not function as expected")
  - preset field `VoiceOverAlwaysAllowKeyboardNav` and `session.SetVoiceOverAlwaysAllowKeyboardNav`, which `Run` passes on; the agent's prompt names it when on (`voiceOverWebDiffGuide`), and its Quick Nav guide and the Quick Nav results say what reaches the page
  - NVDA doesn't change: in focus mode it already hands these keys to the page, and hears the page's reaction as with Quick Nav off
- `TestVoiceOverQuickNavLeavesKey`, `TestValidateCustom` (the setting on), `TestVoiceOverWebNavigationInPrompt`, `TestE2EVoiceOverArrowQuickNav` (ArrowDown in an ARIA list box heard by both readers, the setting on moving by the rotor instead) and `TestE2EVoiceOverSingleKeyQuickNav` (a letter in a `role="application"` reaching the page, kept with the setting on) cover it; the README and `agent/SCREEN_READER.md` are updated

## [0.261.0] - 2026-12-11

### Added
- Chrome's find bar and its native context menu, as NVDA reads them on Windows (`session/chromeui.go`). Until now Control+F reached the page as a plain key and nothing happened, and the Applications key and Shift+F10 only reached the page: a blind NVDA user heard silence where they expect Chrome's UI, and an agent couldn't tell whether a page's own context menu suppresses Chrome's or coexists with it
  - `press` performs Control+F (IDC_FIND), F3 / Control+G (next match) and Shift+F3 / Control+Shift+G (previous), none reserved: the page can cancel them, as in Chrome. NVDA+Control+F in focus mode, which reaches the page as Control+F, opens the find bar too. The bar is a native text field simulated with the JavaScript prompt's field machinery (`jsFieldKey`): NVDA says "Find", "edit" and the last search, "selected …" (or "blank"); typing is echoed and searches the page as it goes, and NVDA hears the match count label's accessible name as it changes ("1 of 3", shown "1/3", or "No results"), as Chrome's polite announcement of the label's name has it. Enter / F3 / Control+G go to the next match, Shift+Enter / Shift+F3 / Control+Shift+G to the previous, wrapping. Escape closes it as Chrome ends the find session: the match left as the page's selection (or a focusable element holding it, a link, focused), NVDA speaking focus back in the document. Up, Down, PageUp, PageDown and Control+Home / End go to the page (its focus cleared first, as Chrome forwards them) with the bar keeping focus and NVDA saying nothing; Control+Enter closes the bar and clicks a link holding the match (the last search is kept). The page gets no other keys meanwhile, NVDA's keys are focus mode's and its report commands report the field. Searching covers the top document's rendered text only, without highlighting
  - The Applications key (Shift too) and Shift+F10 (browse mode still focusing the element at its cursor first) open Chrome's context menu when the page cancels neither the key's keydown nor the `contextmenu` event Chromium fires: a link's, a text field's, a selection's or the page's menu, its first enabled item focused. Focus entering the menu cancels NVDA's speech (`event_focusEntered`), and NVDA says the item as a focused menu item: its name with the accelerator Chrome shows, then its access key ("Back Alt plus Left Arrow", "b"). Arrows, Home, End, access letters, Enter and Escape work; Escape gives focus back where it was, NVDA speaking it as focus returning to the document, without bouncing back to browse mode from the menu (NVDA 2027.2, #18670). Back, Forward, Reload, Copy, Paste and Open link in new tab (a background tab) do what Chrome does; the other items close the menu and say they aren't simulated. A page that cancels `contextmenu` gets no Chrome menu, and the result says so
  - Chrome's strings (the find bar's name, the match count's wording, the menu items, mnemonics and accelerators) aren't in the chromium reference: they are low to medium confidence, kept in one table (`chromeUIWords`, `chromeMenus`)
  - VoiceOver doesn't change: it hears nothing of the find bar or the menu, the Mac's Command+F and Command+G aren't bound, and VO+Shift+M still only sends the page's `contextmenu` event
- `TestBrowserKey` (the new keys, near misses, the Mac's find keys unmatched), `TestChromeUI` (the menus' table, enabled items, NVDA's menu item and find bar speech, the menu's keys, NVDA's keys there), `TestOneKeyPassThrough`, `TestInputHelp`, and the new `TestE2EChromeFindBar` (Control+F, typing, the match count, F3, Enter, Shift+F3, Control+Shift+G, Escape leaving the match selected, the last search shown again, NVDA+Control+F in focus mode) and `TestE2EChromeContextMenu` (Shift+F10 on a link, the arrows, Escape back in browse mode, the Applications key and Open link in new tab, a page cancelling `contextmenu` getting no menu) cover it; `TestE2EPassThroughKeys` and `TestE2EFindFocusMode` now expect Chrome's menu and find bar. The README and `agent/SCREEN_READER.md` are updated

## [0.260.0] - 2026-12-11

### Added
- Activating an `<input type="file">` (Enter or Space in focus mode, Enter or Space in browse mode, a click) opens a simulated Windows "Open" dialog that NVDA reads, so an upload flow can be tested at last. Until now no `filechooser` listener existed: headless Chromium opens no picker, so "Choose File" said nothing and no file could be uploaded
  - Playwright's `filechooser` event, registered on each page the announcer attaches to, is held in the JavaScript dialogs' gate (`session/filechooser.go`): keys and `type` go to the dialog, other page actions fail, and the action that opened it says it is open and how to use it
  - NVDA says "Open", "dialog", then the focused File name field as an editable combo box ("File name:", "combo box", "blank"); typing is echoed with its edit field rules; Tab / Shift+Tab go round File name, Open and Cancel; Enter or Open picks the file named there with `FileChooser.SetFiles`: a plain artifact name read only through the artifacts directory's `os.Root`, several in double quotes for a `multiple` input. A missing name speaks Windows' "File not found" message box and stays in the dialog; Escape or Cancel closes it (the input's `cancel` event fires). Closing it NVDA speaks the page's focus again, then the page's `change` / `input` reaction is heard. NVDA+T says "Open"; input help, sleep mode and NVDA+F2 behave as in a JavaScript dialog. The Windows strings are low confidence, kept in one table
  - The files picked together must be under 50 MB (Playwright refuses buffers that add up to 50 MB or more): Open refuses a larger pick while the dialog is still open, rather than closing it and failing afterwards; a symlink out of the artifacts directory is refused
  - An `<input webkitdirectory>` would open Chromium's folder picker, not the Open dialog; it is not simulated, so nothing opens for it (Playwright takes only a directory path there), and its `cancel` event fires, as when the browser's own picker is dismissed
  - VoiceOver's speech doesn't change: it says nothing of the dialog and hears only the page's reaction afterwards. Without an announcing preset nothing opens, as before
- `TestFileChooser` (names, reading through the artifacts root, NVDA's wording, keys), `TestReadUploadTotalBudget` (the 50 MB total) and `TestE2EFileChooser` (Space, Enter in browse mode and a click opening it, typing and Enter uploading an artifact with the page's reaction heard, a missing name's message box, Escape and Cancel, two files for a `multiple` input, a folder input opening nothing and firing `cancel`, VoiceOver silent) cover it; the README and `agent/SCREEN_READER.md` are updated

## [0.259.0] - 2026-12-11

### Added
- `press` now performs Chrome's Windows keys that take focus out of the page or open a tab, which until now reached the renderer, where no browser shortcut fires, so nothing happened and nothing was said. A blind NVDA user opens an address with Control+L / Alt+D, typing and Enter, and `Blind()` has no `goTo`
  - Control+L and Alt+D focus the address bar; F6 / Shift+F6 go between the address bar and the page (the only panes simulated); Control+T opens a new tab on the New Tab page (about:blank here) with focus in its address bar; Control+Shift+T reopens the tab closed last (its address, as a new last tab); Alt+Home goes to the home page, taken as the New Tab page, focus in the address bar. Control+N and Control+Shift+N say in the result that a new window isn't simulated. Control+T, Control+Shift+T and the new window keys are reserved; the page can cancel Control+L, Alt+D, F6 and Alt+Home, as back and reload
  - The address bar (`session/omnibox.go`) is one native text field holding the page's address, simulated with the JavaScript `prompt()` field's machinery (`jsFieldKey`, `jsFieldCaret`). Focusing it selects all, and NVDA says "Address and search bar" (Chromium's name), "edit", "selected <url>" (`speech.getPreselectedTextSpeech`). Typing, Backspace, Delete and the caret keys are echoed with NVDA's editing speech; Enter goes to the address if it is an absolute http(s) address or about:blank (never relative to the page, as in Chrome's omnibox; anything else would be a search, not simulated, and focus stays), heard as `goTo`'s page load; Escape restores the address, and with nothing to restore (or F6) focus goes back to the page, spoken as focus returning to the document (`returnToDocument`, which NVDA's own windows closing over the address bar now bring back to it)
  - NVDA has no browse mode document there: focus mode's keys, no quick navigation, input help describing keys as in focus mode; its report commands report the field. Input help (NVDA+1) names the new keys without acting; one-key pass-through (NVDA+F2) and sleep mode send them on to Chrome as its other keys. The action's result says what happened (`Chrome focused its address bar (…)`)
  - VoiceOver doesn't change: it hears nothing of the address bar, only the page load after Enter, and the Mac's Command+L, Command+T … are not added
- `TestBrowserKey` (each new key, near misses, and the Mac keys staying unmatched), `TestInputHelp`, `TestOneKeyPassThrough` and the new `TestE2EAddressBar` (Control+L's speech, typing an address and Enter loading it, F6 and Escape back to the page, VoiceOver silent, Control+T then Control+W, Control+Shift+T reopening the closed tab, Alt+Home focusing the empty address bar, Control+N) cover it; the README's "Chrome's own keys" and `agent/SCREEN_READER.md` are updated

## [0.258.0] - 2026-12-11

### Added
- The VoiceOver cursor scrolls each item it lands on into view, as VoiceOver asks Chrome to (`AXScrollToVisible`, "scrolling if necessary"; https://codereview.chromium.org/2365263003): best effort, `DOM.scrollIntoViewIfNeeded` on the item's DOM node, or a text run's nearest element (`voScrollToItem` in `session/voiceover.go`). It does for every item keyboard focus doesn't follow onto (`focus()` scrolls those): VO+ArrowRight / VO+ArrowLeft and their Shift forms, VO+Home / VO+End, VO+ArrowUp / VO+ArrowDown, rotor and Item Chooser jumps, Quick Nav, the VO+Command find commands, VO+F / VO+G, VO+J, web spots, hot spots, frames, auto web spots, table cell moves, VO+Shift+PageDown / PageUp, VO+Command+PageDown / PageUp, VO+Shift+Fn+F4, VO+Shift+Fn+F5, and each item VO+A or a page's auto-speak reads (a frame is drawn after each that scrolled, awaited only then, so observers fire for every item without a wait per item). Before, only the mouse pointer commands scrolled, so reading a long page never scrolled it: `IntersectionObserver` and scroll-driven lazy loading never fired. It moves no focus, clicks nothing and says nothing; VO+Shift+W now reads what is in view after the cursor's last move. NVDA is unchanged
- `TestE2EVoiceOverCursorScrollsIntoView` and `TestE2EVoiceOverReadAllScrollsEachItem` cover it; the README's VoiceOver cursor and VO+Shift+W bullets are updated

## [0.257.0] - 2026-12-11

### Added
- NVDA's Windows OCR settings (`[uwpOcr]`): `NVDASettings.OCRLanguage` (`language`, one of `preset.NVDAOCRLanguages`, `en-US` alone; "" by default, set to `en-US` by NVDA+R as `getConfigLanguage` does), `OCRAutoRefresh` (`autoRefresh`, off) and `OCRAutoSayAllOnResult` (`autoSayAllOnResult`, off), which `preset.Validate` checks. With the defaults, NVDA+R's Result document is as before
  - Automatic say all on result: as the Result first gets focus, after "Result", "document" and its first line, say all reads it from the caret to its end (`event_gainFocus`'s `readText(CURSOR.CARET)`)
  - Automatic refresh (`RefreshableRecogResultNVDAObject`): the same rectangle is recognised again once after each later action, a `wait` included (`session.Perform` calls `recogAutoRefresh`; the simulation has no 1500 ms timer), while the Result has NVDA's focus, the cursor kept. LiveText speaks the lines not in the old text, with report dynamic content changes on, dropping a single new line of one character. NVDA+F5 says "The result of content recognition is already automatically updated"; a failed refresh says "Refresh of recognition result failed" and stops. A Result whose focus went to one of NVDA's windows drops the recognition due and those after it, as `_recognize` does; a message window closing gives it the focus back, LiveText watching again, but the automatic refresh has stopped (nothing is recognised or spoken until it is toggled off and on, or NVDA+R is used again). NVDA's LiveText diffs by character (`diff_match_patch`), so for a line changed in part it speaks only the inserted text, where the simulation speaks the whole line
- `cycleOcrLanguage` ("English (United States)", `getLanguageDescription`'s name) and `toggleAutomaticRefreshOfRecogResult` ("Automatic refresh enabled" / "Automatic refresh disabled"; in a Result with the focus it schedules a recognition either way, LiveText only starting at the Result's next focus), both unbound, bind through `NVDASettings.Gestures`, and `activateWindowsOCRSettings` ("Shows NVDA's Windows OCR settings") opens the Windows OCR panel; `preset.Validate` no longer refuses them
- The settings dialog's Windows OCR panel has `UwpOcrPanel`'s controls: Recognition language (English (United States)), Periodically refresh recognized content and Automatically say all on result. OK writes all three, as its `onSave` does
- `TestE2ENVDAOcrSettings`, `TestRecogLiveText`, `TestRecogAutoRefreshFocus` and new cases in `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestSettingKeysGlobalGestures`, `TestSettingsPanel`, `TestSettingsPanelTabOrder`, `TestE2ENVDAOcr`, `TestE2ENVDACustomGlobalGestures` and `TestE2ENVDASettingsPanels` cover it. The README's content recognition, settings dialog, settings and global gestures sections and the agent guide (`agent/SCREEN_READER.md`) are updated. VoiceOver is unchanged

## [0.256.0] - 2026-12-10

### Added
- `press` now performs Chrome's Mac keys, for the VoiceOver user (VoiceOver on macOS with Chrome), as it already did the Windows ones. Until now every Command (Meta) key was turned away, so the VoiceOver user couldn't go back, reload, close a tab or switch tabs with the keys they know, and `Blind()` has no `goTo`
  - From Chrome's `accelerators_cocoa.mm`: `Command+[` / `Command+]` go back / forward, Command+R reloads, Command+Shift+R reloads ignoring the cache, Command+W closes the tab. From `global_keyboard_shortcuts_mac.mm`: `Command+Shift+]` / `Command+Shift+[` and Command+Option+ArrowRight / ArrowLeft go to the next / previous tab, Command+1 … 8 and the keypad's digits to that tab, Command+9 to the last one. Command+ArrowLeft / ArrowRight go back / forward as Chrome's delayed shortcuts, which web content handles first: in a text field they stay the field's caret move. Control+Tab, Control+Shift+Tab and Control+PageDown / PageUp are the same keys as on Windows. Chrome's interface is English, so back and forward aren't swapped as in a right-to-left locale
  - Command is written `Meta+` (or `Command+` / `Cmd+`, pressed on the page as Meta). `Command+R` is no longer read as Command+Shift+R: as after Control, a capital after Command is just the key's name
  - Command+W and the tab keys are reserved; back, forward, the reloads and Command+1 … 9 can be cancelled by the page's keydown, as for the Windows keys
  - What VoiceOver keeps still comes first: VO keys (VO+Command+[ …), Command+letter while fast searching is on outside a text field, and every key while its rotor, Find field (Command+Backspace), label field, keyboard help, VO lock or scroll mode has them. Command+A is not taken by press (on a Mac host it stays the page's select-all)
  - VoiceOver hears what it hears for the Windows keys: its page load ("<title>", "HTML content") or tab switch. NVDA's behaviour doesn't change: it binds none of these keys and hears only the page load or tab switch, as for `goTo` / `tabSwitch`
- `TestBrowserKey` (each Mac key, and Command keys that stay unmatched: Command+A, VO+Command+[, Command+Control …) and `TestE2EBrowserKeys` (Meta+BracketLeft going back with VoiceOver's "Doc", "HTML content", Meta+ArrowLeft kept by a text field, Meta+r reloading, Meta+Alt+ArrowRight switching tab, Meta+w closing one) cover it; the README's "Chrome's own keys" and `agent/SCREEN_READER.md` are updated

## [0.255.0] - 2026-12-10

### Added
- VoiceOver's scrolling (`session/voscroll.go`), until now not simulated:
  - VO+Shift+S ("Interact with scroll bars", Apple's interaction commands; the procedure of vo2702) starts scrolling: Chromium gives VoiceOver no scroll bars for a web page's native scrolling, so what it scrolls is this project's mapping, the document or the nearest scrollable ancestor of the VoiceOver cursor's item when it is in one (low confidence). VoiceOver says "Scrolling" (low confidence, in `voWords`: Apple prints no words). The arrow keys scroll (40 pixels), PageUp / PageDown a page vertically, Shift+PageUp / Shift+PageDown a page horizontally, silently, with `(sound: boundary)` when it can't scroll any farther; Escape or Fn+Tab stops. Other VoiceOver commands are unavailable meanwhile: every key (a type action's characters too) goes to VoiceOver and reaches neither NVDA nor the page, as the rotor's keys, and the scrub gesture is Escape. It is in the Commands menu under Interaction and in keyboard help (VO+K)
  - Trackpad Commander's three-finger flicks scroll the page one viewport: down / up for `threeFingerFlickDown` / `threeFingerFlickUp` ("scroll one page"), right / left for `threeFingerFlickRight` / `threeFingerFlickLeft`, as "Scroll gesture moves content instead of scroll bar" is by default (off). `(sound: boundary)` where the page can't go further; the "not simulated" result is gone
  - The three-finger tap says the scroll page, "Page N of M" (N = floor(scrollTop / clientHeight) + 1, M = ceil(scrollHeight / clientHeight), N = M once scrolled to the end, and the same for X / Y), with " and Horizontal page X of Y" only when the document scrolls sideways (Apple's example; medium confidence, in `voWords`), instead of running VO+Shift+W
- NVDA's behaviour doesn't change: it hears only what the page does when it scrolls. `TestE2EVoiceOverTrackpadCommander` (a tall page: flicks, the tap, VO+Shift+S with PageDown to the boundary), `TestE2EVoiceOverHelpMenus`, `TestVOTrackpadCommands`, `TestVoiceOverKeys` and `TestParseKeyVoiceOver` cover it; the README's interaction commands and Trackpad Commander list and `agent/SCREEN_READER.md` are updated

## [0.254.0] - 2026-12-10

### Added
- NVDA+Control+U (`activateAudioSettingsDialog`) and NVDA+Control+W (`activateMagnifierSettingsDialog`) open NVDA's settings dialog on its Audio and Magnifier panels ("NVDA Settings: Audio (normal configuration)"), no longer "NVDA command not simulated". The Magnifier panel has none of its controls (the magnifier isn't simulated), so focus starts on the categories list, as for the other panels without controls
- The Audio panel has `AudioPanel`'s controls, in NVDA's order and with its labels: "Audio output &device:" (inert, "Default output device" alone), "Audio d&ucking mode:" (the mode NVDA+Shift+D cycles), "Volume of NVDA sounds follows voice volume" (inert, off), "Volume of NVDA sounds" (inert slider, 0 to 100, disabled while it follows the voice's), "&Sound split mode:" (all eight states: the state NVDA+Alt+S cycles), "&Modes available in the 'Cycle sound split mode' command:" (a check list: the modes NVDA+Alt+S cycles through, `includedSoundSplitModes`, until now fixed at NVDA's default 0, 2, 3) and "Time to &keep audio device awake after speech (seconds)" (inert spin control, 0 to 3600, 30). OK writes them all, as `AudioPanel.onSave` does; with no sound split mode checked it refuses with NVDA's "Invalid configuration" message box ("At least one sound split mode has to be checked."), the dialog checking the panels shown in the order they were shown (`_validateAllPanels`). NVDA+Control+C saves and NVDA+Control+R reverts the modes with the ducking mode and sound split state
- New `preset.NVDAInertSettings`: `NVDAAudioOutputDevice`, `NVDASoundVolumeFollowsVoice`, `NVDASoundVolume`, `NVDAAudioAwakeTime`, with configSpec's defaults
- NVDA+Control+S (`activateSynthesizerDialog`, Select Synthesizer) stays not simulated, its result now saying why: the dialog lists the synthesizer drivers installed and switches NVDA's synthesizer, and the simulation knows only the OneCore voices it speaks with
- VoiceOver hears none of it. `TestSettingsPanel`, `TestSettingsPanelTabOrder`, `TestSettingsPanelInert`, `TestE2ENVDASettingsPanels`, `TestE2EGlobalInfoCommands` and `TestNVDADefaultsConfigSpec` cover it; the README's NVDA settings and Keys sections and `agent/SCREEN_READER.md` are updated

## [0.253.0] - 2026-12-10

### Added
- NVDA's "Keep search history" setting (`virtualBuffers.findHistory`, a BoolFlag feature flag whose default is enabled), until now left out: `preset.NVDASettings.FindHistory` (on in `NVDADefaults`), with `preset.NVDAFindHistory` / `SetNVDAFindHistory` keeping Default (Enabled) and Enabled apart as `UnicodeNormalization` does. Each of its three values passes `preset.Validate`
  - The Browse Mode panel (NVDA+Control+B) has NVDA's "&Keep search history" `FeatureFlagCombo` (Default (Enabled), Disabled, Enabled) where NVDA has it, after "Trap all non-command gestures from reaching the document". NVDA+Control+C saves it and NVDA+Control+R reverts it
  - With it Disabled, NVDA's Find dialog (NVDA+Control+F) gives a plain edit (`wx.TextCtrl`, cursorManager's `FindDialog.__init__`): "Find dialog Type the text you wish to find edit", with no combo box. The field still holds the text searched for last, selected. ArrowUp / ArrowDown recall nothing: they speak the field's text, or "blank" when it is empty, as NVDA's line movement does in a plain edit. A search isn't added to the history (`doFindText`), but the history keeps what it had, back when the setting is. The field stays as the setting was when the dialog opened. The default doesn't change, and neither does VoiceOver's own find history
  - `TestE2EFind`, `TestAddFindHistory`, the new `TestFindFieldHistorySetting` and `TestFindPlainEditArrowSpeech`, `TestSettingsPanel`, `TestSettingsPanelTabOrder`, `TestE2EBrowseModeSettings`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec` and `TestSetNVDASettings` cover it. The README's Find and Browse Mode panel sections are updated, Keep search history is gone from the list of controls left out, and the agent's prompt says when a preset turns history off

## [0.252.0] - 2026-12-10

### Added
- NVDA's screen curtain (NVDA+Control+Escape, globalCommands' `script_toggleScreenCurtain`; `session/screencurtain.go`), before "NVDA command not simulated". Nothing visible changes; NVDA says and plays what it would:
  - With the curtain off and `screenCurtain.warnOnLoad` on (its default), NVDA opens its modal warning dialog (`WarnOnLoadDialog`), one of its own windows: Windows' asterisk sound ("(sound: asterisk)", a WARNING dialog's `MessageBeep(MB_ICONASTERISK)`), then "Warning dialog Enabling Screen Curtain will make the screen of your computer completely black. Ensure you will be able to navigate without any use of your screen before continuing. Do you wish to continue? No button Alt plus N". Its "Always show a warning when enabling Screen Curtain" check box, Yes and No (focus on No, the default) take Tab, Space, Enter, Alt+S, Alt+Y and Alt+N; Escape does nothing (no fallback action). Yes stores the check box in `warnOnLoad`, gives the focus back and says "Temporary Screen curtain, enabled until next restart" (pressed once) or "Screen curtain enabled" (pressed twice); No says nothing more. The key pressed again with the dialog open reads it again
  - With the curtain on the key says "Screen curtain disabled"; a third or later press repeats the last outcome; with `warnOnLoad` off NVDA enables at once, and a quick second press over a temporary curtain makes it persist ("Screen curtain enabled", no sound)
  - The key works in NVDA's other windows (the Elements List, menus, message boxes) as a global command, the dialog taking the arrows like Tab and Shift+Tab; the sounds are never cut off by speech; the configuration results list the screen curtain.
  - The toggle sounds ("(sound: screen curtain on)" / "(sound: screen curtain off)", `playToggleSounds`) play in every speech mode; the messages are silent in on-demand speech mode. NVDA+R's Result doesn't refuse it: NVDA refuses only for a self-refreshing result (`recogUi._shouldBlockScreenCurtainEnable`), and Windows OCR's automatic refresh is off
  - The curtain is in NVDA's configuration as NVDA keeps it (a persisted curtain and `warnOnLoad`, not a temporary curtain): NVDA+Control+C saves it, and a configuration reset turns off a curtain the configuration doesn't have enabled, with its sound. NVDA+N is blocked while the dialog waits for an answer
- The unbound `reportScreenCurtainState` script (speakOnDemand, "Reports the state of the screen curtain.") is one of the global scripts `NVDASettings.Gestures` can bind (`preset.NVDAGlobalScripts`), no longer refused by `preset.Validate`
- VoiceOver hears none of it. `TestE2EGlobalInfoCommands`, `TestE2ENVDAOcr`, `TestSettingKeysGlobalGestures`, `TestValidateNVDASettings` and `TestInputHelp` cover it; the README's Keys section ("Bound, but not simulated", the NVDA windows), saved configuration and Gestures sections, and `agent/SCREEN_READER.md` are updated

## [0.251.0] - 2026-12-10

### Added
- NVDA's menu (NVDA+N, globalCommands' `script_showGui`; `session/nvdamenu.go`), before only described for input help and otherwise "NVDA command not simulated". It is NVDA's own window, built as `SysTrayIcon.__init__` builds it for an installed copy (Preferences: Settings..., Speech dictionaries with its three dictionaries, Punctuation/symbol pronunciation..., Input gestures...; Tools: View log, Speech viewer, Braille viewer, Add-on store..., Python console, Create portable copy..., Run System Accessibility Repair Tool..., Reload plugins; Help; Configuration profiles..., Revert to saved configuration, Reset configuration to factory defaults, Save configuration; Donate; Exit), its labels and access keys through `nvdalocale`:
  - NVDA says "NVDA menu" as it opens, then each item as a focused menu item: its name, "subMenu" for a submenu, "not checked" for the Speech viewer and Braille viewer, its access key ("Preferences subMenu P")
  - ArrowUp / ArrowDown (wrapping), Home / End move; ArrowRight / Enter open a submenu on its first item; ArrowLeft / Escape close one; Escape closes the menu, back in the page or the NVDA window it was over; access letters choose an item
  - Settings... opens the settings dialog on General, View log the Log Viewer (NVDA+F1's entries), Revert to saved configuration and Save configuration run NVDA+Control+R's and NVDA+Control+C's logic, and Reset configuration to factory defaults resets and opens NVDA's "Factory Defaults Restored" message box (`FactoryResetUndoDialog`: OK keeps the defaults, Undo or Escape says "Factory reset undone. Previous configuration restored."). The other items close the menu, and the result says they aren't simulated
- NVDA's Exit dialog (NVDA+Q, `script_quit`, and the menu's Exit; `gui/exit.py`'s `ExitDialog`, "Exit NVDA"): its "What would you like to do?" combo box (Exit, Restart, Restart with add-ons disabled and debug logging enabled, Restart with debug logging enabled), OK and Cancel. Cancel (Escape) goes back where focus was; OK doesn't end the session or restart, the result saying what NVDA would have done. With the General panel's "Show exit options when exiting NVDA" off, NVDA+Q says nothing and the result says NVDA would have exited
- NVDA+N and NVDA+Q work from NVDA's own windows (the Elements List, Find dialog, settings dialog, Log Viewer and message windows, which stay open under them), and while a modal message box waits for an answer (the Find dialog's "0 matches", a settings dialog's message box, "Factory Defaults Restored") NVDA+N only says "Action unavailable while a dialog requires a response" (`blockAction.when(MODAL_DIALOG_OPEN)` on `script_showGui`); NVDA+Q has no such block, so it says nothing there and the result says that opening the Exit dialog over the box isn't simulated. In the Exit dialog's choice a letter picks the next choice starting with it. NVDA's global commands that don't look at the page and its report commands work in the menu, the Exit dialog and the message box as in NVDA's other windows. VoiceOver hears none of it; input help still only describes both keys
- `TestE2ENVDAMenu` and `TestE2ENVDAMenuOverWindows` cover them; the README's Keys section (NVDA menu, Exit dialog, "Bound, but not simulated"), saved configuration and General panel, and `agent/SCREEN_READER.md` are updated

## [0.250.0] - 2026-12-10

### Added
- NVDA's global commands run in NVDA's own Elements List (NVDA+F7), Find dialog (NVDA+Control+F) and its "0 matches" message box, and settings dialog (NVDA+Control+G / V / K / M / O / B / D, and the message boxes it opens), ordinary wx windows where `globalCommands` run as anywhere (`session/nvdawindow.go`). Before, every NVDA+ key was answered "…isn't simulated there":
  - The global commands that don't look at the page (`windowGlobalKeys`: NVDA+X, NVDA+Control+X, NVDA+C, NVDA+End, NVDA+F12, NVDA+S, NVDA+Shift+B, NVDA+Control+F1, NVDA+Shift+D, NVDA+Alt+S, NVDA+2 … 7, P, U, M, NVDA+Control+C and NVDA+Control+R) work as they do in a browseable message (NVDA+X pressed twice, which would open a message window over the dialog, isn't simulated there: it says so and changes nothing); NVDA+Control+F1 names NVDA's own app module ("nvda.exe") there. A quick navigation script the user bound one of them to doesn't run there, with no browse mode document
  - The report commands answer at the window's focused control: NVDA+Tab says it (`preset.NVDAReportFocus`, a query, a tree item's level placed by NVDA's `oldTreeLevel`; pressed again spelled, a third time with character descriptions), NVDA+T the window's title ("Elements List", "Find", "0 matches", or `_getDialogTitle`'s "NVDA Settings: <panel> (normal configuration)", a message box's own; pressed twice spelled, three times copied), NVDA+Up arrow an edit's text (the Elements List filter, the Find field, a spin control) or another control's first line of text, its name and value (`script_reportCurrentLine`'s `POSITION_FIRST`, `basicText`), NVDA+Shift+Up arrow an edit's selection ("the selected", a spin control's number as focus selects it) or "No selection" (its fourth press, the selection in a window, isn't simulated: the result says so). They speak in on-demand speech mode too
  - NVDA+Space, the browse mode keys and NVDA's other commands still do nothing there (the window has no tree interceptor), and no key reaches the page. VoiceOver hears none of it, as before
- `checkNVDAWindowGlobals` (shared by `TestE2EElementsList`, `TestE2EElementsListSearch`, `TestE2EFind`, `TestE2ENVDASettingsPanels` and `TestE2EBrowseableGlobals`) and new cases in `TestSettingsPanel` cover it; the README's Elements List, Find and settings dialog sections and `agent/SCREEN_READER.md` are updated

## [0.249.0] - 2026-12-10

### Added
- VoiceOver's window and app orientation commands (Apple's orientation commands, https://support.apple.com/guide/voiceover/cpvokys03/mac; `session/voorient.go`):
  - VO+Fn+F1 ("Hear a summary of open apps") says "Google Chrome" and its window count ("1 window"); VO-Fn-F1-F1 ("Open the Application Chooser") opens an Application Chooser with that one app
  - VO-Fn-F2-F2 ("Open the Window Chooser to access open windows and system dialogs") opens a Window Chooser listing the simulated Chrome window by the title VO+Fn+F2 says, filtered, moved and closed as the Hot Spot Chooser is; Return keeps the window, saying nothing
  - VO+Fn+Command+F2 ("Hear the dimensions of the current window and the section of the screen where it's located") says the browser window's width and height in points and its ninth of the screen, worded as VO+Fn+Command+F3 ("width 1280, height 720", "center of the screen"); pressed twice its top left, worded as VO-Fn-F5-F5 ("x 0, y 0"), and "nothing overlaps it"
  - VO+Shift+Fn+F2 (window to the front) and VO+Shift+Z (save the last phrase and crash log to the desktop) say nothing; the result says why
- The VO keys that leave the browser, VO+D, VO+Shift+D, VO+M, VO-M-M, VO+O, VO+Shift+O, VO+Shift+J, VO+Command+Backslash (navigation, cpvokys04), VO+Shift+K, VO+Fn+F8, VO+Fn+Command+F8 and VO+Question Mark (`VO+?` / `VO+Shift+Slash`; general, cpvokys01), have Apple's descriptions in keyboard help (VO+K) and the Commands menu; pressed, VoiceOver says nothing and the result says the key leaves the browser and isn't simulated, where before it was "VoiceOver command not simulated"
- The Commands menu has an Orientation category after General, following cpvokys03 in its order (all 20 rows: VO+Fn+F1 to F6 with their doubles and VO-Fn-F5-F5-F5, VO+Fn+Command+F2 / F3 with theirs, VO+A, VO+Shift+W, VO+Z, VO+Shift+C, VO+Shift+Z); VO+Fn+F7 stays under General. Their descriptions are Apple's words from that table
- A key pressed twice can be written as one key, as `VO+H+H` is (`VO+Fn+F2+F2`, `VO+Fn+F1+F1`, `VO+Fn+Command+F2+F2`, `VO+Fn+Command+F3+F3`, `VO+Fn+F4+F4`, `VO+Fn+F5+F5`, `VO+Fn+F5+F5+F5`, `VO+M+M`; only the repeats the table lists): it runs as its last press, keyboard help names it as written ("Control-Option-Fn-F2-F2", "Control-Option-Fn-1-1") with its own command, and Return on it in the Commands menu runs its last press
- Apple prints none of the spoken words: "Google Chrome", the window count and the choosers' names are low confidence, kept in `voWords`. These are VO keys: they reach neither the page nor NVDA, and NVDA's feed, repeat counts and cut-off are unchanged. `TestVoiceOverKeysOrientation`, new cases in `TestVoiceOverKeys`, `TestE2EVoiceOverReportCommands`, `TestE2EVoiceOverHelpMenus` and `TestE2EVoiceOverKeysOff` cover them; the README's VoiceOver report commands and help menus sections are updated

## [0.248.0] - 2026-12-10

### Added
- VoiceOver's custom punctuation groups (VoiceOver Utility's Verbosity > Text > Punctuation > Customize, https://support.apple.com/guide/voiceover/vod1f1248b5e/mac): `Preset.VoiceOverPunctuationGroups` (`preset.VoiceOverPunctuationGroup`: a `Name`, a `Base` of `all`, `some` or `none`, and `Entries` of a `Symbol`, an `Action` and a `Replacement`; `session.SetVoiceOverPunctuationGroups`), and `Preset.VoiceOverPunctuation` may name one. A group "will inherit and include the punctuation entries from All, Some, or None": each symbol without an entry is spoken as at its base. An entry's action is Apple's: `replace` says the replacement, set off by spaces as a name ("*" as "star"); `remove` drops the symbol, as None does; `ignore` leaves it unnamed, as written ("Some punctuation you set to Ignore may still be read, depending on the language and voice"; how it differs audibly from Remove is low confidence)
  - It applies wherever the level does: the editing echo, VO+L / P / S, VO+Command+PageDown / PageUp, VO+A and the cursor's moves. VoiceOver's own wording, a single character named alone (VO+C, a character typed), a decimal point, a minus and an emoji sequence keep their wording
  - The Verbosity rotor's Punctuation list (VO+V) offers the groups after None, and selects one for the session
  - `preset.Validate` refuses an empty, duplicate or built-in group name, an unknown base or action, an empty symbol, a letter, digit or white space, one of more than one character (an emoji's variation selector aside) or one repeated in a group, a name with surrounding white space, and Replace without a replacement
  - The agent's prompt (`agent/SCREEN_READER.md` and the punctuation part of the prompt) describes the group in use and names the rotor's groups
- The built-in levels and NVDA (its symbol level and `symbols.dic` processing) are unchanged. New cases in `TestVoiceOverSymbols`, `TestSpeakVoiceOverSymbols`, `TestSpeakVoiceOverSymbolsOwnWording`, `TestVoiceOverEcho`, `TestVoiceOverKeys`, preset's VoiceOverPunctuation validation cases (`TestDescribeAnnouncementSpeechMode`), `TestVoiceOverPunctuationInPrompt`, `TestE2EVoiceOverVerbosityRotor` and `TestE2EVoiceOverEditingEcho` cover each action; the README's punctuation level, editing echo, Verbosity rotor and preset sections are updated

## [0.247.1] - 2026-12-10

### Fixed
- VoiceOver no longer speaks state changes Chromium on macOS never posts it a notification for. When focus stays on the same element (or its active descendant), it says nothing for a new `aria-selected` ("selected" on a tab or option), visited, `aria-current` ("current page"), `aria-haspopup` ("menu pop-up"), required or disabled ("dimmed"): in `BrowserAccessibilityManagerMac::FireGeneratedEvent` (`browser_accessibility_manager_mac.mm`) `ARIA_CURRENT_CHANGED` returns with no notification ("There currently is none"), and `SELECTED_CHANGED`, `ENABLED_CHANGED`, `REQUIRED_STATE_CHANGED` and `HASPOPUP_CHANGED` are among its "Currently unused events on this platform". Checked / unchecked / mixed, on / off, pressed, expanded / collapsed, "invalid data", the value and the name are still said (`voNotifiedStates` in `preset/announce.go`). Changes under the VoiceOver cursor, which use the same wording, follow the same rule
- When the selection of the focused option or tree item (or of the active descendant) toggles in a multi-selectable list box or tree, with neither focus nor active descendant moving, VoiceOver says the item again in full, without the context it already entered ("Pears, selected, 2 of 3"; deselected "Pears, 2 of 3"), as Chromium replaces the focus's native object (`ReplaceNativeObject`, "VoiceOver does not read anything if selection changes on the currently focused object") (`voSelectionReread`). A single-select container, a grid or tree grid (selected rows changed) and a disabled item (it has no selection container) say nothing for it. Only the focus's own toggle is modelled, not a sibling's selection change (range selection, Ctrl+A) while the focus stays selected
- NVDA is unchanged. `TestAnnounceUnnotifiedChanges` and new cases in `TestVoCursorStateSpeech` cover it; `TestAnnounceVisitedCurrentToggle`, `TestAnnounceAllNotSelected`, `TestE2EFieldLiveValidation` and `TestE2ENotSelected` are updated, as are the README's focus speech, VoiceOver wording and changes under the VoiceOver cursor sections

## [0.247.0] - 2026-12-10

### Added
- NVDA's speech Unicode normalization is its three-way feature flag (`featureFlag(BoolFlag)`, default behaviour enabled): `preset.NVDAUnicodeNormalization` / `SetNVDAUnicodeNormalization` give and set it as `NVDABoolFlagDefault`, `NVDABoolFlagDisabled` or `NVDABoolFlagEnabled`. `NVDASettings.UnicodeNormalization` stays a bool: true is Default (Enabled), or Enabled when that was chosen, false Disabled. Default and Enabled both normalise, so what NVDA says is unchanged
- The Speech panel's "Unicode normalization" combo box saves Enabled as itself and shows it again; before, it reopened as "Default (Enabled)"
- `speech_cycleUnicodeNormalization` (unbound by default, "Cycle through the speech Unicode normalization states") cycles Default → Disabled → Enabled, saying NVDA's "Speech Unicode normalization Disabled" / "Speech Unicode normalization Enabled" / "Speech Unicode normalization default (Enabled)" (`BoolFlag`'s display strings, through NVDA's locale); `preset.Validate` no longer refuses it. VoiceOver is unchanged
- `TestSettingsPanel`, `TestSettingKeysGlobalGestures`, `TestSetNVDASettings`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec` and `TestE2EUnicodeNormalization` cover it; the README's settings and global gestures sections are updated

## [0.246.0] - 2026-12-10

### Added
- NVDA's math settings: `NVDASettings.Math` (`preset.NVDAMathSettings`, `config.conf["math"]`'s speech and navigation keys with `configSpec`'s defaults and ranges, `preset.NVDAMathDefaults`) change how MathCAT speaks and navigates math, as NVDA's `applyUserPreferences` gives them to it (`preset.NVDAMathPrefs`): as MathCAT starts, as the Math panel is saved and as `session.SetNVDASettings` sets them. Math NVDA's buffers already read is spoken anew under them. VoiceOver's math (`session/vomath.go`) is unchanged
  - Impairment, Language (MathCAT 0.7.2's rules' languages, NVDA's order: de, en-GB, en, es, fi, id, nb, sv, vi, zh-TW), speech style per language (`SpeechStyles`; ClearSpeak where the language has it, else its first, `getConfigForSpeechStyle`), Verbosity, MathRate, PauseFactor (`preset.NVDAMathPauseFactorNone` for NVDA's 0), SpeechSound (Beep: "(sound: math start beep)" / "(sound: math end beep)"), Chemistry, Overview, NavMode, ResetNavMode, ResetOverview, NavVerbosity, AutoZoomOut, CopyAs; "" and 0 are the defaults, and `preset.Validate` checks them
  - With the defaults, what NVDA says is unchanged
- The settings dialog's Math panel has `MathSettingsPanel`'s controls, in its order and with its labels and options (pgettext's "math" context): the Speech group's Impairment, Language (choosing one reloads Speech style's options), Decimal separator for numbers (inert, as in NVDA), Speech style, Speech verbosity, Relative speech rate and Pause factor (sliders, the pause factor on NVDA's 0–14 log scale), Beep at the beginning and end of math, Chemical formulae, When entering an equation; the Navigation group's Default navigation mode, Reset to the default navigation mode for each new equation, Automatically zoom out of two-dimensional notation, Navigation verbosity, Copy math as; the Braille group's Output code and Highlight navigation focus with dots 7 and 8 and the Application support group's Use native math support in Word and Outlook (inert: `preset.NVDAMathDecimalSeparator`, `NVDAMathBrailleCode`, `NVDAMathBrailleNavHighlight`, `NVDAMathUseWordNativeMath`). OK saves every control as `onSave` does (the reset box writes `resetNavMode` and `resetOverview`; AsCompound chemistry, which it can't show, is saved as Spell it out) and gives MathCAT the settings. A slider (`EnhancedInputSlider`) moves with the arrows, PageUp / PageDown, Home and End
- `activateMathSettings` (unbound by default, "Shows NVDA's math settings") opens that panel; `preset.Validate` no longer refuses it
- Control+C in NVDA+Alt+M's math follows Copy math as: MathML as before, Speech (MathCAT's words, "copy as speech"); LaTeX and ASCIIMath say "copy as latex" / "copy as ASCIIMath" but leave the clipboard as it is (NVDA copies MathCAT's braille in that code, which the embedded MathCAT doesn't give)
- The agent's prompt (`agent/render.go`) says which math settings differ from NVDA's defaults. `TestSettingsPanelMath`, `TestE2EMathSettings`, `TestNVDAMathSettingsInPrompt` and new cases in `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestSettingsPanelTabOrder` and `TestSettingKeysGlobalGestures` cover it; the README's settings, global gestures and math sections are updated

## [0.245.1] - 2026-12-10

### Fixed
- VoiceOver now echoes caret moves and selection changes in a JavaScript `prompt()` field. Before, it echoed only text changes there. Real VoiceOver echoes them in every native text field: Text verbosity's "When moving the cursor" applies to any field (https://support.apple.com/guide/voiceover/cpvouverbtext/mac), and Chrome's views Textfield posts the same selected-text-changed notification through `ax_platform_node_cocoa.mm` as a page's field. `jsFieldKey` (`session/jsdialog.go`) speaks what a page's field speaks (`voiceOverEcho`)
  - The arrows say the character passed ("n"). Control with them says the word passed, with no phonetic word. Home and End, with or without Control, say the text passed. The echo follows `VoiceOverMovingCursor`, `VoiceOverCapitals`, `VoiceOverPunctuation` and `VoiceOverPhoneticCharacters`
  - Shift with them says the text newly selected, then "selected" ("n", "selected"), or the text that left the selection, then "unselected". A plain arrow collapsing a selection says its text, then "unselected"
  - `jsFieldEchoVO` now passes the field's real carets to `voiceOverEdit`. This is cleanup only: `voiceOverEdit` diffs the texts alone, so what it says is unchanged
  - NVDA is unchanged: its `speakEdit` and `speakSelectionChange` calls stay as they were
- `TestE2EJavaScriptDialogs` covers it. Its VoiceOver expectations for the prompt's caret and Shift keys are now the echo, and new steps (End, ArrowLeft, ArrowRight, Shift+ArrowLeft, Shift+ArrowRight, Home, Control+End, ArrowUp (VoiceOver silent), Control+Home, Shift+Control+ArrowRight, Shift+Control+ArrowLeft) check both readers. The README's JavaScript dialog paragraph is updated

## [0.245.0] - 2026-12-10

### Added
- VoiceOver's Trackpad Commander: VoiceOver driven by trackpad gestures, the new `voGesture` action (`{"gesture": "flickRight"}`; `action.VOGestures`, validated in the `action` package; `session/votrackpad.go`). Apple's table (https://support.apple.com/guide/voiceover/vo27992/mac, https://support.apple.com/guide/voiceover/cpvokys10/mac) gives each gesture a command; most gestures run a VO key's handler, so their words and sounds are the key's, while touch (with `tap` and `drag`) and read-from-top are commands of their own
  - Like a VO key, a gesture is heard only while VoiceOver is on (NVDA in focus mode), cuts VoiceOver's speech off, and reaches neither NVDA nor the page: NVDA's feed is empty for every gesture. `action.IsScreenReader` covers it, so `Default` and `Full` leave it out; `Blind` allows it, and `preset.Validate` refuses it without `Perceive.Focused`
  - Off by default: `voTwoFingerRotateClockwise` (VO with a two-finger rotate clockwise) turns it on, `voTwoFingerRotateCounterclockwise` off, said "Trackpad Commander on" / "Trackpad Commander off" (Apple prints no words for them: low confidence, kept in `voWords` as "Quick Nav on" is). Every other gesture does nothing until it is on
  - `flickRight` / `flickLeft` are VO+ArrowRight / VO+ArrowLeft; `touch`, `tap`, `drag` speak the item in the VoiceOver cursor, or play a blank-area sound when there is none; `doubleTap`, `splitTap` VO+Space; `twoFingerFlickRight` / `twoFingerFlickLeft` VO+Shift+ArrowDown / VO+Shift+ArrowUp, with their sounds; `twoFingerRotateClockwise` / `twoFingerRotateCounterclockwise` VO+Command+ArrowRight / ArrowLeft; `flickDown` / `flickUp` VO+Command+ArrowDown / ArrowUp, the rotor's next / previous item (silent when there is none, as the keys are), or VO+ArrowDown / VO+ArrowUp on a slider or stepper VoiceOver interacts with; `twoFingerFlickDown` VO+A, `twoFingerFlickUp` the page from the top; `threeFingerTap` VO+Shift+W; `tripleTap` VO+Fn+F3; `twoFingerScrub` Escape to VoiceOver's menus, Find field, label field and keyboard help
  - Mute (`threeFingerDoubleTap`), the screen curtain (`threeFingerTripleTap`), scrolling (the three-finger flicks) and pausing speech (`twoFingerTap`) have no backing command: they only cut speech off, and the action's result says so
- `TestVOGestures`, `TestVOTrackpadCommands`, `TestVoiceOverGestureNoAnnouncer` and `TestE2EVoiceOverTrackpadCommander` cover it; README (after arrow-key Quick Nav, the action and preset tables), `agent/SCREEN_READER.md` and the agent's guide (`agent/render.go`) document it

## [0.244.0] - 2026-12-10

### Changed
- VoiceOver follows Chrome's focus into a date or time input's spin buttons and a media element's controls, as NVDA already did (`session/shadowfocus.go`, `preset.VoiceOverFocus`). On macOS Chromium fires `NSAccessibilityFocusedUIElementChangedNotification` for its manager's focus, the inner object, and value changes for it (`BrowserAccessibilityManagerMac`, `browser_accessibility_manager_mac.mm`); TetraLogical (VoiceOver with Chrome 139, macOS 15.5) has a date input's fields moved between with Left / Right and adjusted with Up / Down, a time input's Up / Down adjusting a stepper, and a named video's controls read one by one. Medium confidence for the behaviour, low for the per-field wording
  - The first Tab still says the input or video ("Born", "date picker"; "Intro", "group") with its hint. ArrowLeft / ArrowRight (or a digit completing a field) then say the next field as VoiceOver's focus: its name, its value, "stepper" (`IDS_AX_ROLE_SPIN_BUTTON` on Mac), and the stepper hint; a digit completing a field says only the next field. ArrowUp / ArrowDown and a digit say only the new value ("1"), as any stepper's
  - Tab from a video into its controls says each control ("play", "button"; the time scrubber's name, its value, "slider", its description) with its hint; a control's new name after Space ("pause") is spoken as a change of the focused element
  - `voFocused`, VO+Fn+F4, the VoiceOver cursor's tracking of focus and hints follow the inner object (`preset.AnnounceWith` and `preset.VoiceOverHint` speak it when focus stays on the element); a spin button isn't editable text to VoiceOver, so typed digits aren't echoed. The focused element (`Focused`) stays the input or player, and NVDA's speech is unchanged
  - `TestE2ENVDAWindowsRoles`, `TestE2ENVDAMediaControls` and `TestAnnounceNVDAContext` expect VoiceOver's speech where they expected silence

## [0.243.0] - 2026-12-10

### Added
- NVDA+F1 (`globalCommands.script_navigatorObject_devInfo`), before bound but not simulated, now logs developer info for the navigator object and opens NVDA's Log Viewer on it (`session/devinfo.go`)
  - The log entry is NVDA's: the header `INFO - globalCommands.GlobalCommands.script_navigatorObject_devInfo (<%H:%M:%S.%03d>) - MainThread (…):`, then "Developer info for navigator object:" and devInfo, one item per line, in NVDA's field names and order. That's `NVDAObject._get_devInfo` (name, role, processID, roleText, states, isFocusable, hasFocus, Python object and class mro, description, location, value, TextInfo, the base app module's lines), `Window._get_devInfo` (Chrome_RenderWidgetHostHWND) and `IAccessible._get_devInfo` (accName, accRole, accState, accDescription, accValue, and IAccessible2's uniqueID, role, states, attributes and relations)
  - What Chrome exposes comes from Chromium's `ax_platform_node_win.cc` (`MSAARole`, `ComputeIA2Role`, `MSAAState`, `ComputeIA2State`, `ComputeAttributes`, `GetValueAttributeAsBstr`, `EnumerateRelationships`), built from the snapshot's node and the element's DOM. NVDA's states are mapped from Chrome's as `IAccessibleHandler`, `IAccessible`, `ia2Web` and `chromium.py` map them. NVDA's role names come from the preset's table, through the new `preset.NVDARoleName`
  - Values only a running Windows, Chrome and NVDA know (process, window and thread ids, window styles, Python and COM addresses, the RPC binding handle) are fixed stand-ins shaped as NVDA logs them; the IA2 unique id is the DOM node id, negated. The README lists each, and what is left out
  - The Log Viewer is NVDA's window titled "NVDA Log Viewer", focus on its read-only multi-line edit, not a browseable message. NVDA says the title, "edit", "read only", "multi line", then the line at the caret (the entry's header). Up and Down arrow read its lines, Control+Home / Control+End go to its ends, NVDA+Up arrow, NVDA+Down arrow and NVDA+T report, and Escape closes it, focus coming back as from NVDA's other windows. The log's earlier entries are left out. It reuses the message window's plumbing (`browseableMsg`), so NVDA owns the keys while it's open and the global commands that work in a message window work there
  - Input help still only describes the key. NVDA+Control+Shift+F1 (`log_markStartThenCopy`) stays unsimulated and now says why in its result. VoiceOver is unchanged
- `TestPyRepr`, `TestDevInfoLines`, `TestDevInfoStates`, `TestE2ENVDADevInfo` and `TestE2ENVDADevInfoDocument` cover it, and `TestInputHelp` and `TestE2EInputHelp` have NVDA+F1. The README (NVDA's global information keys, the "Bound, but not simulated" paragraph) is updated

## [0.242.0] - 2026-12-10

### Added
- VoiceOver reads MathML as math: a `<math>` is one item, said "math", then its expression in words, and VO+Shift+ArrowDown interacts with its parts. Apple: "VoiceOver can read aloud math equations … encoded using MathML on the web" and "announces 'math' before it begins reading an equation" (https://help.apple.com/ipod-touch/7/en.lproj/iphb89056596.html); Chromium gives the Mac the structure (`AXMathBase`, `AXMathSuperscript`, `AXMathFractionNumerator`, … in `ax_platform_node_cocoa.mm`); VO-Shift-Down / VO-Shift-Up, VoiceOver's interaction commands (https://support.apple.com/guide/voiceover/cpvokys07/mac), are assumed to enter and leave an equation's parts (low confidence: Apple documents no Mac math navigation); leaving a part with parts of its own says "out of group" (low confidence). Before, the VoiceOver cursor read a `<math>`'s bare tokens ("𝑥", "2"), with no "math" and no structure
  - The words: a superscript 2 "squared", 3 "cubed", any other "to the power of n"; a fraction "a over b"; a square root "square root of …"; a subscript "sub"; an `<mroot>`, under- and overscripts and prescripts likewise. `x²` is "math", "x squared" in the VoiceOver cursor, focus speech (`FocusedElement.VoiceOverMath`, not in the JSON), VO+A and the Item Chooser ("math x squared"). Apple publishes none of the Mac's math words: low confidence, kept in one table (`voWords`, `session/voiceover.go`)
  - Its hint is a group's, "To start interacting with the items in this math, press Control-Option-Shift-Down Arrow." (`preset.VoiceOverGroupRoles` has `MathMLMath`, "math" its role word). VO+ArrowRight steps over it
  - VO+Shift+ArrowDown goes onto its first top-level part (x²'s base, "x"); VO+ArrowRight / VO+ArrowLeft step through the parts without leaving it ("squared", then the boundary sound), each in the same words; VO+Shift+ArrowDown on a part with parts of its own (a fraction, root, script or row) goes one level deeper, VO+Shift+ArrowUp back out (`(sound: stop interacting)`, "out of math")
  - NVDA is unchanged: MathCAT, `session/math.go`, `session/mathcat.go` and NVDA+Alt+M are as they were, and NVDA's buffer keeps `<math>` its math marker. A `role="math"` element is still "math" alone to VoiceOver
- The new `TestVoMath` and `TestAnnounceVoiceOverMath`, and `TestE2EMath` (its VoiceOver walk over x²), `TestMathNavCommands` (`mathImgBuf` now holds x²: VoiceOver's buffer has it as one item, NVDA's as before) and `TestVoiceOverHintLocation` cover it. README (VoiceOver's math, after NVDA's) is updated

## [0.241.0] - 2026-12-10

### Added
- NVDA+R (`recognizeWithUwpOcr`, `contentRecog/recogUi.recognizeNavigatorObject`), which said "NVDA command not simulated", now recognises the navigator object's content in browse, focus and review mode (`session/recog.go`). Asleep the key still reaches the page, and input help still only describes it
  - "Content is not visible" for a navigator object with no box or an empty one (a width or height of 0, as `RecogImageInfo`); "Already in a content recognition result" in a result; otherwise "Recognizing", then NVDA's focus goes to its fake "Result" document (`RecogResultNVDAObject`), spoken as a document gaining focus: "Result", "document", its first line. A failure says "Recognition failed". The words are NVDA's own, through `tr()`, so they translate
  - It is a fake focus object, as in NVDA (the operating system focus stays in the page): only its own keys go to it, any other goes the normal way (global commands, the review and navigator keys included, run; the rest reaches the page, Tab moving the page focus, which dismisses the Result). As NVDA's `cursorManager`, the arrows, Control+arrows, Alt+Up / Down, Home / End, Control+Home / End and Page Up / Down read and move by character, word, line (each line is a paragraph), sentence and page, over `LinesWordsResult`'s text (words joined by a space, each line ending in a line feed, an empty line past the last); Shift with them selects, Control+A selects all, Control+C copies; NVDA+Up arrow, NVDA+Shift+Up arrow, NVDA+Tab and NVDA+Down arrow report the line, the selection, the document and read to the end
  - Enter and Space ("Activates the text at the cursor if possible") click the page at the word under the cursor, at its top left, 1 px inside, the pointer put back: NVDA's `TextInfo.activate` clicks `pointAtStart`, the top left of the word's rectangle, not its centre. What the page does is heard as any change
  - Escape ("Dismiss the recognition result") gives focus back to the page, spoken as focus coming back from NVDA's Elements List; focus moving elsewhere, or a new page, dismisses it. NVDA+Control+F, NVDA+F3 and NVDA+Shift+F3 say "Not supported in this document". NVDA+F5 ("Refresh the recognition result") recognises the same rectangle again, silently, keeping the cursor; failing, "Refresh of recognition result failed"
  - The text is an approximation (medium-low confidence): the rectangle is captured as NVDA captures it (`Page.captureScreenshot` with a clip; a failure is "Recognition failed"), but no OCR engine reads it. The lines are built from Chromium's rendered text boxes (`DOMSnapshot.captureSnapshot`'s layout text boxes, frames included) inside the navigator object's rectangle cut to the viewport, grouped into lines by vertical overlap, left to right, the words' rectangles estimated by their characters (`recogLines`). Text drawn in images, canvas or SVG shapes isn't recognised; text an OCR couldn't see (covered, transparent) still is. The README (NVDA's review and global keys) and the agent guide (`agent/SCREEN_READER.md`) say so
- `TestRecogLines`, `TestRecogResultUnits` and `TestE2ENVDAOcr` cover it

### Changed
- `NVDASettings.Gestures` validation now says `cycleOcrLanguage` and `toggleAutomaticRefreshOfRecogResult` are refused because "Windows OCR's settings aren't simulated" (was "OCR isn't simulated"); they are still refused
- VoiceOver is unchanged: NVDA+R is NVDA's key only, VoiceOver's feed and VO keys are as they were. VoiceOver's key routing is not changed by the Result document

## [0.240.0] - 2026-12-10

### Added
- NVDA's settings dialog has the controls it left out, at NVDA's places, with NVDA's labels, access keys and `configSpec` defaults (`gui/settingsDialogs.py`, through NVDA's catalogue in its language), so Tab and Alt plus an access key go through a panel as in NVDA. Most change nothing said in a page: with Chrome's IA2, NVDA reads none of them (`reportEmphasis`, say, is fed only by `virtualBuffers/MSHTML.py`). They are `preset.NVDAInertSettings` (`preset.NVDAInertOf`, `preset.SetNVDAInert`, `preset.NVDAInertDefault`; not in the preset's JSON): they hold their value while the dialog is open, OK applies them, NVDA+Control+C saves and NVDA+Control+R reverts them
  - Speech: Trust voice's language when processing characters and symbols, Speech dictionaries (a check list: Default Dictionary and the voice's, "Voice dictionary (oneCore-Microsoft David - English (United States).dic)" for the synth settings ring's voice), Capital pitch change percentage (-100 to 100, 30), Use spelling functionality if supported
  - Keyboard: Handle keys from other applications, Multiple key press timeout (ms) (100 to 20000, 500). Mouse: Report mouse shape changes, Play audio coordinates when mouse moves, Brightness controls audio coordinates volume, Ignore mouse input from other applications
  - Object Presentation: Report tooltips, Report notifications, Guess object position information when unavailable, Report background progress bars, Play a sound when auto-suggestions appear
  - Document Formatting: Small Caps, Emphasis, Style, Comments, Bookmarks, Spelling or grammar errors, Pages, Line numbers, Indent tone duration (ms) (10 to 2000, 40; enabled with tones for line indentation), Line spacing, Cell borders (Off / Styles / Both Colors and Styles), Report formatting changes after the cursor (can cause a lag). Spelling or grammar errors is a check list (Speech, Sound, Braille) of `ReportSpellingErrors` and `SpellingErrorReport`, which are simulated, so it does change what is said
  - Document Navigation: Word Segmentation Standard (Default (Automatic) / Automatic / Chinese / Unicode (ICU) / Legacy (Uniscribe))
  - General, which NVDA+Control+G (`activateGeneralSettingsDialog`) now opens, focus on its first control: NVDA Language (requires restart) (User default, then NVDA's locales that have an `nvda.mo` as "{desc}, {lc}", Windows' English names, low confidence), Save configuration when exiting NVDA, Show exit options when exiting NVDA, Play sounds when starting or exiting NVDA, Start NVDA after I sign in and Use NVDA during sign-in (Windows' registry, so NVDA+Control+R leaves them), the Use currently saved settings during sign-in and on secure screens button, Automatically check for updates to NVDA, Notify for pending update on startup, the Update mirror group's read-only text box ("No mirror") and Change... button, Prevent display from turning off during say all or reading with braille. The two buttons open windows that aren't simulated: pressing one does nothing
  - Browse Mode: Touch navigation elements, disabled as NVDA has it on a Windows without touch, so Tab and Alt+O pass it
  - Still left out: the Synthesizer group and the voice's own settings, Keep search history, the Advanced panel's other controls and the other categories' controls
- `NVDASettings.Gestures` accepts toggleReportEmphasis, toggleReportStyle, toggleReportPage, toggleReportLineNumber, toggleReportLineSpacing, toggleReportComments and toggleReportCellBorders, no longer refused as "its setting isn't simulated". Each changes its inert setting and says `globalCommands.py`'s message ("report emphasis on" / "report emphasis off", "report style", "report pages", "report line numbers", "report line spacing", "report comments"; "Report cell borders Off" / "Styles" / "Both Colors and Styles", cycling), input help saying its description. Braille, the magnifier, OCR, Remote Access, the Speech Viewer and the rest stay refused
- `TestSettingsPanelTabOrder` and `TestSettingsPanelInert` cover the dialog; `TestSettingsPanel`, `TestSettingKeysGlobalGestures`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestE2ENVDASettingsPanels`, `TestE2EDocumentFormattingSettings`, `TestE2EBrowseModeSettings`, `TestE2ENVDACustomGlobalGestures` and `TestE2ENVDACustomGlobalGesturesReports` are extended. VoiceOver reads neither `NVDASettings` nor NVDA's dialog: its feed is unchanged. The README (NVDA's settings, the bound global scripts) and the agent guide (`agent/SCREEN_READER.md`) are updated

## [0.239.1] - 2026-12-10

### Fixed
- The default for VoiceOver's "When progress indicator changes under VoiceOver cursor" was re-checked against TetraLogical's test (VoiceOver with Chrome 139, macOS 15.5, https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html: "VO does not announce the new value of the progress bar if the value attribute is updated"). It stays Speak Update: Apple's "Hear changes in progress or status" (https://support.apple.com/guide/voiceover/vo14110/mac) says "By default, VoiceOver announces when the progress bar or status text in the VoiceOver cursor changes", and TetraLogical's note doesn't say where the VoiceOver cursor was (a tester changing the value from a button leaves it on the button). Behaviour is unchanged
  - The README, `session/vocursorchange.go` and `preset` no longer say Apple doesn't print the default: they cite Apple's page, record TetraLogical's contrary note and why it isn't followed, and raise Speak Text / Speak Update for status and progress from low to medium-low confidence (Apple says VoiceOver announces these by default, so not Do Nothing, but gives both a spoken example and a ticking sound: Speak is taken over Play Tone). The row count default stays low confidence
  - Focus speech of a focused progress bar's value change (`preset.Announce`) is unchanged: TetraLogical's note is about a native `<progress>`, which can't take focus. The agent's prompt is unchanged, since the default is. NVDA's progress bar beeps and speech are unchanged

## [0.239.0] - 2026-12-09

### Added
- VoiceOver Utility's Navigation category (Apple, https://support.apple.com/guide/voiceover/navigation-category-cpvounav/mac), not simulated before, as eight new preset fields with `session.SetVoiceOver…` setters (`session/vonav.go`). Apple states a default only for Mouse pointer (Ignores VoiceOver cursor); each other default is taken as the behaviour simulated before (Standard grouping, no wrapping, focus synchronised, Keyboard focused item, the rest off; low confidence), so the zero values change nothing
  - `VoiceOverGrouping` ("Grouping behavior"): "standard" (default), "bookend groups", "announce groups", "ignore groups". The last three never stop on a group: VO+ArrowRight / VO+ArrowLeft, VO+Shift+ArrowRight / VO+Shift+ArrowLeft and VO+Home / VO+End go straight to its items. Bookend says the group's role entering it and "end of" its role leaving it ("list", "end of list"), Announce its role and "out of" its role ("list", "out of list"), Ignore nothing. Apple prints no words: they are in `voWords`, low confidence. "Tables always require interaction": a table is one item, VO+Shift+ArrowDown alone enters it, and VO+Command+= changes nothing. When the item entered is focusable, its focus speech names the groups it enters, so the crossing doesn't say them twice; with Ignore, VoiceOver's focus speech leaves out group context too (`voIgnoreGroups`), while NVDA keeps its own
  - `VoiceOverCursorWrapping` ("Allow cursor wrapping"): past the last / first item, VO+ArrowRight / VO+ArrowLeft (and VO+Shift+ArrowRight / VO+Shift+ArrowLeft at their level; VO+ArrowDown / VO+ArrowUp past the last / first group when navigating by grouping items) go to the first / last item, not `(sound: boundary)`
  - `VoiceOverCursorTrackingOff` ("Synchronize keyboard focus and VoiceOver cursor" off): each tab's cursor starts with cursor tracking off, as VO+Shift+Fn+F3 turns it off
  - `VoiceOverMousePointer` ("Mouse pointer"): "ignores" (default), "follows" (the real pointer goes to each item the cursor moves to, as VO+Fn+Command+F5 does), "moves" (a hover moves the cursor to the item under the pointer and says it, as VO+Shift+Fn+F5 does)
  - `VoiceOverSkipRedundantLabels` ("Skip redundant labels"): a control whose name VoiceOver has just said (its label's text) is said without it, from the cursor and on focus. NVDA's share is kept. Low confidence
  - `VoiceOverInitialPosition` ("Initial position of VoiceOver cursor"): "keyboard focused item" (default), "first item in window" (on a page load or tab switch with nothing focused, the cursor goes to the first item, said after the web area)
  - `VoiceOverTabInteract` ("Automatically interact when using tab key"): Tab focusing a slider, stepper, splitter or text field starts interacting with it, with `(sound: interact)`. Low confidence
  - `VoiceOverFastSearching` ("Enable fast searching"): Command+letter (`Meta+s`) out of a text field moves the cursor to the next item whose text starts with the letter, with Shift the previous one, else `(sound: not found)`. The key reaches neither NVDA nor the page. Low confidence
  - `preset.Validate` rejects an unknown grouping, mouse pointer or initial position (`VoiceOverGroupingSettings`, `VoiceOverMousePointerSettings`, `VoiceOverInitialPositionSettings`). The agent's prompt describes each non-default setting. NVDA is unchanged
- `TestValidateVoiceOverNavigation`, `TestVoiceOverNavigationInPrompt` and `TestE2EVoiceOverNavigationSettings` and `TestE2EVoiceOverNavigationFocusableGroups` cover it. The README (VoiceOver's keys and the VoiceOver cursor, the preset fields) and the agent guide (`agent/SCREEN_READER.md`) are updated

## [0.238.1] - 2026-12-09

### Fixed
- VoiceOver now says `<output>`, a titled `<abbr>`, a named `<video>`, a labelled `<optgroup>` and `<blockquote>` as TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5 (https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html). The VoiceOver cursor and focus speech both use the new words. The words are in one table, `voHeardWords` in `preset/announce.go`, with each one's confidence
  - A named `<output>` or `role="status"` says its value (its text), then "status", but not its name: "42", "status" ("In Chrome, when the output element has an accessible name, it is announced as output value + "status""). An unnamed one says only its text, "42" ("VO only recognises the element as "output/status" if the output element has an accessible name"). Before, the cursor read only the text and never said "status", and focus said the name, then "status". Medium confidence; low for other `role="status"` elements
  - `<abbr title="World Health Organization">WHO</abbr>` is one cursor item: "World Health Organization", "group", "WHO" ("Expands abbreviation if `title` attribute is present, announces as "group""). Before, the cursor said only "WHO". A focusable one gets its name from its text and the title as its description; it says the same, without the title as a help tag. An untitled one is unchanged. Medium-low confidence: TetraLogical has no Chrome-specific note
  - A named `<video>` says its name, then "group" ("Intro", "group"), and its controls are the group's items. An unnamed one is ignored and its controls are read one by one ("The `video` element is ignored by VO unless an accessible name is provided"). Before, the video said only its name on focus, and the cursor stopped on a focusable unnamed one as an item of its own. Medium confidence. Chromium names a video it can't play "Unable to play media.", and that counts as a name
  - An `<optgroup>` in a list box labelled by `aria-label` or `aria-labelledby` says its label, then "dimmed" ("Fruit", "dimmed"), with no hint, both on the cursor and as focus enters it. Its options' hints name the list box. An ARIA group in a list box labelled the same way is treated as one. One labelled by its `label` attribute is still a group. Medium-low confidence: TetraLogical has no Chrome-specific note
  - A `<blockquote>` is read as normal text ("Reads content as normal text", "No additional semantics conveyed"): no "blockquote", no group, no hint, and its content is the items. VO+Command+Q / W still find it. This follows TetraLogical over Chromium's `IDS_AX_ROLE_BLOCKQUOTE`, as the project already does for `<summary>` and `<hr>`. Before, VO+ArrowRight said "blockquote" and an interact hint, and focus entering a blockquote said "blockquote". Medium-low confidence: Chromium does give VoiceOver the role description, and TetraLogical's note may mean only that it isn't said while reading
  - Under the hood: `preset.ContextItem` has a new `NameFrom` field (not in its JSON), which the session sets. `VoiceOverGroupRoles` no longer has "blockquote". The new `preset.VoiceOverNamedRoleWord`, `VoiceOverHeardNamed`, `VoiceOverLabelledOptGroup` and `VoiceOverOptGroupWords` give the session these rules. The snapshot keeps `internalRoleARIA` as it was ("Abbr" and "Video" are still `generic`) and reads Chromium's role from `ChromeRole`. NVDA is unchanged (its abbreviation handling, "grouping" for media, its status wording)
- `TestAnnounceRoles`, `TestVoiceOverItem`, `TestVoiceOverHintLocation`, `TestVoTreeItems`, `TestE2EVoiceOverCursor` and `TestE2EVoiceOverRoleDescriptions` cover it. `TestE2ENVDAMediaControls`' VoiceOver expectation for the named video is now "Intro", "group" and its hint; its NVDA expectations are unchanged. The README's VoiceOver cursor and wording paragraphs are updated

## [0.238.0] - 2026-12-09

### Added
- VoiceOver Utility's Verbosity > Speech > "Additional options" (Apple, https://support.apple.com/guide/voiceover/cpvouverbgeneral/mac: "Display a list of controls for which you can individually set a verbosity level ... (Default, Low, Medium, or High)", and "To customize or reorder the information VoiceOver provides (for example, to hear Status first), choose Custom") as the preset's new `VoiceOverControlVerbosity` (`map[string]preset.VoiceOverControlSetting`), set by `session.SetVoiceOverControlVerbosity`. Before, only the default level was simulated
  - Keyed by control, named by VoiceOver's role words (`preset.VoiceOverControls`: button, checkbox, combo box, link, menu item, pop-up button, radio button, slider, switch, tab, text field). Apple doesn't print the list: low confidence
  - A control's Low, Medium or High is kept (`voControlVerbosity`; Default follows the default level), and speech stays as at High, as for the default level: Apple doesn't say what Low or Medium leave out
  - Custom takes an `Order` of the parts of VoiceOver's focus speech (`preset.VoiceOverSpeechParts`: name, value, status (the state words), role, position, description; low confidence on the names) and says that control's parts in it, a part not listed left out, key shortcuts last: a checkbox with status, name, role says "checked", "Agree", "checkbox". It applies to that control's focus speech (`announceElement`, through `VoiceOverOptions.Controls`) and its rotor and Item Chooser entry (the new `preset.VoiceOverItemWith`: name and role in the order). With no entries, the default, nothing changes
  - `preset.Validate` rejects an unknown control, level or part, a part listed twice, Custom without an `Order`, an `Order` without Custom and a Custom `Order` with neither name nor role (the control would say nothing), saying why. The role word "out of …" names (`preset.VoiceOverRoleWords`) ignores a Custom order and keeps VoiceOver's own wording
  - The Verbosity rotor's result for its Verbosity list and the agent's prompt name the per-control levels (spoken as at High) and orders. NVDA is unchanged: it doesn't read the setting, and the merged feed still pairs the items both say as far as the two orders allow
- `TestAnnounceCustomOrder`, `TestAnnounceFull`, `TestMergeFeeds`, `TestValidateCustom`, `TestVoiceOverRoleWords`, `TestVoiceOverTextVerbosityInPrompt` and `TestE2EVoiceOverVerbosityRotor` cover it. README (the Verbosity rotor paragraph, the preset fields) and the agent guide (`agent/SCREEN_READER.md`) are updated

## [0.237.4] - 2026-12-09

### Fixed
- VoiceOver's focus and cursor speech for text fields now follows TetraLogical's tests (VoiceOver with Chrome 139, macOS 15.5, https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)
  - A text field (a textbox, searchbox or editable combo box) with no name, no value and no placeholder says "blank" after its role word: "edit text", "blank" (TetraLogical: "Announces as "edit text, blank" when there is no associated label"). Before, it said only "edit text". A labelled field, one with a value or a placeholder, and a password field are unchanged. Medium confidence for a single-line text input, the only case TetraLogical tests; low confidence for the extension to search fields, editable combo boxes, textareas and contenteditable textboxes, for which it gives no "blank". The word is `voBlankWord`, next to `voSecureFieldWord`
  - A multi-line field (a `<textarea>`, `AXState.Multiline`) says its value after its role word: "Notes", "edit text", "Hello" (TetraLogical: "accessible name (if present) + "edit text", followed by the value"). Before, the value came before the role. Single-line fields keep name, value, role. Medium-low confidence
  - Both reach focus, VO+Fn+F3 / VO+Fn+F4 and the VoiceOver cursor. The rotor, the Item Chooser (`VoiceOverItem`) and NVDA are unchanged. In the merged feed an unnamed empty field's "blank" is now said by both readers, and a named one's is still NVDA's alone
- `TestAnnounceRoles`, `TestAnnounceFull`, the new `TestAnnounceAllBlank` and `TestVoiceOverRoleWords` cover it. The new exported `preset.VoiceOverRoleWords` (VoiceOver's words for an element taken as its role alone, without the empty-field "blank") keeps "out of edit text" as it was. README (VoiceOver's wording of these properties) and the agent guide (`agent/SCREEN_READER.md`) are updated

## [0.237.3] - 2026-12-09

### Fixed
- In NVDA, `role="math"` on an `<img>` is a graphic, as NVDA has it (#16007: publishers setting `role=math` on images with alt text). Before, the simulation counted any `role="math"` as math, so `<img role="math" alt="E equals m c squared">` said "math" (or MathCAT's reading), G missed it and the math quick navigation found it
  - Browse mode: NVDA's buffer turns Chromium's `ROLE_SYSTEM_EQUATION` back into `ROLE_SYSTEM_GRAPHIC` when the IA2 tag is `img` (gecko_ia2), with `data-mathml` or not, so the field is a graphic: by line "graphic", then its alt text; by G and Shift+G "E equals m c squared", "graphic"; not math to the bindable `nextMath` / `previousMath`, nor to NVDA+Alt+M at the review cursor ("Not math" without MathML). The buffer reads the tag, and whether an `<img>` has MathML (`data-mathml`, or a single `<math>` child), from its DOM snapshot
  - Focus, NVDA+Tab and the navigator object: with no MathML it is a graphic (`ia2Web.Math._get_role`), its alt text then "graphic", without Chromium's image read-only state (Chromium's role is still math); with `data-mathml` it is math, with MathCAT's speech, as before. `preset.AXState` has a new `MathGraphic` field for this (not in its JSON), which the session sets
  - `<math>` and other `role="math"` elements are unchanged, and so is VoiceOver
- `TestMathSSMLSpeech`, `TestMathNavCommands`, `TestAnnounceNVDARoles`, `TestNVDAReportFocusQueryStates`, `TestE2EMath` and `TestE2ENVDACustomQuickNav` cover it. README (the math paragraph, `nextMath`) is updated

## [0.237.2] - 2026-12-09

### Fixed
- VoiceOver's live-region and `ariaNotify` handling now follows Chromium's macOS code (`BrowserAccessibilityManagerMac`, https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm). Before, the README and comments said Chrome posts a live region to VoiceOver as an announcement with a priority, and `ariaNotify`'s `interrupt` cut VoiceOver off
  - A live region's change in an ordinary Chrome window is the native `kAXLiveRegionChangedNotification` on the changed node (20 ms later, `kLiveRegionChangeIntervalMS`, and only if the node is still there), with no text and no priority; an alert posts `kAXLiveRegionCreatedNotification` first. Chromium posts a live region as an announcement (`PostAnnouncementNotification`, assertive at `NSAccessibilityPriorityHigh`) only in an app-shim (PWA) window. An assertive region cutting VoiceOver off and a polite one queuing is now given as VoiceOver's own reading of `AXARIALive`, at lower confidence. What VoiceOver says for live regions is unchanged
  - `ariaNotify` is still an announcement, but `FireAriaNotificationEvent` maps only its priority (`"high"` to `NSAccessibilityPriorityHigh`, else `NSAccessibilityPriorityMedium`) and never reads `interrupt`. So `{ interrupt: "all" }` or `{ interrupt: "pending" }` without `priority: "high"` no longer cuts VoiceOver off: it's queued. NVDA is unchanged, still cutting off for them
  - `Preset.VoiceOverWebAnnouncementsOff` still silences both live regions and `ariaNotify`, as Apple's "speak automatic updates on webpages" covers both; the README no longer says Chrome delivers them the same way
- `TestE2EAriaNotify`'s VoiceOver assertions for `interrupt: "all"` and `interrupt: "pending"` alone now expect no cut-off. README (VoiceOver's cut-off speech, "Enable Web Announcements") and the comments in `session/interrupt.go`, `session/arianotify.go`, `session/announcer.go` and `preset/state.go` are updated, and so is the agent guide (`agent/SCREEN_READER.md`), whose VoiceOver cut-off now includes a high-priority `ariaNotify`

## [0.237.1] - 2026-12-09

### Fixed
- NVDA's input help (NVDA+1, `nvdaChangeMode` `Input help`) now speaks as NVDA's `inputCore._handleInputHelp` does (#6621). Before, it said the character after every key name, browse mode's command keys included, named shifted symbols by the symbol, and spoke the name at the user's symbol level, so punctuation keys were misnamed or silent
  - The character a key types is said only when the key has no script, as `KeyboardInputGesture._get_inputHelpCharacter` returns none for one with a script or an NVDA modifier. In browse mode every character key has one (its quick navigation, or with `TrapNonCommandGestures` on `browseMode.getAlternativeScript`'s `script_trapNonCommandGesture`), so Shift+H says "shift plus h", "moves to the previous heading", with no "H", and Shift+Z just "shift plus z". With single letter navigation off a character key has no browse mode script: it says its character, and a quick navigation key's description is no longer said. In focus mode with no command, Shift+H still says "shift plus h", then "H". A math command key says no character either. The Num Lock numpad ("numLock numpad 8", "8") is unchanged
  - A symbol typed with Shift is named Shift and its key, as `_get_mainKeyName` names the key by its virtual key ("<" is "shift+,", "?" "shift+/", "!" "shift+1"), reusing `gestureID`'s `shiftedSymbols`; that table also gives the character Shift with a symbol's key types ("shift+," types "<")
  - The key's name, and the character when said, are spoken at symbol level all whatever `NVDASettings.SymbolLevel` (`_INPUT_HELP_SPEECH_SYMBOL_LEVEL`): "," is "comma", "shift+," "shift plus comma" (with the comma symbols.dic keeps after it), "!" "bang", "[" "left bracket", "'" "tick". The description keeps the user's level (`speakMessage`). `preset.Announcement` has a new `NVDASymbolsAll` field for this (not in its JSON), which the session sets and clears as it speaks
  - The character is said only when it and the name, as spoken and case-folded, sound different, and a capital letter or whitespace is spelled (`speakSpelling`, `_shouldSpellInputHelpCharacter`): "cap H" with `SayCapForCapitals`, "(sound: capital beep)" first with `BeepForCapitals`
  - In on-demand speech mode, everything NVDA says while input help is on is heard, as `speech.speak` lets it through (`inputCore.manager.isInputHelpActive`): a focus change or live region arriving meanwhile too, not only input help's own speech
  - VoiceOver is unchanged, its keyboard help (VO+K) included
- `TestInputHelp` (Shift+H, Shift+Z, "[" and "<" in browse mode; Shift+H, Shift+Z, ",", Shift+1, "!", Shift+/, "'" and "[" from focus mode; `SayCapForCapitals`, `BeepForCapitals`, symbol level none, and on-demand speech with a focus change), `TestSpeechFilter` (on-demand in input help), `TestE2EInputHelp`, `TestE2ENVDACustomGlobalGestures`, `TestE2ENVDACustomQuickNav` and `TestE2EMath` cover it. README (input help under `nvdaChangeMode`, the speech modes, symbol levels) and the agent's prompt (`SCREEN_READER.md`) are updated

## [0.237.0] - 2026-12-09

### Added
- `press` now performs Chrome's own history, reload and tab keys, as Chrome on Windows does. NVDA binds none of them in any mode, so they go through it to Chrome. Before, they reached only the renderer (Playwright's CDP keyboard), where no browser shortcut fires, so they did nothing, and `Blind()`, which has no `goTo`, couldn't go back or reload at all
  - Alt+ArrowLeft / Alt+ArrowRight go back / forward (Playwright's `GoBack` / `GoForward`). F5 and Control+R reload, and Control+F5, Control+Shift+R and Shift+F5 reload ignoring the cache. Control+Tab / Control+PageDown and Control+Shift+Tab / Control+PageUp go to the next / previous tab, wrapping round. Control+1 … 8 go to that tab, Control+9 to the last one (the numpad digits too, but only with Num Lock on, where they are Control+1 … 9; off, the numpad sends End, arrows and so on, which Chrome doesn't bind), and Control+W or Control+F4 closes the active tab. The bindings are from Chrome's `accelerator_table.cc`
  - The screen readers hear what they hear for the same change made another way. Back, forward and reload are a page load (`session/pageload.go`): NVDA's say all or "<title> document", the browse mode sound, the cursor remembered per address, and VoiceOver's "<title>", "HTML content" while NVDA is in focus mode. The tab keys go through `switchTab` / `closeTab`, so they sound as `tabSwitch` / `tabClose` do
  - The result says what Chrome did (`Chrome went back to "Doc" (…)`, `Chrome switched to tab 1 of 2, …`). When nothing happens it says why: no history entry that way, no such tab, the tab already active, or Control+W on the only tab (Chrome would close the window, which isn't simulated)
  - As in Chrome, a page's keydown `preventDefault` cancels the keys Chrome doesn't reserve: back, forward, the reloads and Control+1 … 9. It can't cancel the reserved ones, Control+Tab, Control+Shift+Tab, Control+PageDown, Control+PageUp, Control+W and Control+F4 (`BrowserCommandController::IsReservedCommandOrKey`, `kReservedCommandIds` in `accelerator_table.cc`), which never reach the page. The page's frames are all watched, so a handler in the focused iframe cancels the key too
  - The key goes through NVDA first, as before. Input help, NVDA's own windows and JavaScript dialogs keep it. Input help still only names it. Passed through (NVDA+F2), it reaches Chrome. Asleep, the page loads unheard and NVDA reads it on waking. Playwright's Chromium runs with the back-forward cache off (`--disable-back-forward-cache`), so going back fires a `load` event, as a new load does
  - VoiceOver is unchanged: these are the Windows keys, and the Mac's Command+[ and similar keys are not added
- `TestBrowserKey` covers the key recognition (Shift+F5 and Control+F4 too; Control+Numpad1 … 9 are not keys of their own, as Num Lock decides what the numpad sends). `TestInputHelp` (Alt+ArrowLeft, F5, Control+Tab, Control+W named only) and `TestE2EBrowserKeys` cover the behaviour: back after following a link read as a revisit, forward, F5, NVDA+F2 then F5, a page cancelling Alt+ArrowLeft and F5 (also from a focused frame) but not Control+Tab, input help, Control+Tab as `tabSwitch`, Control+1 / 9 / W, and Control+Shift+R asleep. README (Chrome's own keys, after NVDA's mode; Page load) and the agent's prompt (`SCREEN_READER.md`, the NVDA mode guide) are updated

## [0.236.0] - 2026-12-09

### Added
- `NVDASettings.Gestures` now binds two more of NVDA's `globalCommands` scripts that have no default key, worded as `globalCommands.py` words them. Before, they were rejected as an "unknown script"
  - `toggleKeyboardLayout` ("Toggles between desktop and laptop keyboard layout", NVDA 2026.2, #19211) switches the keyboard layout between desktop and laptop and says "laptop layout" / "desktop layout" (`"{layout} layout"` with `KeyboardInputGesture.LAYOUTS`' names, through the locale catalogue). The laptop keys (NVDA+L, …) work from the next key on. Like NVDA's script, it changes only the running configuration: NVDA+Control+C saves the layout, NVDA+Control+R goes back to the saved one (`SetNVDAKeyboardLayout` sets both)
  - `activateAdvancedSettings` ("Shows NVDA's Advanced settings") opens NVDA's settings dialog on its Advanced panel, spoken as NVDA+Control+V's panels are
  - Input help describes each key with its script's description. The Privacy and Security, Vision, Remote Access, Add-on Store, Math and Windows OCR panels' commands are refused, saying their settings aren't simulated
  - A `kb:` binding works in every layout, as in NVDA: a desktop-only key bound to a global script still runs it in the laptop layout (so `toggleKeyboardLayout` can switch back)
  - VoiceOver is unchanged
- `TestValidateNVDASettings`, `TestSettingKeysGlobalGestures` (including toggling twice on a desktop-only key), `TestE2ENVDACustomGlobalGestures` (NVDA+Shift+J: "laptop layout", then NVDA+L, then "desktop layout"; input help) and `TestE2ENVDACustomGlobalGesturesReports` (the Advanced panel) cover it. README's bindable global scripts and keyboard layout paragraphs are updated

## [0.235.0] - 2026-12-09

### Added
- NVDA's browse mode now moves by heading level with 7, 8 and 9 too (Shift: the previous one), as NVDA does since 2025.2 (#18014; `browseMode.py`'s `_addQuickNavHeading(range(1, 10))`). Before, these keys were kept from the page with the default beep
  - Same wording as 1-6, from NVDA's source: "No next heading at level 8" / "No previous heading at level 9" when there is none, and in input help "Moves to the next heading at level 9" / "Moves to the previous heading at level 7"
  - The level matched is Chromium's hierarchical level, so `<div role="heading" aria-level="8">` is found by 8 and said "heading", "level 8"
  - `headingLevel` (`session/browse.go`) goes to 9 and `quickNavKeys` has "7", "8" and "9"; in focus mode the digits still reach the page
  - VoiceOver is unchanged: single-key Quick Nav (`voSingleKey`) keeps its levels 1-6, so 7, 8 and 9 are still keys with no command there
- `TestE2EBrowseModeReading` (aria-level 9 and 7 headings: 7, Shift+9, 8, and 7 in focus mode), `TestInputHelp`, `TestQuickNavWording` and `TestE2EVoiceOverSingleKeyQuickNav` (7 does nothing) cover it; README's quick navigation list and the agent's prompt say 1-9

## [0.234.3] - 2026-12-09

### Fixed
- VoiceOver now says a `role="menuitem"` inside a `role="menu"` that opens a submenu (`aria-haspopup` other than `"false"`, `AXState.HasPopup`) as "submenu", not "menu item": `<div role="menuitem" aria-haspopup="menu" aria-expanded="false">Facts</div>` in a menu is "Facts, collapsed, submenu". A menu bar's item and a `menuitemcheckbox` or `menuitemradio` stay "menu item": the bug shows a submenu only for a `menuitem` in a menu, and its desired behaviour for a menu bar's item is "menu" (attachment 409148), so neither is extrapolated. Source: [WebKit bug 216707](https://bugs.webkit.org/show_bug.cgi?id=216707), comment 10 (2023-11-30): "Submenus now correctly announced as "submenu" by VO" (macOS 14.1.1, Chrome 119.0.6045.199 and Safari 17.1), where the native menu says "Facts, submenu" (comment 8). Chromium's `ax_platform_node_cocoa.mm` gives a menu item no subrole and no role description for a popup, so the word comes from AppKit and VoiceOver. Medium confidence: the source is a bug verification comment, not an Apple document
  - The word is `voSubmenuWord` in `preset/announce.go`, used by `roleWord`, so focus speech, the VoiceOver cursor, the rotor and Item Chooser (`VoiceOverItem`) and hints ("You are currently on a submenu, inside of …") all say it. "expanded" / "collapsed" are kept; no popup state is added (`popupWord` is still for buttons and combo boxes only). An active descendant with no context of its own is inside the focused element, so a menu focused with `aria-activedescendant` says "submenu" for its item too (`descendantIn`)
  - NVDA is unchanged
- `TestAnnounceRoles`, `TestVoiceOverItem`, `TestVoiceOverHintLocation`, `TestVoiceOverHintAccessKey` and `TestE2EFocusEnteredMenuBar` (a submenu item in a menu, a popup item in the menu bar, with NVDA's words checked as unchanged) cover it; README's VoiceOver wording paragraph updated

## [0.234.2] - 2026-12-08

### Fixed
- VoiceOver no longer says "figure" for a `<figure>` (or `role="figure"`) with no accessible name and no `<figcaption>`, as TetraLogical heard with Chrome 139 on macOS 15.5 ("'Figure' is not announced if the element does not have an accessible name or contain a `<figcaption>` element"; medium confidence). Before, its cursor stopped on every figure as a group, said "figure" and the interact hint, and focus moving into one said "figure"
  - VoiceOver's cursor (`voTreeKindOf`) reads such a figure as transparent: its contents are the items in its place, so VO+ArrowRight on `<figure><img alt="Cat"></figure>` says "Cat", "image"; it no longer makes a list item or grouping around it count as having an item inside (`voHasInner`)
  - Focus moving into one says nothing for it (`contextRoleWord`), and a hint's "inside of" skips it for the container around it (`voiceOverContainer`); `preset.VoiceOverUnnamedFigure` holds the rule
  - A figure named by `aria-label` or `aria-labelledby`, or with a `<figcaption>` as a direct child (not through a wrapper; one that is hidden or has another role doesn't count, on focus as on the cursor), keeps "figure" and its group behaviour. The figcaption only makes the figure count (`ContextItem.HasFigcaption`, the cursor tree's `voFigcaption`): Chromium names no figure from it, on macOS either (its `figcaption-expected-mac.txt` is a bare AXGroup), so the caption isn't spoken as the figure's name; two figures differing in having one are different contexts
  - NVDA is unchanged: `ContextItem.HasFigcaption` is VoiceOver's alone
- `TestE2EVoiceOverCursor` (an unnamed figure around an image, a figure with a figcaption, focus into each), `TestAnnounceRoles` and `TestVoiceOverHintLocation` cover it; README's VoiceOver cursor paragraph updated

## [0.234.1] - 2026-12-08

### Fixed
- NVDA now gives a `role="document"` inside a `role="application"` a browse mode document of its own, and a dialog inside an application none, as NVDA does in Chrome. Before, both were the other way round: focus in a document in an application had no browse mode document, and a dialog in one always had one
  - Which objects get one: ia2Web's `findExtraOverlayClasses` makes Chromium's `ROLE_SYSTEM_DOCUMENT` (an article aside) a `Document`, whose `shouldCreateTreeInterceptor` wants READONLY, which Chromium sets on a `role="document"` unless it is richly editable (`ShouldHaveReadonlyStateByDefault`); the page's document leaves out whatever is in an application (`_isNVDAObjectInApplication`), so `treeInterceptorHandler.update` roots a new one at the inner document. A `contenteditable` document, one with `enableOnPageLoad` off, and a `role="document"` in the page get none of their own. A dialog gets one only when its parent is in one (`WebDialog`), so a dialog in an application has none, and one in a document in an application has
  - `docOf` (`session/embedded.go`) follows these rules down from the page; `innermostApp`, `appFocus` and `docRoot` (`session/vbuf.go`) use it. VoiceOver's buffer keeps its rule (`voDocRoot`)
  - Focus entering such a document the first time runs the page load path, `docLoaded`'s `docFirstGainFocus` (`session/pageload.go`), with the document as root (`innerDocFocus`): the focus spoken (nothing when it is the document), browse mode with its sound if NVDA last reported focus mode, the document's name and states (`preset.NVDANameAndStates`) and a say all, or "Message", "document" and the line with `autoSayAllOnPageLoad` off; focus mode on a field. Coming back later from outside: the document, the line at its cursor, the mode's sound, then the focus; a document left in focus mode speaks only the focus. Leaving into the application is pass-through again, silently
  - NVDA+Control+Space from inside it moves to the page's document; NVDA+Space in a dialog in an application makes the dialog a document; the Elements List and Find work inside the inner document
  - VoiceOver's wording and cursor are unchanged; like for any browse mode, it is off once focus enters such a document
  - The page's own mode (its tree interceptor's `passThrough`) is kept when focus enters an inner document and restored on leaving it into the page, with `reportPassThrough`; the buffer's context stops at the document root, so a first entry on a link no longer says "application"
- `TestInEmbeddedApp` (`innermostApp` cases), new `TestDocRoot` and `TestDocOf` (`session/vbuf_test.go`), new `TestE2EInnerDocViaApp` (inner document in focus mode → application → page) and `TestE2EInnerDocViaAppExit` (… → NVDA+Control+Space, which reports the page's mode), and `TestE2EEmbeddedApps` and `TestE2EExitEmbedded` with a document and a dialog inside an application cover it; README's "Applications and dialogs" paragraph updated

## [0.234.0] - 2026-12-08

### Added
- VoiceOver's VO+Slash, "Create a custom label" ([cpvokys07](https://support.apple.com/guide/voiceover/cpvokys07/mac), [vo27942](https://support.apple.com/guide/voiceover/vo27942/mac)), instead of the "not simulated" stub (`session/volabel.go`):
  - On the element or link in the VoiceOver cursor it opens a label field, modelled on VO+F's Find field: VoiceOver says "Label" (low confidence: Apple prints no words for the dialog; `voWords`). Typed keys and `type` actions go into it, Return saves, Escape cancels, VO keys stay VoiceOver's, except that VO+F, a VO key that moves the VoiceOver cursor off the item, or one that opens a menu or keyboard help (VO+H+H included) closes the field unsaved, and the result says so ("VoiceOver's custom label field closed, unsaved.")
  - While a label exists, VoiceOver says it in place of the element's accessible name: focus speech, the VoiceOver cursor, VO+Fn+F3, the rotor and the Item Chooser. An unnamed icon button labelled "Close" is "Close", "button"
  - Labels are kept per tab and URL (its fragment aside), by the element's backendDOMNodeId, as hot spots and web spots are, for the session
  - VO+Slash again renames a label; saving an empty field removes it (Apple documents neither: low confidence)
  - On a group or toolbar ("You can't create labels for toolbars or groups") no field opens, nothing is said, and the result says so
  - The page, the DOM and NVDA's speech are untouched (`preset.AnnounceEachSinceWith` gives VoiceOver's focus speech its labelled copy of the element)
  - Keyboard help and the Commands menu list "Create a custom label" (`voCommandTable`)
- `TestVoiceOverKeys`, `TestE2EVoiceOverReportCommands`, `TestE2EVoiceOverRotorKeys` and `TestE2EVoiceOverItemChooser` cover it

## [0.233.1] - 2026-12-08

### Fixed
- The VoiceOver cursor now makes an `<iframe>` with content an item of its own, a group: VO+ArrowRight says it, its title then "frame" ("Checkout", "frame"), before going in to the frame's first item; VO+Shift+ArrowRight steps over it and VO+Shift+ArrowDown interacts with it ("out of frame" on stopping). TetraLogical (Chrome 139, macOS 15.5) has VoiceOver announce an iframe as title + "frame", "focusable via VO navigation". Before, the cursor went from the item before the frame straight to its first item and nothing said "frame"
  - An untitled frame says "frame" and its 1-based number among the page's iframes the cursor stops at (not hidden, with content), in document order ("frame 2"; how VoiceOver says the number isn't recorded: low confidence, `voFrameNumber` in `session/voiceover.go`)
  - `"Iframe"` joins `preset.VoiceOverGroupRoles`, and Chromium's `Iframe` role is worded "frame" (`voChromeRoleWords`), so the hint says "You are currently on a frame, inside of …" and "To start interacting with the items in this frame, press Control-Option-Shift-Down Arrow."; VO+Command+F / Shift+F, which still land on the frame with the rotor's wording, now give the same hint (`voJump`)
  - VO+Shift+Fn+F5 on a frame's empty part still puts the cursor on the frame's own web area, not the frame item around it (`voPointerItem` stops at a child frame's web area)
  - NVDA is unchanged (its "frame" / "out of frame" lines and focus speech)
- New `TestE2EVoiceOverFrames` (a titled and an untitled same-origin iframe), a frame case in `TestVoiceOverHintLocation`, and `TestE2EVoiceOverWebRotor` and `TestE2ELiveRegionTabsAndFrames` expect the frame's hint after VO+Command+F; README's VoiceOver cursor paragraph and `agent/SCREEN_READER.md` updated

## [0.233.0] - 2026-12-08

### Added
- VoiceOver's hint now announces an item's HTML `accesskey`: "Access key available: S" as an item of its own, after the instructions and before the help tag (`accessKeyOf`, `preset.VoiceOverAccessKey` in `preset/hints.go`), as Apple's "Use access keys" has it (VoiceOver Utility > Verbosity > Hints) and Chromium gives VoiceOver the key as `AXAccessKey`. `<a href=x accesskey=s>Home</a>`'s hint is "You are currently on a link, inside of HTML content.", "To click this link, press Control-Option-Space.", "Access key available: S"
  - The key is taken as written, trimmed and upper-cased as in Apple's example (low confidence, as is the place)
  - The session reads the attribute from the DOM into `AXState.AccessKey` (not in the JSON) for the focused element, its active descendant and the item the VoiceOver cursor lands on (`domRole` in `session/snapshot.go`)
  - It follows the hint's rules: spoken after the pause, dropped by a key, read again by VO+Shift+N, silent with `Preset.VoiceOverHintsOff`. Focus speech, the rotor and the Item Chooser don't say it; NVDA (focus, browse mode, the Elements List) is unchanged
- `TestVoiceOverHintAccessKey`; `TestE2EVoiceOverHints` gains a focused link with an accesskey, `TestE2EVoiceOverCursorHints` one VO+ArrowRight lands on; README's hints paragraph describes it

## [0.232.1] - 2026-12-08

### Fixed
- VoiceOver now says a `<summary>` as "summary" and a `<details>` as "group", as TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5 ([VO-mac.html](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html): a summary is "In Chrome, announced as element content + 'expanded/collapsed, summary'", Safari's "disclosure triangle, group"; a details is "'group' on additional browsers"). Tab to a `<summary>` now gives "group", "More", "collapsed", "summary", where it gave "details", "More", "collapsed", "disclosure triangle" (`roleWord` in `preset/announce.go`, `voSummaryWord`; a `<details>` is now spoken as any group). Medium confidence: Chromium's string table has "disclosure triangle" (`IDS_AX_ROLE_DISCLOSURE_TRIANGLE`) and "details" (`IDS_AX_ROLE_DETAILS`); the recordings are followed, as for other Chrome results (0.217.0)
  - The rotor and Item Chooser ("More summary", "More group") and the hint's location ("You are currently on a summary, inside of group.") follow; the hint's instructions are unchanged ("To expand or collapse this disclosure triangle, press Control-Option-Space.")
  - VO+Backslash ("Open or close a disclosure triangle") and its results are unchanged; NVDA is unchanged ("button")
- `TestAnnounceRoles`, `TestAnnounceVisitedCurrentToggle`, `TestVoiceOverItem`, `TestVoiceOverHintLocation`, `TestVoAsGroupHint` and `TestE2EVoiceOverHints` expect the new words; README's wording and hints paragraphs updated

## [0.232.0] - 2026-12-08

### Added
- VoiceOver's Find field (VO+F) echoes what is typed in it, as VoiceOver does in any text field (the search panel is a native macOS text field): each key goes through `voiceOverEdit` (`session/voiceover_editing.go`) at the session's `VoiceOverTypingEcho`, capitals, punctuation and phonetics settings ("t", "w", "o" for typing "two", then "two" when a space finishes the word, by default), and Backspace says the deleted character as `VoiceOverDeleting` has it. Before, typing was silent until Enter. Nothing reaches the page or NVDA, as before
- VoiceOver's own past searches, as Apple has them ([Use VoiceOver to navigate by Find](https://support.apple.com/guide/voiceover/vo14100/mac): "To review past searches, press VO-F to display the search panel, then press the Up Arrow or Down Arrow key", "Repeat a previous search: Press Return", "Delete a search: Press Command-Delete"): kept for the session, most recent first, without duplicates (any case, as the search), at most 20 (`voAddFindHistory`, `voFindHistoryMax`). In the open Find field ArrowUp / ArrowDown step through them, each said by its text alone and put in the field, "(sound: boundary)" past either end; Return finds the one shown, as Enter does; Command+Backspace (`Meta+Backspace`) deletes it and leaves the field empty (the deletion is echoed as `VoiceOverDeleting` has it; on typed text, with no past search shown, it clears the text the same way; other Command keys and Fn keys do nothing in the field)
  - Low confidence: Apple prints no words for these, so the entry's text alone, the boundary sound, the cap (NVDA's 20) and the field left empty after a deletion are guesses
  - Separate from NVDA's Find history (`browseState.findHistory`): NVDA's Find dialog and its history are unchanged
- `TestVoFindHistory` (order, dedupe, cap, stepping, deleting, edges), `TestVoFindFieldKeys`; `TestE2EVoiceOverFindCommands` now expects the echo ("t", "w", "x", the deleted "x", "o") before "Two" on Enter, and ArrowUp recalling "two", Return finding it again

### Fixed
- VO+F then Escape (or Enter on an empty field) no longer forgets the last search: the field's text is kept apart from the text searched last, so VO+G / VO+Shift+G keep finding the previous search, as on a Mac. Before, VO+G then said "(sound: not found)"

## [0.231.0] - 2026-12-08

### Added
- `Options.Locale` (and `session.Opts.Locale`): the browser's locale, a BCP 47 language tag such as `en-GB` or `cs-CZ`, set on the browser context (fresh or persistent): `navigator.language`, the `Accept-Language` header, and how pages format dates, times and numbers. Empty leaves the browser's own, en-US, as before. `session.ValidLocale` checks a tag; a malformed one is an option error before anything starts. `TestE2ELocale` checks that a page in `cs-CZ` reports it and writes 22:22:22 as such; README's Options section covers it

## [0.230.4] - 2026-12-08

### Fixed
- In browse mode, NVDA now stays in browse mode when focus lands on a list item (`<li tabindex="0">`, `role="listitem"`), and Enter or Space on one clicks it instead of focusing it and switching to focus mode. Chromium gives a list item `STATE_SYSTEM_READONLY` by default on Windows (`ShouldHaveReadonlyStateByDefault`), and NVDA's `shouldPassThrough` returns False for anything read-only except its exempt roles. `shouldPassThroughNVDA` (`preset/browse_nvda.go`) now also counts these default read-only roles as read-only (`readOnlyByDefaultNVDA`), which takes the place of the special case for a focused plain `role=list`. Before, NVDA played the focus mode sound and VoiceOver came back on
  - NVDA's exception (#13221) is kept: a focused list item whose list is focusable (`<div role="list" tabindex="-1">`, Slack's message list) still switches when focus lands on it, and on Enter or Space on the focused item (NVDA tests the focused state, `FocusedElement.Focused`, set from the active element of its root (document or shadow root) in `activate` and `caretPassThrough`; the announcer still follows `document.activeElement`, so focus inside a shadow root is not covered end to end). `ContextItem.Focusable`, from Chromium's `focusable` property, records whether the list is focusable
  - An option (`kListBoxOption`, not read-only by default) still switches, on focus and on activation; Alt+ArrowDown/Up on a list item is unchanged (`NVDAExpandableControl` ignores read-only, as NVDA's `_isExpandableControlAtCaret` does)
  - VoiceOver's wording is unchanged; it stays off on such an item, following NVDA's mode
- `TestNVDAShouldPassThrough` and `TestNVDAShouldPassThroughOnActivate` (list item, option, a list item in a focusable list) and `TestE2EBrowseModeSwitching` (NVDA's `test_focus_mode_on_focusable_read_only_lists` markup, and a plain `<li tabindex="0">`) cover it; README's browse mode Switching paragraph updated

## [0.230.3] - 2026-12-08

### Fixed
- VoiceOver now speaks the web area when a tab is switched to (`tabSwitch`, or a `tabClose` that activates a neighbour) and nothing in it has focus: the page's title (whitespace collapsed), then "HTML content" (`preset.VoiceOverWebArea`), as on a page load or VO+Fn+F3 with nothing focused, with VoiceOver's cursor on the web area so VO+Right starts at the top (`voTabEntered` in `session/pageload.go`, called by `attachAnnouncer`). Chrome on macOS fires a focus event on the focused node whenever the tab's web contents gains window focus (`BrowserAccessibilityManager::OnWindowFocused`, `FireFocusEventsIfNeeded`; `OnWindowBlurred` forgets the last focus, so it fires on every return), the root web area when nothing is focused, posted as `NSAccessibilityFocusedUIElementChangedNotification`. Before, VoiceOver said nothing
  - A focused element in the tab entered is spoken in full by its focus change, as before, without the web area
  - A document still loading, or that loaded while hidden (its load entry still queued), is left to VoiceOver's page load handling, the one utterance
  - A new blank tab (`tabOpen`) stays silent: Chrome focuses its address bar, not the web contents, and a blank page has no title
  - Silent while VoiceOver is off (NVDA not in focus mode, decided after NVDA's own tab-return handling); NVDA is unchanged
- `TestE2ETabSwitchNVDA` expects VoiceOver's "<title>", "HTML content" in focus mode and silence in browse mode; new `TestE2EVoiceOverTabSwitch`; README's tab-switching paragraph updated

## [0.230.2] - 2026-12-08

### Fixed
- NVDA now speaks `ariaNotify` by the UI Automation notification processing Chrome on Windows raises it with (`BrowserAccessibilityManagerWin::FireAriaNotificationEvent`), as NVDA's `event_UIA_notification` does (`session/arianotify.go`'s `uiaProcessing`):
  - `{ interrupt: "pending", priority: "high" }` (`ImportantMostRecent`, which Chrome resolves as `"all"`) now cancels NVDA's speech, as `{ interrupt: "all" }` (`MostRecent`) does; `"pending"` alone (`CurrentThenMostRecent`) still doesn't
  - During a say all started in the same batch, one of those no longer marks the say all cut off: NVDA speaks it at once (`Spri.NOW`) and the say all resumes. It is put after the reading chunk being said
  - `{ priority: "high" }` (`ImportantAll`, `Spri.NEXT`) goes after the say all's chunk being said, and a normal one after the chunks queued, as assertive and polite live regions do (`sayAllLiveAt`); outside say all both are appended, nothing cut off, as before
  - NVDA still says nothing of it in sleep mode (`insertSaid`, an `appendSaid`-based `insertLiveSaid`). VoiceOver is unchanged
- `TestE2EAriaNotify` covers pending with and without priority high, priority high after focus speech, and each kind during a say all; README's `ariaNotify` paragraph and the comments in `session/arianotify.go` and `session/interrupt.go` describe the rules

## [0.230.1] - 2026-12-08

### Fixed
- Waking NVDA (NVDA+Shift+S, NVDA+Shift+Z in the laptop layout, or `nvdaChangeMode`) after the active tab's page loaded while asleep (`goTo`, a link, a reload, or a tab first entered asleep) now does what NVDA does on a page load, after "Sleep mode off": NVDA makes no browse mode document in sleep mode (`treeInterceptorHandler.update`), so the `gainFocus` that `toggleCurrentAppSleepMode` fires on waking creates it and runs its first `event_treeInterceptor_gainFocus` (`session/sleep.go`, `session/pageload.go`'s `docLoaded`). From the mode NVDA was in before sleeping: the focus spoken (the fake focus event), native selection mode with `NativeSelectionMode`, then browse mode with its sound if NVDA was in focus mode, the title and say all (the cursor left at the last chunk read), or "<title> document" and the line; focus mode on a focused field (auto pass-through); with `EnableOnPageLoad` off, focus mode and the document's text. Before, only "Sleep mode off" was heard, and NVDA stayed in focus mode if it had been in it
  - Recorded per tab, until waking on it or its first focus awake (a tab entered awake after waking on another does the page load then, not a return to its kept document); a page unchanged while asleep wakes as before (the focused element announced again)
  - Woken by `nvdaChangeMode` into another mode than the one the load ends in, that mode change cuts the page load's speech off and stops its say all, as NVDA+Space after NVDA+Shift+S would, so the cursor stays where the say all started
  - VoiceOver is unchanged: off while asleep, its page load ran at load time and isn't repeated
- `TestSleepMode` (a load asleep in focus mode: "Sleep mode off", "(sound: browse mode)"; then the page unchanged) and `TestE2ESleepMode` (waking after `goTo` in browse mode and in focus mode, woken by `nvdaChangeMode` into focus mode after a load, and unchanged, and a tab loaded asleep entered awake after waking on another tab, which gets its page load, with NVDA+Up checking the stopped say all left the cursor at the top), `TestE2EFirstFocusNativeSelectionMode` (changed for the wake page load); README's Sleep and Page load paragraphs updated

## [0.230.0] - 2026-12-08

### Added
- VoiceOver's hint now starts with where the item is: "You are currently on a <role>, inside of <container>." (`voiceOverLocation` in `preset/hints.go`), spoken as an item of its own before the instructions and the help tag, after a pause and by VO+Shift+N. A focused link's hint is "You are currently on a link, inside of HTML content.", "To click this link, press Control-Option-Space."
  - Every item VoiceOver lands on gets it: one with no instructions too. A heading, a landmark, an image or a read-only field now has a hint ("You are currently on a content information, inside of HTML content." for a `<footer>` reached from the rotor or Quick Nav), and VO+Shift+N reads it rather than saying the item has none
  - The role is the item's as VoiceOver speaks it (`roleWord`: "link", "heading level 2", "content information"; "group" for a group with none). An item VoiceOver speaks no role for (static text, a run of marked text such as a deletion or a highlight, a list item, a cell, an option) has no such sentence: what VoiceOver says for it isn't recorded
  - The container is the nearest ancestor VoiceOver reads as a group (`preset.VoiceOverGroupRoles`, moved from the session's `voGroupRoles`) with a role word, so a row is passed over for its table; else the web area, "HTML content", Chrome's AXRoleDescription for it (Safari's is "web content"), a frame's document too. It is taken from `FocusedElement.Context` (with the focused element itself for an active descendant); an item the VoiceOver cursor reaches without focus (VO arrows, the rotor, Quick Nav, VO+Shift+N) has its ancestors from VoiceOver's tree or the browse buffer (`voInTree`, `voInBuffer`). Low confidence on which ancestor VoiceOver names, kept in one place (`voiceOverContainer`)
  - A group keeps its "To start interacting with the items in this <role>…" after the sentence; the help tag stays last
  - The article is always "a", the only one recorded ("a content information", "a group"), so "a image" (low confidence); the recordings' other form, "You are currently in a group." with no container, isn't modelled
  - Sources (medium confidence): [The Gymnasium](https://thegymnasium.com/take5/introduction-to-screen-readers-using-voiceover) ("You are currently on a content information, inside of web content.") and [egghead](https://egghead.io/lessons/screen-reader-navigate-a-webpage-with-voiceover-in-safari) ("You are currently on web content. To enter the web area, press Control-Option-Shift-Down Arrow."), both VoiceOver with Safari
  - NVDA is unchanged: it has no hints
- `TestVoiceOverHintLocation`, `TestVoAsGroupHint` (containers from VoiceOver's tree) and the VoiceOver browser tests cover it; the native `<select>` transcripts (`testdata/select*.golden`) have the sentence

### Changed
- The README's hints section and the agent's screen reader guide (`agent/SCREEN_READER.md`) describe the sentence

## [0.229.2] - 2026-12-08

### Changed
- The tree test in `session/voiceover_test.go` covers a `<del>` nested in an `<em>` and in a `<mark>`; test only, no behaviour change (the words already come from `voRunWord` in `session/voiceover.go`)

## [0.229.1] - 2026-12-08

### Fixed
- NVDA's typing echo and Caps Lock's lowercase beep for characters that reach the page outside focus mode, as in NVDA: a typed character fires `event_typedCharacter` on the focus whatever the mode (browse mode has no handler of its own; only sleep mode drops it), which speaks it with `speech.speakTypedCharacters` and then beeps for a lowercase letter with Caps Lock on. Before, only focus mode (and review mode entered from it) echoed or beeped (`nvdaHears` in `session/editing.go`)
  - Covers single letter navigation off, `TrapNonCommandGestures` off, the key one-key pass-through (NVDA+F2) passes from browse mode, and a field still focused after NVDA+Space, for `press` and `type` alike; never sleep mode, input help, or a key NVDA keeps (quick navigation, a trapped key)
  - The focus decides, as `isFocusEditable` does: a still-focused text field echoes with the default "Only in edit controls", the page's document (read-only, Chromium's `ShouldHaveReadonlyStateByDefault`) only with "Always"; a password field's characters are "star". The lowercase beep plays whatever the echo setting
  - The field's own speech (caret, selection, deleted text, auto select detection) stays focus mode's
  - VoiceOver, off outside focus mode, is unchanged
- `TestTypedCharacter` covers which modes hear typing (`nvdaHears`) and the focus's editable/"Always" decision, `TestCapsLockTyping` the beep on the read-only document; `TestE2ESingleLetterNavigation` covers "Always" and the Caps Lock beep with letters off, `TestE2EOneKeyPassThrough` a key passed from browse mode on a focused field

### Changed
- The README's typing echo paragraph describes the echo outside focus mode, and its Caps Lock paragraph the beep in browse mode

## [0.229.0] - 2026-12-08

### Added
- VoiceOver speaks an element's `aria-keyshortcuts`, which Chromium gives it as `AXKeyShortcutsValue`, the raw string (`ax_platform_node_cocoa.mm`), and which VoiceOver speaks on focus and with VO-Right Arrow (WebKit bug 221997, verified fixed on macOS 14.1.1 with Chrome 119):
  - For the focused element, its active descendant and the item the VoiceOver cursor speaks, as one item, last: after the position and the description (also when the description is the help tag), before the hint (`preset.Announce`, `appendKeyShortcutsVoiceOver`). Low confidence on the words and the place: no source gives them
  - Passed through VoiceOver's punctuation level like other page text: at "some", "Save", "button", "Control plus S"
  - Not said for an ancestor focus enters, in the rotor's or Item Chooser's items, or in hints
  - NVDA is unchanged
- `TestAnnounceFull` and `TestAnnounceRoles` cover it, with an active descendant and a help tag; `TestE2EFocusEnteredStates` (none for the entered group, said for a focused button), `TestE2EFieldProperties` and `TestE2EVoiceOverCursor` too

## [0.228.0] - 2026-12-08

### Added
- The VoiceOver cursor reads deletions, insertions, highlights, suggestions, comments and blockquotes as Chromium gives them to VoiceOver (`ax_platform_node_cocoa.mm`: an `AXGroup` each, `<del>` with `AXDeleteStyleGroup`, `<ins>` with `AXInsertStyleGroup`, the text of a `<mark>` and a suggestion annotated) (`session/voiceover.go`):
  - A `<del>`, `<ins>`, `<mark>`, `role="suggestion"` or `role="comment"` in running text is an item of its own, its word, then its text: `<p>Price <del>$10</del> <ins>$8</ins></p>` is "Price", "deletion", "$10", "insertion", "$8" with VO+ArrowRight. Before, their text was read bare
  - The words: Chromium's role descriptions "deletion", "insertion", "comment", "suggestion" (`ax_strings.grd`); TetraLogical heard "deletion" and "insertion" with the text (macOS 15.5, Chrome 139; medium confidence); "highlighted" for a `<mark>` as TetraLogical heard it, not Chromium's "highlight" (medium-low confidence; `voHighlightWord`, one constant beside `voPercentWord`); a suggestion and a comment taken to be said the same way (low confidence)
  - VO+L, VO+P, VO+S, VO+A and grouping items say the same word before the run's text (low confidence on its placement; one helper, `voRunWord`)
  - A `<blockquote>` is a group (`voGroupRoles`), as a list is: VO+ArrowRight says "blockquote", then goes into it
  - `preset.VoiceOverRunWord`; `roleWords` has "deletion", "insertion", "comment" and "suggestion", so a focusable one says its role ("Old", "deletion"). Focus moving into one says no word for it, as before
  - NVDA, whose browse mode reports them its own way, is unchanged
- `TestVoTreeItems`, `TestAnnounceRoles`, `TestE2EVoiceOverCursor` and `TestE2EVoiceOverRoleDescriptions` cover them

## [0.227.1] - 2026-12-08

### Fixed
- NVDA's say all stalls without moving the cursor where the speech mode drops its speech, as in NVDA: say all moves the caret only from the `CallbackCommand` at the start of each chunk (`say-all:lineReached`, `speech/sayAll.py`), which never runs when `speech.speak` returns before the synthesizer. Before, every say all read to the end of the document and left the cursor at the last chunk, whatever the speech mode (`sayAllDropped`, `stallSayAll` in `session/speech.go`)
  - In off and beeps modes, NVDA+Down arrow (browse mode, a focused field, a rich text editor), Numpad plus (the review cursor) and NVDA+Control+Alt+arrows (a table) leave the cursor, review cursor or caret where it was. Beeps mode records one "(beep)", for the first chunks `speakWithoutPauses` speaks, not one per chunk; off mode nothing. The result says NVDA read nothing and didn't move
  - The stalled say all waits until the next key, which stops it (`cancelSpeech`), even in a later batch; with skim reading on, a skim key resumes it (`startedFromScript=None`: the say all's own), stalling again
  - A page load's say all (`readText(CURSOR.CARET)`, not started from a script) and the title before it are dropped in off, beeps (one beep each) and on-demand modes, and the cursor stays where the load put it: the top, the focused element, or where it was left
  - In on-demand mode a say all started from a key, and a skim reading resume of it, reads as in talk mode
  - VoiceOver, its page-load reading included, is unchanged
- `TestSayAllSpeechMode`; `TestE2ESayAllBeepsOtherPaths` covers the review, table, field and rich editor say all in beeps mode; `TestE2ESpeechMode` covers say all in beeps mode and page loads in on-demand and beeps modes

### Changed
- The README's "NVDA's speech mode" paragraph describes say all stalling and the cursor staying put

## [0.227.0] - 2026-12-08

### Added
- NVDA's messages for four bound global commands that were "not simulated", in every mode NVDA takes keys in, in NVDA's message windows and a JavaScript dialog, the key kept from the page (`session/globalinfo.go`), worded from NVDA's source and catalogue:
  - NVDA+Shift+B (say_battery_status): "No system battery", as on a desktop (`winAPI/_powerTracking.py`)
  - NVDA+Control+F1 (reportAppModuleInfo): " chrome.exe is currently running." (NVDA has no app module for Chrome); in NVDA's own browseable message window, " nvda module is loaded.  nvda.exe is currently running."
  - NVDA+Shift+D (cycleAudioDuckingMode): the next audio ducking mode from NVDA's default ("Duck when outputting speech and sounds", "Always duck", "No ducking")
  - NVDA+Alt+S (cycleSoundSplit): the next of NVDA's default `includedSoundSplitModes` ("NVDA on the left and applications on the right", "NVDA on the left and applications in both channels", "Sound split disabled", in pgettext's "SoundSplit" context)
  - Battery status and app module info speak in on-demand speech mode (`speakOnDemand`); the ducking and sound split cycles change silently there
  - The ducking mode and sound split state are part of the configuration NVDA+Control+C saves and NVDA+Control+R puts back
  - VoiceOver never gets NVDA+ keys and is unchanged
- `TestAudioCyclesAndAppModuleInfo`, `TestAudioCyclesTranslated`; `TestE2EGlobalInfoCommands` covers each key

### Changed
- The README's "Bound, but not simulated" paragraph names NVDA+B as the one global information key left unsimulated, and NVDA+Control+Escape (screen curtain, which opens a warning dialog) as not simulated either

## [0.226.0] - 2026-12-08

### Changed
- NVDA+Numpad Delete and NVDA+Shift+Numpad Delete pressed again (laptop NVDA+Delete and NVDA+Shift+Delete), as `script_caretPos_currentDimensions` and `script_navigatorObject_currentDimensions` do with `getLastScriptRepeatCount() > 0` (a third press too): the object's `locationText`, "Object edges positioned … percent from left edge of screen, …", or "No location information". Before, the second press repeated the first
  - NVDA+Numpad Delete (`reportFocusObjectLocation`): the focus object's edges, the focused element's, or with nothing focused the document's, whose location in Chromium is its web area's: the viewport (the window's inner area), not the body's box
  - NVDA+Shift+Numpad Delete (`reportCurrentNavigatorObjectLocation`): the navigator object's edges, the object NVDA+Numpad 5 reads
  - `sayObjectLocation` measures with `objectRectJS`, so the bindable `reportCurrentNavigatorObjectLocation` script (`NVDASettings.Gestures`) changed too: with the navigator on a document, or a frame's document, it gives the viewport, or the frame's content box, not the body's box
  - Spoken on demand too. VoiceOver is unchanged
- `TestLocationMessages` and `TestE2EGlobalInfoCommands` cover the second presses: the document with nothing focused, the heading under the review cursor, a focused button; `TestE2EGlobalInfoFrameEdges` a frame's document, measured as its frame's view: the iframe's content box, border and padding included

## [0.225.0] - 2026-12-08

### Added
- NVDA's other unbound globalCommands scripts whose feature is simulated, bindable with `NVDASettings.Gestures` and run in every mode NVDA takes keys in (`preset.NVDAGlobalScripts`; `session/globalreport.go`), as `globalCommands.py` words them:
  - toggleSimpleReviewMode: "Simple review mode on" / "Simple review mode off" (`NVDASettings.SimpleReviewMode`)
  - reportCaretLocation and reportReviewCursorLocation (NVDA+Numpad Delete's and NVDA+Shift+Numpad Delete's), reportCurrentNavigatorObjectLocation and reportFocusObjectLocation ("Object edges positioned …"), "No location information" when there is none
  - review_currentSymbol: the symbol replacement of the character at the review cursor, in its language, else the synthesizer's ("and" for "&"), or "No symbol replacement"; pressed twice, a browseable message "Character: &\nReplacement: and" titled "Expanded symbol (English (United States))"
  - reportCaretLanguage: the language of the character at the caret, as `getLanguageDescription` names it ("English (United States)"), "{languageDescription} (not supported)" when the OneCore synthesizer has no voice for it, whatever `ReportNotSupportedLanguage` is, or "Unknown language"; pressed twice, a browseable message titled "Language at caret position"; its strings in pgettext's "reportLanguage" context
  - reportFormattingAtCaret, showFormattingAtCaret, reportFormattingAtReview, showFormattingAtReview and reportFormatting (NVDA+Shift+F's script, on another key)
  - reportLinkDestinationInWindow: NVDA+K's destination in a browseable message at the first press
  - activateReviewCursorDialog and activateDocumentNavigationDialog: the settings dialog on its Review Cursor or Document Navigation panel
  - reportActiveConfigurationProfile: "normal configuration profile active"
  - Those `globalCommands.py` marks `speakOnDemand` (the locations, review_currentSymbol, reportCaretLanguage, reportFormattingAtCaret, reportFormattingAtReview, reportFormatting, reportActiveConfigurationProfile) speak in on-demand speech mode; toggleSimpleReviewMode, the show scripts, reportLinkDestinationInWindow and the panels' don't. With no page, those that need one say nothing
  - Input help says each script's description word for word; the agent's prompt lists the reporting scripts apart from the setting toggles (`preset.IsNVDAGlobalSettingScript`)
  - VoiceOver doesn't read `NVDASettings` and is unchanged
- `TestE2ENVDACustomGlobalGesturesReports`; `TestValidateNVDASettings`, `TestSettingKeysGlobalGestures`, `TestGlobalScriptRuns`, `TestInputHelp`, `TestE2EInputHelp` and `TestScreenReaderGuideFollowsPreset` cover them

### Changed
- Validation of `NVDASettings.Gestures` no longer rejects toggleSimpleReviewMode as not simulated (its setting is since 0.221.0)
- The README's "Bindable quick navigation (Input Gestures)" section and its object navigation paragraph describe the new scripts

## [0.224.1] - 2026-12-08

### Fixed
- VoiceOver's rotor menus now say a list as VoiceOver does: VO+U and ArrowLeft / ArrowRight in them say "<Name> menu" then the selected item ("Headings menu", "Welcome heading level 1"), and for a list with no item on the page "No items in", "<Name> menu" ("No items in", "Articles menu"). This wording is from a recorded VoiceOver session ([The Gymnasium](https://thegymnasium.com/take5/introduction-to-screen-readers-using-voiceover): "No items in, Articles menu.", "Links menu.", "No items in, Web Spots menu."; medium confidence, VoiceOver with Safari, but the rotor is VoiceOver's own). The selected item after the name is kept from before; the recording does not show it (low confidence). Before, only the bare name ("Headings"), and an empty list's name alone
  - Every list the Web Rotor setting (`Preset.VoiceOverWebRotor`) includes is in the rotor even when the page has none of its items, Articles and the other optional lists too (`voRotor`); VO+Command+ArrowDown / ArrowUp and arrow-key Quick Nav on an empty list find nothing, as on any list with no next item
  - Unchanged: the action's result (the list and its count), VO+Command+ArrowLeft / ArrowRight's and Quick Nav's rotor turn (the bare name), the Item Chooser, the help menus, the webpage summary and VO+Shift+I counts, and NVDA
- `TestVoRotorMenuSpeech`; `TestE2EVoiceOverRotor`, `TestE2EVoiceOverRotorFilter`, `TestE2EVoiceOverArrowQuickNav`, `TestE2EVoiceOverRoleDescriptions` and `TestE2EVoiceOverWebRotor` (an empty Images list: "No items in", "Images menu") updated; README, `agent/SCREEN_READER.md` and the agent prompt (`agent/render.go`) updated

## [0.224.0] - 2026-12-08

### Added
- The Advanced panel of NVDA's settings dialog has its controls for the simulated annotation settings, from `AdvancedPanel` and `AdvancedPanelControls` (`gui/settingsDialogs.py`), in NVDA's order, labels through NVDA's catalogue (none has an access key):
  - The property page is described by its warning: "Warning!" and "The following settings are for advanced users. …", two catalogue messages on two lines (`panelDescription`)
  - The warning check box "I understand that changing these settings may cause NVDA to function incorrectly.", in a group box with no label (a grouping NVDA doesn't speak). It is not a setting: it is unchecked whenever the panel is made
  - The Restore defaults button (a new button control: Space or Enter presses it, focus staying on it, nothing said), always enabled, which sets the two annotation check boxes back to `preset.NVDADefaults()` (`restoreToDefaults`)
  - The "Annotations" grouping with "Report 'has details' for structured annotations" (`ReportDetails`) and "Report aria-description always" (`ReportAriaDescription`), disabled and skipped by Tab until the warning box is checked (`advancedControls.Enable`)
  - OK applies them as `session.SetNVDASettings` would, only as `AdvancedPanel.onSave` does: with the warning box checked, or with defaults restored and every control still at its default (`haveConfigDefaultsBeenRestored`), so Restore defaults then OK applies the defaults even with the warning box unchecked
  - The Advanced panel's other controls (UI Automation, terminals, logging, …) have no simulated setting and are left out. VoiceOver is unchanged
- `TestSettingsPanel`, `TestE2ENVDASettingsPanels`, `TestE2EReportDetails` and `TestE2EReportAriaDescription` cover it: unchecking "Report aria-description always" there and pressing OK stops browse mode reading an `aria-description` by line

### Changed
- The README's settings panels paragraph lists the Advanced panel's controls instead of naming Advanced among the categories with none

## [0.223.0] - 2026-12-08

### Fixed
- VoiceOver no longer words an ARIA combo box as a native `<select>`. Before, any combo box without `aria-autocomplete` or a datalist was one: value first, "menu pop-up", "button", "pop-up button" in the rotor and the popup hint. Now only a native `<select>` is one (`isSelect`), told by the DOM (`AXState.SelectElement`, not in the JSON: CDP gives both as a plain combobox), as Chromium's `+nativeRoleFromAXRole:` (`ax_platform_node_cocoa.mm`) gives only `kComboBoxSelect` to VoiceOver as `NSAccessibilityPopUpButtonRole`, and `kTextFieldWithComboBox` and `kComboBoxMenuButton` as `NSAccessibilityComboBoxRole`, with no role description of Chromium's (`browser_accessibility.cc`), so AppKit's "combo box"
  - Any other combo box, editable (`<input role="combobox">`) or select-only (`<div role="combobox" tabindex="0">`), says its name, value or placeholder, its popup type as a state (`AXState.HasPopup`, else Blink's implicit listbox), expanded / collapsed, required, invalid data, dimmed, then "combo box": "City", "list box pop-up", "collapsed", "combo box". TetraLogical heard an input with a datalist as "list box pop-up, combobox" (Chrome 139, macOS 15.5)
  - `voPopupWords["listbox"]` is now "list box pop-up", TetraLogical's spelling (medium confidence either way), for a button with `aria-haspopup="listbox"` too
  - The rotor and Item Chooser list it as "City combo box" (`VoiceOverItem`)
  - Its hint: an editable one the text field's ("To enter text in this field, type."), a select-only one the popup's ("To display a list of options, press Control-Option-Space."), low confidence for both
  - A native `<select>` is unchanged ("Medium", "Size", "menu pop-up", "collapsed", "button"), and so is NVDA, which never used these rules
- `TestAnnounceRoles`, `TestVoiceOverItem`, `TestVoiceOverInstructions` and `TestE2EVoiceOverRoleDescriptions` (an editable and a select-only ARIA combo box beside the `<select>`, and in the rotor) cover it

## [0.222.0] - 2026-12-08

### Added
- browseMode's sameStyle, differentStyle and verticalParagraph quick navigation scripts, bindable with `NVDASettings.Gestures` (`"nextSameStyle"`, `"previousDifferentStyle"`, `"nextVerticalParagraph"`, …) and performed (`session/stylequicknav.go`):
  - verticalParagraph (`_iterSimilarParagraph` with `info.location[0]`): the next (or previous) paragraph whose left edge on screen is the current one's, the left edge of the object at the paragraph's start (its buffer element, not the text nor an inline element Chromium leaves out), in screen pixels as NVDA+Numpad Delete takes them, from one `DOMSnapshot.captureSnapshot` layout box per key press (frames' documents offset by their frame's content box); an element with an empty box still has its left edge, as with Chromium's `accLocation`; a paragraph with no location (no layout node) matches one with none; read as the caret's paragraph (`OutputReason.CARET`, `UNIT_PARAGRAPH`), as P reads one; "no next vertically aligned paragraph"
  - sameStyle / differentStyle (`_iterTextStyle`): from the style at the cursor (going back, the character at it), past the rest of its run, across paragraphs (`_expandStyle`), to the next run of text in the same style, or in another (`_extractStyles`, `_mergeIdenticalStyles`), read with `OutputReason.CARET`; a run reaching its paragraph's edge goes on while the next paragraphs keep its style; at most 1000 paragraphs. "No next same style text", "No previous different style text", capitalised as browseMode's qn() has them (`preset.NVDAGestureError`)
  - A style is browseMode's `STYLE_ATTRIBUTES`: font, size, color, background color, bold, italic, underline, strikethrough and marked (a highlight, or a `<mark>`'s MARKED_CONTENT). `_extractStyles` turns every font setting on, so the text's formatting (NVDA+F's, `textFormatsOf`) is taken from the page when the buffer has none (every font setting off, NVDA's default); nothing more is spoken. Text with no text attributes of its own (an image's name, a control with no text) has an empty style; a list marker has its item's
  - Input help says their descriptions ("moves to the next same style text")
  - VoiceOver's Quick Nav, its style and colour find commands included, is unchanged
- `TestE2ENVDAStyleQuickNav`; `TestValidateNVDASettings` accepts the six scripts and checks their messages

### Changed
- Validation of `NVDASettings.Gestures` no longer rejects sameStyle, differentStyle and verticalParagraph as not simulated
- The README's "Bindable quick navigation (Input Gestures)" section describes the three items

## [0.221.0] - 2026-12-08

### Added
- `NVDASettings.SimpleReviewMode`, NVDA's `reviewCursor.simpleReviewMode` (on by default, in `NVDADefaults`). With it off, object navigation walks the plain tree, as `script_navigatorObject_parent` / `firstChild` / `previous` / `next` do (`globalCommands.py`): NVDA+Numpad8 / 2 / 4 / 6 and their laptop keys (NVDA+Shift+arrows) go to the parent, first child, previous and next object, layout objects included (unnamed sections, paragraphs and groupings, empty text), and previous / next stay among the object's siblings. The messages when there is nowhere to go don't change
  - NVDA+Numpad3 / 9 (the flattened view, `nextInFlow` / `previousInFlow`) stay simple whatever the setting, as in NVDA
  - The Review Cursor panel has its "&Simple review mode" check box after "Follow &mouse cursor", as `ReviewCursorPanel` orders them
  - The agent's settings guide says when it is off
  - NVDA gives `toggleSimpleReviewMode` no key, and browse mode's quick navigation scripts are the only ones `NVDASettings.Gestures` binds, so there is no key to toggle it
  - VoiceOver is unchanged
- `TestSimpleReview`, `TestObjectLineInBuffer`, `TestSettingsPanel`, `TestE2EReviewEverywhere` (desktop and laptop keys) and `TestE2ENavigatorRepeats` cover it; the README's object navigation and settings panel paragraphs describe it

### Changed
- A paragraph (`<p>`, `role="paragraph"`) is NVDA's paragraph role in the preset's NVDA wording, Chrome's IA2_ROLE_PARAGRAPH (`ax_platform_node_win.cc`), which NVDA calls Role.PARAGRAPH: spoken as an object ("paragraph"), as the navigator object with simple review mode off, focused, or on mouse enter with `ReportObjectRoleOnMouseEnter`. Before, it had no role label. Browse mode doesn't say it, as before
  - A paragraph isn't announced as focus enters a control inside it (it is layout to NVDA), unless it has an `aria-roledescription`, which makes it content. Focus ancestors are also told apart by roledescription, so moving from a plain paragraph into one with a roledescription announces it (`TestAnnounceNVDAContext`)

## [0.220.0] - 2026-12-07

### Added
- NVDA's unbound globalCommands scripts that change a simulated setting, bindable as NVDA's Input Gestures dialog binds them (`session/globalgestures.go`; gestures.ini's `[globalCommands.GlobalCommands]`): `NVDASettings.Gestures` maps a key to the script's name (`"kb:nvda+alt+l": "toggleReportLinks"`), listed in `preset.NVDAGlobalScripts`:
  - On / off toggles, each saying `globalCommands.py`'s message ("report links off", "report landmarks and regions on", "report if clickable off", "report figures and captions on", "report highlighted off", "report colors on", "Ignore blank lines for line indentation reporting on", "delayed character descriptions on", "report CLDR characters off"): links, headings, lists, tables, table cell coordinates, graphics, landmarks, articles, frames, figures, clickable, groupings, block quotes, font name, font size, superscripts and subscripts, revisions, highlighted text, colors, alignment, paragraph indentation, blank lines for line indentation, delayed character descriptions and CLDR. toggleReportLinkType says "Report link type on/off", or with report links off "The report links setting must be enabled to toggle report link type", changing nothing
  - Cycles: toggleReportFontAttributes ("Do not report font attributes", "Speak font attributes", "Braille font attributes", "Speak and braille font attributes"), toggleReportSpellingErrors ("Report errors Sound", …, its braille bit kept), toggleReportLineIndentation ("Report line indentation Tones"), toggleReportTableHeaders ("Report table headers Rows"), cycleSpeechAutomaticLanguageSwitching ("Automatic language and dialect switching on"), toggleMouseTextResolution ("Mouse text unit resolution character") and cycleParagraphStyle ("Single line break")
  - A bound key runs its script in every mode NVDA takes keys in, after the sleep key, input help, MathCAT's interaction and NVDA's dialogs, before NVDA's own command for the key, after browse mode's and the focused text field's scripts (`scriptHandler`'s order): browse mode keeps a key it binds, and traps a character key with no script (a beep) with `TrapNonCommandGestures` on, unless single letter navigation is off (`getAlternativeScript`). Input help says the script's description ("Toggles on and off the reporting of links"); the agent's prompt lists the bindings
  - `preset.NVDAFontAttributeReporting` / `SetNVDAFontAttributeReporting` and `NVDASpellingErrorFlags` / `SetNVDASpellingErrorFlags` give fontAttributeReporting and reportSpellingErrors2 with their braille bit, which the settings dialog's font attributes combo box now keeps too
- `TestSettingKeysGlobalGestures`, `TestGlobalScriptRuns` and `TestE2ENVDACustomGlobalGestures`; `TestValidateNVDASettings`, `TestSetNVDASettings` and `TestInputHelp` cover the global scripts

### Changed
- Validation of `NVDASettings.Gestures` rejects unbound globalCommands scripts whose setting isn't simulated, saying why (toggleReportEmphasis, toggleReportStyle, toggleReportPage, toggleReportLineNumber, toggleReportLineSpacing, toggleReportCellBorders, toggleReportComments, toggleSpeakingOnNavigatingByUnit, toggleMouseAudioCoordinates, toggleSimpleReviewMode, the magnifier's toggleFollowMouse and its other toggles, OCR, Remote Access, braille, Speech Viewer, configuration profile triggers, toggleKeyboardLayout, speech_cycleUnicodeNormalization, a three-way feature flag in NVDA, and the braille_ show cursor, cursor shape and show selection, messages, focus context, speak on routing, review routing and Unicode normalization scripts). VoiceOver is unchanged
- The README's "Bindable quick navigation (Input Gestures)" section describes the global scripts

## [0.219.0] - 2026-12-07

### Added
- NVDA reads the document's text after "<title> document" when it speaks the page's document as focus in focus mode, in `session/doctext.go`: on focus lost, on a page load with `NVDASettings.EnableOnPageLoad` off, on coming back to a tab in focus mode with the page's focus on the document, on focus coming back to the document from NVDA's own dialogs and messages or an application left, and on NVDA+Tab with nothing focused
  - `speech.getObjectSpeech` reports an object's text content when its `_hasNavigableText` is true, as it is for Role.DOCUMENT (`NVDAObjects/__init__.py`), except for the root of a browse mode document not passing keys through: browse mode stays silent on focus loss, and NVDA+Tab there is unchanged
  - With a selection that isn't collapsed, "selected …" (`getPreselectedTextSpeech`); else the line, "blank" for a blank one. Chromium's `get_caretOffset` gives 0 (S_FALSE, success to comtypes) without a visible caret or selection (`ax_platform_node_win.cc`), so it is the first line
  - Chrome's non-editable document has no Editor overlay, so its text is the root's own IAccessibleText (`IA2TextTextInfo`), which doesn't step into child objects: the text directly under the root (`<body>` being ignored when it has a block child; a body of inline content alone is an unignored generic, one embedded object character, so nothing is heard) is read, and each other child is an embedded object character (U+FFFC), kept for the locale's symbols (English has none: heard as nothing). `Hello <button>OK</button><p>…</p>` reads "Hello"; a page starting with a heading, a paragraph or `<main>` adds nothing audible; an empty one says "blank". The line runs up to the root's first child laid out as a block, or a line break; text wrapped over several lines on screen is read whole (not modelled)
  - Known cost: the root's children come from a full `buildVbuf` on each focus loss, page load, tab return and NVDA+Tab in focus mode (about 0.4 s at 1,000 links, 1.6 s at 4,000; before, one `document.title` evaluation), growing with the page; fetching only the root's children (`Accessibility.getRootAXNode` and `getChildAXNodes`) is not done
  - What is left of an embedded object character after the locale's symbols (`symbols.dic`, as zh_HK's) is dropped as nothing in `speakSymbols`; the selection is worked out in a few page calls however many children the root has, and the focus-return path reuses its buffer
  - The editable top document (`designMode`) now reads its line at the caret on focus lost as it does on load ("Design document editable Second line"), and its editor goes on from there
  - VoiceOver is unchanged
- `TestE2EFocusLost`, `TestE2EFocusLostInlineBody`, `TestE2EPageLoad`, `TestE2EPageLoadEditableDocument`, `TestE2ETabSwitchNVDA`, `TestE2ECollapseOrExpand`, `TestE2EMenuStartFocus` and `TestE2EReportCommands` cover it; the README's "Focus lost", "Page load" and tab switch paragraphs and NVDA+Tab describe it

## [0.218.0] - 2026-12-07

### Added
- NVDA speaks math through MathCAT, as it does (`mathPres`): the `mathcat` package runs MathCAT itself, the version NVDA bundles (0.7.2, nvda-mathcat's `libmathcat_py`) with its own rules, built for WebAssembly (`mathcat/mathcat.wasm`, from the crate in `mathcat/wasm`, rebuilt with `mathcat/wasm/build.sh`) and run with wazero (`github.com/tetratelabs/wazero`), so it needs neither cgo nor Rust. MathCAT's MIT license is in `mathcat/LICENSE.MathCAT`
  - MathCAT gets NVDA's default math preferences (`applyUserPreferences`): English, NVDA's own math language setting; ClearSpeak (`getConfigForSpeechStyle`); Medium verbosity; no sounds; Enhanced navigation; TTS SSML, and the capital letter settings of NVDA's synthesizer. Its SSML becomes NVDA's speech as `convertSSMLTextForNVDA` makes it for OneCore: each run of text an item, a character in character mode an item of its own, breaks and prosody silent, a phoneme its text, the language switched to MathCAT's
  - The MathML is `ia2Web.Math`'s: a `<math>`'s inner HTML (Chromium's IA2 `math` attribute, comments stripped) in a `<math>` with the element's language, else a `data-mathml` attribute (given the language when it has none), else a single `<math>` child's. Invalid MathML says "Invalid math formatting found"
  - Browse mode (`_extendSpeechSequence_addMathForTextInfo`): NVDA's buffer renders no child of math (gecko_ia2's `renderChildren` for `ROLE_SYSTEM_EQUATION`), so a `<math>` is one line, read as MathCAT's speech ("x", "squared"), its role left out by line, in say all and by character (speech's `getPropertiesSpeech`), said by quick navigation and on focus ("math", "1 half")
  - Focus, NVDA+Tab and the navigator object (`getObjectSpeech`'s `Role.MATH` case): NVDA's object speech ends with MathCAT's ("math", "a", "over", "b")
  - NVDA+Alt+M on math starts MathCAT's interaction (`MathCATInteraction`): "math", then MathCAT zooming in; MathCAT's navigation commands have their keys (`navCommands.py`: arrows, Control / Shift / Control+Shift+arrows, Enter, Space, Home, End, Backspace and digits with their modifiers), each spoken as MathCAT says it ("Error in navigating math" on an error), on demand where NVDA marks them so; Control+C copies the navigation position as MathML ("copy as mathml"); Escape ("Exit math interaction") gives focus back, the browse mode document saying "<title> document" when it had focus, then the line at the cursor (`event_treeInterceptor_gainFocus`). Input help describes these keys with NVDA's descriptions. Other keys work as in focus mode, no browse mode document being around NVDA's math object; focus moving or another document ends the interaction. NVDA+Alt+M while interacting says "Not math" (the navigator object is NVDA's math object, which has no MathML)
- `TestEngine` (`mathcat`), `TestMathSSMLSpeech` and `TestMathNavCommands`; TestE2ENVDACustomQuickNav covers the math quick navigation item

### Changed
- A `<math>` (Chromium's `MathMLMath`) is NVDA's math role (`ROLE_SYSTEM_EQUATION`) in the preset's NVDA wording, a marker in browse mode instead of layout; `preset.FocusedElement` has `MathSpeech`, the session's MathCAT speech for focused math
- `TestE2EMath` checks MathCAT's ClearSpeak in browse mode, on focus and through NVDA+Alt+M navigation, instead of NVDA+Alt+M's "not simulated" result
- The README's math paragraph says how math is spoken and navigated. VoiceOver's reading of math is unchanged (its buffer keeps a `<math>`'s children, as before)

## [0.217.0] - 2026-12-07

### Changed
- VoiceOver's wording of a progress bar, a meter and a description list's term, as TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5 ([VO-mac.html](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)), in focus speech, the VoiceOver cursor and its cursor-change speech (`preset/announce.go`):
  - A progress bar is "Announced as accessible name (if present) + current percentage value + 'progress indicator'". Chromium gives VoiceOver the number with its minimum and maximum (`ax_platform_node_cocoa.mm`), and VoiceOver makes the percentage, so without `aria-valuetext` the value is round((value − min) / (max − min) × 100) followed by "percent" (`voPercentWord`, low confidence on the form), from `AXState.ValueMin` / `ValueMax` (0 and 100 when one is missing): `<progress value="0.4">` says "40 percent, progress indicator" (it said "0.4000000059604645"), `<progress value="40" max="200">` "20 percent" (it said "40"). `aria-valuetext` is said as it is, an indeterminate bar says no value. "When progress indicator changes under VoiceOver cursor" speaks the same value (`preset.VoiceOverProgressValue`). Medium confidence
  - A meter "Announces as current value + fallback content/accessible name + 'level indicator'": its value comes before its name ("0.6, Disk, level indicator", `valueFirst`; the fallback content is not modelled, since Chromium gives no name for it: "0.5, level indicator"). Named by `aria-labelledby`, it says no value ("If the meter element is labelled using the `aria-labelledby` attribute, the value is not announced by VO in Chrome"). Medium confidence
  - A term (a `<dl>`'s `<dt>`, with or without `role="term"`; an inline `role="term"` has none) says its position: "Element content suffixed with 'term' along with list item number", "in Chrome, the current dt list item number out of the overall number of dt elements is also announced" ("Apple, term, 1 of 3"). `term` is in `setRoles`; it is not in the page-side `SET_ROLES` (`session/snapshot.go`), so only a `<dl>`'s `<dt>` is counted; the count covers the `<dt>`s, also through a `<div>` grouping them, not its `<dd>`s
- NVDA is unchanged: its focus speech, its progress beeps and speech (`NVDAProgressValue`) and its position (`NVDAPosInSet` / `NVDASetSize`) are as before
- `TestAnnounceRoles`, `TestAnnounceSameElement`, `TestVoiceOverItem`, `TestVoiceOverProgressValue`, `TestNVDAProgressValueUnchanged`, `TestVoCursorStateSpeech`, `TestE2EVoiceOverRoleDescriptions` (`<progress>`, `<meter>`, a `<dl>` read by the cursor), `TestE2EVoiceOverCursorChanges` (a bar of a 0 to 200 range), `TestE2EVoiceOverListMarkers` (a `<dl>` interacted with) and `TestE2EProgressBarUpdates` cover it; the README's wording paragraph and "Changes under the VoiceOver cursor" describe it

## [0.216.0] - 2026-12-07

### Added
- NVDA's unbound browse mode quick navigation scripts, bindable as NVDA's Input Gestures dialog binds them (`session/gesturenav.go`; browseMode's `addQuickNav` with `key=None`): `NVDASettings.Gestures` maps a key, as NVDA's gesture id names it (`"kb:j"`, `"kb:shift+j"`), to a script (`"nextArticle"`, `"previousToggleButton"`):
  - slider, clickable, article, grouping, tab, figure, menuItem, toggleButton, progressBar and math find what gecko_ia2's `_searchableAttribsForNodeType` finds in Chrome's buffer, by the IA2 (or MSAA) role Chromium gives, its `xml-roles` (an explicit `role` only: a native `<article>` isn't an article), a `<fieldset>` or `<figure>` tag, a name for a grouping, and Chromium's click action
  - Each is read as `_quickNavScript` reads it: clickable by line (its `readUnit`), the others whole. When there is none NVDA says its own message ("no next article", "no previous toggle button"); reference, Word's only, is "Not supported in this document"
  - In browse mode a bound key runs its script before the key's own command (a letter's quick navigation, an NVDA command); with single letter navigation off a bound character key reaches the page, and focus mode ignores the bindings. Skim reading and the review cursor follow it as other quick navigation
  - Input help says the script's `nextDoc` / `prevDoc` ("moves to the next article"); the agent's NVDA settings guide lists the bound keys
  - Validation (`TestValidateNVDASettings`) rejects an unknown script, a key that isn't a keyboard gesture for every layout, and the same key twice. sameStyle, differentStyle and verticalParagraph, which need text formatting runs and on-screen layout, aren't simulated, and binding them is an error; the README says so
  - VoiceOver is unchanged
- `TestE2ENVDACustomQuickNav` covers it; the README's quick navigation section lists the bindable items

### Changed
- `NVDASettings` holds a map now, so it can't be compared with `==`: compare with `reflect.DeepEqual`

## [0.215.0] - 2026-12-07

### Added
- VoiceOver's multiple selection in a list or table ([interaction commands](https://support.apple.com/guide/voiceover/cpvokys07/mac): "Start multiple selection in a list or table, and select each item: VO-Command-Return"; [select items](https://support.apple.com/en-asia/guide/voiceover/vo2735/9/mac)), in `session/vomultiselect.go`:
  - VO+Command+Return on a selectable item (an option, row, grid cell or tree item of a list box, grid, tree grid or tree, or a list item or cell Chromium gives a selected state) starts it and selects the item. It "temporarily turns cursor tracking off" (`voCursor.untracked`, as VO+Shift+Fn+F3 does), so focus stays where it is, and it keeps what tracking was before. Pressed again on an item of that list it toggles the item ("Deselect an item: Press VO-Command-Return"). On a plain list item or table cell, or off an item, it does nothing
  - VO+Command+F4, while multiple selection is on, deselects every other selected item of the list ("VoiceOver deselects all items except the one in the VoiceOver cursor"). Off it, it does nothing. VO+Fn+Command+F4 is still "Move the keyboard focus to the VoiceOver cursor"
  - Escape or Fn+Tab stop it, and the key still reaches the page. VO+Shift+ArrowUp out of the list, the cursor leaving it any other way, or a new document stop it too. Stopping "turns cursor tracking on", back to what it was before, unless VO+Shift+Fn+F3 changed it while the mode was on (that choice is kept)
  - Each selection is a Command-click (Meta) with real pointer events at the item's centre (`voMouseClick` now takes modifiers). Off macOS, Control is held as well, because the host's Chromium toggles a `<select multiple>` option on Control-click. Chromium's Cocoa bridge (`ax_platform_node_cocoa.mm`, checked in its source) has `accessibilitySelected` and `accessibilitySelectedRows` as getters only, and no `kSetSelection` for an option or row, so Chrome on macOS has no settable selection for VoiceOver to use: high confidence on that, medium on the Command-click
  - VoiceOver says nothing of its own when it starts or stops (Apple prints no words: low confidence). The page's selection change is heard as any change is. NVDA is unchanged: it never hears VO keys, only the page's resulting change through its own rules
- The keys are in `voCommands`, in the Commands menu (VO+H+H) and in keyboard help (VO+K), under Interaction, in Apple's words. The README and `agent/SCREEN_READER.md` describe them. `TestE2EVoiceOverMultipleSelection`, `TestE2EVoiceOverMultipleSelectionPlainList`, `TestVoMultiSelect`, `TestParseKeyVoiceOver`, `TestVoiceOverKeys` and `TestE2EVoiceOverHelpMenus` cover them

## [0.214.0] - 2026-12-07

### Added
- VoiceOver's hint for a stepper and a splitter, as for a slider: Apple's ["Use sliders, steppers and splitters"](https://support.apple.com/guide/voiceover/mchlp2700/mac) has all three start interacting with VO-Shift-Down Arrow, which the simulation already did. After a pause on a stepper (a spin button) VoiceOver says "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow.", and on a splitter (a separator with a value, `isSplitterControl`) "To begin interacting with this splitter, press Control-Option-Shift-Down Arrow.". VO+Shift+N reads them, and the VoiceOver cursor landing on one notes its hint. Apple doesn't publish the sentences. They follow the slider's pattern: low confidence, in `preset/hints.go`'s table
- A native `<input type=number>` gets the stepper hint. Blink gives it the spin button role, and Chromium (`ax_platform_node_cocoa.mm`) gives every spin button, native or ARIA, to VoiceOver as `AXIncrementor`. VoiceOver already said it as a "stepper" and VO+Shift+ArrowDown interacted with it, but it had no hint at all. It doesn't get the text field hint
- `TestVoiceOverInstructions`, `TestVoiceOverHintOnlyOnLanding`, `TestE2EVoiceOverHints` (an ARIA stepper, a number input and a splitter tabbed to, then VO+Shift+N) and `TestE2EVoiceOverCursorHints` (the cursor landing on a stepper and a splitter) cover it; the README's hints paragraph lists them

### Changed
- NVDA is unchanged: it has no hints

## [0.213.0] - 2026-12-07

### Changed
- NVDA follows Chrome's focus into a date or time input's spin buttons and a media element's controls (`session/shadowfocus.go`, `preset.FocusedElement.NVDAFocus`). Chrome focuses the object inside the element's user agent shadow tree (CDP's `focused` property: the Month / Day / Year or Hours / Minutes spin button, the play button) and fires its focus events for it, so NVDA has it as its focus where the session had the host element. Only NVDA's feed changes:
  - Tab into a date input: the date editor as a focus ancestor entered (`_get_isPresentableFocusAncestor` doesn't leave it out), then the spin button with Chrome's name and value ("Born", "date edit", "Month Month", "spin button", "0"; the value is Chromium's valuetext, else its number, `GetTextForRangeValue`, so the field's own `aria-valuetext` attribute, which isn't in the tree, isn't read). A time input is entered as "grouping". Focus mode turns on (SPINBUTTON is in `ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES`)
  - ArrowLeft / ArrowRight, Tab and a digit completing a field move NVDA's focus to the next one, spoken as a focus change (a completed field's new value first); ArrowUp / ArrowDown and a digit are a value change of the focus, spoken as the new value. Typed digits aren't echoed (`speakTypedCharacters` "editControls": a spin button isn't editable), and no edit field caret text ("blank") is read. `behaviourKindNVDA` no longer makes a date or time input an edit field
  - A `<video controls>` / `<audio controls>`: Tab on from the video ("grouping") into its controls says the focused control ("play", "button"; the time scrubber's name, "slider", value and description), without entering the grouping again, and a control's new name ("pause" when Space plays)
  - The session reads Chrome's accessibility focus again after each key it passes to the page (a media control's keys never reach the page) and when the page's focused date, time or media element gets a keyup or a media event (play, pause, …), queued for NVDA alone
  - Browse mode, the F key and the Elements List read these inputs as Chrome's buffer has them: the date editor is layout, its spin buttons single-line fields with their text, not their value ("Month Month", "spin button", "mm", "slash", …), its picker a menu button, the one form field F finds there ("Show date picker Show date picker", "menu button", "sub Menu"); a named time input is a grouping around its own. Before, the input was one edit field ("Born", "date edit", "mm slash dd slash yyyy")
- VoiceOver is unchanged: its feed and focus (`voFocused`) keep the date input or media element ("Born", "date picker"), and its buffer (`buildVoVbuf`) keeps a date or time input as one field. `preset.VoiceOverEditable` is what VoiceOver treats as editable text, as `NVDAEditable` did before

### Added
- `TestE2ENVDAMediaControls`; `TestE2ENVDAWindowsRoles`, `TestAnnounceNVDARoles`, `TestAnnounceNVDAContext`, `TestNVDAShouldPassThrough` and `TestNVDABrowseEnter` cover the new behaviour, checking names and values against Chrome's live tree and that VoiceOver keeps the input. The README's NVDA Roles and `agent/SCREEN_READER.md` describe how NVDA reads these inputs

## [0.212.0] - 2026-12-07

### Added
- NVDA's saved configuration (`session/nvdaconfig.go`; globalCommands' `script_saveConfiguration` and `script_revertConfiguration`, gui's `onSaveConfigurationCommand`, `onRevertToSavedConfigurationCommand` and `onRevertToDefaultConfigurationCommand`). NVDA+Control+C and NVDA+Control+R were bound but not simulated:
  - A saved copy of NVDA's settings, keyboard layout, speech modes cycled (`excludedSpeechModes`) and synth settings ring values, starting as the preset's (`SetNVDASettings`, `SetNVDAKeyboardLayout`, `SetNVDASpeechModes`, as Run and Loop set them)
  - NVDA+Control+C saves the current configuration into it and says "Configuration saved"
  - NVDA+Control+R puts it back and says "Configuration applied". Pressed three times (`getLastScriptRepeatCount() == 2`), it puts back NVDA's factory defaults (`preset.NVDADefaults()`, the desktop layout, every speech mode, the ring's defaults) and says "Configuration restored to factory defaults", leaving the saved copy as it was. The second press, and the fourth and later, do nothing
  - Either reset restarts speech as `core.resetConfiguration` does: the speech mode goes back to talk, and the ring to Rate, before the message
  - The settings dialog's OK still applies without saving, as NVDA's does, so NVDA+Control+R undoes it
  - Both keys work in NVDA's message windows and a JavaScript dialog, as the other global setting keys do (`windowGlobalKeys`)
  - VoiceOver is unchanged: these keys never reach it
- `TestE2ENVDAConfigurationRevert` and `TestNVDAConfigurationKeys` cover them. The README's NVDA section describes them

## [0.211.0] - 2026-12-07

### Added
- Apple's Fn spellings of VoiceOver's Home / End / Page keys ([navigation commands](https://support.apple.com/guide/voiceover/navigation-commands-cpvokys04/mac), "On some keyboards, press": VO-Fn-Left Arrow for VO-Home, VO-Shift-Fn-Right Arrow for VO-Shift-End, VO-Command-Fn-Left Arrow for VO-Command-Home): a VO key with Fn and an arrow is the key it stands for on every Mac keyboard ([Mac keyboard shortcuts](https://support.apple.com/en-us/102650): Fn-Left / Right / Up / Down Arrow are Home / End / Page Up / Page Down), Fn dropped (`voFnArrow`), before VoiceOver handles it. So VO+Fn+ArrowRight does what VO+End does, VO+Shift+Fn+ArrowLeft what VO+Shift+Home does, VO+Shift+Fn+ArrowDown reads the next paragraph and VO+Command+Fn+ArrowLeft goes to the top of the page, in the VoiceOver cursor, a text field VoiceOver interacts with, a table's cells and the sentence and paragraph keys alike; repeats count across both spellings, and a VO key VO-Tab lets through reaches the page as Control+Option with the key it stands for
- Keyboard help (VO+K) names such a key as Apple writes it ("Control-Option-Fn-Left Arrow") and says the command of the key it stands for
- Apple's text commands page lists the Fn forms of Home and End with Shift swapped (VO-Fn-Left Arrow for VO-Shift-Home); the physical keys and the navigation page are followed, and the code says so

### Fixed
- VO+Fn+ArrowLeft / ArrowRight answered "VoiceOver command not simulated", and VO+Command+Fn+arrows turned the rotor or moved by it

### Changed
- Fn with an arrow is rewritten only in VO keys and the keys VoiceOver's menus and Quick Nav take. NVDA is unchanged: a key without VO reaches NVDA and the page as before. Fn plus a number key is still the function key
- With a VoiceOver menu open (the rotor, for one), Fn with an arrow is Home / End / PageUp / PageDown, which the menus don't handle: it no longer moves the selection or switches the list
- `TestParseKey`, `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestE2EVoiceOverCursor`, `TestE2EVoiceOverTextCommands`, `TestE2EVoiceOverCursorTable` and `TestE2EVoiceOverHelpMenus` cover it; the README, `agent/SCREEN_READER.md` and the agent's VoiceOver guide describe it

## [0.210.0] - 2026-12-07

### Added
- NVDA gives an editable top document no browse mode (`session/editabledoc.go`). This is a page whose root web area Chromium makes editable: `designMode="on"`, checked in Chrome through CDP's `editable` property on it. NVDA's `chromium.Document._get_treeInterceptorClass` refuses its buffer with the EDITABLE state, and `ia2Web.Document._get_shouldCreateTreeInterceptor` needs the read-only state, which Chromium withholds from a richly editable node (`ax_platform_node_win.cc`, `ShouldHaveReadonlyStateByDefault`):
  - Page load: no browse mode sound and no say all. NVDA speaks the document as focus ("Design", "document", "editable", then the line at its caret, or its first line) and stays in focus mode. The next page's sound is compared with the mode NVDA was in before (`reportPassThrough.last`)
  - Keys reach the page as a rich text editor's do (typing echo, caret lines; NVDA+Tab says the document)
  - NVDA+Space finds nothing to create and does nothing (`script_toggleVirtualBufferPassThrough` returns)
  - NVDA+F7 and the Find commands have no document: unbound, they reach the page
  - A focus loss in the page leaves NVDA's focus on the document, unspoken. Tabs keep it per document
  - A `<body contenteditable>` alone leaves the root web area read-only (the body is the editor, checked in Chrome), so it loads in browse mode as before. An iframe's document stays part of the top document's browse mode
  - VoiceOver is unchanged: its page load is as with NVDA in focus mode (the title and "HTML content"), and its focus and cursor stay the page's (`voFocused`)
  - NVDA's "editable" state word, for an editable root web area (`_processPositiveStates` drops EDITABLE only on an edit field or an object that isn't focusable)
- `preset.NVDAMaxLineLengthUnbounded` (-1) for `NVDASettings.MaxLineLength` is NVDA 2027.2's 0, "lines are no longer split by length" (`VBuf_getLineOffsets` wraps by length only when `maxLineLength > 0`). Browse mode's lines then don't wrap by length. 0 stays NVDA's default, 100, for existing callers (VoiceOver's rich editor buffer included). The Browse Mode panel's spin control goes down to 0 (NVDA's `min=0`), saved as no limit. The agent prompt says "NVDA's browse mode lines aren't split by length"
- `TestE2EPageLoadEditableDocument`, `TestAnnounceNVDAEditableDocument`, and additions to `TestVbufLines`, `TestSettingsPanel`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestNVDAReadingSettingsInPrompt` and `TestE2EBrowseModeSettings` cover them. The README's NVDA settings, virtual buffer and page load sections describe them

## [0.209.0] - 2026-12-07

### Added
- VoiceOver's sweet spot ([web spots](https://support.apple.com/en-asia/guide/voiceover/vo27959/9/mac): "mark one of the web spots you create as the sweet spot", VO-Command-}-}): VO+Command+Shift+} pressed again right after (counted as VO+W+W is) makes that web spot the tab's and URL's one sweet spot. VoiceOver says "Sweet spot set" (`voWords`; Apple prints no words: low confidence); removing the web spot removes it too
- A "Window Spots" rotor list (`preset.VoiceOverRotorWindowSpots`; Apple's [rotor page](https://support.apple.com/guide/voiceover/mchlp2719/mac) names it: "such as Window Spots, Headings, or Audio Graphs"), holding exactly the items VO+] / VO+[ walk: the web spots created and the auto web spots, in the page's order (`voWindowSpotItems`). It is in `preset.VoiceOverRotorDefault` just before Web Spots (Apple does not say where it sits: low confidence), so VO+U and the rest still start on Headings. It is shown always and never counted by the webpage summary or VO+Shift+I

### Changed
- The rotor's Web Spots list starts with the web spots created with VO+Command+Shift+} for the tab and URL, the sweet spot at the very top ("appears first in the list of web spots in the VoiceOver rotor") and the others in the page's order, then the auto web spots, each item once. VO+Command+N / Shift+N keep to the auto web spots
- Rotor steps (VO+Command+ArrowDown / ArrowUp, VO+ArrowDown / ArrowUp, Quick Nav) go to the nearest item in the page's order, whatever order the list shows them in
- NVDA is unchanged: its Elements List never reads the rotor's lists or the web spots
- `TestE2EVoiceOverRotor`, `TestVoRotorEnabled`, `TestVoPageStatistics` and `TestVoPageSummary` cover them; the README, `agent/SCREEN_READER.md` and the agent's VoiceOver guide describe them

## [0.208.0] - 2026-12-07

### Changed
- VoiceOver's single-key Quick Nav (VO+Q) has its own letters (`voSingleKeys`, one table to correct), apart from the VO+Command find commands: `w` / `W` next / previous landmark (the W3C APG's landmarks AT page: "W (Quick Nav): Go to next landmark", medium confidence), `r` text field, `c` form control, `i` image and `s` static text (a community table, low to medium confidence), each matched as the rotor's Landmarks, Text Fields, Form Controls, Images and Static Text lists. Before, they were the find commands' blockquote of the same level, (nothing), style change, italic text and item of the same type. `b` and 1–6 are as before, as are H, L, T, X, G, V, P, E, Q, D, J, U, K, O and M (still heading of the same level, as the sources conflict); nothing found plays the not-found sound
- The VO+Q result, the README and the agent's prompt list the letters. The VO+Command find commands and NVDA's browse mode quick navigation are unchanged; `TestE2EVoiceOverSingleKeyQuickNav` covers the new letters
- A VoiceOver jump onto an element with no wording of its own (a canvas with fallback content) now reads its text, as VO+ArrowRight does; before it said nothing. This is in `voMoveTo`, so the rotor, the find commands, the Item Chooser and every single-key letter share it

## [0.207.1] - 2026-12-07

### Fixed
- NVDA now says "not sorted" when the focused row or column header loses its sort (`aria-sort` removed or set to "none"), and when the sorted header around the focused button that sorts it does (the case NVDA's `event_stateChange` names, #10890). Before, it said nothing. NVDA's `_processNegativeStates` adds State.SORTED to the negatives when a sorted state was lost and none is left, and words it `_("not %s") % _("sorted")`. Chromium tells NVDA of a sort change on a table header (`AXEventGenerator`'s SORT_CHANGED, an IA2 attribute change on Windows). Going from ascending to descending still says only "sorted descending"
- VoiceOver is unchanged: it says nothing for a sort that changes. `TestAnnounceNVDASort`, `TestAnnounceNVDAAncestorState`, `TestE2EFocusGridCells` and `TestE2ESortedHeaders` cover it, and the README's NVDA "Changes:" describes it

## [0.207.0] - 2026-12-07

### Added
- NVDA's menuStart: a `role="menu"` element that goes from ignored to shown in Chromium's tree takes NVDA's focus while the page's focus stays where it was (`session/menustart.go`). Chromium fires its menu-popup-start event only on that change (`ax_event_generator.cc` `OnIgnoredChanged`; not for a menu created, "Do not fire MENU_POPUP_START merely because a menu is created"), Windows' EVENT_SYSTEM_MENUPOPUPSTART, and NVDA's `IAccessibleHandler.processMenuStartWinEvent` gives the menu a focus event (`processFocusNVDAEvent(menu, force=True)`) after its batch's focus events:
  - NVDA speaks it as focus, the ancestors it enters, then "Actions", "menu"; browse mode switches to focus mode with its sound (POPUPMENU is in `ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES`; "Menus sometimes get focus due to menuStart events"); NVDA+Tab and the navigator have the menu (NVDA+Tab without "focused"). `document.activeElement` is unchanged
  - A focus event to a menu or menu item in the same batch wins (its `validFocus` check against ROLE_SYSTEM_MENUPOPUP / ROLE_SYSTEM_MENUITEM: `preset.NVDAMenuFocus`): a menu shown with its first item focused says only the item. A menu shown as another element is focused takes NVDA's focus after it
  - Hiding the menu (menuEnd) with no focus event in its batch has NVDA look for the real focus 50 ms later (`processFakeFocusWinEvent` / `_fakeFocus`): with NVDA's focus still on the menu, the focused element is spoken again as any focus change, browse mode switching back; with NVDA's focus on it already, nothing. Changes to the page's focused element meanwhile aren't NVDA's focus's, so NVDA says nothing for them
  - Checked in Chrome with CDP (each node's `ignored` flag and AX node id): `visibility:hidden`, `aria-hidden`, `display:none`, the `hidden` attribute and a class with `display:none`, on the menu or an ancestor, keep it in the tree as the same ignored node, so revealing it by any of them counts. The page checks its menus once the task that changed them ended (`announcerJS`'s menu entries)
  - Asleep, nothing happens; NVDA's speech modes apply as usual. VoiceOver hears none of it: its focus, cursor and feed stay the page's (`voFocused`)
- `TestE2EMenuStartFocus`, `TestNVDAMenuStartRoles` and `TestAnnounceNVDAContext` cover it; the README's NVDA section describes it

### Changed
- Version bump to 0.207.0, past 0.206.1 (NVDA deferring invalid and autocomplete speech), which is already on master

## [0.206.1] - 2026-12-07

### Fixed
- NVDA no longer speaks "invalid entry" or "has auto complete" when only `aria-invalid` or `aria-autocomplete` changes on the focused element (or its active descendant) or on a focus ancestor. Chromium never tells NVDA: `AXEventGenerator::OnIntAttributeChanged` gives an invalid state change only INVALID_STATUS_CHANGED (no WIN_IACCESSIBLE_STATE_CHANGED, as checked, has-popup, restriction and the boolean states get), which `BrowserAccessibilityManagerWin` makes UI Automation events alone, and AUTO_COMPLETE_CHANGED is unused on Windows; NVDA speaks states on a change only on `event_stateChange` (and ia2Web's IA2AttributeChange for sort and `aria-current`). So live validation setting `aria-invalid="true"` while the user is in the field is silent with real NVDA, which the simulation hid
- NVDA's speech cache (`_speakObjectPropertiesCache`, the states it last spoke) is modelled: the next state change NVDA hears of on the same element says the invalid difference too, in its state order ("required invalid entry"). `NVDAAncestorStates` carries it as `Cached` / `DescendantCached` (`NVDACachedStates`, by depth, 0 the element itself), beside the ancestors it has had a state change for, and forgets it as focus moves. A lost invalid state is never said (`_processNegativeStates` has no negative for it)
- Focus speech, NVDA+Tab, browse mode and the `aria-errormessage` text are unchanged, as is VoiceOver ("invalid data"). `TestAnnounceNVDASilentStates`, `TestAnnounceNVDAAncestorState` and `TestE2EFieldLiveValidation` cover it; the README's NVDA "Changes:" describes it

## [0.206.0] - 2026-12-07

### Added
- In a text field VoiceOver interacts with, VO+Home / VO+End ([cpvokys06](https://support.apple.com/guide/voiceover/cpvokys06/mac): "Move to the beginning of text, scrolling if necessary", "Move to the end of text, scrolling if necessary") move VoiceOver's own position to the text's first / last word, and VO+Shift+Home / VO+Shift+End ("Move to the first visible word", "Move to the last visible word") to the first / last word of the lines the field's box shows (`voTextEdge`, `voVisibleLines`), saying the word ("blank" when there is none). The caret doesn't move, the field isn't scrolled and VoiceOver goes on interacting; before, the keys moved the VoiceOver cursor as elsewhere, which stopped interacting. Apple prints nothing said beyond the word: low confidence
- The Commands menu's Text category lists VO+L, VO+P, VO+S, VO+W, VO+C, VO+Home, VO+End, VO+Shift+Home and VO+Shift+End in Apple's words; keyboard help still says their navigation command

### Changed
- Version bump to 0.206.0, past 0.205.0 (the VoiceOver speech verbosity setting and rotor list), which is already on master

### Fixed
- VO+L / VO+P / VO+S / VO+W / VO+C on a text field (a text box, search box, text area or contenteditable) read its label ("Message"), not its text. They now read the field's text (`voFieldTextCommand`): at VoiceOver's own position while it interacts with the field, as VO+Fn+F3 does; at the caret when the field is focused (the word the caret is just after counts as the word there; a contenteditable's caret placed in its rich text lines); else from the start of its text. An empty line or field says "blank"; VoiceOver's punctuation, number and capitals settings apply, and VO+W+W / VO+W+W+W and VO+C+C spell as before. A password field says nothing, so its text isn't revealed (low confidence)
- NVDA is unchanged: VO keys never reach it, and its feed stays empty for them
- `TestE2EVoiceOverTextCommands`, `TestE2EVoiceOverHelpMenus` and `TestVoiceOverKeys` cover them; the README and `agent/SCREEN_READER.md` describe them

## [0.205.0] - 2026-12-07

### Added
- VoiceOver Utility's Verbosity > Speech > "Default Speech Verbosity" ([Speech](https://support.apple.com/guide/voiceover/cpvouverbgeneral/mac): "Choose the default verbosity level—High, Medium, or Low—for items on the screen") as `Preset.VoiceOverSpeechVerbosity` (`preset.VoiceOverSpeechVerbosity`: "high", the default, as "By default, VoiceOver provides a high level of detail"; "medium"; "low"; validated in `validateVoiceOverText`) and `session.SetVoiceOverSpeechVerbosity`
- It is the Verbosity rotor's first list ("To use the Verbosity rotor to change the default verbosity level while working, press VO-V"), named "Verbosity" (low confidence), with High, Medium and Low. VO+V now opens on it the first time ("Verbosity", "High") instead of Punctuation; it is changed and selected as the other lists are, and kept with the Text settings
- Apple doesn't document what Medium or Low leave out, so speech stays as at High: selecting Medium or Low says in the action's result that the level is set but the simulation speaks at High, and the agent's prompt (`agent/SCREEN_READER.md`, the VO+V guide, and `voiceOverTextDiffGuide` for a preset set to Medium or Low) says the same. `voSpeechVerbosity` is the one place that reads the level, for the omissions to be added from evidence. Per-control levels aren't simulated
- NVDA is unchanged. `TestE2EVoiceOverVerbosityRotor`, `TestVoiceOverTextVerbosityInPrompt` and the preset validation test cover it; the README describes it

## [0.204.0] - 2026-12-07

### Added
- VoiceOver Utility's Verbosity > Hints > "When an item has a help tag" ([Hints tab](https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac): "Choose how you want to hear the descriptions (called help tags or tooltips) that are displayed when the pointer rests briefly over an item") as `Preset.VoiceOverHelpTags` (`preset.VoiceOverHelpTags`: "speak help", the default and the behaviour so far, low confidence; "speak notification"; "do nothing"; validated in `validateVoiceOverHints`) and `session.SetVoiceOverHelpTags`. Do Nothing leaves the help tag (a `title`) out of the hint VoiceOver speaks after a pause (`preset.VoiceOverHint`, which now takes the setting); Speak Notification has `(sound: help tag)` (`preset.VoiceOverHelpTagSound`) in its place, as Apple doesn't print what VoiceOver says (low confidence). VO+Shift+N and VO+Shift+H still read the whole hint and the help tag
- VoiceOver Utility's Verbosity > Hints > "Append phonetic pronunciation to single characters" ("when VoiceOver reads text by character, it says 'a alpha n november t tango.'") as `Preset.VoiceOverPhoneticCharacters` (off by default) and `session.SetVoiceOverPhoneticCharacters`: each single character VoiceOver says is followed by its phonetic word (`voPhonetic`, in `voCapital`): the typing echo ("a alpha"), a character deleted or passed in a field, VO+C ("F foxtrot"), VO+W-W's spelling and VO+Fn+F3's character. A character with no phonetic word (punctuation, a space) is said as before; VO+C-C and VO+W-W-W still say the phonetic word alone
- The agent's prompt says when a preset changes either (`voiceOverHintsDiffGuide`, `agent/SCREEN_READER.md`); the README describes them
- NVDA's speech, echo and hints are unchanged. `TestVoiceOverHelpTagDescriptions`, `TestE2EVoiceOverHints`, `TestE2EVoiceOverCursorHints`, `TestVoiceOverEcho`, `TestVoWordsAndCharacters`, `TestE2EVoiceOverTextCommands`, `TestE2EVoiceOverEditingEcho`, `TestE2EVoiceOverReportCommands` and `TestVoiceOverHintsInPrompt` cover them

## [0.203.1] - 2026-12-07

### Fixed
- NVDA+Space from browse mode to focus mode focuses the innermost focusable element at the browse mode cursor, as NVDA's `script_toggleVirtualBufferPassThrough` does through `_set_disableAutoPassThrough` and `_focusLastFocusableObject` (`browseMode.py`; `session/browse.go`: `focusAtCursor`). Before this, focus stayed on the element focused earlier, so the keys after NVDA+Space went there:
  - NVDA turns pass-through on first, so the focus event is handled in focus mode. NVDA says the sound (or "Focus mode" with `PassThroughAudioIndication` off), then the element as focus speech (focus ancestors entered, then the element: "Go", "button"; `event_gainFocus`'s `nextHandler` with passThrough on), not silently as browse mode's own focus syncs are
  - Focus doesn't move when there is no focusable element at the cursor (plain text), when it is the document itself, when it already has focus, or when it is an application, dialog or embedded object (`_shouldSetFocusToObj`). Then only the sound plays
  - VoiceOver, back on in focus mode, hears the real focus move as it hears any. Its rules and wording are unchanged
  - The `nvdaChangeMode` action to `Focus` still only sets the mode. NVDA has no such action, and it is also how VoiceOver is turned back on, which mustn't move the page's focus
- `TestE2EBrowseModeSwitching` covers NVDA+Space on a button and a link that aren't focused (`document.activeElement`, the speech, Enter reaching the button), on the focused link, on a heading and on a button whose focus handler moves focus on (the result then doesn't say the element at the cursor was focused). The README's browse mode section and `agent/SCREEN_READER.md` describe it

## [0.203.0] - 2026-12-07

### Added
- VoiceOver's VO+Fn+Command+F3 ([cpvokys03](https://support.apple.com/guide/voiceover/cpvokys03/mac): "Hear the dimensions of the current item and the section of the screen where it's located") says the width and height of the VoiceOver cursor's item, its box in points, then the ninth of the screen the part of it on the screen is centred in: "width 200, height 40", "top left of the screen" (`voItemPlaceReport`). Pressed twice ("Hear the position of the current item and whether anything overlaps it") it says the box's top left on the screen as VO+Fn+F5-F5 words the pointer's, "x 120, y 340", then "nothing overlaps it" or "overlapped by" and the name of each other item (up to three, not one it is in or holds, nor one inside an item already listed: a dialog counts once, not with each item in it) whose box covers part of it and is painted above it (by the page's stacking contexts from one `DOMSnapshot.captureSnapshot`: the two are compared among the children of the nearest stacking context holding both, negative z-index, in-flow content, z-index auto or 0 and positioned items by their nearest positioned ancestor, positive z-index, then document order; z-index counts only on a positioned element or a flex/grid item; an item inside the other is not counted; so click-through overlays and items below the fold count, and the page's MutationObservers see nothing). Apple prints no words: low confidence, kept in `voWords`
- In a text field VoiceOver interacts with, VO+Fn+F3 ([cpvokys06](https://support.apple.com/guide/voiceover/cpvokys06/mac): "Reads the current word and character in the VoiceOver cursor") says the word at VoiceOver's own position in the text and its character there ("cd", "c"); pressed twice ("Reads the total number of lines and the number of visible lines in a document") the text's lines as laid out and how many the field shows, "3 lines", "2 visible" (`voTextReport`; low confidence on the words). Elsewhere VO+Fn+F3 still describes the item
- VO+Fn+F7 pressed twice and three times (battery and network status, [cpvokys01](https://support.apple.com/guide/voiceover/cpvokys01/mac)) and VO+Slash ("Create a custom label", [cpvokys07](https://support.apple.com/guide/voiceover/cpvokys07/mac)) are reported as not simulated, saying nothing, instead of repeating the date or the generic "not simulated" message
- The Commands menu and keyboard help list VO+Fn+Command+F3 (General) and VO+Fn+F3 (Text)

### Fixed
- The Commands menu's and keyboard help's VO+Home / VO+End and VO+Shift+Home / VO+Shift+End descriptions were swapped: in Apple's navigation table ([cpvokys04](https://support.apple.com/guide/voiceover/cpvokys04/mac)) VO+Home is "Move to the top of the area, scrolling if necessary" and VO+Shift+Home "Move to the top of the visible area" (End: the bottom). VO+Command+End is "Move to the lower-right corner of a window". What the keys do is unchanged
- NVDA is unchanged: VO keys never reach it
- `TestVoiceOverKeys`, `TestE2EVoiceOverReportCommands` and `TestE2EVoiceOverHelpMenus` cover the new commands and descriptions, including a backdrop with a negative z-index inside a positive z-index context, a z-index on a non-positioned wrapper, and a positioned badge over a heading in a z-index auto wrapper, and a dialog holding several items beside a separate overlay (the dialog is listed once, the overlay too); the README, `agent/SCREEN_READER.md` and the agent's report guide describe them

## [0.202.0] - 2026-12-07

### Added
- VoiceOver Utility's Web > Navigation > "Navigate webpages by" as `Preset.VoiceOverNavigateBy` (`preset.VoiceOverNavigateBy`: "dom order", the default, or "grouping items"; validated in `validateVoiceOverWeb`) and `session.SetVoiceOverNavigateBy`. Apple ([Navigation tab](https://support.apple.com/guide/voiceover/navigation-tab-cpvouwebnavigation/mac)): Grouping items "Move the VoiceOver cursor from one group of information to the next, such as from one paragraph to the next paragraph", moving in any direction. With it:
  - A paragraph, block quote, caption, figure caption, a list item with links or controls in it, or a run of text in an element with text of its own and no block inside is one item; one with a paragraph, heading, block quote, list, table or other group inside it isn't a group, the inner ones are (`session/voweb.go`: `voGroupingNode`, `voGroupingRun`); headings, cells and text-only list items are items already
  - VO+ArrowRight / VO+ArrowLeft step from group to group, each read whole as VO+P reads it, "link" before each link's text (`voGroupingSpeech`, `voParagraphIn`); a group with links or controls is stepped over, VO+Shift+ArrowDown interacts with it to reach them one by one, and VO+ArrowRight from inside it goes on to the next group
  - VO+ArrowUp / VO+ArrowDown move to the group above or below by its box on the screen (`voGroupingVertical`, on `voBoxer`), in place of the rotor's list; with none that way, `(sound: boundary)`
  - VO+P inside a run reads the run; VO+A, VO+B and VO+Shift+W read each group once (`voReadOnce`)
  - Apple prints no words for it: low confidence. DOM order is unchanged, and NVDA is unaffected
- The agent's prompt says when a preset navigates by grouping items (`voiceOverWebDiffGuide`, `agent/SCREEN_READER.md`); the README describes it
- `TestE2EVoiceOverNavigateGroupingItems` covers VO+ArrowRight over two paragraphs each with a link, VO+ArrowUp / ArrowDown, VO+Shift+ArrowDown onto the link and on to the next paragraph, and DOM order unchanged; `TestVoTreeItems`, `TestValidateCustom` and `TestVoiceOverWebNavigationInPrompt` cover the items, the speech, the validation and the prompt

### Fixed
- VO+ArrowRight / VO+ArrowLeft from inside a grouped table go on from the innermost group the walk has, not from an outer group (a landmark) around it

## [0.201.1] - 2026-12-07

### Fixed
- Turning native selection mode off (NVDA+Shift+F10, or setting `Browse`) leaves the page a caret, a collapsed selection, at the start of NVDA's selection, or at the cursor when nothing is selected, instead of removing all of the page's ranges. NVDA's `script_toggleNativeAppSelectionMode` calls `collapseAppSelection`, which for Chrome (`Gecko_ia2.collapseAppSelection`) sets one degenerate IA2 selection, "which places the caret in the application" (`session/selection.go`: `collapseAppSelection`, `setPageCaret`). When the position has no text in the page, the page's selection is left as it is, as NVDA's `_setAppSelection` leaves it
- In native selection mode, turning focus mode on by hand (NVDA+Space) first puts NVDA's selection into the page: the selected range, or a caret at the cursor when nothing is selected (`BrowseModeDocumentTreeInterceptor._set_disableAutoPassThrough` calling `updateAppSelection`; `session/browse.go`, `session/selection.go`: `updateAppSelection`). In browse mode, moving without selecting still clears the page's selection; NVDA+Space with native selection mode off, and VoiceOver, are unchanged
- `TestE2ESelection` checks the page's caret (`rangeCount` 1, collapsed, where it should be) after native selection mode is turned off, and the page's caret or selection after NVDA+Space in native selection mode. The README's native selection notes say so

## [0.201.0] - 2026-12-07

### Added
- VoiceOver says a row or column header's sort direction after its role and any coordinates: "Title", "column header", "sort up" for `aria-sort="ascending"`, "sort down" for `descending`, nothing for `none` or any other value (`preset/table_voiceover.go`: `sortWordsVoiceOver`, `sortSpeechVoiceOver`). It does this for a focused header, an active descendant header, a header under the VoiceOver cursor, and a sorted header that focus enters (the button inside it focused). Chromium gives VoiceOver the direction on headers only (`NSAccessibilitySortDirectionAttribute`). [a11ysupport.io](https://a11ysupport.io/tests/tech__aria__aria-sort/aria__aria-sort_attribute/convey_value_ascending/vo_macos/safari) heard "Title, button, column 2 of 3, sort up" with Safari; "sort down" follows by symmetry (low-medium confidence). A sort that changes is still not spoken to VoiceOver
- VO+| (VO-Vertical Line, "Jump to the sort button in a column header", Apple's [navigation commands](https://support.apple.com/guide/voiceover/cpvokys04/mac) and [Navigate tables](https://support.apple.com/guide/voiceover/mchlp2723/mac)) moves the VoiceOver cursor from a table cell to the first button in a column header of its column, or else to a header with `aria-sort`, and says it (`session/votable.go`: `voSortTarget`). Focus follows onto the button and says only the header it enters, not the table again (`voInTableBeforeFocus`). With neither, or off a table's cells, it plays `(sound: not found)`
  - A literal `VO+|` is the key without Shift; `VO+Shift+|` stays the page's statistics
  - VO+Space after VO+| presses the sort button it moved to, so "VO-Vertical Line, then VO-Space bar" sorts (a control that only keeps focus in the cell isn't pressed) (`voSortButtonIn`)
  - Apple's menu of headers for a table with row headers too, and pressing the key again to go back, are written for app tables and aren't simulated
- The Commands menu and keyboard help list VO+| as "Jump to the sort button in a column header"
- NVDA is unchanged: it still says "sorted ascending"
- `TestE2EVoiceOverSortButton` covers VO+|, VO+Space on the button and the not-found sound; `TestE2EVoiceOverSpaceOnCellWithFocusedButton` covers that a control only keeping focus in the cell isn't pressed; `TestE2ESortedHeaders` expects VoiceOver's "sort up". `TestAnnounceVoiceOverTableCell`, `TestAnnounceVoiceOverActiveDescendantCell`, `TestParseKeyVoiceOver`, `TestVoiceOverKeys` and `TestVoTableGrid` cover the words, the key and the column lookup. The README and `agent/SCREEN_READER.md` describe it

## [0.200.1] - 2026-12-07

### Fixed
- The key NVDA passes through after NVDA+F2 (one-key pass-through, or `nvdaChangeMode`) leaves NVDA's speech alone, as `keyboardHandler.internal_keyDownEvent` returns while `passKeyThroughCount >= 0`, before `inputCore.executeGesture` could cancel or pause speech (`session/interrupt.go`: `cutOffForKey` returns for it as in sleep mode, so pressed keys and typed text's first character alike):
  - Nothing NVDA said earlier in the batch is marked "(cut off)" by it: "Pass next key through" is heard
  - It doesn't stop a say all, page or field, nor leave the cursor where say all started
  - A passed Shift doesn't pause speech
  - NVDA+F2 itself still cancels, as any NVDA command does, so a say all before it in the batch is still stopped by it. The passed key's echo is still spoken; VoiceOver is unchanged
- `nvdaChangeMode` during one-key pass-through is a mode change, not a passed key: it ends pass-through (under the announcer's lock) and still cancels speech as NVDA+Space would, "Pass next key through" included (`session/perform.go`: `changeNVDAMode`)
- `TestOneKeyPassThroughSpeech` covers a passed letter, Shift, Control, NVDA+h and Enter during a say all, then a key that cancels again; `TestOneKeyPassThroughModeChangeCancels` covers the mode change; `TestE2EOneKeyPassThroughSpeech` say all, NVDA+F2 and a passed letter or Shift in one batch. The README's Cut-off speech says so

## [0.200.0] - 2026-12-07

### Added
- VoiceOver Utility's Web > Web Rotor ([Apple](https://support.apple.com/guide/voiceover/cpvouwebrotor/mac): "specify which items to include, and in what order, in the VoiceOver rotor when viewing webpages") as `Preset.VoiceOverWebRotor` (`[]preset.VoiceOverRotorList`) and `session.SetVoiceOverWebRotor`: the rotor's lists, in that order (`preset.VoiceOverRotorListsAll`, validated in `validateVoiceOverWeb`: known lists, each once, at least one; nil is the default, `preset.VoiceOverRotorDefault`)
  - Besides the default lists it may include Visited Links, Images, Frames, Buttons, Text Fields, Checkboxes, Radio Groups, Lists and Static Text (each run of text). Apple doesn't print the pane's items: the names are of low to medium confidence
  - It changes the rotor menus (VO+U), VO+Command+arrows, arrow-key Quick Nav's rotor and VO+ArrowUp / ArrowDown. Single-key Quick Nav, the find commands, VO+Command+N / F and the window spots (VO+] / VO+[) keep finding their items whatever it includes (`voRotorItems`)
  - "Speak webpage summary" (`voPageSummary`) and VO+Shift+I (`voPageStatistics`) count only the lists it includes, as Apple says: "The items you include in the VoiceOver rotor determine the details VoiceOver speaks in the webpage summary" ([vo15219](https://support.apple.com/guide/voiceover/vo15219/mac)). With none of their lists they say nothing
  - The agent's prompt names the lists when a preset changes them (`voiceOverWebDiffGuide`, `agent/SCREEN_READER.md`); NVDA's Elements List is separate and unchanged

### Changed
- VoiceOver's rotor no longer shows Visited Links, Images or Frames by default: it shows Headings, Links, Form Controls, Tables, Landmarks and Web Spots, then Articles when the page has any. In [Mozilla bug 1662155](https://bugzilla.mozilla.org/show_bug.cgi?id=1662155) Marco Zehe writes that the Web Rotor items with bugs of their own under [bug 1613749](https://bugzilla.mozilla.org/show_bug.cgi?id=1613749) (headings, links, form elements, tables, landmarks, articles) are on by default and "The rest are not enabled by default" (frames, images, the individual form controls, lists, static text, visited links): medium confidence, from a 2020 bug. VO+Command+F still moves to frames
- `TestE2EVoiceOverWebRotor` covers the default lists, a preset's lists and order, VO+Shift+I and VO+Command+F with Frames left out; `TestE2EVoiceOverPageLoad` the summary without Headings

## [0.199.0] - 2026-12-07

### Added
- VoiceOver plays its secure-input sound for each character typed into a password field, recorded in its feed as `(sound: secure character)` (`voSoundSecureCharacter`), instead of echoing nothing. TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5: "instead a noise indicates this is secure information" ([VO-mac](https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)). Typing "ab" gives two sounds (`voiceOverSecureEcho`, counted from the caret since the text is masked)
  - Like VoiceOver's other sounds it is not speech: never marked cut off, never repeated by VO+Z. Apple doesn't name it (low confidence on the name)
  - Typing echo "nothing" (`VoiceOverTypingEcho`) leaves it silent too, and deleting, caret moves and selection changes in a password field stay silent (low confidence)
- NVDA is unchanged: it still says "star" for each character typed into a password field
- `TestVoiceOverEcho` and `TestE2EVoiceOverEditingEcho` expect the sounds; the README and `agent/SCREEN_READER.md` describe it

## [0.198.4] - 2026-12-07

### Fixed
- NVDA names its modifier key "NVDA", not "insert", as its `KeyboardInputGesture.displayName` does (`keyboardHandler.py`: `_get_modifierNames` and `_get_mainKeyName` name an NVDA modifier key "NVDA", and `keyLabels.localizedKeyLabels` has no "nvda" to translate, so it is "NVDA" in every language) (`session/inputhelp.go`: `keyDisplayName`):
  - Input help says "NVDA+f2", spoken "NVDA plus f 2" (the builtin dictionary still splits "f2"); the toggle says "input help on. Press NVDA+1 again to turn it off."
  - Speak command keys (NVDA+4 on) says "NVDA+t"
  - The NVDA key pressed alone in input help says "NVDA": Insert, "NVDA", and Caps Lock when it is an NVDA key (`NVDASettings.CapsLockNVDAKey`), which said nothing before; it still doesn't toggle Caps Lock. Speak command keys still doesn't name a lone NVDA key
  - Num Lock and the other modifiers keep their names; VoiceOver is unchanged
- `TestInputHelp`, `TestBuiltinDict`, `TestSpeakSymbolsBuiltinDict`, `TestNumLockKeys`, `TestE2EInputHelp`, `TestE2ETypingEchoSettings`, `TestE2ETypingEchoAndSymbolLevelSettings` and `TestE2EMath` expect "NVDA plus …"; `TestInputHelp` covers the NVDA key alone. The README, `agent/SCREEN_READER.md` and the NVDA settings descriptions say "NVDA+…"

## [0.198.3] - 2026-12-07

### Fixed
- The VoiceOver cursor reads list markers, separators and images without alt text as TetraLogical heard VoiceOver with Chrome 139 on macOS 15.5:
  - A list item says its marker before its text (`voListMarker`, `voMarkerWord`): "bullet", "Apples", "1 of 2" in a `<ul>`; the number in an `<ol>` ("1.", "Wash", "1 of 2"); "white bullet", "black small square" for the circle and square bullets. VO-P, VO-L, VO-S and VO+Shift+PageDown / PageUp read it with the item's text ("bullet Apples"; `voParagraph`), VO+A and VO+B as VO-Right does. A list item whose link or control is the cursor's item still says no marker (medium confidence)
  - The Item Chooser lists a marker with its item's text ("bullet Apples", "1. Wash"), not as an item of its own ("•") (`voChooserItems`); the cursor says the marker too before the first text of a list item with a link or a nested list in it (`voGroupItemMarker`), VO-S keeps a number marker with the first sentence (`voSentences`), and a marker before an empty list item isn't carried to the next paragraph
  - An `<hr>` or `role="separator"` without a value says its orientation before "splitter" ("horizontal splitter", "vertical splitter" with `aria-orientation="vertical"`; `preset/announce.go`: `roleWord`, `separatorOrientation`). A splitter control (a focusable separator with a value) is still a "splitter" (medium confidence)
  - An image without alt text, which the cursor reaches when Navigate Images is Always, says its file name (the src's last path segment, decoded, without the query) before "image" ("red apple.png", "image"; `voImageSrc`, `imageFileName`). One with a `data:` or `blob:` URL, a path ending in "/", or no src, is still a bare "image" (low-medium confidence)
- NVDA is unchanged: its browse mode list markers (`session/browse.go`) and its separator wording aren't touched
- `TestE2EVoiceOverListMarkers` covers `<ul>`, `<ol>`, `<hr>`, a vertical separator, VO-P and the Item Chooser; `TestE2EVoiceOverListMarkerEdges` VO-S on an `<ol>` item, an empty list item and a list item with a link in it; `TestE2EVoiceOverListMarkerGroupItems` the cursor on list items with a link or a nested list; `TestE2EVoiceOverNavigateImages` an image with a file name

## [0.198.2] - 2026-12-07

### Fixed
- VO+ArrowDown / VO+ArrowUp ("Move the VoiceOver cursor down / up") outside a table's cells and a control VoiceOver is interacting with now move to the next / previous item of the rotor's current list in DOM order, as VO+Command+ArrowDown / ArrowUp and arrow-key Quick Nav's Down / Up do, instead of to the item on the line below / above by screen boxes (`voLineStep`, removed). VoiceOver Utility's Web > Navigation page says, for "Navigate webpages by: DOM order" (the default, and the only mode simulated): "Moving up and down in DOM mode is based on items included in the VoiceOver rotor when viewing webpages" ([Navigation tab](https://support.apple.com/guide/voiceover/navigation-tab-cpvouwebnavigation/mac))
  - The list is the one VO+Command+ArrowRight / ArrowLeft or VO+U last chose; before any choice, the first, Headings (Apple doesn't say which: low confidence)
  - The item is focused or spoken as a rotor jump does it (`voJump`); with none that way the cursor stays and VoiceOver plays `(sound: not found)`, as its other jumps do (Apple doesn't say: low confidence), instead of the boundary sound and "top line" / "bottom line"
  - A table's cells (VO+ArrowDown / VO+ArrowUp down and up the column), a text field's lines and a slider's or stepper's increment / decrement while interacting are unchanged; NVDA doesn't hear VO keys, so it is unchanged
- `TestE2EVoiceOverCursor` and `TestE2EVoiceOverCursorTable` expect the rotor's list (Headings, then Links) for VO+ArrowUp / VO+ArrowDown; the README, `agent/SCREEN_READER.md` and the VoiceOver command list (`voCommands`) describe it. Apple's command names in `voCommandTable` ("Move the VoiceOver cursor up / down") stay

## [0.198.1] - 2026-12-07

### Fixed
- VoiceOver's focus speech words these controls as Chrome hands them to VoiceOver on macOS (`preset/announce.go`: `roleWords`, `roleWord`, `stateWords`, `announceElement`). The VoiceOver cursor, rotor and Item Chooser (`preset.VoiceOverItem`) use the same words, except that a `<select>` and a button with `aria-haspopup` are a "pop-up button" there (Chromium's role description, no popup state):
  - A search field (`role="searchbox"`, `<input type="search">`) is a "search text field", not a "search box": Chromium's `IDS_AX_ROLE_SEARCH_BOX` (`ui/strings/ax_strings.grd`) is "search box" on Windows only
  - A password field (`AXState.Protected`) is a "secure edit text": Chromium gives it no role description (AppKit's would be "secure text field"), VoiceOver rewords it, as TetraLogical heard it with macOS 15.5 and Chrome 139
  - A native `<select>` says its value, then its name, then "menu pop-up", "collapsed" / "expanded", "button" ("Medium", "Size", "menu pop-up", "collapsed", "button"), not "Size, Medium, collapsed, pop-up button"
  - A button with `aria-haspopup` says its popup's type as a state before "button" ("Share", "dialog pop-up", "button"; "menu pop-up" for `menu` and `true`, "listbox pop-up", "tree pop-up", "grid pop-up"), kept in one table (`voPopupWords`)
  - An unchecked radio button says "unselected" ("Red", "unselected", "radio button", "1 of 3"). Options, tree items and rows still say nothing when unselected
  - A file input says its value ("No file chosen" or the file's name), then its name, then "file upload button"
- VoiceOver's hints (`preset/hints.go`) key the "pop-up button" instructions as a "button with a popup": a `<select>` and a button with `aria-haspopup` still say "To display a list of options, press Control-Option-Space."; a file upload button has a button's, a search or password field a text field's
- NVDA's speech is unchanged; `session/testdata/select.golden` and `select_linux.golden` change only in their VoiceOver lines
- `TestE2EVoiceOverRoleDescriptions` covers the six controls in focus speech and the rotor's Form Controls

## [0.198.0] - 2026-12-07

### Added
- NVDA in a JavaScript `prompt()` field (`session/jsdialog.go`). Chrome's field is a views text field, which reaches NVDA through `AXPlatformNodeWin` with IAccessibleText. NVDA treats it as any editable text (`editableText`, `EditableTextWithAutoSelectDetection`), as a page's field in focus mode, with the field logic of `session/editing.go` and `session/selection.go`:
  - The field keeps a caret and a selection (`jsDialog`'s `anchor` and `caret`, replacing `selected`). The default text starts selected with the caret at its start (`MessageBoxView`'s `SelectAll(true)`); Tab back into the field, Control+A and VoiceOver's cursor select it with the caret at its end
  - ArrowLeft / ArrowRight / Home / End speak the character at the caret ("blank" at the end; a plain arrow collapses a selection to its edge, then "… unselected"); Control+ArrowLeft / ArrowRight speak the word (`prevWordStart` / `nextWordStart`); Delete and Control+Delete speak the character or word now at the caret; Backspace and Control+Backspace speak what they deleted (`speakEdit`)
  - Shift with those keys says "… selected" / "… unselected" (`speakSelectionChange`)
  - A character typed, Backspace or Delete over a selection says the echo, then "selection removed" (`speakSelectionChange` with generalize)
  - Typed words are echoed as `SpeakTypedWords` (NVDA+3) says, through NVDA's typing echo (`typedCharacterIn`, the page's `typedCharacter` with the focus's editable and protected states given): the caret keys and focus moves forget the word being typed. A lowercase letter typed with Caps Lock on beeps, as on the page
  - NVDA's report commands report the dialog (`jsDialogReport`): NVDA+Up arrow the field's text (a button's name), NVDA+Shift+Up arrow its selection or "No selection", NVDA+Tab the focused control, NVDA+T the dialog's title as the window's ("<site> says"), NVDA+C the clipboard, each spelled when pressed again. NVDA+T's third press (copying the title) and NVDA+Shift+Up arrow's fourth (the selection in a window) aren't simulated there (the result says so; later presses spell again)
  - NVDA names the field's command keys before their script runs (`speakCommandKey`, NVDA+4); Control+Home / End move to the field's ends, Up / Down arrow and Page Up / Down leave the caret and NVDA reads the line (Control with Page Up / Down has no NVDA script: silent), Shift+Up / Down arrow select to its start / end
  - NVDA+X repeats the last speech, and NVDA+End, NVDA+F12, NVDA+S and the setting keys (NVDA+2 … 7, P, U, M) work there, as in NVDA's message windows (`jsDialogGlobal`). NVDA+X pressed twice (its window) and NVDA+Control+X aren't simulated there
- `TestE2EJavaScriptDialogs` covers the caret keys, Shift+End then typing ("x", "selection removed"), Delete, Backspace over a selection, typed words, NVDA+Up arrow, NVDA+Shift+Up arrow, NVDA+Tab, NVDA+T and NVDA+X in a prompt

### Changed
- In `prompt()`, a character typed over the selected default now says "selection removed" after its echo, and Backspace over it says "selection removed" instead of the whole text: the caret is at the selection's start, so nothing is before it (`_backspaceScriptHelper`)
- VoiceOver is unchanged for typing and Backspace (`jsFieldEchoVO`, `sayJSDialogVO`). Delete and Control+Backspace are echoed as its Deleting Text setting has it, through the same field echo (`voiceOverEdit`). That echo doesn't cover caret or selection moves, so VoiceOver says nothing for the arrows, Home and End in the field

## [0.197.0] - 2026-12-07

### Added
- `TestE2EDocumentTitleChange` checks that NVDA and VoiceOver say nothing when a script changes `document.title` with nothing focused, in browse and focus mode
- The README (focus section) and `agent/SCREEN_READER.md` document that NVDA says nothing for a title change: Chromium's `AXEventGenerator` adds no `NAME_CHANGED` event for the tree's root (`ax_event_generator.cc`), only `DOCUMENT_TITLE_CHANGED`, which Windows ignores

## [0.196.1] - 2026-12-07

### Fixed
- NVDA's progress bar updates follow `ProgressBar.event_valueChange` more closely (`session/settings.go`, `progressBarChange`):
  - A bar Chromium has off screen (`STATE_SYSTEM_OFFSCREEN`: none of it within the viewport or a box clipping it, `offscreenJS`, as NVDA+Tab has it), such as an upload bar below the fold, no longer beeps or speaks "40 percent"; a hidden one still says nothing
  - The last beeped and spoken percentages are kept by the bar's centre on screen (`progressValueCache`'s "beep,x,y" / "speech,x,y", in the screen pixels behind NVDA+Numpad Delete), not by DOM node: a bar the page re-creates in the same place with the same value no longer beeps again
  - With output off, off screen, or a value that isn't a number, the change goes to NVDA's generic value change, which speaks the new value when the bar is the focus (or the active descendant), as before through the focus speech
  - A focused bar that beeps or speaks a percentage no longer also speaks its value in NVDA's focus speech (`preset.AnnounceNVDA` leaves a progress bar's value change out). VoiceOver's focus speech of it, and its progress value speech for the VoiceOver cursor, are unchanged
  - Asleep, NVDA neither reports progress bars nor records their values
- `offscreenJS` (NVDA+Tab's and the navigator object's "off screen" too) follows Chromium's `RelativeToTreeBounds` for a box with no height or no width: it is off screen only when it lies beyond the viewport or clipping box on that axis, not whenever its intersection is empty
- `TestProgressUpdate` and `TestE2EProgressBarUpdates` cover the off screen bar, the cache by place, a re-created bar and a focused bar

## [0.196.0] - 2026-12-07

### Added
- VoiceOver's hot spots and window spot keys (Apple's [navigation commands](https://support.apple.com/guide/voiceover/cpvokys04/mac) and [hot spots](https://support.apple.com/guide/voiceover/vo14092/mac); `session/vohotspot.go`), instead of falling through to the cursor keys. Up to ten hot spots, one for each number key, are kept per tab and URL (its fragment aside) for the session, as web spots are, each on an item of the VoiceOver cursor (a run of text that is all its element holds is kept on the element, so the page replacing the text keeps it; in a mixed paragraph or loose in the body, on the run itself); with none, `(sound: not found)`:
  - **VO+Shift+1 … 0** sets that hot spot on the item in VoiceOver's cursor ("Hot spot 1 set"), or removes it with the cursor on its item ("Hot spot 1 removed")
  - **VO+1 … 0** jumps there as a rotor jump does; **VO+Command+1 … 0** says its item without moving
  - **VO+Command+Shift+1 … 0** toggles watching it ("Watching hot spot 1" / "Stopped watching hot spot 1"): while watched, a change to its item's text or value is said by VoiceOver alone as the item's new text, wherever its cursor is. The page watches it by its backendDOMNodeId beside the item under the cursor (`hotspot()` in the announcer's page side, a "hotspot" cursor entry); a change focus speech, a live region or the cursor's own change announcements say already is said once
  - **VO+Shift+X** opens the Hot Spot Chooser, the hot spots by number, a menu like the Item Chooser
  - **`VO+} / VO+{`** move to the next / previous hot spot; **`VO+] / VO+[`** to the next / previous window spot of all, web spots and auto web spots (`VO+Command+] / [` keep to the web spots set)
  - Apple prints none of the words: the confirmations, the toggle's words and the chooser's name are low confidence, kept in `voWords`. `VO+Shift+!` and Playwright's `Digit1` work too
- The keys are in `voCommandTable` (the Commands menu's Navigation list and keyboard help: "Set or remove hot spot 1", "Jump to hot spot 1", "Hear a description of hot spot 1", "Toggle watching hot spot 1 for changes", "Open the Hot Spot Chooser", "Move to the next hot spot", "Move to the next window spot (automatically created spots and spots you created)", …), the README, `agent/SCREEN_READER.md` and the agent's find guide
- `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestE2EVoiceOverRotor` (hot spots beside web spots, window spots), `TestE2EVoiceOverItemChooser` (the Hot Spot Chooser), `TestE2EVoiceOverCursorChanges` (watched changes), `TestE2EVoiceOverHotSpotTextRuns` (text runs) and `TestE2EVoiceOverHelpMenus` cover them

### Changed
- NVDA is unchanged: VO keys never reach it, and it hears no watched hot spot's change

## [0.195.0] - 2026-12-07

### Added
- Three more of VoiceOver Utility's Verbosity > Announcements settings ([Announcements tab](https://support.apple.com/guide/voiceover/announcements-tab-cpvouverbann/mac); `session/vokeyannounce.go`), each a preset field and a session setter, passed by `Run` as `VoiceOverStatusChanges` is, the zero value VoiceOver's default:
  - **"Announce when the Caps Lock key is pressed"** ("Hear when you press the key that makes all letters uppercase"): VoiceOver, while on, now says "caps lock on" / "caps lock off" as Caps Lock toggles (in `press`, a `CapsLock+` key and a JavaScript dialog alike), beside NVDA's own report. Before, VoiceOver said nothing. Apple states neither the default nor the words: on, and these words, are what users commonly report (medium-low confidence, in `voWords`). Num Lock and Scroll Lock still say nothing in VoiceOver's feed. `Preset.VoiceOverCapsLockOff` / `session.SetVoiceOverCapsLock` turn it off
  - **"Announce when a modifier key is pressed"** ("Hear when you press a modifier key"): with `Preset.VoiceOverModifierKeys` / `session.SetVoiceOverModifierKeys` (off by default, low confidence), a lone `Shift`, `Control`, `Alt` (Option) or `Meta` (Command) says "shift", "control", "option", "command" (low confidence, in `voWords`)
  - **"Speak header when navigating across a table row"** ("Hear header text in a table row"; on by default, as before): with `Preset.VoiceOverTableRowHeaderOff` / `session.SetVoiceOverTableRowHeader` (`preset.VoiceOverOptions.TableRowHeaderOff`, beside `RowColumnNumbersOff`), a cell reached across its row (focus, the active descendant or the VoiceOver cursor coming from another cell of the same row of the same table) leaves out its column's header text; a cell reached from another row or from outside the table still says it, and VO+C still reads it
- The agent's prompt names each of them when the preset sets it away from VoiceOver's default (`voiceOverAnnounceDiffGuide`); the README and `agent/SCREEN_READER.md` describe them
- `TestE2EToggleKeys` (VoiceOver's feed: Caps Lock's state, nothing for Num Lock and Scroll Lock, the setting off, the modifier names), `TestCapsLockTyping`, `TestAnnounceVoiceOverTableCell`, `TestE2EVoiceOverGridCells`, `TestE2EVoiceOverCursorTable`, `TestE2EVoiceOverRowColumnNumbersOff`, `TestValidateCustom` and `TestVoiceOverAnnounceSettingsInPrompt` cover them

### Changed
- NVDA is unchanged: its toggle key report ("caps lock on", "num lock off", in the modes it had it), its lowercase-with-Caps-Lock beep and its table speech are as before, whatever these settings; it still says nothing for a lone modifier

## [0.194.0] - 2026-12-07

### Added
- VoiceOver Utility's other six Verbosity > Text settings ([Apple](https://support.apple.com/guide/voiceover/cpvouverbtext/mac)), as `preset.Preset` fields validated like `VoiceOverLinks`, set by `Run` through `session.SetVoiceOverRepeatedPunctuation` and its siblings, and as Verbosity rotor (VO+V) lists after Links. Apple describes them but states neither their defaults nor the words VoiceOver says, so each default keeps the behaviour from before (low confidence) and the words ("4 spaces", "1 tab", "indent level", "misspelled") live in `voWords`; `session/votext.go` applies them:
  - `VoiceOverRepeatedPunctuation` ("Repeated punctuation": "always", the default, "with a count", "a specific number of times"): With a Count says a run of two or more of the same mark as "3 exclamation points"; A Specific Number of Times says no more than 3 of them (VoiceOver Utility's chosen number isn't simulated)
  - `VoiceOverRepeatedSpaces` ("Repeated spaces": "speak count", "play tone", "do nothing", the default): two or more spaces inside text are "4 spaces" or `(sound: spaces tone)`
  - `VoiceOverIndentation` ("Line Indentation": "speak spaces and tabs", "speak level", "play level tone", "do nothing", the default): before the line the caret arrives on in a field (or VoiceOver reads interacting with a text area), "4 spaces" / "1 tab", "indent level 1" (a tab or 4 spaces a level) or `(sound: indent level 1)`
  - `VoiceOverMovingCursor` ("When moving the cursor": "speak text the cursor passes", the default, "speak text to the right of the cursor"): an arrow says the character right of the caret after the move (a word move or Home / End: the word there) instead of the text passed; a line move still says the line
  - `VoiceOverMisspelled` ("When encountering a misspelled word": "do nothing", the default, "play tone", "speak attributes", "change pitch"): Speak Attributes says "misspelled" before a misspelled word VO+L / P / S / W, VO+A and VO+arrows read or the caret passes in a rich text editor; Play Tone `(sound: misspelled tone)`; Change Pitch and Do Nothing add nothing (a pitch can't be written down). A misspelled word is text under the spelling marker Chromium hands VoiceOver in its attributed string (`ax_platform_node_cocoa.mm`), as VO+T's "misspelled" has it: the page's `spelling-error` highlights
  - `VoiceOverNumbers` ("Read numbers as": "words", the default, "digits"): Digits says "123" as "1 2 3", except text shaped like VoiceOver's own counts ("1 of 12", "12 items", "level 2", "row 3", "column 4", "12 spaces", `voOwnNumbers`): VoiceOver's role, state and position words reach it mixed with page text, so page text written the same way ("15 items left") stays whole too
  - Repeated punctuation, repeated spaces and numbers act on everything VoiceOver reads but its own wording, as its punctuation level does (`speakVoiceOverSymbols`, which now takes VoiceOver's text settings); a tone standing in the text is an item of its own
- The agent's prompt names each of them when a preset sets it apart from its default (`voiceOverTextDiffGuide`), and its VO+V guide lists the new rotor lists
- NVDA is unchanged: its echo, its symbol level and its own settings (line indentation, spelling error reporting) are separate from VoiceOver's
- `TestE2EVoiceOverVerbosityRotor` (the six lists, VO+L, VO+arrows, a text area's caret and a rich text editor's misspelled word), `TestE2EVoiceOverTextCommands` (VO+L / P / S / W and VO+A with each setting), `TestVoiceOverEcho`, `TestVoiceOverKeys`, `TestVoWordsAndCharacters`, `TestVoiceOverSymbols`, `TestSpeakVoiceOverSymbols`, `TestValidateCustom` and `TestVoiceOverTextVerbosityInPrompt` cover it

### Changed
- The README ("VoiceOver in an editable field", the Verbosity rotor, the `Preset` fields) and `agent/SCREEN_READER.md` describe the six settings, saying Apple doesn't state their defaults or words

## [0.193.0] - 2026-12-07

### Added
- VoiceOver's mouse pointer commands (Apple's cpvokys03 / cpvokys04), instead of answering that the command isn't simulated; Fn plus 5 stands in for F5:
  - **VO+Fn+F5** ("Hear a description of the item under the pointer") describes the item under the mouse pointer (where the last `hover`, NVDA's mouse keys or VoiceOver's own pointer moves left it) as VO+Fn+F3 describes the cursor's item, its state included; with nothing there but the page, the web area ("<title>", "HTML content")
  - **VO+Fn+F5 twice / three times** (counted as VO+Fn+F4-F4 is) say the pointer's x and y on the screen, then relative to the window, in points (Announcements' "Speak size and position in", taken as Points): "x 120, y 340". The window's chrome is taken as above the page. Apple prints no words: low confidence, kept in `voWords`
  - **VO+Shift+Fn+F5** ("Move the VoiceOver cursor to the mouse pointer") moves the cursor to the item under the pointer and says it, focusing it when it can take focus, as other cursor moves do
  - **VO+Fn+Command+F5** ("Move the mouse pointer to the VoiceOver cursor") moves the real pointer to the centre of the cursor's item, scrolled into view, without clicking: the page gets mouseover / mouseenter, so a hover menu or tooltip opens, heard as any change
- **VO+Command+Shift+Space** ("Perform a sticky mouse down or mouse up", cpvokys07): the first press holds the mouse button down at the centre of the cursor's item, the second moves the pointer, still down, to the cursor's item then and lets it go, a real drag with pointer and drag events. VoiceOver says nothing
- The four keys are in `voCommandTable` (the Commands menu and keyboard help: "Describe the item under the mouse pointer", "Move the VoiceOver cursor to the mouse pointer", "Move the mouse pointer to the VoiceOver cursor", "Perform a sticky mouse down or mouse up"), the README and `agent/SCREEN_READER.md`
- `TestE2EVoiceOverActivate` (a hover menu opened by VO+Fn+Command+F5; a draggable list reordered by VO+Command+Shift+Space twice), `TestE2EVoiceOverReportCommands` (VO+Fn+F5 and its repeats, VO+Shift+Fn+F5), `TestE2EVoiceOverHelpMenus`, `TestParseKeyVoiceOver` and `TestVoiceOverKeys` cover them

### Changed
- VoiceOver's pointer moves (VO+Shift+Space's click, VO+Fn+Command+F5, the sticky mouse) now record where the pointer is, so VO+Fn+F5 and NVDA's mouse keys after them use it. NVDA is unchanged: VO keys never reach it, and its mouse tracking doesn't hear these moves

## [0.192.0] - 2026-12-07

### Added
- VoiceOver interacts with a control, as Apple's "Use sliders, steppers and splitters" has it ("Start interacting with the control (press VO-Shift-Down Arrow …)", "Then increase or decrease the setting (use the VO and arrow keys …)", "stop interacting with the control (press VO-Shift-Up Arrow …)"), so the slider's hint ("To begin interacting with this slider, press Control-Option-Shift-Down Arrow.") now leads somewhere. Before, VO+Shift+ArrowDown on anything but a group answered that it isn't a group:
  - **VO+Shift+ArrowDown** on a slider, a stepper (spin button), a splitter (a focusable separator with a value), a text field, a text area or a contenteditable plays `(sound: interact)` and the VoiceOver cursor remembers the control (`voCursor.control`, `session/vocontrol.go`); **VO+Shift+ArrowUp** plays `(sound: stop interacting)` and says "out of" and its role ("out of slider", "out of stepper"), the cursor staying on it, as for a group. Moving the cursor off the control stops interacting too
  - with a slider or stepper, **VO+ArrowUp / VO+ArrowRight** increase its value and **VO+ArrowDown / VO+ArrowLeft** decrease it, through the Actions menu's Increment / Decrement (`voPerform`: a native range or number input steps, firing `input` and `change`; an ARIA one gets the arrow key Chromium synthesizes). The new value is said as focus speech's value change ("7"; a focused number input's as VoiceOver's editing echo says the text put in), or as a change under the VoiceOver cursor when the control isn't focused; nothing at its limit. Chromium gives a splitter no Increment or Decrement action, so the keys do nothing on one
  - with a text field (Apple's text commands), **VO+ArrowRight / VO+ArrowLeft** read the next / previous word and **VO+ArrowDown / VO+ArrowUp** the next / previous line ("blank" for an empty one; a text area's lines as laid out, a contenteditable's as the rich text echo has them) from VoiceOver's own position in the text, starting before its first word. The caret doesn't move. Past either end `(sound: boundary)`. **VO+Return** starts a VoiceOver text selection ("Start text selection") and stops it, saying the text from where it started to what was read last, then "selected" ("End text selection" when empty); text selection tracking is taken as on, and the page's selection is left alone. Apple prints none of these words: low confidence, in `voWords`
  - the Commands menu (VO+H+H) lists the keys again under Interaction ("Increase the setting of a slider or stepper", …) and a new Text category ("Read the next word", "Read the previous word", "Read the next line", "Read the previous line", "Start and stop text selection in a text field"); keyboard help still says each key's navigation command
- `TestE2EVoiceOverCursor` (ARIA slider and stepper), `TestE2EVoiceOverActionsMenu` (native slider and number input), `TestE2EVoiceOverTextCommands` (a text area: words, lines, the boundary sound, VO+Return, and a contenteditable's lines), `TestE2EVoiceOverHints` (the slider's hint followed), `TestE2EVoiceOverHelpMenus`, `TestVoiceOverKeys`, `TestParseKeyVoiceOver` and `TestVoiceOverInteractionKeysInPrompt` cover it

### Changed
- NVDA is unchanged: VO keys never reach NVDA or the page, and a value VoiceOver adjusts is heard by NVDA too (except a native number input's, which NVDA leaves to editing), as for the Actions menu's Increment. NVDA's editing speech is as before (`TestE2EFocusModeEditing`)
- The README ("VoiceOver's keys and the VoiceOver cursor": Interacting with a control; the Commands menu's categories; the slider's hint) and `agent/SCREEN_READER.md` describe it

## [0.191.0] - 2026-12-07

### Added
- NVDA+Control+V, NVDA+Control+K and NVDA+Control+M open NVDA's settings dialog on its Speech, Keyboard and Mouse panel (globalCommands' `activateVoiceDialog` / `onSpeechSettingsCommand`, `activateKeyboardSettingsDialog`, `activateMouseSettingsDialog`), in every mode, instead of answering "NVDA command not simulated". A tester can now change settings that have no toggle key, or only a cycling one, mid-session, as an NVDA user does: the symbol level, typing echo, speech interrupts, capitals, the mouse's text unit, the keyboard layout, the speech modes NVDA+S cycles through, …
- The controls are `gui/settingsDialogs.py`'s, in NVDA's order, with its labels and access keys, looked up through `nvdalocale`, but only those backed by `preset.NVDASettings`, the keyboard layout or the speech modes:
  - Speech (`SpeechSettingsPanel`, through the `VoiceSettingsPanel` it embeds): Automatic language switching, Automatic dialect switching, Report language changes while reading, Report when switching to language is not supported by synthesizer (enabled with automatic language switching), Punctuation/symbol level, Unicode normalization, Say all reads by, Report 'Normalized' when navigating by character (enabled with normalization), Extra dictionaries for character and symbol processing (CLDR), Delayed descriptions for characters on cursor movement, Say cap before capitals, Beep for capitals, Speak selected text if it has fewer characters than, and Modes available in the Cycle speech mode command
  - Keyboard (`KeyboardSettingsPanel`): Keyboard layout, Select NVDA Modifier Keys (Caps Lock; the Insert keys stay NVDA keys), Speak typed characters, Speak typed words, Speech interrupt for typed characters, Speech interrupt for Enter key, Allow skim reading in Say All, Beep if typing lowercase letters when caps lock is on, Speak command keys, Play sound for spelling errors while typing (disabled with spelling errors off)
  - Mouse (`MouseSettingsPanel`): Enable mouse tracking, Text unit resolution, Report object when mouse enters it
- A check list box control (`CustomCheckListBox`) for the modifier keys, the extra dictionaries and the speech modes: a list named by its label, its items check boxes; the arrows move between them, Space toggles one. Unchecking talk asks first (`_onSpeechModesListChange`'s "Warning" message box, Yes / No); OK with fewer than two speech modes shows "Invalid configuration" and saves nothing (`isValid`)
- NVDA's categories list ("Categories:"), which was left out: Shift+Tab from a panel's first control (or Alt+C) reaches it, its items said with their place ("Mouse 9 of 20"); the arrows, Home and End switch panels, the dialog's title following; Control+Tab and Control+Shift+Tab switch from anywhere (`onCharHook`). It reaches the Review Cursor panel (Follow system focus, Follow System Caret, Follow mouse cursor) and the Document Navigation panel (Paragraph style), which have no key, and names NVDA's other categories, whose controls aren't simulated. A panel keeps its values while the dialog is open; OK saves every panel shown, as each `onSave` writes it, taking effect at once (Speak typed characters Off silences typing echo; Paragraph style Single line break changes Control+ArrowDown); Escape drops them all
- `TestSettingsPanel`, `TestE2ENVDASettingsPanels`, `TestInputHelp` and `TestParseKey` cover it
- Speech is worded as the other panels: "NVDA Settings: Speech (normal configuration)" dialog, the property page with its description (Speech has none), then the controls. Input help still describes the keys as before ("Shows NVDA's speech settings")
- VoiceOver is unaffected: the dialog is NVDA's own window, so VoiceOver hears none of it, and its settings and feed don't change
- The README ("NVDA's settings" → Settings panels) and `agent/SCREEN_READER.md` describe the new panels and the categories list

## [0.190.0] - 2026-12-07

### Added
- VoiceOver speaks the page's JavaScript dialogs (`alert()`, `confirm()`, `prompt()`, `beforeunload`) while it is on (NVDA in focus mode), as Chrome on macOS hands its views tab-modal dialog to it (`ax_platform_node_cocoa.mm`). With VoiceOver Utility › Verbosity › Announcements' "Automatically speak text in dialog boxes" ("Hear labels and other text in dialogs") taken as on, its default (low confidence), it says, as the dialog opens, its title, its role word and its message, then the focused control as its focus speech words it, name then role: "<site> says", "dialog", "Saved", "OK", "button"; for `prompt()` the field, named with the message, "Name?", "Ann", "edit text"; `beforeunload` "Leave site?", "dialog", "Changes you made may not be saved.", "Leave", "button". Apple prints no words: the order is of medium confidence; the role word, "dialog" (Chrome's dialog sets no window role, views' default being the dialog role; an alert dialog's would be "alert dialog"), is of medium to low confidence and kept in `voWords`
- Tab and Shift+Tab in the dialog are spoken in VoiceOver's words ("Cancel", "button"); typing and Backspace in `prompt()` are echoed as VoiceOver's typing echo has it (`voiceOverEdit`, its typing and deleting settings); the keys cut off what VoiceOver was saying, as on the page
- VO+ArrowRight / VO+ArrowLeft move the VoiceOver cursor over the dialog's title, message and controls, playing `(sound: boundary)` at either end; keyboard focus follows it onto a control, both readers hearing the focus change, as on the page (unless cursor tracking is off). VO+Space presses the button the cursor is on (on the field, focuses it). Its other VO keys do nothing in the dialog, and with VoiceOver off a VO key says so. This replaces the no-op that said VoiceOver's handling isn't simulated
- VoiceOver's hints ("To click this button, press Control-Option-Space.") follow the dialog's controls after its pause, on opening, Tab and its cursor; select-all in `prompt()` is echoed as VoiceOver's selection echo ("Ann", "selected")
- When the dialog closes, VoiceOver speaks the page's focus again, as NVDA does (the focused element, or the web area with nothing focused)
- NVDA is unchanged: its speech of the dialog and its keys are as before. "When system dialogs are displayed" (a tone every 30 seconds) isn't simulated: the dialog is the tab's, not the system's
- `TestE2EJavaScriptDialogs` now expects VoiceOver's speech for alert, prompt and beforeunload (with Tab, Shift+Tab and typing), its VO keys in an alert, and its silence in browse mode (confirm)

### Changed
- The README's JavaScript dialogs paragraph and `agent/SCREEN_READER.md` describe VoiceOver's speech of the dialog instead of saying it isn't simulated

## [0.189.0] - 2026-12-07

### Added
- NVDA+Control+D, NVDA+Control+B and NVDA+Control+O open NVDA's settings dialog on its Document Formatting, Browse Mode and Object Presentation panel (globalCommands' `activateDocumentFormattingDialog`, `activateBrowseModeDialog`, `activateObjectPresentationDialog`), in every mode, instead of answering that the command isn't simulated. A tester can now change settings that have no toggle key (`ReportArticles`, `ReportLandmarks`, `ReportTables`, `ReportTableHeaders`, `ReportTableCellCoords`, `IncludeLayoutTables`, `ReportObjectDescriptions`, `ReportPositionInfo`, `AutoPassThroughOnFocusChange`, `AutoSayAllOnPageLoad`, …) mid-session, as an NVDA user does
- The dialog is NVDA's own window, as the Elements List and Find dialog are: keys go to it, not the page. Focus starts on the panel's first control (`setPostInitFocus`). The controls are `gui/settingsDialogs.py`'s (`DocumentFormattingPanel`, `BrowseModePanel`, `ObjectPresentationPanel`), in NVDA's order and with its labels, looked up through `nvdalocale`, but only those for settings `preset.NVDASettings` has: check boxes, combo boxes (Font attributes, Line indentation reporting, Headers, Native selection mode on page load, Progress bar output) and the browse mode spin controls. A control disabled in NVDA is skipped (Ignore blank lines with line indentation off, Link type with links off)
- Tab and Shift+Tab move between the controls, then OK and Cancel; Space toggles a check box; the arrows choose a combo box's option or step a spin control, digits type over it; Alt plus an access key goes to its control. Enter (OK) saves the settings as each panel's `onSave` writes them, as `session.SetNVDASettings` would; Escape (Cancel) drops them. On closing NVDA speaks the document's focus again, as the Elements List's Escape does
- NVDA speaks the controls as it speaks any object, with the dialog ("NVDA Settings: Document Formatting (normal configuration)", `_getDialogTitle`), the panel (a property page with its description) and the group box as focus enters them: "Articles", "check box", "not checked", "Alt plus C"
- `TestE2ENVDASettingsPanels` (Articles saved with Enter, dropped with Escape; automatic focus mode for focus changes unticked keeps browse mode as Tab lands on a field) and `TestSettingsPanel` cover it

### Changed
- Input help still describes the three keys as before ("Shows NVDA's document formatting settings"). VoiceOver is unaffected: its settings and feed don't change
- The README ("NVDA's settings", which lists the controls left out: Report tooltips, Small Caps, Comments, Spelling or grammar errors, Cell borders, Keep search history, the categories list, the Apply button and the others with no setting here) and `agent/SCREEN_READER.md` describe the keys

## [0.188.0] - 2026-12-07

### Added
- VoiceOver's table item grouping, VoiceOver Utility's Web › Navigation › "When navigating web tables: Group items within" ("Hear a summary of a table and a summary of each cell as you navigate the table using the arrow keys"; off by default, as before):
  - **VO+Command+=** (Apple's VO-Command-Equals; Playwright's `Equal` works too) turns it on or off for the table the cursor is on or in only (as Apple says: other tables keep the setting, a preset's included; off a table it does nothing and says nothing), saying "Table item grouping on" / "Table item grouping off" (Apple prints no words: low confidence); it is in the Commands menu and keyboard help under Web
  - with it on, VO+ArrowRight / VO+ArrowLeft take a table as one item, said by its name, "table" and its size ("3 rows, 2 columns"), and step over it as VO+Shift+ArrowRight does; VO+Shift+Home / End / Escape and VO+Command+Home / End use the same items, so a page ending in a grouped table ends on the table; only VO+Shift+ArrowDown enters it, its cells said as before (a cell's "summary" isn't documented: low confidence)
  - the per-table setting is remembered across reloads, by the page's address (fragment ignored) and the table's place among its tables
  - preset field `VoiceOverGroupTableItems` and `session.SetVoiceOverGroupTableItems`, which `Run` passes on; the agent's prompt names it when on (`voiceOverWebDiffGuide`)
- NVDA is unchanged: its table navigation and speech are as before
- `TestE2EVoiceOverGroupTableItems`, `TestE2EVoiceOverGroupTableItemsPerTable`, `TestParseKeyVoiceOver`, `TestVoiceOverKeys` and `TestVoiceOverWebNavigationInPrompt` cover it

### Changed
- The README (the preset's fields, the VoiceOver cursor, web commands) and `agent/SCREEN_READER.md` describe it

## [0.187.0] - 2026-12-07

### Fixed
- Each tab is its own NVDA browse mode document (a BrowseModeDocumentTreeInterceptor per Chrome document, whose buffer stays alive while its tab is hidden). Its mode (browse or focus, and whether NVDA entered focus mode by itself), reading cursor, selection, format cache and the element last focused there are kept per tab, next to its native selection mode, and switching back restores them. Before, NVDA's mode was one for all tabs and the cursor went back to the top of every tab entered
- Coming back to a tab NVDA has been in is spoken as browseMode's `event_treeInterceptor_gainFocus` speaks it: `reportPassThrough`'s sound when the tab's mode differs from the one NVDA was in (heard first; its words, with the sound setting off, after the rest in browse mode and before "<title> document" in focus mode), then in browse mode "<title> document" (`speakObject(rootNVDAObject, FOCUS)`) and the selected text, "selected …" (`speakPreselectedText`), or the line at the cursor (`speakTextInfo`, `UNIT_LINE`). The focus event for the element NVDA last saw focused there is ignored (`event_gainFocus`: `_lastFocusObj == obj`), so the cursor doesn't jump; focus that moved while the tab was hidden is spoken as any focus change. In focus mode the focus is spoken as before, and "<title> document" when the document has it, where nothing was said. Speech mode and sleep apply; a tab entered for the first time, or whose document changed while hidden (another address, or the same one loaded again, as by a reload), still has its first focus (`docFirstFocus`, the page load)
- Single letter navigation (NVDA+Shift+Space) is kept per tab too, as NVDA keeps `singleLetterNavEnabled` on each browse mode document: turned off in one tab, it stays off there and is unchanged in the others; a tab entered for the first time or after a reload has it on
- VoiceOver is unchanged: its own per-tab cursor handling and its feed are as before
- The new `TestE2ETabSwitchNVDA` covers it

### Changed
- The README's tab switching describes it

## [0.186.0] - 2026-12-07

### Added
- The page's JavaScript dialogs (`alert()`, `confirm()`, `prompt()`, `beforeunload`) stay open while a preset announces, as Chrome's own tab-modal dialog (views) on Windows, instead of Playwright dismissing them unheard (`confirm()` false, `prompt()` null). NVDA reads one as focus lands in it, as any dialog (Chrome's views UI through `AXPlatformNodeWin`; NVDA's Dialog behaviour, `Dialog.getDialogText`): "<site> says", "dialog", its message, then the focused control ("OK", "button"; for `prompt()` the field, named with the message, which Chrome hides from the dialog itself: "Name?", "edit", "selected Ann"; Control+A or Command+A selects all there, the caret keys aren't simulated); `beforeunload` is "Leave site?", "Changes you made may not be saved.", with Leave and Cancel. Chrome's strings (`IDS_JAVASCRIPT_MESSAGEBOX_TITLE` and the others) are kept in one place, `session/jsdialog.go`, with medium confidence, the chromium reference not holding them
- The action that opens one returns at once, saying a dialog is open and which keys close it. Keys go to it: Tab and Shift+Tab move between its controls, spoken; Enter or Space press the focused button (OK or Leave accepts, Cancel dismisses), Escape dismisses; in `prompt()` typing is echoed as NVDA echoes it and OK passes the text to the page. As it closes NVDA speaks the page's focus again (`returnToDocument`), as when its own dialogs close
- The page is frozen while it is open: the announcer's CDP calls and the keys and clicks NVDA and VoiceOver send return at once (`dialogGate`), the snapshot has no screenshot or DOM and its focused element is the dialog's control, and any other action on the page fails rather than hang
- `TestE2EJavaScriptDialogs` and `TestJSDialogTitle` cover it

### Changed
- VoiceOver's handling of JavaScript dialogs isn't simulated: the dialog's speech is NVDA's alone and VoiceOver's feed is unchanged; the page's reaction to the answer is heard by both. Without a preset that announces, Playwright dismisses dialogs as before
- The README (a JavaScript dialogs paragraph after browseable messages) and `agent/SCREEN_READER.md` describe it

## [0.185.0] - 2026-12-07

### Added
- VoiceOver's `VO+T` ("Speak text attributes", Apple's text commands) says the attributes of the text at the VoiceOver cursor (the first text in its item, else its element): its size, then bold, italic, underline, strikethrough, its colour when it isn't black and "misspelled" for a spelling marker ("16 point, bold", "16 point, strikethrough, bright red text color"). The facts are NVDA+F's extraction (`formatJS`, the colour named by `preset.NVDAColorName`), which is what Chromium's attributed string gives VoiceOver (`ax_platform_node_cocoa.mm`). There's no font name: Chromium doesn't give VoiceOver the font family or name (crbug.com/41456329), so it can't say "16 point Helvetica" as other apps do. Apple publishes no wording, so the words are low confidence and live in `voWords`. The size is the CSS pixel size said as "point" (Chromium's Cocoa node does not convert it to points) and bold is a font weight of exactly 700, as Chromium sets it. The cursor stays, and NVDA hears nothing
- VoiceOver Utility's Verbosity > Text > "When text attributes change" now takes effect: before text whose bold, italic, underline or font size differs from the text read before, as the VoiceOver cursor moves (VO+arrows and its other moves), VO+A reads, VO+L reads a line and the caret's echo passes text in a field, Speak Attributes says what changed ("bold", "not bold", "24 point"; low confidence), Play Tone `(sound: attribute tone)`, Do Nothing (taken as the default, as before) nothing. The attributes of a VO+A read are fetched in one call. Set from the Verbosity rotor, the text at the cursor counts as the text read before
- `preset.Preset`'s `VoiceOverTextAttributes` ("do nothing", "play tone", "speak attributes"), validated like `VoiceOverLinks` and set by `Run` through `session.SetVoiceOverTextAttributes`. The agent's prompt names it when it isn't the default
- Keyboard help (`VO+K`) and the Commands menu list `VO+T` (`voCommandTable`)
- NVDA is unchanged: NVDA+F and its formatting reporting share only the data extraction
- `TestE2EVoiceOverTextCommands` (VO+T on heading, plain, bold, italic underlined and struck coloured text), `TestE2EVoiceOverVerbosityRotor` (Play Tone and Speak Attributes on VO+ArrowRight, VO+L, VO+A and a rich text editor's caret), `TestVoiceOverKeys`, `TestVoAttributesSpeech`, `TestVoAttrsChanged`, `TestValidateCustom` and `TestVoiceOverTextVerbosityInPrompt` cover it

### Changed
- The README, `agent/SCREEN_READER.md` and the agent's VoiceOver guide describe `VO+T` and the Text Attributes setting; the Verbosity rotor no longer says Text Attributes changes nothing

## [0.184.0] - 2026-12-07

### Fixed
- Focus lost is spoken as NVDA speaks it. When the focused element is removed from the DOM, hidden (`display:none`, `hidden`, `inert`) or blurred (`element.blur()`), or a same-page link's target can't take focus and Chrome clears it, Chromium makes the top document the focus (`BrowserAccessibilityManager::GetFocusFromThisOrDescendantFrame`) and NVDA gets a focus event on it. In focus mode browseMode's `event_gainFocus` passes it on and NVDA says "<title> document", in its speech mode, cutting off the focus speech of the elements focus left in the batch, staying in focus mode with no sound. In browse mode it says nothing, its cursor staying where it was. Before, NVDA said nothing in either mode
- The page notices a removed focused element too: Chrome fires no `focusout` for it, so the announcer's MutationObserver checks whether `document.activeElement` fell back to the body or the element last recorded left the DOM, and queues the loss once
- A focus queued straight after the loss, before it is processed, wins, as NVDA's focus events coalesce. Asleep NVDA says nothing
- The document's focus event forgets the control Alt+ArrowDown expanded, as `event_gainFocus` forgets `currentExpandedControl` on any focus event: focus lost and then back on the control leaves NVDA in focus mode
- VoiceOver's feed is unchanged: the speech is NVDA's alone
- The new `TestE2EFocusLost` covers it. `TestE2ECollapseOrExpand`, `TestE2EBrowseSamePageLink` and `TestE2EVoiceOverCursorSamePageLink` now expect the document's speech where focus is lost

### Changed
- The README's focus announcements, same-page links and expanding a control, and `agent/SCREEN_READER.md`, describe it

## [0.183.0] - 2026-12-07

### Added
- VoiceOver Utility's Web › Navigation settings, as preset fields (validated like `VoiceOverLinks`) and session setters that `Run` passes on; the zero value of each is VoiceOver's default:
  - `VoiceOverNavigateImages` (`session.SetVoiceOverNavigateImages`), "Navigate Images": "with descriptions" (the default, as before: the VoiceOver cursor stops only on an image with alt text), "never" (no image is a cursor item; an image that takes focus stays one, as any focusable element) or "always" (an image without alt text is an item too, said as "image"). The rotor's Images list and Quick Nav's G are unchanged
  - `VoiceOverWebAnnouncementsOff` (`session.SetVoiceOverWebAnnouncements`), "Enable Web Announcements" off: VoiceOver says nothing for a live region's change or an `ariaNotify` call, cuts nothing off for them and doesn't list them in VO+N; busy regions are still tracked. Apple doesn't state the default; it is taken as on (medium confidence for `ariaNotify`, which Chrome posts as the same NSAccessibility announcement)
  - `VoiceOverRowColumnNumbersOff` (`session.SetVoiceOverRowColumnNumbers`), "Speak column and row numbers" off: a table cell, focused, an active descendant or reached by the VoiceOver cursor, is said without "row R of N, column C of M"; VO+Shift+T, an explicit command, still says them (medium confidence). `preset.AnnounceWith` / `AnnounceAllSinceWith` take the setting as `preset.VoiceOverOptions`
- With web announcements off, a live `role="status"` under the VoiceOver cursor is spoken by "When status text changes under VoiceOver cursor" (Speak Text), as its live region says nothing
- The agent's prompt names each of them set to a non-default value (`voiceOverWebDiffGuide`)
- "Navigate webpages by" stays "DOM order", its default: "Grouping items" isn't simulated, and is documented so
- NVDA is unchanged: its live regions, `ariaNotify`, table speech and images are as before (`TestE2EVoiceOverWebAnnouncementsOff` checks `TestE2ELiveRegionNVDA`'s NVDA feed)
- `TestVoTreeItems` (Navigate Images), `TestVoiceOverLiveSpoken` (web announcements off), `TestAnnounceVoiceOverRowColumnNumbersOff`, `TestValidateCustom`, `TestVoiceOverWebNavigationInPrompt`, `TestE2EVoiceOverNavigateImages`, `TestE2EVoiceOverWebAnnouncementsOff` and `TestE2EVoiceOverRowColumnNumbersOff` cover them

### Changed
- The README (the preset's fields, the VoiceOver cursor, live regions and VoiceOver's tables) and `agent/SCREEN_READER.md` describe them

## [0.182.0] - 2026-12-07

### Fixed
- VoiceOver speaks changes to the item under its VoiceOver cursor that isn't the focused element (or its active descendant, whose changes focus speech already says), as Chromium on macOS posts NSAccessibilityValueChangedNotification (checked state, range value, selected value, a text field's value), kAXExpandedChangedNotification (or row expanded / collapsed on rows and tree items) and NSAccessibilityRowCountChangedNotification for every element (`browser_accessibility_manager_mac.mm`), per VoiceOver Utility's Verbosity > Announcements:
  - a value or state change in focus speech's words for the same change (`preset.Announce`; medium confidence): VO+Space on an unfocusable `<div role="checkbox">` says "checked", VO+Backslash on an unfocusable `aria-expanded` element "expanded". Before, VoiceOver said nothing
  - a progress bar's new value as Chromium gives it (`aria-valuetext`, else the value), "When progress indicator changes under VoiceOver cursor"
  - "N rows" as the row count of the table the cursor is on or in changes when a row or tree item expands or collapses (the count is read once per table, as the cursor first reaches it, so rows inserted silently since then count into the next "N rows"), the one case Chromium posts NSAccessibilityRowCountChangedNotification for (`HandleAriaExpandedChanged`, `AXEventGenerator`), not for rows inserted or removed, and only when the count did change (low confidence; a table size's wording), "When number of rows change under VoiceOver cursor"
  - the new text of the `role="status"` the cursor is in, "When status text changes under VoiceOver cursor", only when it isn't live (`aria-live="off"`): a live status is said once, by VoiceOver's live region speech
- The page side watches the cursor's item (marked by its backendDOMNodeId, as the cursor moves) and queues its changes as cursor entries; Go speaks them with VoiceOver alone, while it is on
- NVDA is unchanged: its progress bar beeps (`progressUpdate`) and focus speech are as before
- `TestVoCursorStateSpeech`, `TestVoCursorRowsAndStatusSpeech`, `TestSetVoiceOverAnnounce` and the new `TestE2EVoiceOverCursorChanges` cover it

### Added
- `preset.Preset`'s `VoiceOverStatusChanges`, `VoiceOverProgressChanges` and `VoiceOverRowChanges` (Apple's Play Tone, Speak Text / Speak Update, Do Nothing; Speak Text / Speak Update taken as the defaults, low confidence), validated as `VoiceOverLinks` is, set by `Run` through `session.SetVoiceOverStatusChanges`, `SetVoiceOverProgressChanges` and `SetVoiceOverRowChanges`. Play Tone records `(sound: status tone)`, `(sound: progress tone)` or `(sound: rows tone)`. The agent's prompt names them when they aren't the default; `TestValidateVoiceOverAnnouncements`, `TestVoiceOverRowCount`, `TestVoiceOverProgressValue` and `TestVoiceOverAnnounceSettingsInPrompt` cover them
- The README and `agent/SCREEN_READER.md` describe them

## [0.181.0] - 2026-12-07

### Added
- VoiceOver's `VO+Shift+PageDown` / `VO+Shift+PageUp` ("Read the next / previous paragraph", Apple's text commands) read the next / previous paragraph from the cursor's item, as `VO+P` splits it (at the punctuation level, with the link word or tone), and move the VoiceOver cursor to its first item without focusing it. At the first or last paragraph of the page VoiceOver plays its boundary sound and the cursor stays (medium confidence)
- `VO+Shift+A` ("Select all text in the VoiceOver cursor") selects the text of the cursor's item in the page (a DOM Range over it) and says it, then "selected", as VoiceOver's selection echo. In a focused text field it selects all the field's text, echoed as any selection change there; NVDA's auto select detection hears that change as it hears a script's `select()`
- `VO+Command+Home` / `VO+Command+End` ("Move to the top of a window", "Move to the lower-right of a window", Apple's navigation commands) go to the first / last item of the web page, as `VO+Shift+Home` / `VO+Shift+End` do
- Keyboard help (`VO+K`) and the Commands menu describe the five keys in Apple's words (`voCommandTable`)
- NVDA is unchanged: VO keys never reach it
- `TestE2EVoiceOverTextCommands` (paragraph steps both ways with the boundary sound at the ends, `VO+Shift+A` in the page and in a text field), `TestE2EVoiceOverActivate` (`VO+Command+Home` / `End`), `TestVoiceOverKeys` and `TestParseKeyVoiceOver` cover them

### Changed
- The README's "VoiceOver's keys and the VoiceOver cursor", `agent/SCREEN_READER.md` and the agent's VoiceOver guide describe them

## [0.180.0] - 2026-12-06

### Fixed
- NVDA's mandatory `builtin` speech dictionary (`builtin.dic`, `mandatory=True`, so always on) is applied to everything NVDA says before its symbols, as `speech.processText` does (`builtinDict`): a space between a lowercase and a capital letter ("GitHub" is "Git Hub", "iPhone" "i Phone"), between an all-caps word and a capitalised one ("HTMLElement" is "HTML Element") and between a letter and a digit ("Step2" is "Step 2"), with Python `re`'s classes (`[A-Z]` / `[a-z]` ASCII, `\d` and `\w` Unicode, so "foo_1" is "foo_ 1"). In every mode: focus, browse reading, say all, live regions, word echo, reports and input help, where NVDA+F2 is now "insert plus f 2" (was "insert plus f2") and Numpad8 with Num Lock on "num Lock numpad 8" (NVDA's label "numLock numpad 8"). An item it changes is NVDA's alone, beside VoiceOver's, as for symbols. Spelled output (moving by character, spelling a line, typed characters) is unchanged: each character is its own item, which no rule changes
- VoiceOver's feed and its own punctuation processing are unchanged
- `TestBuiltinDict` and `TestSpeakSymbolsBuiltinDict` cover it; `TestInputHelp`'s function key names and `TestE2EToggleKeys`' Num Lock key name and review line ("Ab Cda E 8 plus"), `TestE2EFieldParagraphStyles` ("A 2", "B 1 B 2") and `TestE2EPassThroughKeys` ("got shift F 10 focused") change in NVDA's wording

### Changed
- The README's speech dictionary sentence and NVDA's symbol level, and `agent/SCREEN_READER.md`, describe it

## [0.179.0] - 2026-12-06

### Fixed
- In sleep mode NVDA speaks the page's live regions, as NVDA does in Chrome: their changes are spoken by its in-process WinEvent hook (nvdaHelper's `ia2LiveRegions.cpp`), not its event handler, and `nvdaControllerInternal_reportLiveRegion` returns early only with dynamic content changes off or the focus's `sleepMode` `"full"`, which NVDA+Shift+S doesn't set (it sets `True`). An `aria-live` polite or assertive region's change, or a status, log or alert's, is spoken as when awake (`speakText`, the assertive one at `Spri.NEXT`): in the speech mode, with symbols, and kept as NVDA's last speech for NVDA+X. With dynamic content changes off (NVDA+5) it stays silent. Before, sleep mode silenced them
- Everything else stays silent asleep, as NVDA's events and scripts do: focus speech, alert events, `ariaNotify` (Chromium's `EVENT_OBJECT_LIVEREGIONCHANGED`, a `liveRegionChange` event), progress bar updates, page loads, same-page links, typing echo and mouse tracking. VoiceOver is off in sleep mode, so it is unaffected
- `TestSleepMode` and `TestE2ESleepMode` (now with live regions, `ariaNotify`, a focus move and NVDA+5 while asleep) cover it

### Changed
- The README's sleep mode paragraph describes it

## [0.178.0] - 2026-12-06

### Fixed
- Escape in focus mode NVDA entered by itself reaches the page, and NVDA stays in focus mode with no sound, when the focused element is a menu item, a check or radio menu item or a table or grid cell: browseMode's `script_disablePassThrough` sends the key for `IGNORE_DISABLE_PASS_THROUGH_WHEN_FOCUSED_ROLES` (MENUITEM, CHECKMENUITEM, RADIOMENUITEM, TABLECELL; "ARIA menus should get the Escape key unconditionally"). An ARIA menu or grid now gets its Escape. Before, NVDA always switched back to browse mode and kept the key. A column or row header, a text field and anything else still switch back to browse mode (`preset.NVDAEscapeGoesToPage`)
- The X, B and F quick navigation keys, and the Elements List's Buttons and Form fields lists, find what NVDA's Chrome buffer searches find (`gecko_ia2.py`'s checkBox, button and formField, by the IAccessible2 roles Chromium's `ax_platform_node_win.cc` gives the buffer):
  - X and B also find a `switch` (Chromium's IA2_ROLE_TOGGLE_BUTTON; the checkBox search takes the ARIA role `switch`).
  - F also finds a `tab` (ROLE_SYSTEM_PAGETAB) and an editable root (a contenteditable editor, a number input). It no longer finds a slider, a check or radio menu item, a spin button that isn't editable, or a read-only (`aria-readonly`) button, check box, radio button, switch, tab, list box or tree. A read-only text field or combo box is still found.
- VoiceOver is unchanged: its handling of Escape is the same, and it hears the page's reaction as for any key reaching the page
- `TestNVDAEscapeGoesToPage`, `TestQuickNavRoleSets` and the new `TestE2EBrowseModeEscapeMenuGrid` and `TestE2EQuickNavFormFieldRoles` cover it

### Changed
- The README's browse mode switching and quick navigation describe both

## [0.177.0] - 2026-12-06

### Added
- VoiceOver's sound effects (VoiceOver Utility › Audio, "Mute sound effects") go in its feed as NVDA's sounds do, VoiceOver's alone: `(sound: boundary)` when its cursor can't move past an edge (VO+ArrowRight / VO+ArrowLeft and VO+Shift+ArrowRight / VO+Shift+ArrowLeft at the first or last item, VO+ArrowUp / VO+ArrowDown at the top or bottom line, a table's edge), which the result alone described before; `(sound: interact)` / `(sound: stop interacting)` with VO+Shift+ArrowDown / VO+Shift+ArrowUp on a group or table, before what is said ("(sound: interact)", "Apples", "1 of 2"; "(sound: stop interacting)", "out of list"). Apple names none of them: low confidence on which play, so their names are plain
- `TestCutOffVOSkipsSounds`; `TestRememberVoiceOverSpeech`, `TestVoiceOverKeys`, `TestE2EVoiceOverCursor`, `TestE2EVoiceOverCursorTable`, `TestE2EVoiceOverCursorWalksThroughTable`, `TestE2EVoiceOverCursorFocusableGrid`, `TestE2EVoiceOverArrowQuickNav` and `TestE2EVoiceOverPageLoad` cover it

### Changed
- VoiceOver's "nothing found" is recorded as `(sound: not found)` (was `(no more)`), so it is no longer VO+Z's last phrase nor copied by VO+Shift+C
- VoiceOver's sounds are never marked cut off (`VoiceOverCutOff`), not being speech
- The README's VoiceOver cursor, table, VO+J, VO+Fn+F6, "Nothing found" and web command text, a new "Sounds" bullet, the agent's prompt and `agent/SCREEN_READER.md` say so. NVDA and its feed are unchanged

## [0.176.0] - 2026-12-06

### Added
- NVDA's beep for a character key it traps in browse mode: with single letter navigation and `TrapNonCommandGestures` on, a character key with no command runs `script_trapNonCommandGesture`, which is `winsound.MessageBeep()`, Windows' default beep (browseMode's `getAlternativeScript`). NVDA's feed records it as "(sound: default beep)". It is a sound: it plays in every speech mode, as the mode sounds do, and doesn't change NVDA's last speech (NVDA+X). A `type` action in browse mode beeps once per trapped character. No beep with single letter navigation off, with `TrapNonCommandGestures` off, or for a key passed through. VoiceOver is off in browse mode, so it is unaffected. It is never marked cut off by the next key, as `cancelSpeech` can't stop Windows' sound
- `TestE2EBrowseModeReading`, `TestE2ESpeechMode`, `TestE2ESingleLetterNavigation` and `TestE2EBrowseModeSettings` cover it

### Changed
- The README's browse mode "Keys kept from the page" and `TrapNonCommandGestures` setting, the agent's browse mode guide and its prompt (`SCREEN_READER.md`) describe the beep

## [0.175.0] - 2026-12-06

### Added
- VoiceOver's help and command menus, from Apple's general commands (cpvokys01), in `session/vohelp.go`:
  - VO+K starts keyboard help ("keyboard help on"), as NVDA's input help does for NVDA: each key says its name ("Control-Option-Right Arrow", "Tab") and a VO key also its command's description ("Move to next item"), without doing it; Escape leaves it ("keyboard help off").
  - VO+H opens the VoiceOver Help menu (Commands, Keyboard Help); VO+H again, or `VO+H+H`, the Commands menu, every simulated VO command under Apple's categories (General, Navigation, Interaction, Find, Web; ArrowLeft / ArrowRight change category).
  - VO+Shift+F opens the Find Commands menu, the VO+Command+letter find commands; Return on one finds as its key does. Before, VO+Shift+F said it wasn't simulated.
  - VO+N opens the Notifications menu: VoiceOver's last 20 live region and ariaNotify announcements, newest first; Return reads one again.
  - The menus work as the rotor's: ArrowUp / ArrowDown, typing filters, Return or Space runs the item, Escape or Fn+Tab closes.
  - VO+Semicolon locks the VO modifier ("VO lock on"): every key is VO and that key until VO+Semicolon (or Semicolon) again ("VO lock off").
- While a menu is open, keyboard help or the VO lock is on, keys go to VoiceOver and reach neither the page nor NVDA (NVDA+ keys stay NVDA's); they cut VoiceOver's speech off and drop a waiting hint as VO keys do.
- The commands' descriptions follow Apple's command tables (navigation, interaction, finding, web, general), kept in one table (`voCommandTable`, medium to low confidence). The menus' names and contents, the key names and the toggles' words are low confidence (`voWords`): Apple doesn't print what VoiceOver says for them
- `TestVoiceOverKeys`, `TestParseKeyVoiceOver`, `TestE2EVoiceOverKeysOff` and the new `TestE2EVoiceOverHelpMenus` cover it

### Changed
- NVDA is unchanged: its input help (NVDA+1) and feed are as before
- The README (VoiceOver's find commands, and a new "VoiceOver's help and command menus" section) and the agent's prompt (`SCREEN_READER.md`) describe the keys

## [0.174.0] - 2026-12-06

### Added
- NVDA settings from its `configSpec` that change what it says or plays, in `preset.NVDASettings`, each validated (`validateNVDASettings`) and listed in the agent's prompt when it differs from NVDA's default. An integer or string left at 0 / "" is NVDA's default:
  - `ReportRevisions` (`documentFormatting.reportRevisions`, on): off, inserted and deleted content (`<ins>`, `<del>`) is layout (`getPresentationCategory`): no "inserted" / "deleted", its text read alone; A still finds it, as NVDA's `annotation` quick navigation is by role.
  - `SpellingErrorReport` (`reportSpellingErrors2`'s flags: `speech`, the default, `sound`, `speechAndSound` or `braille`), how `ReportSpellingErrors` reports an error: with the sound flag, reading that enters a spelling or grammar error plays NVDA's `textError.wav`, recorded as "(sound: text error)", before "spelling error" / "grammar error" or instead of it; "out of …" is said with speech or sound (`_shouldReportOutOfError`); braille alone says nothing. `AlertForSpellingErrors` still alerts whenever the setting isn't off, braille alone included (`behaviors.py`).
  - `MaxLineLength` (`virtualBuffers.maxLineLength`, 100, up to 1000) and `LinesPerPage` (`virtualBuffers.linesPerPage`, 25, 5 to 150): where browse mode lines wrap, and how far Page Up / Page Down move, selecting with Shift.
  - `MaxSelectionReportingLength` (`speech.maxSelectionReportingLength`, 512, 1 to 10000): from that many characters on a selection is reported by how many, as it changes, by NVDA+Shift+Up arrow (whose second press spells only a shorter one) and for a field's preselected text on focus; the agent's browse mode guide gives the page size and length in effect.
  - `CLDRSymbols` (the `cldr` entry of `speech.symbolDictionaries`, on): off, emoji and the other characters only `cldr.dic` names are left as they are, in speech and spelling, English's and a locale's alike (the new `nvdalocale.WithoutCLDR`: its `symbols.dic` alone, the locale's being the first that has one).
- `TestNVDASpellingErrorReport`, `TestNVDAPreselectedTextLength`, `TestNVDAReadingSettingsInPrompt` and `TestE2ECLDRSymbolsOff` are new; `TestNVDABrowseCategorySettings`, `TestValidateNVDASettings`, `TestNVDADefaultsConfigSpec`, `TestNVDAKeyboardAndAnnotationSettingsInPrompt`, `TestVbufLines`, `TestSelectionMessage`, `TestCLDRSymbols`, `TestCLDRMergeOrder`, `TestE2EDocumentFormattingSettings`, `TestE2EBrowseModeSettings`, `TestE2ETextMarks`, `TestE2EReadingFormat`, `TestE2EAlertForSpellingErrors`, `TestE2ERareQuickNav` and `TestE2ESelection` cover the settings off their defaults. VoiceOver is unchanged.

### Changed
- The hard-coded defaults (the constants `vbufMaxLineLength`, `nvdaLinesPerPage` and `maxSelectionReportingLength`, the 512 in `report.go` and `announce_nvda.go`, and the 25 and 512 in the agent's browse mode guide) give way to the settings; the README's NVDA settings list, browse mode and report command sections say so.

## [0.173.0] - 2026-12-06

### Added
- VoiceOver's Verbosity rotor, VO+V (Apple's "Hear punctuation" and "Change typing echo"): it opens on the list used last (Punctuation the first time), saying the list's name and current setting ("Punctuation", "Some"); ArrowRight / ArrowLeft go to the next / previous list, saying the same, ArrowUp / ArrowDown say each setting, Space (or Return) selects the one said, saying it, for the session, and Escape or Fn+Tab closes it. Every key goes to it while it is open, reaching neither the page nor NVDA. Its lists are Punctuation, Typing Echo and Text Attributes (Apple-documented), then Capitals, Deleting Text and Links (medium confidence); the setting names are VoiceOver Utility's (low confidence beyond them, and on Typing Echo's order, Characters and Words, Words, Characters, Nothing). Text Attributes changes nothing heard. The rotor's Punctuation list changes the level 0.171.0 added, for the session
- `Preset.VoiceOverTypingEcho`, `VoiceOverCapitals`, `VoiceOverDeleting` and `VoiceOverLinks` (zero value: VoiceOver's default), set with `session.SetVoiceOverTypingEcho`, `SetVoiceOverCapitals`, `SetVoiceOverDeleting` and `SetVoiceOverLinks`, checked by `preset.Validate` together with `VoiceOverPunctuation`. Typing echo "words" says only the finished word ("hi" for "hi "), "characters" each character and no word, "nothing" nothing; deleting "speak" says the deleted text, "play tone" says "(sound: delete tone)" and "do nothing" nothing; capitals "speak cap" says "cap H" for a capital echoed alone in a field and for VO+C, "play tone" puts "(sound: capital tone)" before it; links "play tone" says "(sound: link tone)" and "change pitch" / "do nothing" nothing in place of the "link" VO+L / P / S say before a link's text. The agent's prompt names the settings that differ from the defaults and explains VO+V
- `TestE2EVoiceOverVerbosityRotor` and `TestVoiceOverTextVerbosityInPrompt`; `TestVoiceOverKeys`, `TestVoiceOverEcho`, `TestVoWordsAndCharacters` and `TestValidateCustom` cover it

### Changed
- The README's VoiceOver in an editable field, VO+L, VoiceOver's keys and `Preset` struct, and `agent/SCREEN_READER.md`, describe the settings and the rotor. NVDA, its settings (NVDA+P / 2 / 3) and its feed are unchanged

## [0.172.0] - 2026-12-06

### Added
- NVDA's object review of the focused text field starts at its caret, as `review.getObjectPosition` does (`makeTextInfo(POSITION_CARET)`), not at its text's start: after typing "hello world" in a field, Numpad5 says "world". A rich text editor's review still starts at its text's start
- The review cursor follows the focused field's caret (`review.handleCaretMove`, from `event_caret` and the editable text scripts): after each key the field has in focus mode (a typed character, an arrow, Home, End, Backspace, …) it moves to the caret, in object review with the field as the navigator object, unless `followCaret` is off (NVDA+6)
- Focus moving in focus mode turns document review into object review, as `api.setNavigatorObject` does when the object's document passes keys through (#3320): Tab into a field in focus mode after browse mode moved the review cursor reviews the field, at its caret
- `TestE2EReviewFieldCaret` covers typing then Numpad5, NVDA+6, and a textarea's lines with Numpad7 / Numpad9; VoiceOver, with no review cursor, says nothing for a review key and echoes the field's keys as before

### Changed
- Object review reads a field by line: the focused one as Chromium gives NVDA its text (its line breaks, a blank line too, and where a textarea wraps, `fieldCaret.Wraps`). Numpad7 / Numpad9 move through a textarea's lines instead of saying "Top" / "Bottom". NVDA+Shift+NumpadMinus pressed twice and NVDA+Alt+Home / End use the same lines
- A review cursor on a line after the first of an object whose lines start in the same node (a textarea's text) stays there, instead of going back to the first line
- `TestE2ENavigatorRepeats` starts its field steps from the caret (Home first), the field focused in focus mode being in object review already; `TestObjectLineInBuffer` has a textarea case
- The README's review cursor "Review modes" and "Following" bullets say so

## [0.171.0] - 2026-12-06

### Added
- VoiceOver's punctuation level (VoiceOver Utility › Verbosity › Text › Punctuation): the page's text VoiceOver says goes through it, as NVDA's goes through its symbol level. `Preset.VoiceOverPunctuation` (`session.SetVoiceOverPunctuation`) is `some` by default (Apple doesn't state the default; medium confidence), `all` or `none`. At Some, keyboard and math symbols are spoken by name, set off by spaces: + "plus", - "minus" as a lone operator or before a number, = "equals", @ "at", # "number sign", $ "dollar sign", % "percent", & "ampersand", * "asterisk", / "slash", \ "backslash", < "less than", > "greater than", ^ "caret", _ "underscore", | "vertical bar", ~ "tilde", ` "grave accent", ° "degree"; so VO+L on "Mail me at a+b@x.com" says "Mail me at a plus b at x.com". Sentence punctuation stays as written, for pauses. At All it is named too ("comma", "period" / en-GB "full stop", "question mark", "exclamation point" / "exclamation mark", "colon", "semicolon", "apostrophe", "quote", "hyphen", "left paren", "right paren", brackets, braces, curly quotes, "en dash", "em dash", "ellipsis" and € £ ¢ ¥ § © ®, which stay as written at Some and None); at None the symbols are dropped. An emoji is spoken by its CLDR name at every level ("🎉" "party popper", from the `cldr.dic` NVDA's names come from; medium confidence); symbols in the emoji ranges that `cldr.dic` leaves out take `symbols.dic`'s names ("✔" "check", "→" "right arrow"), except ⌘ "command" and ⌥ "option" (low confidence); keycaps are "keycap #", "keycap *". The names are in one table (`voSymbols`, medium to low confidence: Apple prints only "plus sign" and "asterisk"). Sounds, "(no more)" and VoiceOver's own wording (hints, the VO+F7 date, page statistics, tracking and Quick Nav messages, "out of …", table size and coordinates) are left alone; VO+Z repeats what was said, own wording unpunctuated too and VO+Shift+C still copies the raw text
- The agent's prompt says so when a preset sets the level to All or None
- `TestVoiceOverSymbols`, `TestSpeakVoiceOverSymbols`, `TestVoiceOverPunctuationInPrompt` and `TestE2EVoiceOverTextCommands` cover it

### Changed
- VO+C, VO+W's spelling and VoiceOver's typing, deleting and selection echoes name single characters from the same table, so '@' is "at", '+' "plus", '(' "left paren". VO+C and VO+W's spelling, which had their own names, now say "at" (was "at sign"), "percent" (was "percent sign") and, in US English, "exclamation point"; they name the rest of the symbols too. `TestVoiceOverEcho` and `TestVoWordsAndCharacters` cover it
- NVDA is unchanged: an item both readers say that VoiceOver's level changes is split, VoiceOver's processed text its own and NVDA's item exactly as before. `TestE2ESymbolLevel`, `TestE2ECLDRSymbols`, `TestE2EAriaModalLiveRegions` and `TestE2EVoiceOverRoleDescriptions` expect VoiceOver's names ("Q ampersand A", "party popper", "Zoom 120 percent", "number sign 000000") and NVDA's text as before
- The README's VoiceOver wording section and the agent's prompt (`SCREEN_READER.md`) describe it

## [0.170.0] - 2026-12-06

### Fixed
- An NVDA+ key NVDA doesn't bind reaches the page without the NVDA key, as NVDA's `executeGesture` raises `NoInputGestureAction` and `keyboardHandler` keeps only the NVDA modifier: NVDA+H in a focused text field types "h" (NVDA echoes it, after "insert plus h" with speak command keys on), NVDA+Control+F reaches the page as Control+F. Before, every unperformed NVDA+ key said "NVDA command not simulated" and nothing reached the page. Bound keys are told apart by NVDA's gesture maps (`nvdaGlobalCommandDocs`, the browse mode ones, the laptop layout, and NVDA+Control+F2, bound with no description); a bound key the simulation doesn't perform keeps the "not simulated" result. In focus mode browse mode's own keys (NVDA+V, NVDA+Control+F, NVDA+F3, NVDA+Shift+F3, NVDA+F5, NVDA+Shift+F10, NVDA+Shift+Space, NVDA+Control+Alt+arrows) are unbound, as NVDA doesn't run their scripts while passing keys through; in browse mode an unbound NVDA+ key isn't trapped, also in an empty document (no "blank"). The key cuts NVDA's speech off and is echoed as any key reaching the page. NVDA+ keys pressed in sleep mode reach the page without the NVDA key too. NVDA's own windows (Elements List, Find dialog, browseable messages) and input help keep their keys. VoiceOver is unchanged: it hears the key reaching the page as any page key
- After NVDA+F2 (pass next key through), an NVDA+ key reaches the page as `Insert+…` instead of failing the action with `Unknown key: "NVDA"`; NVDA still echoes the typed character, as its `keyboardHandler` does for a gesture it passed through
- `TestCommandDocIndex`, `TestParseKey`, `TestInsertForNVDAKey`, `TestE2EOneKeyPassThrough`, `TestInputHelp`, `TestE2EFindFocusMode`, `TestE2EScreenLayoutAndRefresh`, `TestE2EBrowseableGlobals`, `TestE2EGlobalInfoCommands`, `TestE2EInputHelp`, `TestE2ETypingEchoSettings` and `TestE2ESpeechCutOff` cover it

### Changed
- The README (Find, and a new paragraph on NVDA+ keys), the input help comment in `nvdacommands.go` and `agent/SCREEN_READER.md` say what happens to an NVDA+ key the simulation doesn't perform

## [0.169.0] - 2026-12-06

### Added
- NVDA's auto select detection in focus mode: NVDA speaks every change to a focused field's selection, not only those Shift+arrows and Control+A make. Chrome's fields are NVDA's `EditableTextWithAutoSelectDetection`, and Chromium sends a selection change as a caret event, so NVDA compares the selection with the one it saw last (`detectPossibleSelectionChange`) and speaks the change (`speech.speakSelectionChange`). It starts from the selection the field has on focus. When the text changed since then (`generalize`), NVDA speaks the whole new selection ("… selected"), "%s selected instead" or "selection removed", in NVDA's words from its locale catalogue. After a key, the change is spoken after the key's own speech:
  - a letter, Backspace or Delete over a selection (e.g. a prefilled field reached with Tab) says the key's echo, then "selection removed";
  - an inline autocomplete that selects its completion says "C", then "anada selected", and typing on "a", then "nada selected instead";
  - a plain ArrowLeft / ArrowRight, Home or End collapsing a selection says the character first, then "… unselected".
- The page's own script selecting text in the focused field (`input.select()`, `setSelectionRange`, a `contenteditable`'s selection) is spoken the same way, from its `select` / `selectionchange` events (a new announcer entry), unless focus moved on meanwhile. A single character is spelled. A rich text editor's text is read from NVDA's buffer. VoiceOver's feed and wording are unchanged
- `TestSpeakSelectionChange`, `TestSelectionWords`, `TestSelectionMessage`, `TestEditKindOf` and `TestTypedCharacter` cover "selection removed", "selected instead" and `generalize`. `TestE2EFocusModeEditing` (Tab into a prefilled field then a letter, Shift+ArrowLeft then ArrowRight, a button whose script selects the field's text), `TestE2ESuggestions` (an inline-autocomplete combo box) and `TestE2EVoiceOverEditingEcho` (NVDA's speech for collapsing, VoiceOver's unchanged) cover the detection

### Changed
- NVDA's Backspace over a selection reads the character before the caret, which is at the selection's active end (the IA2 caret), not the character before the selection's start. A fully selected field no longer says nothing
- `TestE2EReportCommands`, `TestE2EReviewToSelection` and `TestE2ERichEditorSelectDelete` expect the selection changes NVDA now speaks
- The README's "NVDA in an editable field" › Selecting, the package comment and the agent's prompt (`SCREEN_READER.md`) describe it

## [0.168.0] - 2026-12-06

### Added
- VoiceOver says an empty field's placeholder, as Chromium gives it (`AXPlaceholderValue`), after the name in the value's place and before the states and role: "Birthday, MM/DD/YYYY, edit text" (medium confidence on the place, from a11ysupport.io's Safari result). Only when the name came from elsewhere (a label, `aria-label`) and differs from it; a typed value silences it, and its disappearing or coming back as the field is typed in or cleared is unspoken. On focus, the VoiceOver cursor and VO+F3 / VO+F4. NVDA is unchanged
- `TestAnnounceFull`, `TestAnnounceSameElement` and `TestE2EFieldProperties` cover it

### Changed
- The README's VoiceOver focus speech and its sentence on which field properties VoiceOver says name the placeholder

## [0.167.0] - 2026-12-06

### Added
- VoiceOver's text commands say "link" before a link's text, as VoiceOver Utility's Verbosity > Text "When encountering a link/attachment" set to Speak (taken as the default, medium confidence; Apple doesn't state it). This applies to VO+L, VO+P, VO+S and VO+Command+PageDown / PageUp: "Read the link terms before you sign". The sentence the cursor's item starts in is still the one read. VO+W and VO+C, VO+A, and NVDA are unchanged. `TestVoTreeItems`, `TestVoWordsAndCharacters` and `TestE2EVoiceOverTextCommands` cover it

## [0.166.0] - 2026-12-06

### Added
- `TestE2ENVDAWindowsRoles`; `TestAnnounceNVDARoles`, `TestAnnounceNVDAContext`, `TestNVDABrowseEnter`, `TestNVDAShouldPassThrough` and `TestNVDAElementsListLabel` cover the new words

### Changed
- NVDA says the role Chromium gives an element on Windows (`ax_platform_node_win.cc`), in NVDA's words (`controlTypes/role.py`, through its locale catalogue): a date input (`date`, `datetime-local`, `month`, `week`) is "date edit" (IA2_ROLE_DATE_EDITOR), not "edit"; a time input "grouping" (ROLE_SYSTEM_GROUPING), not "edit"; a colour input "color chooser" (IA2_ROLE_COLOR_CHOOSER), not "button"; `role="timer"` "clock" (ROLE_SYSTEM_CLOCK), `role="comment"` "comment" and `role="suggestion"` "suggestion" (IA2_ROLE_COMMENT, IA2_ROLE_SUGGESTION), which had no role word. On focus, NVDA+Tab, in browse mode, the Elements List, and as focus enters a timer, comment or suggestion (content to NVDA, so now spoken even unnamed). Tab puts Chrome's focus on a date or time input's spin buttons, which the session has the input in place of, so these inputs still behave as before: focus mode, their text and typing echo as an edit field's, a colour input as a button. VoiceOver is unchanged
- The README's NVDA Roles bullet names them
- NVDA reads a colour input's value as Chromium does on Windows (`GetValueForColorWell`), "100% red 0% green 0% blue" by integer division, not `#rrggbb` ("number ff0000"), on focus, in browse mode and when it changes

## [0.165.0] - 2026-12-06

### Added
- VoiceOver echoes a selection change in an editable field, as it works it out from the selected range Chromium posts with `NSAccessibilitySelectedTextChangedNotification`: the text newly selected, then "selected" (Shift with an arrow, by word, to Home / End, by line or page, and select-all: Control+A, Command+A on macOS); the text that left it, then "unselected" (shrinking it, or a plain arrow collapsing it). A single character is named ("space", "comma"); a password field says nothing; a `contenteditable`'s text is read from its lines in NVDA's buffer. The words are in one table (`voiceOverSelectionWords`; medium confidence, lower for collapsing). NVDA's selection speech is unchanged
- `TestVoiceOverEcho`, `TestVoiceOverKeyEchoes`, `TestVoiceOverKeyMoves` and `TestE2EVoiceOverEditingEcho` cover selecting

### Changed
- The README's "VoiceOver in an editable field" describes selecting, which it said wasn't echoed

## [0.164.0] - 2026-12-06

### Fixed
- A lone Control, Alt, Windows (`Meta`), NVDA key (`Insert`) or Caps Lock as the NVDA key now cancels all of NVDA's speech, as NVDA's `speechEffectWhenExecuted` has it (`executeGesture` cancels before it drops a modifier). This includes say all, which leaves the cursor where it started, as any key cutting it off does. With `speechInterruptForCharacters` off, a lone Control, Alt, Windows or NVDA key still cancels, since its name makes it a command; Caps Lock, a toggle key, doesn't. A modifier keeps the say all it came during for the next key (`lastModifierWasInSayAll`), for skim reading
- A lone Shift pauses NVDA's speech (`speech.pauseSpeech`): what NVDA was saying is cut off, unless Shift comes again before NVDA says anything new or cancels its speech (`speech.speak` cancels paused speech first). A say all paused and never resumed is never heard, and leaves the cursor where it started. With `speechInterruptForCharacters` off, Shift does nothing. Sleep mode, volume keys and VoiceOver are unchanged
- The package comment, the README's "Cut-off speech" section and the agent's prompt (`SCREEN_READER.md`) describe the rule
- `TestCancelsSpeech` and `TestCancelsSpeechSettings` expect lone modifiers to cancel and Shift to pause; `TestE2ESpeechCutOff`, `TestE2ESayAllCutOff` and `TestE2EFieldSayAllCutOff` cover Control, Alt, Insert and Shift in a batch

## [0.163.0] - 2026-12-06

### Added
- VoiceOver's remaining navigation and orientation commands (Apple's VoiceOver commands, `cpvokys03` / `cpvokys04`), VoiceOver's alone like every `VO+` key (they never reach the page or NVDA, whose feed stays empty for them):
  - VO+ArrowUp / VO+ArrowDown outside a table's cells: the item on the line above / below, by the items' boxes on the screen (medium confidence on the line logic), said as VO+ArrowRight says it, focus following; the boundary sound at the top / bottom line. In a table's cells they still move by column
  - VO+J, "Jump to a linked item": the first of Chromium's `AXLinkedUIElements` (`aria-controls`, `aria-flowto`, a same-page link's target, a radio button's group), focused when it can take focus, as rotor jumps; with none, the not-found sound (`(no more)`)
  - VO+Shift+Fn+F4 moves the VoiceOver cursor to the keyboard focus and says it; VO+Fn+Command+F4 moves focus to the cursor's item when it can take focus
  - VO+Shift+Fn+F3 turns cursor tracking off for the tab, and on again ("Cursor tracking off" / "Cursor tracking on", low confidence, in `voWords`): the cursor doesn't follow focus, nor focus the cursor; it lasts across the tab's page loads
  - VO+Shift+M, "Open a shortcut menu": a `contextmenu` event at the cursor's item, as a right-click fires; VoiceOver says nothing
  - VO+Fn+F6, "Read the selected item": the focused field's or the page's selection (the one NVDA+Shift+ArrowUp reads); with none, the not-found sound
  - VO+Shift+W, "Read the visible contents of the window": the items in view, as VO+A reads them, the cursor staying
- The keys are in the "VoiceOver command not simulated" list and the README; `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestE2EVoiceOverCursor`, `TestE2EVoiceOverActivate`, `TestE2EVoiceOverReportCommands` and `TestE2EVoiceOverCursorTable` cover them

### Changed
- VO+ArrowUp / VO+ArrowDown outside a table's cells no longer do nothing (see above)

## [0.162.0] - 2026-12-06

### Added
- NVDA follows a same-page link (`session/scrollanchor.go`), as its Chrome buffer's `event_scrollingStart` does with browseMode's `_handleScrollTo`. Chromium's `kScrolledToAnchor` on the fragment's target is raised on Windows as `EVENT_SYSTEM_SCROLLINGSTART`. Unless NVDA's cursor is already on the target's first line, NVDA reads that line as ArrowDown would (the containers it enters too, e.g. "heading", "level 2", "Content") and puts its cursor at its start. The selection is dropped and the review cursor follows, so the next arrow key reads on from the target and Tab goes on from it. It happens in browse and focus mode alike, for a link activated, clicked or followed with VO+Space, the same link again, or a script setting `location.hash`. It doesn't happen asleep or for a preset without browse mode, and it is silent in on-demand speech mode. A focusable target's focus is spoken as any focus change. The page side queues a new `anchor` entry for it, from the Navigation API's `navigate` event (not `pushState` / `replaceState` or history traversal)
- The README's browse mode section and the agent's prompt (`SCREEN_READER.md`) describe it
- `TestE2EBrowseSamePageLink`, `TestFragmentMoveSameDocument`

### Changed
- A URL whose fragment alone changed is the same document to NVDA's browse mode and review cursor: they no longer start over at the top of the page, and the cursor isn't remembered as if the page had been left
- `TestE2EVoiceOverCursorSamePageLink` also checks NVDA reading the target as VO+Space follows the link (in focus mode); what VoiceOver says, and its cursor, are unchanged

## [0.161.0] - 2026-12-06

### Added
- `preset.AXState.InputType` and `AXState.DetailsElement` (not in the JSON): an `<input>`'s type and whether an element is a `<details>`, from the DOM, for focus speech, the VoiceOver cursor and the buffer's fields
- `preset.BrowseField.ChromeRole`: Chromium's internal role, so the rotor and Item Chooser word a date input or a `<dl>` as focus speech does
- `TestE2EVoiceOverRoleDescriptions`; `TestAnnounceRoles`, `TestAnnounceLanguages`, `TestVoiceOverItem`, `TestVoiceOverInstructions`, `TestVoAsGroupHint` and `TestE2EVoiceOverHints` cover the new words

### Changed
- VoiceOver speaks the role Chromium gives it as `AXRoleDescription` (`accessibilityRoleDescription` in `ax_platform_node_cocoa.mm`; Chromium's strings from `ax_strings.grd`, AppKit's for the roles Chromium leaves to it): "tooltip", not "help tag"; "tree grid", not "outline" (a tree stays "outline"); a tree item "outline row" (AppKit's `AXOutlineRow`, medium confidence), not "tree item"; an email, telephone or URL field "email", "telephone" or "url"; a date input "date picker", a `datetime-local`, `week` or `month` input "local date and time picker", "week picker" or "month picker"; a colour input "color well" (medium confidence), not "button"; a time input "time field" (low confidence); `<mark>` "highlight", `<blockquote>` "blockquote", `<details>` "details" (also as focus enters it), `<dl>` "definition list", and each DPUB `doc-*` role its `IDS_AX_ROLE_DOC_*` word ("footnote", "table of contents", …). Focus speech, the VoiceOver cursor, the rotor, the Item Chooser and a group's hint agree; a text field of any type keeps a text field's hint. NVDA is unchanged
- The README's VoiceOver wording paragraph names the sources

## [0.160.0] - 2026-12-06

### Added
- `NVDASettings.NativeSelectionMode` (NVDA's "Native selection mode on page load", `virtualBuffers.nativeSelectionMode`, off by default): each page starts in native selection mode at NVDA's first focus on it (`_hadFirstGainFocus`: when it loads, when its tab is first entered, or the start page's first switch to browse mode), silently, the page's selection cleared and NVDA's put into it (`_initialize_nativeAppSelectionModeSupport`), before NVDA's page load handling. The README's settings list and the agent's prompt mention it
- `TestE2ESelectionPerDocument`, `TestE2EPageLoadNativeSelectionMode`, `TestE2EFirstFocusNativeSelectionMode`

### Changed
- Native selection mode belongs to each document, as NVDA's `_nativeAppSelectionMode` does: a page that loads (`goTo`, a link, a reload) starts with it off, so NVDA is back in `Browse` and Control+C copies NVDA's own selection. Each tab keeps its own, which switching back to it restores. The README and the agent's prompt say so

## [0.159.0] - 2026-12-06

### Added
- VoiceOver hints for more items, in the same table in `preset/hints.go` (Apple doesn't publish the sentences: low to medium confidence; the keys are Apple's): a radio button ("To select this radio button, press Control-Option-Space."), a slider ("To begin interacting with this slider, press Control-Option-Shift-Down Arrow."), a tab ("To select this tab, press Control-Option-Space."), a disclosure triangle (a `<summary>`, Chromium's `DisclosureTriangle`: "To expand or collapse this disclosure triangle, press Control-Option-Space.") and a group the VoiceOver cursor is on without interacting with it, such as a list, a table or a landmark ("To start interacting with the items in this list, press Control-Option-Shift-Down Arrow.", with its role word)
- `preset.FocusedElement.VoiceOverGroup` (not in the JSON), which the session sets when VO-arrows, a rotor or Quick Nav jump put the cursor on a group, and for `VO+Shift+N` there
- `TestVoAsGroupHint`; `TestVoiceOverInstructions`, `TestVoiceOverHintOnlyOnLanding`, `TestVoiceOverHelpTagDescriptions`, `TestVoiceOverHintKeys`, `TestE2EVoiceOverHints`, `TestE2EVoiceOverCursorHints` and `TestVoiceOverHintsInPrompt` cover them

### Changed
- VoiceOver speaks a `<summary>` (Chromium's `DisclosureTriangle`, `DisclosureTriangleGrouped`) as a "disclosure triangle", not "button", so its role and its hint agree; NVDA still says "button"
- A toggle button (`aria-pressed`) with a popup is hinted as a button, as its role word ("toggle button") has it, not as a pop-up button
- The README and the agent's prompt (`SCREEN_READER.md`) describe the new hints; NVDA is unchanged

## [0.158.0] - 2026-12-06

### Added
- `preset.NVDAReportFocusCell`, and `FocusedElement.Unfocused` / `Offscreen` (not part of the JSON), which the session sets for NVDA+Tab and NVDA+Numpad5
- `TestNVDAReportFocusQueryStates`; `TestE2EFocusEnteredTableCell` checks NVDA+Tab on a focused grid, `TestE2EMouseNavigator` NVDA+Numpad5 on a link that isn't the focus

### Changed
- NVDA+Tab and NVDA+Numpad5 speak with NVDA's `OutputReason.QUERY` state rules (`processAndLabelStates` returns early for a query), not its focus rules: "focused" on Chromium's focus (its active descendant, a visible menu bar, the selected item of a single-select list box or menu whose parent is the focus; not on a navigator object that isn't the focus), "linked" on every link, "modal", "off screen" (Chromium's `IsOffscreen`), "selected" on a selected list item, tree item, menu item, row or check box, "read only" on any role (Chromium's restriction or its read-only default: article, document, image, list, list item, progress bar, toolbar, tool tip, …) and a submenu item's expanded or collapsed state, in NVDA's state order ("Home link focused visited linked"). "not selected" is never said for a query; "not checked", "not pressed" and "off" are. Focus and change speech, and VoiceOver, are unchanged
- NVDA+Tab and NVDA+Numpad5 on a table, grid or tree grid say its size ("with 3 rows and 2 columns", "with N rows", "with N columns"; `aria-rowcount` / `aria-colcount` first), which only a query allows (speech's `rowCount` / `columnCount`), after a cell's place and before `aria-current`, and NVDA then forgets the table it spoke last
- NVDA+Tab with nothing focused reads the document as Chromium's focus: "<title> document focused read only"
- `TestNVDAReportFocus`, `TestAnnounceNVDASettings`, `TestNVDAReportMultiSelect`, `TestNVDAReportDetails`, `TestE2EReportCommands`, `TestE2EFieldProperties`, `TestE2EFieldCaretText`, `TestE2EFrames`, `TestE2ENVDAPosition`, `TestE2EReviewEverywhere`, `TestE2ERepeatedPresses`, `TestE2ERichEditor` and `TestE2ENavigatorRepeats` expect the query states
- The README describes NVDA+Tab's and NVDA+Numpad5's query states

## [0.157.0] - 2026-12-06

### Added
- NVDA+Numpad5 (laptop: NVDA+Shift+O) pressed again right after, as NVDA's `navigatorObject_current` does: the second press spells the navigator object's text (`speakSpelling`, in NVDA's own language), the third copies it ("Copied to clipboard: …", the number of characters from 1024 on, to the clipboard NVDA+C reads). The text is the object's name, if not blank, then its selection, or else the line at its caret (Chromium's IAccessibleText: the focused field's caret, a non-empty page selection, else its first line), joined by a space; blank text says nothing. It is spoken in on-demand speech mode too
- NVDA+Shift+NumpadMinus (laptop: NVDA+Shift+Backspace) pressed again right after, as NVDA's `navigatorObject_moveFocus` does (`review.updateCaret`, the line read with OutputReason.CARET): the browse mode cursor moves to the review cursor (in object review, to that place in the document) and NVDA reads the line, the review cursor following it; the focused text field the review cursor reviews in object review has its caret moved there instead. "No caret" when the review cursor has no text, and in screen review (its display model can't set a caret: `NotImplementedError`). Not spoken in on-demand speech mode
- `TestE2ENavigatorRepeats`, `TestObjectLineInBuffer`

### Changed
- The README and the agent's keys guide describe the repeated presses

## [0.156.0] - 2026-12-06

### Added
- NVDA's default `cldr` symbol dictionary ("Unicode Consortium data (including emoji)", `speech.symbolDictionaries`): everything NVDA says names emoji and other characters as NVDA's English `cldr.dic` does, under its `symbols.dic`, at every symbol level ("✅ Saved" is "check mark button Saved", an icon button "🔍" "magnifying glass tilted left", "👍🏽" "thumbs up medium skin tone", "🇩🇪" "flag Germany"; four or more of one, "4 party popper"), in browse mode, focus mode, live regions and typing echo, then Unicode normalization as before. A symbol `symbols.dic` has keeps its own name and level ("✓" is "check"). VoiceOver's feed is unchanged
- `session/cldr/cldr.dic`: NVDA's English `cldr.dic` (its `nvda-cldr` submodule's, CLDR 49), Unicode CLDR data under the Unicode License v3 (`session/cldr/LICENSE`, `session/cldr/README.md`), apart from the code
- `nvdalocale.Files.CLDR`: a locale's `cldr.dic`, merged as NVDA's `SpeechSymbolProcessor` merges it: the locale's `symbols.dic`, its `cldr.dic`, then English's two, a symbol's field from the first that sets it; a locale with only a `cldr.dic` is the one whose symbols are used, as in NVDA
- `TestCLDRSymbols`, `TestCLDRMergeOrder`, `TestE2ECLDRSymbols`

### Changed
- Spelling (moving by character, typed characters) names an emoji by its CLDR name ("party popper"), and a character NVDA's symbols name isn't spelled normalized ("ℹ" is "information", "…" "dot dot dot"), as `getSpellingSpeech` takes `processSpeechSymbol`'s name first
- The README and the package docs no longer say NVDA's CLDR symbols aren't modelled; the agent's prompt (`SCREEN_READER.md`) says NVDA speaks emoji by their Unicode names
- A locale's multi-character symbols (CLDR's are thousands) are tried only where one can start, not each at every character

### Fixed
- A locale's multi-character symbol with a character newer than Go's Unicode tables (U+1FAEF in a CLDR sequence) never matched: it was escaped with `regexp2.Escape`, which writes such a character as a four-digit `\u` escape

## [0.155.0] - 2026-12-06

### Added
- NVDA+Alt+M (`script_interactWithMath`) is NVDA's command in every mode (browse, focus, review) and never reaches the page: with no math around the review cursor's position or at the navigator object, NVDA says "Not math" (from NVDA's catalogue). Math is a `<math>` element (Chromium's `MathMLMath`, `ROLE_SYSTEM_EQUATION` to NVDA) or a `role="math"` element with a `data-mathml` attribute or a single `<math>` child (`ia2Web.Math._get_mathMl`). On math, MathCAT's interaction isn't simulated: nothing happens and the result says so
- `TestE2EMath` and a `/math` test page

### Changed
- The README's statement on math: MathCAT's speech and interaction are still not simulated; NVDA+Alt+M is. VoiceOver is unchanged

## [0.154.0] - 2026-12-06

### Added
- VoiceOver cuts its own speech off within one batch of actions (one `Perform`; speech before it or before a `wait` counts as heard), marked in the feed by the new `preset.Announcement.VoiceOverCutOff` and shown in VoiceOver's feed as "(cut off)" (medium confidence: Apple doesn't publish VoiceOver's interruption rules). A key VoiceOver takes (a `VO+` key, its Quick Nav or menus), Control alone, a typed key (each echo cuts off the one before), the VoiceOver cursor or focus landing on another item (Tab, Tab over two links cuts off the first), and a high-priority announcement cut off what VoiceOver was still saying. As Chromium on macOS posts them, an assertive live region (or alert) and an `ariaNotify` with `priority: "high"` or `interrupt: "all"` / `"pending"` are high priority (`NSAccessibilityPriorityHigh`); a polite one is queued and cuts nothing off. NVDA's `NVDACutOff` and its order are unchanged
- `TestE2EVoiceOverSpeechCutOff`; `TestVoiceOverLiveSpoken`, `TestDescribeAnnouncement` and `TestE2EAriaNotify` cover VoiceOver's cut-off and priority

### Changed
- VoiceOver's live region items keep their region's politeness through the merge with NVDA's (`liveMergeVO`), for VoiceOver's priority; the merge's order is unchanged
- `DescribeAnnouncement` compares the two feeds with their "(cut off)" marks for "NVDA said the same."; the README's cut-off speech section and the agent's prompt (`SCREEN_READER.md`) describe VoiceOver's

## [0.153.0] - 2026-12-06

### Added
- The VoiceOver cursor in a table, as Apple's VoiceOver guide gives it: VO+Shift+ArrowDown on a table, grid or tree grid lands on its first cell (VO+Shift+ArrowUp from a cell goes back to the table); on a cell VO+ArrowDown / VO+ArrowUp move up and down the column and, while VoiceOver is interacting with the table, VO+ArrowRight / VO+ArrowLeft along the row, passing over a column with nothing in any cell (VoiceOver's default table verbosity isn't High); a table walked into with VO+ArrowRight is walked on through, row by row, and out after its last cell, as before; VO+Home / VO+End go to the table's first / last cell, VO+Command+Y / VO+Command+Shift+Y to the same row of the next / previous column. At the table's edge the cursor stays, VoiceOver playing its boundary sound (said in the result)
- VoiceOver's table commands in a cell: VO+R says the row header, VO+R+R reads the row from the cursor to its end; VO+C says the column header, VO+C+C reads the column from the cursor down; VO+Shift+T says "row R of N, column C of M", VO+Shift+T+T the table's size, "N rows, M columns" (`preset.VoiceOverRowHeader`, `VoiceOverColumnHeader`, `VoiceOverCellCoords`, `VoiceOverTableSize`, focus speech's medium-confidence words). Outside a table VO+C is the character as before. The agent's prompt and its screen reader guide list the keys
- `TestE2EVoiceOverCursorTable`, `TestE2EVoiceOverCursorFocusableGrid`, `TestE2EVoiceOverCursorWalksThroughTable`, `TestVoTableGrid`, `TestVoCellContext`

### Changed
- A table cell the VoiceOver cursor reaches is spoken as focus speech speaks it: its content, only the header that changed since the cell VoiceOver spoke before (the cursor's or focus's), then its coordinates, where it repeated both headers every time; the cursor moving focus onto a cell goes on from the cell (or header) the cursor spoke too, even with nothing focused before, and says nothing of the table or the containers around it, which the cursor is already in. NVDA's feed and its cell tracking don't change
- `TestE2EVoiceOverGridCells`, `TestAnnounceVoiceOverTableCell`, `TestAnnounceVoiceOverActiveDescendantCell`, `TestVoiceOverKeys` and `TestVoWordsAndCharacters` cover the cursor's cells and table keys

## [0.152.0] - 2026-12-06

### Added
- VoiceOver's web commands (Apple's vo27972): `VO+Command+N` / `VO+Command+Shift+N` move VoiceOver's cursor to the next / previous auto web spot (the rotor's Web Spots items, headings and landmarks: low confidence), `VO+Command+F` / `VO+Command+Shift+F` to the next / previous frame, as rotor jumps do, "(no more)" when there is none
- Web spots: `VO+Command+Shift+}` sets one on the item in VoiceOver's cursor, `VO+Command+Shift+{` removes it ("Web spot created" / "Web spot removed": Apple doesn't document the words, low confidence), `VO+Command+]` / `VO+Command+[` move between them; kept per tab and URL for the session (`BracketRight` / `BracketLeft` and Shift with `]` / `[` work too)
- `VO+B` reads from the top of the web page to the VoiceOver cursor, which stays; `VO+Command+PageDown` / `VO+Command+PageUp` read the next / previous sentence from the cursor's item (split as `VO+S` splits it), going on to the next item outside its paragraph
- `VO+Shift+I` (and `VO+Shift+|`, Apple's current key) reads the page's statistics from the rotor's lists, "3 headings, 12 links, 2 form controls, 1 table, 4 landmarks" (low confidence on the wording, kept in `voPageStatistics`)
- `TestVoPageStatistics`; `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestE2EVoiceOverRotor`, `TestE2EVoiceOverFindCommands`, `TestE2EVoiceOverTextCommands`, `TestE2EVoiceOverCursor` and `TestE2ELiveRegionTabsAndFrames` cover the new keys

### Changed
- The README and the agent's prompt (`render.go`, `SCREEN_READER.md`) list the web commands; NVDA is unchanged

## [0.151.0] - 2026-12-06

### Added
- VoiceOver's interaction commands (Apple's interaction commands page), on the item under the VoiceOver cursor, VoiceOver's alone (they reach neither NVDA nor the page; NVDA is unchanged):
  - `VO+Shift+Space` clicks the mouse at the item's centre, a real click with pointer events (unlike `VO+Space`'s accessibility press); pressed again right after, a double-click
  - `VO+Return` selects (clicks) an option, list item, menu item or tree item
  - `VO+Backslash` opens or closes a disclosure triangle: a `<summary>` (Chromium's `DisclosureTriangle`) or an element with `aria-expanded`, clicked, its new state heard as usual
  - `VO+Command+Slash` reads the item's custom content: the `aria-describedby` / `aria-description` text Chromium sends as `accessibilityCustomContent`, labelled "description"
  - `VO+Shift+L` says an image's name, or "No description" (low confidence on the wording)
  - `VO+Command+Space` opens the Actions menu with Chromium's actions for the item (Press; Decrement / Increment for a slider or spin button; Show menu for a pop-up button or `<select>`): ArrowUp / ArrowDown move, Return performs, Escape closes, and keys go to it while it is open, as with the rotor. The words (medium–low confidence) are in one table, `voWords`
  - `VO+Shift+Escape` moves the cursor to the top of the page
- `preset.VoiceOverCustomContent`, `preset.VoiceOverCustomContentLabel`
- `TestVoActionsOf`, `TestE2EVoiceOverActionsMenu`, `TestVoiceOverInteractionKeysInPrompt`; `TestParseKeyVoiceOver`, `TestVoiceOverKeys`, `TestE2EVoiceOverActivate`, `TestE2EVoiceOverRotorKeys`, `TestE2EVoiceOverKeysOff`, `TestE2EDetailsCycling` and `TestE2ECollapseOrExpand` cover the new keys

### Changed
- A `VO+` key's "not simulated" result lists the new keys; the README and the agent's prompt (`SCREEN_READER.md`, the keys guide) describe them

## [0.150.0] - 2026-12-06

### Added
- VoiceOver on page load: when the active tab's top document finishes loading (`goTo`, a link, a reload) without the page focusing an element, VoiceOver's cursor moves to the web area, as VoiceOver answers Chromium's load-complete notification, and VoiceOver alone says the page's title, then "HTML content" (Chromium's web area role description; medium confidence on the wording). It speaks only while VoiceOver is on (NVDA in focus mode after its own page load handling)
- `Preset.VoiceOverSpeakSummary` / `session.SetVoiceOverSpeakSummary` ("Speak webpage summary"): after the title, "N headings, M links" from the rotor's lists (low confidence on the wording), and `Preset.VoiceOverAutoSpeak` / `session.SetVoiceOverAutoSpeak` ("Automatically speak the webpage"): the page read from the top as `VO+A` does, the cursor ending on the last item. Apple doesn't state their defaults: both are off (low confidence); the agent's prompt says when one is on
- `TestE2EVoiceOverPageLoad`, `TestVoPageSummary`, `TestVoiceOverPageLoadInPrompt`; `TestE2EPageLoad` and `TestE2EPageLoadFocusedField` check VoiceOver's feed

### Changed
- A page loading in the same tab starts its VoiceOver cursor over (before, only a tab switch did), its rotor menus and Find field closing; NVDA's page load and feed don't change
- The agent's prompt (`SCREEN_READER.md`) and the README describe VoiceOver's page load

## [0.149.0] - 2026-12-06

### Added
- NVDA reports an item that becomes selected (`aria-selected="true"`) inside what the focused element controls (any of its `aria-controls` targets, each a Chromium IA2 controller-for relation, which NVDA loops over), with no `aria-activedescendant`, as focus, alone ("Rome 2 of 2"), cancelling its speech first, as NVDA's `event_selection` does on Chromium's EVENT_OBJECT_SELECTION; focus stays put, and VoiceOver says nothing of it
- In a rich text editor (a contenteditable) in focus mode, NVDA's table navigation: Control+Alt with the arrows, Page Up / Page Down and Home / End move the caret by table cell, and NVDA+Control+Alt with the arrows read a row or column, as in browse mode (NVDA's `Ia2Web.Editor` is a `DocumentWithTableNavigation`), over the editor's text with its speech state
- In a rich text editor, the `singleLineBreak` / `multiLineBreak` paragraph styles move the caret (a line the editor wraps doesn't end a paragraph), and Alt+ArrowDown / ArrowUp move it by sentence, the sentence read with its fields
- `preset.NVDAFocusCancel`, `ContextItem.TableCell`
- `TestE2EFocusEnteredMenuBar`, `TestE2EFocusEnteredTableCell`, `TestE2EFocusEnteredStates`, `TestE2EControlsSelection`, `TestE2ERichEditorTableNavigation`, `TestE2ERichEditorParagraphStyle`, `TestE2ERichEditorSentencesAndLanguage`

### Changed
- NVDA speaks the ancestors focus enters as its `focusEntered` event does (`getObjectSpeech` with OutputReason.FOCUSENTERED, `isPresentableFocusAncestor`, `presentationType`): their states, `aria-current` and `aria-details` too, but not their value, level or keyboard shortcut (a list's but kept); a table cell with its name and place, its row's and column's headers and numbers as they changed ("Ann row 2 Name column 1 Ann link"), unless it is unnamed with tables or cell coordinates off; an unnamed grouping, frame, property page, form or region only with a description or an `aria-roledescription`; never a progress bar or edit field
- Focus entering a menu bar, a menu or a menu item says nothing for it in NVDA (no "menu bar" tabbing into one): NVDA cancels its speech instead, so what it was still saying in the same batch is cut off. VoiceOver is unchanged
- A rich text editor's focus mode speech is in its text's language: moving by character, word and sentence, Backspace, Delete and selecting, the switch reported
- `TestE2ENVDAPosition` expects no "Edit", "menu" in NVDA as focus enters the menu, which cancels its speech instead

## [0.148.0] - 2026-12-06

### Added
- `VO+Shift+ArrowRight` / `VO+Shift+ArrowLeft` move the VoiceOver cursor to the next / previous item at its level without interacting with a group ("Navigate without automatically interacting with a group on a webpage", Apple's interaction commands): what `VO+ArrowRight` / `VO+ArrowLeft` did before. With arrow-key Quick Nav on, Shift+ArrowLeft / Shift+ArrowRight are these keys
- `VO+Shift+Home` / `VO+Shift+End` move the VoiceOver cursor to the first / last item of the web page
- A list group says its count of list items after its role ("list", "2 items"; medium confidence: heard in Safari and Chrome, Apple doesn't print it)
- `TestE2EVoiceOverCursor`, `TestE2EVoiceOverActivate`, `TestE2EVoiceOverArrowQuickNav` and `TestVoTreeItems` cover these, and the unnamed image

### Changed
- `VO+ArrowRight` / `VO+ArrowLeft` move through the web page in DOM order, interacting with groups automatically, as VoiceOver does on web pages by default: coming to a list, table, landmark, form, article, figure or toolbar they say the group, then go on into its first item (`VO+ArrowLeft` its last), and on past the group after its last item. `VO+Shift+ArrowDown` / `VO+Shift+ArrowUp` still interact and stop ("out of list"). NVDA doesn't change
- An image with no name (an `<img>` without alt text) is no VoiceOver cursor item, nor read by `VO+A` ("Navigate Images" is "With Descriptions" by default)
- The agent's prompt, `SCREEN_READER.md` and the README describe this; the README no longer says VO-arrow navigation and interacting with groups aren't simulated

## [0.147.0] - 2026-12-06

### Added
- `FocusedElement.NVDAPosInSet` / `NVDASetSize` and the same on `ActiveDescendant` (not part of the JSON): the position NVDA reads, Chromium's own (`session/orderedset.go`, a port of `AXTree::GetPosInSet` / `GetSetSize`)
- `TestE2ENVDAPosition`, `TestAnnounceNVDAPosition`, and unit tests of the ported ordered set computation (`TestOrderedSet…`, `TestSetDOMFrom`, `TestOrderedSetFromSetAlone`)

### Changed
- NVDA says the position ("3 of 5") Chromium gives it as IAccessible2's `groupPosition`, worked out by Chromium's ordered set rules over its accessibility tree, in place of the DOM count of siblings with the same role: options each wrapped in a `<div>`, or in groups inside a list box, count together; a menu's menu items, check box and radio menu items are one set; a flattened tree is split into sets by `aria-level`; articles in a feed, terms in a description list, a tree grid's focusable rows and summaries have one too; hidden items are skipped but in a collapsed combo box; `aria-posinset` / `aria-setsize` combine with the count rather than replace it, so NVDA never says "6 of 5". NVDA reads it for any role, only when 0 < number <= total (speech's `getPropertiesSpeech`), on focus, for an active descendant, on NVDA+Tab and in object navigation, which said none before
- VoiceOver's position (`posInSet` / `setSize` in the JSON) is unchanged; the README no longer calls its DOM count Chromium's
- The position is worked out from the item's ordered set alone: its ancestors (`Accessibility.getPartialAXTree` with relatives) find the set, then the set's subtree (`Accessibility.queryAXTree`) and its DOM attributes (`DOM.describeNode`) give the items, so a focus change doesn't fetch the whole page's tree and DOM; only a named radio input, whose group is its whole form or tree scope, does

## [0.146.0] - 2026-12-06

### Added
- VoiceOver's hints (VoiceOver Utility > Verbosity > Hints, on by default): after a pause on the item its cursor lands on, VoiceOver speaks the instructions for using it, then its help tag (`preset.VoiceOverHint`). The instructions, in one table (`preset/hints.go`, low to medium confidence: Apple doesn't publish them), are for a link ("To click this link, press Control-Option-Space."), a button, a checkbox, a text field ("To enter text in this field, type.") and a pop-up button. The pause is the batch of actions: the hint is spoken when the batch ends with the element still focused, at a `wait`, or when the announcements are taken, and dropped when VoiceOver says anything else or a key is pressed first in the batch
- `VO+Shift+N` reads the hint of the item in VoiceOver's cursor, `VO+Shift+H` its help tag (`preset.VoiceOverItemHint`, `preset.VoiceOverHelpTag`), beside VoiceOver's other keys; like them they reach neither NVDA nor the page, and any `VO+` key (or a key Quick Nav takes) drops a hint still waiting. They read the item the cursor is on, not the focused element, as the cursor moves onto items focus doesn't follow
- A cursor command, rotor or Quick Nav jump that lands on an item without moving focus notes its hint for VoiceOver's pause, as a focus change does
- `Preset.VoiceOverHintsOff` and `session.SetVoiceOverHints` / `session.VoiceOverHints`: VoiceOver speaks no hints after a pause; `VO+Shift+N` and `VO+Shift+H` still read them. The agent's prompt explains the hints and keys, and says when they are off
- `AXState.DescriptionFrom` (`"aria-describedby"`, `"aria-description"`, `"title"` or `"other"`) and `AXState.Fieldset`, not in the JSON: where the description came from, told from the element's attributes in Blink's order
- `TestE2EVoiceOverHints`, `TestE2EVoiceOverCursorHints`, `TestVoiceOverHelpTagDescriptions`, `TestVoiceOverInstructions`, `TestVoiceOverHintOnlyOnLanding`, `TestDescriptionFrom`, `TestVoiceOverHintKeys`, `TestVoiceOverHintsInPrompt`

### Changed
- VoiceOver speaks a description that isn't from `aria-describedby` or `aria-description` (a `title` the name didn't use, another native source), and any `<fieldset>`'s, as the item's help tag in its hint, last, not with the element, as Chromium gives it as `AXHelp` (`ax_platform_node_cocoa.mm`). `aria-describedby` and `aria-description` are spoken with the element as before. NVDA's feed doesn't change
- VoiceOver tests and the native `<select>` recordings (`select.golden`, `select_linux.golden`) expect the hints; `TestE2EVoiceOverReportCommands` expects the checkbox's hint after its focus, which VO+Z then repeats as VoiceOver's last utterance

## [0.145.0] - 2026-12-06

### Added
- VoiceOver's report commands, as Apple's VoiceOver guide lists them: VO+Z repeats VoiceOver's last utterance; VO+Shift+C copies it (parts joined by ", ") to the clipboard NVDA+C reads, silently; VO+Fn+F3 describes the item in the VoiceOver cursor and VO+Fn+F4 the focused element, as they are now, in full as `preset.Announce` words them, without their containers ("<title>", "HTML content" with nothing there); VO+Fn+F4 twice says where the insertion point is in a text item ("line 2, column 2", an approximation); VO+Fn+F2 reads Chrome's window title on a Mac, the page's title without " - Google Chrome"; VO+Fn+F7 the date and time ("Sunday, December 6, 2026 at 3:45 PM"); VO+Tab lets the next key through, a VO key reaching the page as Control+Alt with it. Fn plus a number key stands in for the function key. VoiceOver's last speech is its own; with no screen reader listening, a VO key reaches the page as Control+Alt with it
- The agent's prompt lists VoiceOver's report commands when the preset allows pressing keys
- `TestE2EVoiceOverReportCommands`, `TestVoiceOverKeys`, `TestRememberVoiceOverSpeech`

### Changed
- An unknown VO key's result says "VoiceOver command not simulated", and lists the report commands with the others

## [0.144.0] - 2026-12-05

### Added
- In an editable field, the simulated VoiceOver echoes the keys as VoiceOver on macOS does with VoiceOver Utility's defaults (Verbosity > Text), its items its alone. The field's text and caret are read before and after each key, as NVDA's are:
  - **Typing** ("Characters and Words"): each typed character ("h", "i"), and the word a space or punctuation finishes ("hi" for the space, not "space"; "there", "period" for a full stop); nothing in a password field
  - **Deleting** ("Change Pitch"): the character (or text) deleted, as plain text
  - **Moving the caret** ("Speak text the cursor passes"): the character an arrow passed, the word a word move passed, the line ArrowUp / ArrowDown and Page Up / Page Down arrive on; in a rich text editor, from its blocks as NVDA lays them out, not its `innerText`
- `TestVoiceOverEcho`, `TestVoiceOverKeyEchoes`, `TestE2EVoiceOverEditingEcho`

### Fixed
- VoiceOver no longer re-reads an editable field's whole value on every change ("a", "ab", "abc" while typing "abc"): Chromium tells VoiceOver only the text inserted or deleted, so `preset.Announce` leaves out the value of a field `preset.NVDAEditable` accepts, as NVDA already did. NVDA's speech is unchanged

### Changed
- `TestE2ELiveRegionSearch` expects VoiceOver's typed character ("z"), not the field's value ("az"); `TestAnnounceSameElement` expects a text field's value change to be silent, and a read-only field's and a slider's to be spoken

## [0.143.0] - 2026-12-05

### Added
- VoiceOver's tables, as Chromium gives them to VoiceOver on macOS (AXTable, AXCell, each cell's row and column index ranges and header cells, the table's counts), with "Speak column and row numbers" on as VoiceOver's default: focus entering a table, grid or tree grid (or landing on one) says its name, role and size, "3 rows, 2 columns"; a focused cell or grid cell (or active descendant) says its content, its column's header text when the column changed, its row's when the row changed, and "row 2 of 3, column 2 of 2". The wording is medium confidence and kept in `preset/table_voiceover.go`
- `ContextItem.TableRows` / `TableColumns`, `FocusedElement.TableRows` / `TableColumns` and `BrowseTableCell.TableRows` / `TableColumns` (the table's `aria-rowcount` / `aria-colcount` when positive, else its grid's; not in the JSON; a browse mode cell leaves them 0)
- `TestAnnounceVoiceOverTableCell`, `TestAnnounceVoiceOverActiveDescendantCell`, `TestE2EVoiceOverGridCells`

### Changed
- VoiceOver says "table" for a grid, not "grid", as Chromium's Mac mapping gives a grid AXTable
- `TestE2EFocusGridCells` and `TestAnnounceNVDAGridCell` expect VoiceOver's new table speech; their NVDA expectations are unchanged

## [0.142.0] - 2026-12-06

### Added
- VoiceOver says a visited link's "visited" and `aria-current` ("current page", "current step", "current location", "current date", "current time", "current" for true) among its states, before the role ("Home, visited, current page, link"), as Chromium gives them to it (`AXVisited`, `AXARIACurrent`); a new `aria-current` on the focused element is spoken too
- `TestAnnounceVisitedCurrentToggle`

### Changed
- VoiceOver calls a button with `aria-pressed` a "toggle button" (Chromium's `IDS_AX_ROLE_TOGGLE_BUTTON` role description), not "button", a popup or not; pressed it still says "selected", half pressed "mixed". NVDA is unchanged

## [0.141.0] - 2026-12-06

### Added
- The VoiceOver cursor (`session/voiceover.go`), one per tab, separate from focus and NVDA's browse cursor: VO-Right / VO-Left, VO-Home / VO-End, VO-Shift-Down / VO-Shift-Up (interact with a group / stop), VO-Space, VO-A (read to the end), VO-L / P / S / W / C (line, paragraph, sentence, word, character; VO-W and VO-C again spell and give phonetics)
- Focus and the VoiceOver cursor follow each other, as VoiceOver's defaults have it: landing on a focusable item focuses it, the focus change announced by both readers as the rotor's are, and focus moving (Tab, a click, the page's script) brings the cursor there
- A VO-keys section in the agent prompt, a note in `agent/SCREEN_READER.md` and a README section
- `TestE2EVoiceOverCursor`, `TestE2EVoiceOverActivate`, `TestE2EVoiceOverTextCommands`, `TestE2EVoiceOverOffInBrowseMode`, and unit tests for the `VO+` modifier, the cursor's items and the word / spelling / phonetic helpers

### Changed
- The rotor (VO+U, VO+Command+arrows), the Item Chooser, the find commands, single-key Quick Nav and the Find field move this VoiceOver cursor, in place of the minimal one they had, and VO+Shift+U reads the link under it; focus follows it onto an item that can take focus
- Arrow-key Quick Nav's Left / Right, Right+Down / Left+Down and Up+Down are the VoiceOver cursor's VO-Left / VO-Right, VO-Shift-Down / VO-Shift-Up and VO-Space, as Apple has them: a list's items say their position ("One", "1 of 2"), stopping interacting says "out of list", and the end of the items is silent
- A same-page link moves the cursor of its tab; a new document starts that tab's cursor over

## [0.140.0] - 2026-12-05

### Added
- VoiceOver's find commands: VO+Command with X, T, J, G, H, M, L, V, P, E, Q, W, D, S, B, I, U, C, K or O finds the next list, table, control, graphic, heading, heading of the same level, link, visited link, plain text, misspelled word, blockquote, blockquote of the same level, different item, item of the same type, bold, italic or underlined text, style, colour or font change (with Shift, the previous one); VO+F opens VoiceOver's Find field, VO+G / VO+Shift+G find again
- VoiceOver's Quick Nav, off by default, its toggles said: arrow-key Quick Nav (VO+Shift+Q, or Left and Right arrows together) moves the VoiceOver cursor with Left / Right, turns the rotor with Left+Up / Right+Up (the rotor VO+U and VO+Command+arrows use) and moves by it with Up / Down, as VO+Command+ArrowDown / ArrowUp do, presses with Up+Down and starts / stops interacting with Right+Down / Left+Down; single-key Quick Nav (VO+Q) takes character keys outside text fields ("b" / "B" button, "1"–"6" / "!"–"^" heading level, H heading, L link, T table and the find letters). NVDA's browse mode keeps every letter and arrow: a key both readers would take is NVDA's
- The agent's prompt explains VoiceOver's find commands and Quick Nav to a preset that may press keys
- `TestE2EVoiceOverFindCommands`, `TestE2EVoiceOverSingleKeyQuickNav`, `TestE2EVoiceOverArrowQuickNav`, `TestArrowChord`

### Changed
- VoiceOver's cursor also moves by the find commands, Quick Nav's Left / Right and its letters, through the page's fields and plain text, without moving focus; the item it lands on is said as `preset.Announce` words it, and finding nothing is VoiceOver's "(no more)", an approximation of its sound
- A same-page link (the URL's fragment changing) moves VoiceOver's cursor to the element the fragment names; only a new document starts the cursor over, closing its Find field and interaction, while its rotor, Quick Nav toggles and searched text stay

## [0.139.0] - 2026-12-05

### Added
- VoiceOver's own keys, written with a `VO+` modifier (never NVDA's `CapsLock+`), VoiceOver's alone: they reach neither NVDA nor the page, and do nothing while VoiceOver is off (NVDA not in focus mode)
- VoiceOver's rotor menus (VO+U): ArrowRight / ArrowLeft change list, saying its name; ArrowUp / ArrowDown move through its items ("Welcome heading level 1"); typing narrows a list to the items containing the letters, and a digit the Headings list to that level; Backspace / Delete shows all items again; Return or Space jumps there (VoiceOver's cursor, and focus when the item takes it); Escape or Fn+Tab closes without moving. Keys go to the rotor, not the page, while it is open. The lists are Headings, Links, Form Controls, Tables, Landmarks and Web Spots, then Visited Links, Images, Articles and Frames where present (medium confidence: Apple doesn't publish the default order)
- VO+Command+ArrowRight / ArrowLeft turn the rotor, saying the list; VO+Command+ArrowDown / ArrowUp jump to the next / previous item of that kind
- VO+Shift+U speaks the address of the link VoiceOver's cursor is on
- VoiceOver's Item Chooser (VO+I): every item in the window, in order, filtered by typing, Return to go there, Escape to close
- A minimal VoiceOver cursor for them: where the rotor took it, or keyboard focus once it moves
- `preset.VoiceOverItem`; the agent prompt explains VoiceOver's keys
- `TestE2EVoiceOverRotor`, `TestE2EVoiceOverRotorFilter`, `TestE2EVoiceOverRotorKeys`, `TestE2EVoiceOverItemChooser`, `TestE2EVoiceOverKeysOff`, `TestVoiceOverItem`

## [0.138.0] - 2026-12-05

### Added
- Num Lock and Scroll Lock are toggle keys too, per session, off to start with, as Caps Lock is: pressing one toggles it and NVDA says its new state, "num lock on" / "scroll lock off" (keyboardHandler's `_reportToggleKey`: the key's label and "on" / "off", in NVDA's language), cutting its speech off as any key does; asleep or in one-key pass-through the key toggles silently. VoiceOver says nothing of them
- Caps Lock on, `type` types letters with their case swapped too, as `press` does
- Num Lock on, the numpad's digit and decimal keys (NVDA's `numLockNumpad0`…`9`, `numpadDecimal`) and its / * - + keys (Num Lock their modifier) are bound to no NVDA command, in either layout, and type on the page instead of NVDA's review and object navigation commands; input help names them as NVDA does ("numLock numpad 8", "8"), and Num Lock bypasses input help (it toggles, and NVDA reports it), as `_get_bypassInputHelp` has it
- `NVDASettings.CapsLockNVDAKey` (the CapsLock bit of NVDA's `NVDAModifierKeys`, off by default as NVDA's default is 6): Caps Lock as one of NVDA's modifier keys, `CapsLock+T` being NVDA+T and Caps Lock alone doing nothing
- `TestE2EToggleKeys`, `TestSplitCapsLock`, `TestNumLockKeys`, `TestCapsLockRune`

### Changed
- `CapsLock+` is no longer NVDA's modifier by default: it is a Caps Lock press, then the key, as Caps Lock is no NVDA key in NVDA's default settings (`NVDA+` and `Insert+` are). `NVDASettings.CapsLockNVDAKey` makes it NVDA's again
- Numpad keys are NVDA's review keys (and never reach the page) only with Num Lock off, as each session starts; input help names them "numpad 8" then, "numLock numpad 8" with Num Lock on
- A `nvdaKey` test writes NVDA+Shift+Z as `Insert+Shift+Z`, not `CapsLock+Shift+Z`

## [0.137.0] - 2026-12-05

### Added
- `NVDASettings.ReportLinkType` (NVDA's `reportLinkType`, on): off, a link into the page doesn't say "same page", in browse mode and the Elements List
- `NVDASettings.ReportMultiSelect` (NVDA's `reportMultiSelect`, off): on, an element Chromium gives the multiselectable state (`aria-multiselectable`, `<select multiple>`) says "multi-select" on focus and in browse mode, never an item, row, cell or check box
- `NVDASettings.ReportDetails` (NVDA's `reportDetails`, on): off, an object NVDA speaks (on focus, NVDA+Tab, the mouse entering it) doesn't say "has details" / "has comment" / "has foot note"; browse mode's text speech still does, as NVDA's doesn't check it
- `NVDASettings.ReportAriaDescription` (NVDA's `reportAriaDescription`, on): an `aria-description` (Chromium's description-from, told from the element's attribute) is read as an annotation, in browse mode by line, character, word and in say all, a layout element's too, and on focus, quick navigation, a focus ancestor and mouse enter with `ReportObjectDescriptions` off
- `NVDASettings.AlertForSpellingErrors` (NVDA's `alertForSpellingErrors`, on): a space or punctuation typed in an editable field after a word whose last character is under a CSS spelling-error highlight plays "(sound: text error)", not with `ReportSpellingErrors` off nor in the off and on-demand speech modes
- `NVDASettings.BeepForLowercaseWithCapsLock` (NVDA's `beepForLowercaseWithCapslock`, on): a lowercase letter typed with Caps Lock on beeps, "(sound: lowercase with caps lock beep)". Caps Lock is modelled: a `CapsLock` press on its own toggles it ("caps lock on" / "caps lock off", not in sleep mode), and while it is on a pressed letter key types the other case
- `NVDASettings.SpeechInterruptForCharacters` and `SpeechInterruptForEnter` (NVDA's, both on): off, a typed character (and Caps Lock, Num Lock, Scroll Lock) or Enter doesn't cut NVDA's speech off; command keys still do, and every key in input help
- `NVDASettings.SymbolLevel`, `SpeakTypedCharacters`, `SpeakTypedWords` and `SpeakCommandKeys` (NVDA's `symbolLevel`, `speakTypedCharacters`, `speakTypedWords`, `speakCommandKeys`): a preset can start with them changed; NVDA+P, NVDA+2, NVDA+3 and NVDA+4 cycle them from there, and `session.NVDASettings` reads them as they are now
- `preset.NVDASymbolLevel`, `preset.NVDATypingEcho`, `preset.NVDASymbolLevelOf`, `preset.NVDATypedCharactersOf`, `preset.NVDATypedWordsOf`; `AXState.DescriptionFromAria` and `ContextItem.DescriptionFromAria` (not in the JSON)
- The agent's prompt lists these settings when a preset changes them
- `TestNVDADefaultsConfigSpec`, `TestValidateNVDASymbolLevelAndEcho`, `TestNVDAReportLinkType`, `TestNVDAReportMultiSelect`, `TestNVDAReportDetails`, `TestNVDAReportAriaDescription`, `TestCancelsSpeechSettings`, `TestCapsLockTyping`, `TestNVDAKeyboardAndAnnotationSettingsInPrompt`, `TestE2EReportLinkType`, `TestE2EReportMultiSelect`, `TestE2EReportDetails`, `TestE2EReportAriaDescription`, `TestE2ESpeechInterruptSettings`, `TestE2ETypingEchoAndSymbolLevelSettings`, `TestE2ECapsLockBeep`, `TestE2EAlertForSpellingErrors`

### Changed
- `preset.NVDAElementsListLabel` takes NVDA's settings, after the locale
- `BrowseField.DescriptionFromAria` is now `AXState.DescriptionFromAria`, which `BrowseField` embeds, so browse mode and focus speech share one flag: `f.DescriptionFromAria` reads as before, a composite literal sets it with `AXState: preset.AXState{DescriptionFromAria: true}`
- `preset.NVDABrowseDescription` reads an `aria-description` as an annotation only with `ReportAriaDescription`; with it off, the description follows `ReportObjectDescriptions` like any other

## [0.136.0] - 2026-12-05

### Added
- In focus mode, NVDA says where a focused table cell, grid cell, row header or column header (or the active descendant) is, as its getPropertiesSpeech does on focus: the row's header text and "row 2" ("through 4"), the column's header text and "column 3" ("through 5"), "through row 4 column 5", after the description and keyboard shortcut. The row part comes only when the row changed and the column part only when the column did, since the last cell spoken in the same table; browse mode's cells share that state (NVDA's single `_speechState`). `ReportTableHeaders`, `ReportTableCellCoords` and `ReportTables` apply as `_objectSpeech_calculateAllowedProps` has them, and a cell's role stays unspoken when it has a row or column number
- `FocusedElement.TableCell` / `ActiveDescendant.TableCell`: where the cell is, from the grid Chromium's table info makes (browse mode's), `aria-rowindex` / `aria-colindex` giving the numbers; `FocusedElement.TrackTableCell` / `LastTableCell` and `preset.NVDATableCellAfter` for the state
- NVDA speaks the focused element's (or active descendant's) new description (`event_descriptionChange`), and the states a focus ancestor gains, negative ones included (`event_stateChange`, e.g. a column header's "sorted ascending" as the button in it is pressed); `ContextItem.State` carries an ancestor's states
- The page queues, for NVDA alone, a change to the text of the `aria-describedby` targets, an `aria-sort`, and the watched attributes on the focus's ancestors; VoiceOver goes on from the element as it last heard of it (`preset.AnnounceAllSince`)
- `TestE2EFocusGridCells`

### Changed
- NVDA no longer speaks a focused element's (or active descendant's) name change when the name comes from its contents: Chromium fires no name change for it, so a button going from "Play" to "Pause" is silent; an `aria-label` change is still spoken
- README: the note that NVDA doesn't say table coordinates or list item counts is gone (its focus speech has no list item counts)
- A focused cell's grid is kept per table until the table's rows, cells or header names change, so moving through a large table, a roving tabindex or selection moving with focus, doesn't read the whole table on every focus
- NVDA says an unnamed (layout) ancestor's states in full, without the negative ones, on its first state change since focus moved, as its empty speech cache does; later changes say the states it gained, the negative ones included

## [0.135.0] - 2026-12-05

### Added
- `BrowseField.DescriptionFromAria`, set when the description came from `aria-description` (the element's non-empty `aria-description` is its description, as NVDA tells by Chromium's IA2 `description-from` attribute), and `preset.NVDABrowseDescription`
- Entering an element NVDA doesn't announce (a plain `<span aria-description=…>`) says its `aria-description` in browse mode ("Visit", "capital of France", "Paris"), as speech's `_reportDescriptionAsAnnotation` has it
- `TestE2EBrowseDescription`, `TestNVDABrowseDescription`

### Fixed
- Browse mode speaks a description only where NVDA's `getControlFieldSpeech` does: an `aria-describedby` or `title` description on quick navigation and focus only, with `ReportObjectDescriptions` (an `<input aria-describedby>` by line or in say all is "Name edit", by F "Name edit Enter your full name"); an `aria-description` by line, in say all and by character or word too, whatever `ReportObjectDescriptions` says. A description that is the element's text isn't repeated (one equal to its name is). VoiceOver is unchanged

## [0.134.1] - 2026-12-05

### Changed
- Requires aclio-go v0.14.1

## [0.134.0] - 2026-12-05

### Added
- With `ReportParagraphIndentation`, a plain text field's first line indent (CSS `text-indent`, an IA2 object attribute of the field) is said by the first move by character, word, line, paragraph or sentence after focusing it ("first line indent 0.50 inches"), then not again while it stays, as NVDA's format field cache for the field has it
- `TestE2EFieldParagraphIndentReading`

### Changed
- `gofmt` alignment of two comments in `fieldparagraph.go` and `sentencenav.go`

## [0.133.1] - 2026-12-05

### Fixed
- A document's own language, for text no `lang` covers, takes its HTTP `Content-Language` header (its first language) after a content-language meta and before the browser's language, as Blink's root language does; the headers are recorded from every document response since `Open`
- An iframe's document has its own language (its `<html lang>`, meta, header, else the browser's), not the page's: its text no longer takes the page's `<html lang>`
- An empty `lang=""` no longer counts as a language: the parent's is inherited, as Blink takes only a non-empty one
- `TestE2EDocumentLanguage`

## [0.133.0] - 2026-12-05

### Added
- `NVDASettings.ReportNotSupportedLanguage` (NVDA's `reportNotSupportedLanguage`, speech by default): `beep` reports a language the synthesizer has no voice for by its name and a beep ("German", "(sound: language not supported beep)"), `off` not at all (its name only with `ReportLanguage`)
- `TestE2EReportNotSupportedLanguage`

## [0.132.0] - 2026-12-05

### Added
- The spelling commands spell in the text's language, as NVDA's `spellTextInfo` does: NVDA+ArrowUp pressed twice (in browse mode and in a text field) and the review cursor's line, word and character description pressed again use each run's symbols and character descriptions, with no language switch reported
- `TestE2ESpellLineLanguage`

### Changed
- `TestE2ENVDALocale` spells with `AutoLanguageSwitching` off: its page has no `lang`, so its text is the browser's en-US, which NVDA would spell with English's descriptions

## [0.131.0] - 2026-12-05

### Added
- A focused text field's text is read in its language (its nearest `lang`, else the document's, as Chromium's text attributes give NVDA): moving by character, word, line, paragraph or sentence, NVDA+ArrowUp, Backspace / Delete and say all in the field use its symbols and character descriptions, the switch to it reported ("German (not supported)"); typed characters stay in NVDA's own language
- `TestE2EFieldLanguage`

## [0.130.0] - 2026-12-05

### Changed
- A textarea's lines are the lines drawn, as Chromium's IA2 line boundary gives them: a long line it wraps reads a drawn line at a time by line (Up and Down arrow), with NVDA+ArrowUp, for `ReportLineIndentation`, for say all by line and for the paragraph styles' lines; a paragraph is still the text between line breaks. The wraps are found by laying the text out again with the textarea's font and width, up to 10000 characters

### Added
- `TestFieldLinesWrapped`, `TestE2EWrappedTextareaLines`

## [0.129.0] - 2026-12-05

### Added
- `NVDASettings.ParagraphStyle` in a focused text field: with `singleLineBreak` or `multiLineBreak`, Control+ArrowDown / ArrowUp move the caret by NVDA's own paragraphs (paragraphHelper's `moveToSingleLineBreakParagraph` / `moveToMultiLineBreakParagraph`), the key not reaching the page, and speak the paragraph, or "No next paragraph" / "No previous paragraph"; with skim reading, say all goes on from there
- `TestFieldParagraphMoves`, `TestE2EFieldParagraphStyles`

### Fixed
- Control+ArrowDown / ArrowUp in a text field reported the line's indentation: NVDA reads the paragraph there, without it (indentation is reported only by line)

## [0.128.0] - 2026-12-05

### Added
- Moving by sentence in a text field (Alt+ArrowDown / ArrowUp, NVDA's `caret_nextSentence` / `caret_previousSentence`): the caret moves to the next sentence's start, or the start of the one before it, as NVDA moves it when Chrome doesn't, and the sentence is read; past either end the sentence is read again. With `AllowSkimReadingInSayAll`, a move by sentence during say all in the field goes on reading from there
- `TestSentenceMove`, `TestE2EFieldSentenceNavigation`

## [0.127.1] - 2026-12-05

### Changed
- Requires aclio-go v0.14.0

## [0.127.0] - 2026-12-05

### Added
- Moving by character in browse mode and with the review cursor spells in the text's language (`getSpellingSpeech`'s locale): its symbols and delayed character descriptions, dialects as NVDA has them (`AutoDialectSwitching`), the switch to it reported ("German (not supported)") as reading reports it
- `TestE2ESpellingLanguage`

## [0.126.3] - 2026-12-05

### Added
- `TestE2EReportLanguageWithoutSwitching`: with `ReportLanguage` on and `AutoLanguageSwitching` off, languages are named by their whole code ("German (Germany)", then "German"), never "(not supported)", and the text keeps its language's symbols
- README: reportLanguage without autoLanguageSwitching

## [0.126.2] - 2026-12-05

### Fixed
- A page with no `lang` attribute had no language: Chromium gives its text the root's (`AXObject::Language`), a `<meta http-equiv="content-language">`'s first, else the browser's accept language ("en-US"), so with `ReportLanguage` "English" is said, and German after the page's English is reported again
- `TestE2ERootLanguage`

## [0.126.1] - 2026-12-05

### Added
- `TestE2EPasswordMask`: a password field's text reads a bullet per UTF-16 code unit (an emoji is two), whatever `-webkit-text-security` the page sets, as Chromium exposes it
- README: how a password field's text is read while moving through it

## [0.126.0] - 2026-12-05

### Added
- `NVDASettings.SayAllReadingUnit` (NVDA's `sayAllReadingUnit`, a sentence by default): `paragraph` or `line` has say all read, and move the cursor, a paragraph or a line at a time, in browse mode, with the review cursor and in a focused field; the result names the unit ("NVDA read 2 paragraphs with say all")
- `TestE2ESayAllReadingUnit`

## [0.125.0] - 2026-12-05

### Added
- Skim reading in a focused field: with `AllowSkimReadingInSayAll`, a move by line, paragraph or page (Up and Down arrow, Page Up and Down, Control with Up, Down, Home or End) during say all in the field moves the caret without reading its line, and say all goes on from the caret, as NVDA's caret scripts with `resumeSayAllMode` do
- `TestE2EFieldSkimReading`

### Fixed
- Skim reading in browse mode read where the key moved before say all went on from there: NVDA's scripts don't report it when say all resumes (`willSayAllResume`); a key that finds nothing still says so

## [0.124.0] - 2026-12-05

### Added
- `NVDASettings.ReportParagraphIndentation` (NVDA's `reportParagraphIndentation`, off): a rich text editor's paragraphs say their first line indent (CSS `text-indent`) as it changes, "first line indent 1.00 inch", "no first line indent"; NVDA+F in focus mode reports it too, as NVDA's focused text has it (never in browse mode)

## [0.123.1] - 2026-12-05

### Fixed
- A live region speaking during a say all not yet heard was put after all of it: NVDA speaks an assertive one (Spri.NEXT) after the reading chunk being said, a polite one after the ten chunks say all queues ahead, and goes on reading after each

## [0.123.0] - 2026-12-05

### Added
- `NVDASettings.AutoDialectSwitching` (NVDA's `autoDialectSwitching`, off): languages compare by their whole code, so dialects are reported apart ("German (Switzerland) (not supported)", "English (United Kingdom)" with `ReportLanguage`), a dialect taking its language's symbols when it has none

### Changed
- Language names with a region are Windows' ("German (Switzerland)"), not CLDR's ("Swiss High German")

## [0.122.1] - 2026-12-05

### Changed
- Verified and documented that NVDA reports no paragraph indentation in browse mode in Chromium (its virtual buffer takes only `text-align` from the object attributes, not `text-indent`), even with NVDA+F; a test pins it

## [0.122.0] - 2026-12-04

### Changed
- The review cursor's say all (NumpadPlus / NVDA+Shift+A) reads by sentence from the review position, as NVDA's `_ReviewTextReader` does with the default `sayAllReadingUnit`, instead of whole lines from the review cursor's line

## [0.121.2] - 2026-12-04

### Fixed
- A text field's caret was placed in its text by UTF-16 code units, so a character outside the Basic Multilingual Plane (an emoji) before it shifted what was read at the caret (moving by character read the next one, say all started late): offsets are characters now, and say all puts the caret back in code units

## [0.121.1] - 2026-12-04

### Fixed
- Say all in a focused field cut off by a key in the same batch, before any of it was heard, left the caret at the last chunk: it stays where say all started, as NVDA moves it only as each chunk's speech starts

## [0.121.0] - 2026-12-04

### Added
- Say all in focus mode in a rich text editor (a contenteditable) reads it from its caret to its end by sentence, with its fields, as NVDA does; it was not simulated

## [0.120.0] - 2026-12-04

### Changed
- Say all in browse mode reads by sentence, NVDA's default `sayAllReadingUnit`, from the cursor on and within each paragraph, instead of by line; the cursor moves to each sentence as it is read

## [0.119.0] - 2026-12-04

### Added
- Say all (NVDA+Down arrow) in focus mode reads the focused text field from its caret to its end, a sentence at a time and none past a line, as NVDA's say all at the caret does, leaving the caret at the last chunk; it was not simulated

## [0.118.2] - 2026-12-04

### Changed
- Verified and documented that NVDA reads a live region in another language as a message, in its own language and symbols with no language reported; a test pins it

## [0.118.1] - 2026-12-04

### Changed
- Verified and documented that `aria-invalid="spelling"` / `"grammar"` on text is no text marker for NVDA in Chromium (only document markers and highlights are), while a field so marked is an invalid entry; a test pins it

## [0.118.0] - 2026-12-04

### Added
- A rich text editor's (contenteditable) line read by line says its indentation first with `ReportLineIndentation`, compared with the last read in that editor; no-break spaces starting a line are indentation

## [0.117.0] - 2026-12-04

### Added
- NVDA+Up arrow says the line's indentation first with `ReportLineIndentation`, in a text field and in browse mode, when it differs from the last line read, as moving by line does

## [0.116.0] - 2026-12-04

### Fixed
- NVDA+Up arrow in a rich text editor (a contenteditable) read its line as plain text: it reads it with its fields, as moving by line does

## [0.115.0] - 2026-12-04

### Fixed
- NVDA+Tab on a rich text editor read no line: it reads the line at its caret with its fields, as focus does
- NVDA+Tab on an edit field read its text at the caret as focus had found it: it reads the field as it is now

## [0.114.0] - 2026-12-04

### Added
- "busy" in NVDA's focus speech for an element with `aria-busy="true"`, Chromium's busy state, in NVDA's state order
- `preset.AXState.Busy`
- `TestE2EBusyState`

## [0.113.0] - 2026-12-04

### Added
- `NVDASettings.AllowSkimReadingInSayAll` (NVDA's `allowSkimReadingInSayAll`, off by default): a browse mode move during say all (by line, page, paragraph or sentence, quick navigation, the container keys, NVDA+F3) is made, then say all goes on from there
- `TestE2ESkimReading`

## [0.112.0] - 2026-12-04

### Added
- Unicode normalization, on by default as in NVDA 2026.3 (`NVDASettings.UnicodeNormalization`): NVDA's speech is normalised after its symbols (NFKC and NVDA's decorative letters), so "𝐁𝐨𝐥𝐝" is read "Bold"; moving onto such a character spells what it normalises to, then "normalized" (`ReportNormalizedForCharacterNavigation`)
- `TestE2EUnicodeNormalization`

## [0.111.0] - 2026-12-04

### Added
- `NVDASettings.FollowMouse` (NVDA's `followMouse`, off by default): as the pointer moves, the navigator object goes to the object under it and the review cursor to the character under it
- `TestE2EFollowMouse`

## [0.110.0] - 2026-12-04

### Added
- Line indentation in browse mode, for text whose white space the page keeps (a `<pre>`): with `ReportLineIndentation` on, moving by line says a changed indentation first; say all doesn't
- `TestE2EBrowseIndentation`

### Fixed
- A text's own line feeds (a `<pre>`'s code) break lines in the virtual buffer, as in NVDA's: a code block read as one line before
- The reading cursor found its line again in a rebuilt buffer by its text's first line only: on a text over several lines (wrapped, or a `<pre>`'s), ArrowDown stuck after the second

## [0.109.0] - 2026-12-04

### Added
- A link's or button's text in another language is read in it (its symbols, "German (not supported)" before it), its role and states in NVDA's own, by line and by quick navigation

## [0.108.0] - 2026-12-04

### Added
- Focus on a rich text editor (a contenteditable) reads the line at its caret with its fields, as NVDA's getObjectSpeech does ("heading level 2 Notes"); with no caret in it yet, its first line
- `preset.FieldCaret.Rich`

### Fixed
- Focus on an empty edit field says "blank" after its properties and placeholder, as NVDA's getTextInfoSpeech reports the empty line

## [0.107.0] - 2026-12-04

### Added
- Tab and Shift+Tab in browse mode, as NVDA's `_tabOverride`: with NVDA's cursor moved away from the focus by a reading key, focus goes to the next or previous focusable element from the cursor
- `TestE2ETabOverride`

## [0.106.1] - 2026-12-04

### Changed
- Struct fields reordered for memory layout (pointers and strings first, booleans last): `Options`, `preset.AXState`, `preset.NVDASettings`, `preset.TextFormat` and session internals. JSON follows field order, so a focused element's states now come after its other properties
- `TestAXState` expects that order

## [0.106.0] - 2026-12-04

### Added
- Enter in a text field, as NVDA's `caret_newLine`: once the caret moved, the new line's text before the caret (what the page put there, an editor's continued numbering), blank left unsaid
- `TestE2ENewLine`

## [0.105.0] - 2026-12-04

### Added
- The page's `ariaNotify` (document or element): both readers speak the announcement, as NVDA speaks Chrome's UI Automation notification; `interrupt: "all"` cuts off what NVDA was still saying
- `TestE2EAriaNotify`

## [0.104.0] - 2026-12-04

### Added
- `NVDASettings.MouseTextUnit` (NVDA's `mouseTextUnit`: paragraph by default, line, word or character): how much of the text under the pointer mouse tracking speaks
- `TestE2EMouseTextUnit`

## [0.103.0] - 2026-12-04

### Added
- `NVDASettings.ReportLineIndentation` (NVDA's `reportLineIndentation`: off, speech, tones or both; off by default) and `IgnoreBlankLinesForRLI`: moving by line in a text field says a changed indentation first ("4 space", "tab", "no indent", or "(sound: indent tone 247 Hz)")
- `TestE2ELineIndentation`

## [0.102.0] - 2026-12-04

### Added
- `NVDASettings.AutoPassThroughOnCaretMove` (NVDA's `autoPassThroughOnCaretMove`, off by default): a browse mode caret move onto a field focuses it and switches to focus mode, and an arrow that can't move the field's caret goes on in browse mode from the field's edge
- `TestE2EAutoPassThroughOnCaretMove`

## [0.101.0] - 2026-12-04

### Added
- `preset.FieldCaret` and `FocusedElement.Caret`: an editable field's text at its caret
- `TestE2EFieldCaretText`

### Changed
- NVDA's focus speech for an editable field reads its text last, as NVDA's getObjectSpeech does for an object with navigable text, not its value after the role: "selected …" for selected text (all of it after Tab), else the line at the caret, so a multi-line field reads one line

## [0.100.0] - 2026-12-04

### Added
- `TestE2ERichEditorSelectDelete`

### Fixed
- In a rich text editor (a contenteditable), selecting, Backspace and Delete read the editor's text from the virtual buffer's lines: the page source's white space had shifted the selection ("ne two selected" for "One two")

## [0.99.0] - 2026-12-04

### Added
- Text in another language (a `lang` attribute), as NVDA's `autoLanguageSwitching` reads it: browse mode and rich text editor reading process it with that language's symbols, and say "German (not supported)" first as reading switches to a language the synthesizer (OneCore's English voices) has no voice for
- `Preset.NVDATextLocales` and `session.SetNVDATextLocales`: the locales for text in other languages
- `NVDASettings.AutoLanguageSwitching` (on by default) and `ReportLanguage` (off)
- `preset.Announcement.Lang`
- `TestE2ELanguageSwitching`

### Changed
- `golang.org/x/text` is a direct dependency (language names)

## [0.98.0] - 2026-12-03

### Added
- NVDA's synth settings ring: NVDA+Control+ArrowLeft / ArrowRight move through OneCore's Voice, Rate, Rate boost, Pitch and Volume (starting on Rate), NVDA+Control+ArrowUp / ArrowDown and Page Up / Page Down change the setting, each saying "<setting> <value>" ("Rate 55")
- `TestE2ESynthSettingsRing`

## [0.97.0] - 2026-12-03

### Added
- `NVDASettings.DelayedCharacterDescriptions` (NVDA's `delayedCharacterDescriptions`, off by default): moving by character in browse mode, a field or review, a character with a description is followed by it ("b", "Bravo")
- `TestE2EDelayedDescriptions`

## [0.96.0] - 2026-12-03

### Added
- `NVDASettings.SayCapForCapitals` and `BeepForCapitals` (NVDA's synthesizer settings, off by default): a capital letter spelled (moving by character, typing echo, review and spelling commands) gets "cap" around it and "(sound: capital beep)" before it
- `TestE2ECapitals`

## [0.95.0] - 2026-12-03

### Added
- Browse mode's passThrough keys (Control+Enter, Shift+Enter, Control+Shift+Enter, Alt+Enter, the Applications key, Shift+F10) focus the focusable element at NVDA's cursor, silently, before reaching the page
- `TestE2EPassThroughKeys`

### Fixed
- Shift+Enter in browse mode activated the element at the cursor: NVDA passes it to the page

## [0.94.0] - 2026-12-03

### Added
- Rich text editors (a contenteditable) in focus mode read through their fields, as NVDA reads Chromium's: moving by line reads the virtual buffer's line with the lists, links and headings it enters and leaves, moving by character or word says the fields entered and left, with the editor's own speech state
- `TestE2ERichEditor`

### Fixed
- Content inside a contenteditable was each an editable field of its own on its own line, and "clickable": it is the editor's content now, only the contenteditable element has Chromium's click action
- In a contenteditable, Home / End and the arrows spoke characters from the wrong offset (its innerText, with blank lines for paragraph margins)

## [0.93.0] - 2026-12-03

### Added
- Font formatting while reading in browse mode, as NVDA's `getFormatFieldSpeech` reports it with its settings on: `NVDASettings.ReportFontName`, `ReportFontSize`, `ReportFontAttributes`, `ReportSuperscriptsAndSubscripts`, `ReportColor` and `ReportAlignment` (all off by default) say what changed as reading enters text formatted otherwise ("bold", "no bold", "subscript", "baseline", "align center", "bright red")
- `preset.NVDAFormatChange`
- `TestE2EReadingFormat`, `TestNVDAFormatChange`

### Changed
- Text markers share NVDA's format field cache with the font formatting

## [0.92.0] - 2026-12-03

### Added
- Text markers while reading in browse mode, as NVDA's `getFormatFieldSpeech` reads Chromium's: "spelling error" / "grammar error" entering text under the page's spelling-error / grammar-error highlights, "out of spelling error" leaving one by character or word, "marked" / "not marked" for other highlights, compared with where speech last ended; moving by paragraph leaves spelling and grammar errors out
- `NVDASettings.ReportSpellingErrors` (NVDA's `reportSpellingErrors2` speech, on by default)
- `TestE2ETextMarks`

## [0.91.0] - 2026-12-03

### Added
- Alt+ArrowDown / Alt+ArrowUp in browse mode on a control that takes them itself (a combo box, or anything collapsed, expanded, with auto complete or a popup), as NVDA's `collapseOrExpandControl`: NVDA focuses it silently and hands it the key; a collapsed one switches to focus mode, and focus landing on it again switches back to browse mode
- `preset.NVDAExpandableControl`
- `TestE2ECollapseOrExpand`

## [0.90.0] - 2026-12-03

### Added
- `TestE2ESuggestions`: a field's suggestions opening and closing are spoken as the combo box's "expanded" / "collapsed" after the character, with no suggestion sounds (NVDA plays them only for UI Automation's controllerFor event, never over IA2)

### Fixed
- Backspace and Control+Backspace speak what they deleted before the page's events from meanwhile (a combo box collapsing, a live region), as NVDA's backspace script speaks it before its queued events run

## [0.89.0] - 2026-12-03

### Fixed
- F2 in the Elements List's tree does nothing, silently, as NVDA vetoes renaming a web page's element (only Excel's can be renamed), and keeps the search typed so far

## [0.88.0] - 2026-12-03

### Added
- NVDA's global commands in a browseable message window: those that don't look at the page (NVDA+X, NVDA+Control+X, NVDA+C, NVDA+End, NVDA+F12, NVDA+S, the setting keys) as anywhere, and the report commands at the window's own cursor (NVDA+Up arrow, NVDA+Down arrow, NVDA+Shift+Up arrow, NVDA+Tab, NVDA+T)
- `TestE2EBrowseableGlobals`

### Fixed
- In on-demand speech mode a browseable message window opens silently, as its speech isn't a command's report

## [0.87.0] - 2026-12-03

### Added
- NVDA+Numpad Slash (laptop NVDA+Shift+M) moves the mouse pointer to the review position's start, which mouse tracking hears, and NVDA+Numpad Star (laptop NVDA+Shift+N) says "Move navigator object to mouse" and makes the object under the pointer the navigator object, speaking it, as NVDA's `moveMouseToNavigatorObject` / `moveNavigatorObjectToMouse`
- `preset.NVDASettings.ReportObjectRoleOnMouseEnter` (off by default): an object the pointer enters says its role and states first ("heading", "Search"), and `preset.NVDAMouseObject`
- The agent prompt lists the keys and says when a preset turns the setting on
- `TestE2EMouseNavigator`

## [0.86.0] - 2026-12-03

### Added
- `preset.NVDASettings.ParagraphStyle` (NVDA's `paragraphStyle`: `application`, the default, `singleLineBreak` or `multiLineBreak`): with `multiLineBreak`, Control+ArrowDown / ArrowUp move between runs of lines separated by a blank line, read as plain text, or say "No next paragraph" / "No previous paragraph", as NVDA's `moveToMultiLineBreakParagraph` does
- The agent prompt says when a preset uses `multiLineBreak`
- A `/paras` test page, `TestE2EParagraphMultiLineBreak`

## [0.85.0] - 2026-12-03

### Added
- `preset.NVDATreeLevelAfter` and `FocusedElement.TrackTreeLevel` / `LastTreeLevel` (and the same on `ActiveDescendant`): NVDA's `oldTreeLevel`, the last tree or list item level it said first
- `TestAnnounceNVDATrackedTreeLevel`

### Changed
- A tree or list item's level is said first when it differs from the last level NVDA said first, kept across all its focus speech and its Elements List, as NVDA's `oldTreeLevel` is, not when it differs from the element just before: after a button between two level 1 items, the second ends with "level 1"

## [0.84.0] - 2026-12-03

### Added
- A `/lists` test page and `TestE2ESelectedItemOnly`

### Changed
- In browse mode an interactive list box (`<select size>`, `role=listbox`) or a tree shows only its selected item (the first one; with none, its first item), as NVDA's buffer renders it (`renderSelectedItemOnly`), instead of every item or none
- A read-only list box (`aria-readonly="true"`, read from the page as the tree CDP gives leaves it out) is a list container, "list with 2 items", its options on their own lines

## [0.83.0] - 2026-12-03

### Added
- Applications and dialogs outside the page's browse mode document, as NVDA's Chrome buffer has them: a dialog is a browse mode document of its own (focus entering it says "Settings dialog", browse mode then reads only inside it, with its own cursor, the page's kept); focus in an application has no browse mode document, so keys reach the page in focus mode with no mode sound, until NVDA+Space makes the application a document of its own; leaving it, NVDA is back in its mode silently
- `TestE2EEmbeddedApps`

### Changed
- In the page's browse mode, a `role=application`, `role=dialog` / `alertdialog` and an embedded object are a marker, their name their text ("application", "Editor"; by O, "Settings", "dialog"), their contents no longer read inline
- NVDA+Control+Space from an application leaves NVDA in the page's mode (browse mode, usually)

## [0.82.0] - 2026-12-02

### Added
- NVDA's mouse tracking (`preset.NVDASettings.MouseTracking`, on by default): the hover action makes NVDA speak the text under the pointer, as its IAccessible2 mouse chunk is (the paragraph at the point in the object there, cut at the objects inside it: "Read the", "terms", "first."), only when that chunk changes, cutting off what it was saying
- NVDA+M toggles mouse tracking ("Mouse tracking off" / "on")
- Numpad Slash / Numpad Star click the left / right mouse button where the pointer is ("Left click" / "Right click"); with Shift they hold the button down or let it go ("Left mouse button lock" / "unlock", "Right mouse button locked" / "unlocked")
- The agent prompt explains them, and says when a preset turns mouse tracking off
- `TestE2EMouseTracking`

## [0.81.0] - 2026-12-02

### Added
- NVDA+Control+Space (NVDA's `moveToParentTreeInterceptor`): with focus in or on an application, dialog or embedded object, focus moves to the page's document, spoken as focus coming back ("<title> document" and the cursor's line in browse mode); anywhere else nothing happens
- An `/app` test page, `TestE2EExitEmbedded` and `TestInEmbeddedApp`

### Fixed
- NVDA+Control+Space no longer toggles browse and focus mode as NVDA+Space does

## [0.80.0] - 2026-12-02

### Added
- NVDA+Alt+Home / NVDA+Alt+End move the review cursor to the first / last character of the selection and say it, or "No selection", as NVDA's `review_startOfSelection` / `review_endOfSelection`: browse mode's selection in browse mode (document review), the focused field's in focus mode (the field reviewed, as NVDA makes it the navigator object)
- The agent prompt lists them
- `TestE2EReviewToSelection`

## [0.79.0] - 2026-12-02

### Added
- NVDA's global information commands: NVDA+End ("No status line found", as Chrome has no status bar object), NVDA+F12 (the time; pressed twice, the date), Shift+Numpad2 (the focused element's shortcut key, or "No shortcut key"), NVDA+Numpad Delete and NVDA+Shift+Numpad Delete (where the text at the caret or review cursor is on screen, "Positioned at x, y", or an object's edges as parts of the screen), with their laptop keys, spoken on demand too
- NVDA+B says in its result why it isn't simulated (it reads Chrome's own window controls)
- `TestE2EGlobalInfoCommands` and `TestLocationMessages`

## [0.78.0] - 2026-12-02

### Added
- A row or column header's `aria-sort` as NVDA's states: "sorted ascending", "sorted descending", or "sorted" for any other value but "none", in browse mode (after the cell's coordinates, before its text) and on focus, as Chromium's `sort` attribute gives it (headers only)
- `preset.AXState.Sort` (the focused element's `sort`); `aria-sort` no longer appears in its `aria` map
- A `/sorted` test page, `TestE2ESortedHeaders`, `TestAriaSort` and `TestAnnounceNVDASort`

## [0.77.0] - 2026-12-02

### Added
- NVDA's browseable messages as a dialog of its own (`ui.browseableMessage`): as it opens NVDA says it ("<title>", "dialog") and, as on a page load, the document's name, then reads the message line by line; keys go to it (the arrows and Control+Home / End read its lines, Tab reaches its Copy and Close buttons, Alt+C copies the message, "Copied to clipboard", Escape closes it, back in the page)
- NVDA+K pressed twice shows the link's destination in one ("Destination of: …", "Graphic" for a link with no text)
- `preset.NVDAFormattingItems`, NVDA+F's attributes one by one
- `TestE2EBrowseableMessages`

### Changed
- NVDA+X pressed twice ("Last spoken information"), NVDA+F and NVDA+Shift+F pressed twice ("Formatting", an attribute per line) and NVDA+Shift+Up arrow pressed four times ("NVDA Message") open that window and read it, instead of saying nothing

## [0.76.0] - 2026-12-02

### Added
- `TestE2ESayAllCutOff`

### Changed
- A say all (NVDA+ArrowDown, or on page load) that a key in the same batch cuts off leaves NVDA's cursor where say all started, not on the last line, as NVDA moves its cursor to each line only as it starts saying it; after a `wait`, or in a later batch, say all was heard to the end and the cursor is on the last line

## [0.75.0] - 2026-12-02

### Added
- `preset.NVDASettings.UseScreenLayout` (NVDA's `useScreenLayout`, on by default): off, browse mode starts a new line at each link, button, field and other inline element, as NVDA's line search stops before any element with content of its own
- NVDA+V in browse mode toggles it ("Use screen layout off" / "on"), and NVDA+F5 refreshes the buffer ("Refreshed", then the top line, the cursor there), as NVDA's browse mode scripts do
- The agent prompt says when a preset turns screen layout off
- `TestE2EScreenLayoutAndRefresh`

## [0.74.0] - 2026-12-02

### Added
- `preset.NVDAUsefulContent` (NVDA's `nodeHasUsefulContent`)
- An `/icons` test page, `TestE2EIconFontNames` and `TestNVDAUsefulContent`

### Changed
- A link, button, heading, graphic, tab or menu item whose only text isn't useful content to NVDA's buffer (white space, or an icon font's private use glyphs, up to 3 characters) reads its name as its text, as NVDA does: "button", "Close" for an icon font button with an `aria-label`, instead of the glyph

### Removed
- `TestUsefulContent`, now `TestNVDAUsefulContent` with the check moved to preset

## [0.73.0] - 2026-12-02

### Added
- Links and graphics without a name are named from a URL in browse mode, as NVDA's buffer does (`getNameForURL`): a link with no name and no text, or holding only an image without alt text, from its address; a focusable image without alt text, from its `src`. The last path part without its extension, then the query and the anchor, cut to 30 characters ("link", "annual-report")
- A `/unlabelled` test page, `TestE2EUnlabelledLinks`, `TestNameForURL` and `TestUsefulContent`

## [0.72.0] - 2026-12-02

### Added
- `preset.NVDASettings.IncludeLayoutTables` (NVDA's `includeLayoutTables`, off by default): on, a table Chromium guesses is for layout (its `LayoutTable`, `LayoutTableRow` and `LayoutTableCell` roles) is read, navigated and found with T as a data table
- The agent prompt names it when a preset turns it on
- A `/layout` test page, `TestE2ELayoutTable` (the default, layout tables read as layout, and the setting) and `TestAsDataTable`

## [0.71.0] - 2026-12-02

### Added
- "clickable" in browse mode, as NVDA's `reportClickable`: entering an element with Chromium's click action (it responds to mouse clicks itself, from DOMSnapshot's `isClickable`, and its role has no action of its own) says "clickable" when it is otherwise layout, the outermost only until text breaks the run; by line, in say all and by character or word
- `preset.NVDASettings.ReportClickable` (on by default) and `preset.BrowseField.Clickable`
- The agent prompt names `ReportClickable` when a preset turns it off
- A `/clickable` test page, `TestE2EClickable`, `TestClickAction` and `TestClickableSpeech`

## [0.70.0] - 2026-12-02

### Added
- Moving by character or word in browse mode says the fields it leaves and enters before the character or word, as NVDA's `extraDetail` speech does: "out of …" for each container (landmarks included) and single-line field left, innermost first, then each one entered without its text ("same page", "link"; "list", "with 2 items"), and a list item, a marker here, as "list item", "level 2"
- `preset.BrowseDetail` and `preset.NVDABrowseExitDetail`
- `TestE2EDetailMoves` and `TestNVDABrowseDetail`

## [0.69.0] - 2026-12-02

### Added
- NVDA+F and NVDA+Shift+F pressed twice show the formatting in a browseable message titled "Formatting", saying nothing (the action's result says so; "No formatting information" is still spoken), and a third press does nothing, as NVDA's `reportOrShowFormattingAtCaret` and `reportFormatting` do
- `TestE2ESayAllToEnd` and `TestE2EFormattingTwice`

### Changed
- Say all reads to the end of the page, however long: the 200-line limit per key press is gone, from NVDA+ArrowDown, page load, the review cursor's say all and NVDA+Control+Alt+ArrowRight / ArrowDown in a table

## [0.68.0] - 2026-12-02

### Added
- `preset.BrowseField.NameExplicit` and `LabelVisible`: where a field's name came from (Chromium's `explicit-name`) and whether the element it came from (the first `<label>`, `<legend>` or `aria-labelledby` target, from the name's CDP sources) is rendered with text
- `preset.NVDAAlwaysReportName`
- A `/labels` test page, `TestE2EBrowseLabels`

### Changed
- Browse mode says a field's name by line and in say all as NVDA does (speech's `alwaysReportName`, set by its Chromium buffer), replacing the approximation that dropped a name only when the text just before matched it. An explicit name whose label isn't visible (an `aria-label`, a hidden `aria-labelledby` target) is said; one from a visible `<label>`, `<legend>` or `aria-labelledby` target isn't, wherever that label is; landmarks and regions always say theirs. Quick navigation and focus always say the name
- A check box or radio button without a visible label, and a link, button, heading, graphic, tab or menu item with no text of its own, reads its name as its text ("check box", "not checked", "Subscribe"; "button", "Close")
- A table's name isn't said by line; a table without a visible caption reads it as its summary after its size
- A `<fieldset>` reads "grouping" and then its legend, not "Ship grouping" and the legend again

## [0.67.0] - 2026-12-02

### Added
- A focused list item's level, from Chromium's hierarchical level (1 for a top-level item, 2 in a nested list): NVDA says "level 2" first when it differs from the item it spoke last, else last ("Pears 2 of 2 level 2"), as its `getPropertiesSpeech` does with `oldTreeLevel`
- A `/nested` test page, `TestE2EListItemLevel`

### Fixed
- A tree item at the same level as the one before now ends with "level N", as in NVDA, instead of leaving the level out
- A treegrid row's level is said last, as a heading's is

## [0.66.0] - 2026-12-02

### Added
- `TestE2ESelectAll`, `TestE2ESelectAllLong` and `TestSelectionMessage`: Control+A in browse mode selects the whole document, says it, copies with Control+C, and is dropped by moving
- A `/long` test page

### Changed
- A selection change of 512 characters or more (NVDA's `maxSelectionReportingLength`) is spoken as its length ("539 characters selected" / "unselected"), as NVDA+Shift+ArrowUp's report already was, in browse mode, review and editable fields
- The selection's text joins a line cut at the maximum line length to the next with a space instead of a line break, as NVDA's text does, so a copied long paragraph keeps its spaces and lengths count as NVDA counts them

## [0.65.0] - 2026-12-02

### Added
- Paragraph and sentence movement in browse mode: Control+ArrowDown / Control+ArrowUp go to the start of the next / previous paragraph (NVDA's buffer paragraph, a line without the maximum line length) and Alt+ArrowDown / Alt+ArrowUp to the next / previous sentence (UAX #29 within the paragraph, as NVDA's ICU segmentation), reading the whole unit; at either end of the document the cursor stays and NVDA reads its unit again. Moving drops a selection, as the other movement keys do
- The agent prompt lists the paragraph and sentence keys
- A dependency on `github.com/rivo/uniseg`, for sentence boundaries
- `TestE2EParagraphAndSentence`, `TestE2EParagraphWrapped`, `TestSentences`, `TestSentenceAtAndParaPos` and `TestLineSegs`

### Changed
- Control+ArrowDown / ArrowUp and Alt+ArrowDown / ArrowUp no longer reach the page in browse mode
- Selecting by paragraph (Shift+Control+ArrowDown / ArrowUp) shares the paragraph bounds with paragraph movement

## [0.64.0] - 2026-12-02

### Added
- NVDA's browse mode find: NVDA+Control+F opens NVDA's Find dialog (the "Type the text you wish to find" combo box with the last text selected and the search history on ArrowDown / ArrowUp, the "Case sensitive" check box on Alt+S, OK and Cancel), whose keys don't reach the page. Enter searches the buffer's text from the cursor as NVDA's `OffsetsTextInfo.find` does, moves the cursor to the match and reads from there to the end of its line; NVDA+F3 and NVDA+Shift+F3 search again forwards and backwards, opening the dialog when nothing was searched for yet. With no match, NVDA's "0 matches" message box opens ('text "…" not found') until Enter, Space or Escape closes it
- The agent prompt explains find
- `TestE2EFind`, `TestE2EFindFocusMode`, `TestFindIn`, `TestStoryText` and `TestAddFindHistory`

### Fixed
- Typing a capital letter into the Elements List's filter field adds the capital, not the lower-case letter
- A `type` action into NVDA's Elements List no longer reports that browse mode took the characters as its own keys

## [0.63.0] - 2026-12-02

### Added
- Single letter navigation: NVDA+Shift+Space in browse mode turns it off ("Single letter navigation off") and on again. While it is off, character keys (one character, or Space, with no modifier but Shift: NVDA's `isCharacter`) reach the page, quick navigation letters, `,` / `<` and Space included; the other browse mode keys stay NVDA's. Each new page starts with it on
- The agent prompt explains it
- `TestE2ESingleLetterNavigation`

### Fixed
- NVDA+Shift+Space no longer switches between browse and focus mode, as NVDA+Space does; in focus mode it does nothing, as before for unsimulated commands

## [0.62.0] - 2026-12-02

### Added
- NVDA's container keys in browse mode: `<` (Shift+,) moves to the start of the innermost container around the cursor (a list, table, block quote, frame, named grouping or region, landmark, …), `,` just past its end, reading the line there as a focus change does; "Bottom" past a container that ends the page, "Not in a container" outside one
- The agent prompt explains the container keys
- `TestE2EContainerKeys`

### Changed
- `,` and `<` are no longer kept silently in browse mode

## [0.61.0] - 2026-12-02

### Added
- The rarer quick navigation keys in browse mode, with Shift backwards, as NVDA's Chrome buffer searches:
  - **M:** frames (iframes), read as the frame and its first line
  - **O:** embedded objects (`<embed>`, `<object>`, `<applet>`, `<audio>`, `<video>`, `<figure>`, and the application and dialog roles)
  - **A:** annotations, inserted and deleted content
  - **V / U:** visited / unvisited links
  - **P:** the next text paragraph, one ending a sentence by NVDA's default `textParagraphRegex` (run on `regexp2` for its lookbehinds), read whole
  - **N:** the text past a block of links (at least 30 characters to the next link), read to the end of its line
  - **W:** "Not supported in this document", as in Chrome, whose buffer can't search errors
- NVDA's messages and input help for each ("no next frame", "no more text after a block of links", "skips forward past a block of links", …)
- Inserted and deleted content (`insertion` / `deletion`) are NVDA's "inserted" / "deleted" single-line fields in browse mode
- The agent prompt lists the new keys
- `TestE2ERareQuickNav`

### Changed
- M, O, A, W, U, V, P and N (and with Shift) are no longer kept silently in browse mode

## [0.60.0] - 2026-12-02

### Added
- NVDA's Elements List (NVDA+F7), in any mode with a document, a dialog of NVDA's own that has the keys while it is open:
  - **Types:** the "Type:" radio buttons choose links, headings, form fields, buttons or landmarks (arrows, or Alt and the label's access key in NVDA's language); it opens on the type last activated or moved to
  - **Tree:** the elements in document order, headings nested by level and the others by containment, each labelled as NVDA labels it, the one at or before the cursor selected; arrows, Home / End, collapsing and expanding, and type-ahead search (letters typed together in one `type` action search for what they spell)
  - **Filter:** "Filter by:" keeps the elements whose label contains the text, ignoring case, echoing what is typed
  - **Buttons:** Activate (links and buttons), Move to (reads the element as quick navigation does and moves the cursor there; in focus mode, focuses it or switches to browse mode) and Cancel; Enter presses the default one, Escape cancels, going back to the document ("<title> document" and the cursor's line)
  - **Speech:** NVDA speaks the dialog's controls as it speaks any object ("Elements List dialog tree view level 1 terms; same page 1 of 1")
- `preset.NVDAElementsListLabel`
- The agent prompt explains the Elements List
- `TestE2EElementsList`, `TestE2EElementsListSearch`, `TestNVDAElementsListLabel`

### Changed
- NVDA+F7 opens the Elements List; it used to do nothing ("NVDA command not simulated")

## [0.59.0] - 2026-12-02

### Added
- Page load, as NVDA's browse mode meets a new document: when the active tab's page finishes loading, NVDA switches to browse mode (with its sound), says the page's title and reads it from the top (say all); with focus on a field, it goes to focus mode instead
- NVDA remembers where its cursor was on each web address it leaves, and a page loading there again is read from that place; a reload keeps the cursor where it was
- `NVDASettings.EnableOnPageLoad` and `AutoSayAllOnPageLoad` (both on, as in NVDA): off, a page loads in focus mode / NVDA says "<title> document" and the cursor's line instead of reading through
- The page side queues the top document's `load` event, with whether an element has focus
- The agent prompt explains what NVDA does when a page loads, and when a preset's page load settings differ
- `TestE2EPageLoad`, `TestE2EPageLoadFocusedField`

### Changed
- A page that loads after announcing started puts NVDA in browse mode, which turns VoiceOver off until NVDA is back in focus mode. `Run`'s start pages load before, so the first turn is unchanged. A preset that allows neither `nvdaChangeMode` nor `press` gets focus mode alone, as it couldn't leave browse mode

### Fixed
- NVDA+Tab with nothing focused says "document" in NVDA's locale

## [0.58.0] - 2026-12-02

### Added
- NVDA's table navigation in browse mode, from the cell the cursor is in, reading the whole cell it lands on:
  - **Moving:** Control+Alt+ArrowDown / ArrowUp to the next / previous row, Control+Alt+ArrowRight / ArrowLeft to the next / previous column, Control+Alt+PageUp / PageDown to the first / last row, Control+Alt+Home / End to the first / last column
  - **Reading:** NVDA+Control+Alt+ArrowRight / ArrowDown read on along the row / column, moving the cursor; NVDA+Control+Alt+ArrowLeft / ArrowUp read the whole row / column without moving it (spoken in on-demand speech mode)
  - **Finding cells:** by their place in the grid, the cell at the destination or one covering it, keeping the column (or row) a movement along one axis started in, as NVDA's virtual buffer and `_lastTableSelection` do, quirks included
  - **Messages:** "Edge of table" (then the cell again) and "Not in a table cell"
- Input help describes the twelve table keys
- `preset.BrowseTableCell.GridRow` / `GridColumn`: a cell's place in the grid, whatever its `aria-rowindex` / `aria-colindex`
- An empty table cell is a line of its own, read "blank", as NVDA's buffer renders it a space
- The agent prompt explains the table keys
- `TestTableNavigation`, `TestEmptyTableCell`, and table navigation in `TestE2EBrowseTableCells`

### Changed
- Control+Alt+arrows, Page Up / Page Down and Home / End no longer reach the page in browse mode, nor do NVDA+Control+Alt+arrows

## [0.57.0] - 2026-12-02

### Added
- NVDA's browse mode reads table cells as NVDA does: each cell is a line of its own, and entering one says:
  - **Row:** its row's header text and "row 2", when the row changed since the last cell NVDA spoke
  - **Column:** its column's header text and "column 3", when the column changed
  - **Spans:** "through 4" for a cell spanning rows or columns, "through row 4 column 5" for both
  - **States:** then its states, `aria-current` and details; entering a table makes NVDA forget the last cell
- Tables follow Chromium's grid: rows in document order, each cell in the first free column of its row, spanning its `rowspan` / `colspan` (or `aria-rowspan` / `aria-colspan`). A column header heads each column it spans, a row header each row, never itself. Explicit `aria-rowindex`, `aria-colindex`, `aria-rowcount` and `aria-colcount` give the numbers NVDA says
- `NVDASettings.ReportTableHeaders` (`preset.NVDATableHeaders`: rows and columns, rows, columns or off) and `ReportTableCellCoords`, as NVDA's `reportTableHeaders` and `reportTableCellCoords`
- `preset.BrowseTableCell` (`BrowseField.Cell`), the `preset.BrowseCell` category, `preset.NVDABrowseCell`, `preset.NVDATableCellState` and `preset.NVDAEnterTable`
- The agent prompt explains table cells in browse mode
- `TestE2EBrowseTableCells`, `TestTableGrid`, `TestTableLines`, `TestTableAriaIndexes`, `TestNVDABrowseCell`

### Fixed
- "Table with N rows and M columns" counts Chromium's grid: a cell spanning columns no longer counts as one column

## [0.56.0] - 2026-12-02

### Added
- NVDA's verbosity settings: `Preset.NVDASettings` (and `session.SetNVDASettings` / `session.NVDASettings`), as NVDA's settings dialog has them; nil is NVDA's defaults (`preset.NVDADefaults`). They cover:
  - **Object presentation:** descriptions, position information and keyboard shortcuts in what NVDA says of an element
  - **Live regions:** `ReportDynamicContentChanges`; off, NVDA doesn't speak live regions, but still speaks alerts
  - **Progress bars:** `ProgressBarOutput` (`preset.NVDAProgressBarOutput`): beep, speak, both or off
  - **Document formatting:** links, graphics, headings, lists, tables, block quotes, groupings, landmarks, articles, figures, frames and highlights; one turned off is read as plain text in browse mode
  - **Browse mode:** auto pass-through on focus change, the mode sounds, and trapping keys with no command
  - **Review cursor:** following focus and the browse mode cursor
- NVDA+5 toggles live regions, NVDA+6 whether the browse mode cursor moves the review cursor, NVDA+7 whether focus moves the navigator object, and NVDA+U cycles progress bar updates, each saying its new state as NVDA does
- Progress bar updates: when a `progressbar` or `meter` value changes, NVDA beeps once it moved a percent ("(sound: progress beep 40%)"), or speaks every 10 percent ("40 percent"), as its `ProgressBar` behaviour does. The page queues the elements whose `aria-valuenow`, `aria-valuetext` or `value` changed, and Go reads their values from the accessibility tree
- `preset.NVDAProgressValue`
- The agent prompt explains the setting keys and progress beeps, and says how a preset's settings differ from NVDA's defaults
- `TestE2EReportDynamicContentChanges`, `TestE2EProgressBarUpdates`, `TestE2EDocumentFormattingSettings`, `TestE2EBrowseModeSettings`, `TestE2EFocusMovesNavigatorObject`, and unit tests for the settings and keys

### Changed
- `preset.AnnounceNVDA`, `NVDAReportFocus`, `NVDAUtteranceList`, `NVDABrowseEnter` and `NVDABrowseExit` take the settings after the locale; `NVDAUtterances` and `NVDABrowseCategory` take them first; `AnnounceAll` takes them last (nil: NVDA's defaults)

### Fixed
- An article is no longer announced in browse mode ("article", "out of article"): NVDA's `reportArticles` is off by default

## [0.55.0] - 2026-12-01

### Added
- NVDA speaks in any of its locales: `Preset.NVDALocale` (and `session.SetNVDALocale` / `session.NVDALocale`), as NVDA's language setting; nil is its own English. VoiceOver, worded by `Preset.Language`, is separate
- `nvdalocale`, which loads a locale from NVDA's own files for it, handed over by the caller (`nvdalocale.Load`, falling back as NVDA does: the locale, its language, then English). This library carries none of NVDA's text: [aclio-go-browser-nvda-locales](https://github.com/AgenticCLIOrchestra/aclio-go-browser-nvda-locales), GPL-2 as NVDA, has every locale's files. It covers:
  - **Catalogues:** `nvda.po` messages, by NVDA's English text and context, and its plural forms (the catalogue's `Plural-Forms` rule, C's syntax)
  - **Messages:** `T`, `TF` (printf placeholders), `TN` (plurals), `TNamed` and `TNNamed` (named placeholders, wherever a translation puts them)
  - **Symbols:** NVDA's symbol processing for a locale, its `symbols.dic` over English's, complex symbols included (`ProcessSymbols`, `SymbolName`), run on `github.com/dlclark/regexp2` for the lookarounds NVDA's regular expressions use; all 73 of NVDA's locales load
  - **Character descriptions:** `Describe`, the locale's, English's for a character it doesn't describe
- In a locale, NVDA's wording is its catalogue's:
  - **Elements:** roles, states, landmarks, positions, levels, table and list sizes, current and details
  - **Browse mode:** "out of …"
  - **Formatting:** colours and formatting
  - **Messages:** speech mode, symbol level, typing echo, command keys, sleep, selection, the report commands, the review cursor and its marks, quick navigation, clipboard, input help with its key names and command descriptions
  - **Symbols and spelling:** its symbols are the locale's, and spelling uses the locale's symbol names and character descriptions (a lone character all of them, joined by an ideographic comma)
- The agent prompt says when NVDA speaks another language
- `TestE2ENVDALocale`, `TestSpellItemsLocale`, and `nvdalocale`'s tests, on made-up locales

### Changed
- `preset.AnnounceNVDA`, `NVDAReportFocus`, `NVDAUtteranceList`, `NVDABrowseEnter`, `NVDABrowseExit`, `NVDAFormatting` and `NVDAColorName` take the locale first, and `AnnounceAll` takes it last (nil: NVDA's own English, as before)
- `github.com/dlclark/regexp2` is a direct dependency (it was an indirect one)

## [0.54.0] - 2026-12-01

### Added
- NVDA's symbol processing: everything NVDA says goes through it, as NVDA's own does (`characterProcessing`'s `SpeechSymbolProcessor`, over its English `symbols.dic`), at its symbol level, `some` by default. A symbol at or below the level is spoken by its name ("Q&A #1" is "Q and A number 1", "name@example.com" "name at example dot com", "50%" "50 percent"). One above it is dropped, unless NVDA keeps it for the synthesiser to pause on (a sentence's full stop, a phrase's colon, commas, brackets, dashes, a word's apostrophe). NVDA's complex symbols (sentence and phrase endings, decimal points, negative numbers, runs of dots), its runs of four or more of a symbol and its trailing spaces are applied too. NVDA's CLDR symbols (emoji names) aren't modelled
- **NVDA+P** cycles the symbol level in every mode, as `script_cycleSpeechSymbolLevel` does: `most`, `all`, `none`, then `some` again ("Symbol level most")
- The agent prompt explains NVDA speaking symbols by name, and NVDA+P
- `TestE2ESymbolLevel`, `TestProcessSymbols`, `TestSymbolGroupsNamed`, `TestSpeakSymbols`, `TestSymbolLevelKey`

### Changed
- NVDA's feed now has symbols as NVDA speaks them at its level, so an item whose text this changes is NVDA's alone, beside VoiceOver's, which keeps the page's text. Input help and command key names are spoken "insert plus t", not "insert+t", as `+` is a symbol NVDA names at `some`

## [0.53.0] - 2026-12-01

### Added
- NVDA cuts its own speech off, as its source has it, and the feed marks what it cut (`preset.Announcement`'s `NVDACutOff`, shown to the agent as "(cut off)"). The item stays, as what the page tried to say. It applies within one batch of actions (one `Perform`), where events come milliseconds apart; speech from before the batch, or before a `wait` in it, counts as heard in full. Two things cut it off:
  - **A key NVDA gets** cancels all its speech (`speechEffectWhenExecuted`, with `speechInterruptForCharacters` and `speechInterruptForEnter` on by default). That covers every pressed key, every typed character (so typing echoes only the last character in full) and a mode change, as NVDA+Space would. A modifier alone (Shift pauses instead), a volume key, or any key in sleep mode doesn't
  - **Focus moving to another element** cancels the focus speech of the elements it left (`removeCancelledSpeechCommands`). Live region speech isn't cut off by it
- Assertive live regions and alerts don't cut anything off: NVDA puts an assertive region before the speech waiting (`Spri.NEXT`), and what an alert interrupts (`Spri.NOW`) resumes afterwards
- The agent prompt explains "(cut off)"
- `TestE2ESpeechCutOff`, `TestCancelsSpeech`

## [0.52.8] - 2026-12-01

### Changed
- The README says that the page applies no screen reader's live region rules: it records each batch of DOM changes, and Go applies each reader's rules to it. It also says that a batch is one entry in the page queue's limit
- Doc comments brought up to date with the move of the live region rules into Go. No change in behaviour

## [0.52.7] - 2026-12-01

### Changed
- The active `aria-modal` dialog, which VoiceOver's live regions are confined to, is tracked in Go (`livemodal.go`), per document, by Blink's rules, instead of in the page. On every `focusin`, the page records where focus moved and the nearest modal dialog around it. It also records the facts on each dialog focus has moved into: still modal, hidden or gone, and inside the newly focused element. Each batch carries those facts too. The page no longer keeps any state for a screen reader. No change in behaviour

### Added
- `TestE2EAriaModalRules`: focus inside a dialog, on the dialog itself, on its container and elsewhere; `aria-modal` taken away; a dialog removed; a native `<dialog>` shown modal, then closed; a dialog in a shadow root, then hidden
- `TestLiveModalAfterFocus`

## [0.52.6] - 2026-12-01

### Changed
- VoiceOver's live region rules run in Go (`livevoiceover.go`), over each batch of DOM changes, instead of in the page. That covers grouping changes per region or atomic element, the added-versus-removed check for identical text, inserted regions and revealed content. It also covers the regions changed while busy, remembered from one batch to the next, which Go now keeps per document (the top page and each iframe). The page keeps no live region rules for either screen reader: it records each batch, and nothing else. No change in behaviour
- A batch also names its document (`doc`, as node ids are each document's own) and gives the active `aria-modal` dialog VoiceOver is confined to (`modal`). When an `aria-busy` ends, it records every live region in the document, so any region remembered as busy can be spoken

### Added
- `TestVoiceOverLiveSpoken`; a `TestE2ELiveRegionRules` case for a region spoken when an ancestor's `aria-busy` ends, after another element's ends

## [0.52.5] - 2026-12-01

### Changed
- The alerts NVDA reports as objects are found in Go (`livealert.go`), from each batch of DOM changes, instead of in the page. That covers the alerts inserted or revealed, their parts NVDA reads after them, and leaving out an alert with focus in it, as before. The parts are still taken as the page was when the change happened. Go reads the alert and its parts from the accessibility tree by their batch ids, which the page now resolves to its nodes (`node(id)`, while they exist). The page no longer queues alert entries. No change in behaviour
- A batch also lists the children of the elements between each alert and the node it was inserted or revealed with, so Go can find it

### Added
- `TestNVDALiveAlerts`, `TestLiveRevealed`; alert cases in `TestE2ELiveRegionTabsAndFrames` (an alert in an iframe) and `TestE2ELiveRegionNVDARules` (focus moved into an alert as it's inserted)

## [0.52.4] - 2026-12-01

### Changed
- NVDA's live region rules run in Go (`livenvda.go`), over each batch of DOM changes the page records, instead of in the page. They cover each element's text before and after, Chromium's guess at what was inserted, and NVDA's atomic, relevant, busy, editable and name-change rules. Matching VoiceOver's entries with NVDA's, so that what both say alike is one item for both, runs in Go too, per batch. The page no longer runs any of NVDA's live region rules: it sends VoiceOver's entries inside the batch, and the separate live entries are gone. The alerts NVDA reports are still found in the page. No change in behaviour
- A batch also lists every node its delivery added, and holds up to 50,000 nodes (5,000 before)

### Added
- `TestLiveInserted`, `TestLiveMerge`, `TestNVDALiveSpoken`

## [0.52.3] - 2026-12-01

### Added
- The live region rules both screen readers share, ported from the page to Go as pure functions over a batch of DOM changes, to match the page's exactly. They are not used yet. No change in behaviour. They cover:
  - finding a node's region and its politeness, and what `aria-relevant` covers there;
  - whether a node is under `aria-busy`, and whether it's hidden;
  - reading text as a screen reader does, collapsing white space as JavaScript sees it, and the 1024-character cap, counted as JavaScript does, in UTF-16 units;
  - reading the state before the batch (children, text and attributes, with its records undone);
  - what the batch added, and the alerts at a node.
- Table tests for each

## [0.52.2] - 2026-12-01

### Added
- The page records each batch of DOM changes (one MutationObserver delivery) that touches a live region, inserts or reveals an alert, or ends an `aria-busy`, as data with no screen reader's rules in it, for Go to apply the rules to next. It holds the change records, with nodes by ids that last as long as the document, and old text and attribute values. It also holds a copy of each affected region or alert as it is (tags, the attributes the rules read, editability, focusability, computed display and visibility, whether it's rendered or a modal dialog, text), the removed subtrees, the ancestors, and the focused element. Go decodes it (`liveBatch`) and doesn't use it yet. No change in behaviour
- `TestE2ELiveBatch`, `TestDecodeLiveBatch`

## [0.52.1] - 2026-12-01

### Changed
- `TestE2ELiveRegionRules` checks what each screen reader says (`TakeAnnouncements`, one item per line spoken), with announcing on, instead of reading the page's queue entries. So it keeps holding while the live region rules move from the page into Go. A live region's politeness, which nothing in Go uses, is no longer checked. No change in behaviour

## [0.52.0] - 2026-12-01

### Added
- NVDA reports an inserted or revealed `alert` (or an element given the role) as its alert event does (IAccessible's `event_alert` on Chromium's `EVENT_SYSTEM_ALERT`). It speaks the alert as an object: its name, "alert", and its text as its description (NVDA's dialog text, which Chrome's alerts keep). Then it speaks its focusable parts ("Undo", "button"), or, for an alert with no text of its own, its headings, lists and list items too. It's spoken even under `aria-busy` or `aria-live="off"`, and not when focus is in it. Before, NVDA read the alert's text as a live region
- NVDA speaks a changed `aria-label` or `aria-description` in a live region whose `aria-relevant` covers text (`EVENT_OBJECT_NAMECHANGE`, `DESCRIPTIONCHANGE`)
- `TestE2ELiveRegionNVDARules`, and `TestE2ELiveRegionRules` cases for each rule where the two readers differ

### Changed
- NVDA's live regions follow NVDA's own rules (nvdaHelper's `ia2LiveRegions` over Chromium's IA2 text events, `ComputeHypertextRemovedAndInserted`), no longer VoiceOver's plus remounts:
  - Removals are never spoken, whatever `aria-relevant` says. Text left in or added to a run of text is spoken as the whole run, as Chromium reports it inserted ("Hello world" when " world" is appended to "Hello")
  - "text" in `aria-relevant` speaks text inserted and "additions" elements inserted, so "additions" alone ignores bare text. The region root's value applies
  - The atomic element is the changed element when it's atomic itself, or, when the region root is atomic, its nearest atomic ancestor, ignoring `aria-atomic="false"` in between. An atomic element inside a region that isn't atomic doesn't apply
  - Only the region root's `aria-busy` silences a change, and a region that stops being busy isn't spoken
  - A change to an editable element (`contenteditable`) isn't spoken
- Repeats, verified against Chromium: NVDA re-reads an element replaced by one with identical text (a new object to Chromium), but not text set to what it already reads, even as a new text node. Before, both were spoken
- Live queue entries say which reader speaks them (`who`: VoiceOver, NVDA or both), replacing the `nvdaOnly` flag

## [0.51.0] - 2026-12-01

### Added
- NVDA's typing echo settings, in every mode:
  - **NVDA+2** cycles speak typed characters through "Off", "Only in edit controls" (the default) and "Always" ("Speak typed characters Always"). With "Always", a character typed in focus mode with focus on something other than an edit control, a button say, is spoken too
  - **NVDA+3** cycles speak typed words the same way (off by default). As in NVDA's `speakTypedCharacters`, a word is letters, marks and digits, Backspace takes one off, and anything else typed (a space, punctuation, Enter, Tab) speaks it ("h", "i", "hi", "space"). Moving the caret or focus forgets the word, and in a password field words aren't spoken
  - **NVDA+4** turns speak command keys on and off ("speak command keys on"). When on, each key that isn't a typed character is named first ("home", "insert+t"), as input help names it, before it does anything. Modifiers alone and the lock keys aren't named
- The agent prompt explains NVDA+2, NVDA+3 and NVDA+4
- `TestE2ETypingEchoSettings`

## [0.50.0] - 2026-12-01

### Added
- NVDA's last speech: the text of its last utterance (speak call), its sounds and beeps left out, kept even in "off" or "beeps" speech mode, as NVDA keeps it. A focus change's last utterance is the element, not the containers it entered first. Now:
  - **NVDA+X** (`repeatLastSpokenInformation`, spoken on demand too) says it again. Pressed again right after, NVDA shows it in a window, saying nothing (the action's result says so)
  - **NVDA+Control+X** (`copyLastSpokenInformation`) copies it, its pieces joined by two spaces ("Copied to clipboard: main landmark  heading  level 1  Welcome"), or says "Nothing to copy"
- `preset.NVDAUtteranceList`: NVDA's utterances for a focus change, in order
- The agent prompt explains NVDA+X and NVDA+Control+X
- `TestE2ELastSpeech`

### Fixed
- A spelling (a repeated report command's second or third press) is one speak call, as NVDA's `speakSpelling` is, so in beeps speech mode it beeps once, not once per character

## [0.49.0] - 2026-12-01

### Added
- NVDA+D cycles through an element's `aria-details` targets, as NVDA's `_annotationNav` does. Pressed again with the same element at the cursor, it reports the next target, and after the last the first again, whatever came between. Another element starts over
- `TestE2EDetailsCycling`

### Changed
- NVDA+D's summary of a target is now NVDA's (`summarizeInProcess`: nvdaHelper's `getTextFromIAccessible`), computed over Chromium's accessibility tree. It's the target's text, each object in it replaced by that object's text, so an image is read by its alt text and a field by its value. An object with no text of its own is read by its name and description, and an `aria-live="off"` part is left out (Chromium gives NVDA `live:off` for it). Before, it was the target's `innerText`
- The targets are Chromium's details relation, in its order, rather than the `aria-details` IDs read from the page

## [0.48.0] - 2026-12-01

### Added
- NVDA+F (and NVDA+Shift+F) reports the text markers Chromium gives NVDA (its "mark" and "invalid" text attributes): "marked" for a highlight, "spelling error" and "grammar error". They come from the page's CSS Custom Highlight API ranges (types `spelling-error`, `grammar-error`, others "marked"), which is what the page can see. Both errors at once is Chromium's `spelling,grammar`, which NVDA reads as neither
- Highlighted text (`<mark>`: Chrome's IA2_ROLE_MARK, NVDA's marked content) is a container in browse mode, read within its line: "highlighted noted out of highlighted". It is also "highlighted" as focus context
- `preset.TextFormat.Marked`, `SpellingError` and `GrammarError`
- `TestE2EFormattingMarkers`

### Changed
- NVDA+F's font is now the one Chrome rendered the text in, from its own font lookup (`CSS.getPlatformFontsForNode`), as Blink gives NVDA its primary font. So it is this machine's font ("Times" on macOS). Windows defaults are only the fallback when Chrome reports none
- NVDA+F's alignment follows Blink: `start` is "align left" and `end` "align right" whatever the text direction. Before, right-to-left text's `start` said "align right"
- The font in NVDA+F expectations in the e2e tests is machine-independent

## [0.47.0] - 2026-12-01

### Added
- Pressing NVDA's commands twice or three times, as NVDA's `getLastScriptRepeatCount`: the same key again, with no other action between, is a repeated press. Now:
  - **Second press:** NVDA+Up arrow, NVDA+Shift+Up arrow (a selection under 512 characters), NVDA+Tab (the focused element's name), NVDA+T, NVDA+C and the review cursor's current line and word spell what they report. Each character is its own utterance, by NVDA's symbol names ("D", "o", "c", "space", "dash")
  - **Third press:** the same with NVDA's English character descriptions ("Whiskey", "Echo", "Lima"; letters only, other characters by name)
  - **Review cursor's character (Numpad2):** its description on the second press, its value on the third ("87,", then "0", "x", "5", "7")
  - **NVDA+T:** the third press copies the title ("Copied to clipboard: …")
  - **NVDA+Shift+Up arrow:** the fourth press shows the selection in a window, saying nothing (the action's result says so)
- The agent prompt explains the repeated presses
- `TestE2ERepeatedPresses`, `TestSpellItems`

### Changed
- An action other than a key press between two presses of the same key makes the second a first press again (NVDA+F10's copy included)

## [0.46.0] - 2026-12-01

### Changed
- The simulated NVDA now says "section" for a focusable generic element, such as a `<div tabindex>` ("Card section", or "section" unnamed). Chrome gives it IA2_ROLE_SECTION, which NVDA names "section" and doesn't leave unspoken on focus. Before, NVDA said no role for it. VoiceOver is unchanged
- Elements Chromium has its own role for (reported as `generic`) get NVDA's word for their Windows role: "grouping" for `<video>` / `<audio>`, "canvas", "label", "text frame" for `<abbr>`, "embedded object" for `<object>` / `<embed>`
- `TestAnnounceNVDARoles` expects "section" for an unnamed generic element

### Added
- `FocusedElement.ChromeRole` and `ActiveDescendant.ChromeRole` (not in the JSON): Chromium's internal role, when `Role` stands in for one
- A focusable `<div>` case in `TestE2EFocusModeEditing`

## [0.45.1] - 2026-12-01

### Fixed
- The simulated VoiceOver no longer hears a live region behind an open `aria-modal="true"` dialog that focus is in. Chromium on macOS removes everything outside the active modal dialog from what VoiceOver gets (`ariaModalPrunesAXTree`, on for Mac and Android only), so real VoiceOver doesn't hear it either. NVDA still does: on Windows nothing is removed, and NVDA has no `aria-modal` handling of its own. The dialog's activity follows Blink's rules:
  - **Becomes active:** when focus moves inside it
  - **Stays active:** while focus is on the dialog or on an element containing it
  - **Stops:** when focus moves elsewhere, or the dialog is removed, hidden or no longer modal
  - **Also covered:** native modal `<dialog>` elements

  NVDA's browse mode still reaches the content behind the dialog, as real NVDA's does.

### Added
- `TestE2EAriaModalLiveRegions`

## [0.45.0] - 2026-12-01

### Added
- In an editable field in focus mode, the simulated NVDA now speaks for the keys, as NVDA's `editableText` scripts and `speakTypedCharacters` do with its defaults. The field's text and caret are read before and after each key, so what is spoken is what the browser did. VoiceOver is unaffected. Now:
  - **Typing:** each typed character is spoken ("a", "space", "comma"), and "star" in a password field. Typed-word echo is off, as NVDA's default is
  - **Moving the caret:** the arrows and Home / End speak the character at the caret ("blank" past the end), Control+ArrowLeft / ArrowRight the word, and ArrowUp / ArrowDown, Page Up / Page Down and Control+Home / End the line
  - **Deleting:** Backspace speaks the character it deleted and Delete the character now at the caret. Control+Backspace and Control+Delete speak words
  - **Selecting:** Shift with those keys, and Control+A, speak the selection change ("b selected")
- NVDA announces the groups around a list box's (or other widget's) active descendant as it enters them ("Vegetables grouping Leek"): `ActiveDescendant.Context`
- NVDA reads a dialog's text as focus enters it, for a native `<dialog>` and `role="alertdialog"` ("Delete file? dialog This can't be undone."). A `role="dialog"` stays without it, as NVDA's Chrome support drops it for ARIA dialogs. The text is the dialog's static text, labels, links and read-only fields, not its headings or controls
- `ContextItem.Description`: an entered ancestor's accessible description (or dialog text), which NVDA speaks after its name and role
- `AXState.Editable`, from Chromium's tree, and `preset.NVDAEditable`
- NVDA spells single characters by its English symbol names (its `symbols.dic`: "comma", "dot", "star", "bang", braille patterns by their dots). This covers typing, moving by character and the review cursor's characters
- `TestE2EFocusModeEditing`, `TestEditKindOf`, `TestCaretUnits`, `TestAnnounceNVDADescendantContext`

### Changed
- NVDA no longer speaks an editable field's value as it changes, as NVDA's `EditableTextWithAutoSelectDetection` ignores those changes. Its typed characters are spoken instead. Other values, such as a slider's, are spoken as before

## [0.44.0] - 2026-12-01

### Added
- NVDA's review cursor and navigator object now work in every mode NVDA takes keys in, as in NVDA, not only in `Review` mode. Their numpad keys are NVDA's (NumLock off), so they no longer reach the page in focus mode. Now:
  - **Review modes:** object review (the default) reads the navigator object's text, such as a field's own text ("cats"). Document review reads the whole page. Screen review reads "blank", which is what NVDA's display model gets from Chrome's window. NVDA+Numpad7 / NVDA+Numpad1 switch to the next / previous mode ("Document review", "No next review mode"), then read the line there
  - **Following:** a browse mode movement key puts the review cursor where the browse mode cursor is, in document review, as NVDA's `handleCaretMove` does. A focus change makes the focused element the navigator object
  - **Object navigation, in NVDA's simple review mode:** layout objects (unnamed sections, paragraphs, groupings, empty text) are skipped. NVDA+Numpad8 / 2 / 4 / 6 move to the parent / first child / previous / next object, NVDA+Numpad3 / 9 to the next / previous in a flattened view, and NVDA+Numpad5 says the current one. NVDA+NumpadSubtract goes back to focus ("Move to focus"), NVDA+Shift+NumpadSubtract moves focus to the navigator object ("Move focus"), and NVDA+NumpadEnter activates what is at the review cursor ("Activate"). At the ends NVDA says "No containing object", "No objects inside", "No previous" or "No next"
  - **Copying:** NVDA+F9 marks the start ("Start marked"), and NVDA+Shift+F9 goes back to it. NVDA+F10 selects from the mark to the review cursor ("Wel selected"); pressed again right after, it copies ("Copied to clipboard: Wel"). A mark set in another review mode or object counts as none ("No start marker set")
  - **Formatting:** NVDA+Shift+F reports the formatting at the review cursor
- NVDA's laptop keyboard layout: `Preset.NVDAKeyboardLayout` (`desktop`, the default, or `laptop`), `session.SetNVDAKeyboardLayout` and `session.NVDAKeyboardLayout`. In the laptop layout, each laptop key from NVDA's source is read as its command's desktop key, and desktop-only keys do nothing. The review cursor moves on NVDA+arrows, objects on NVDA+Shift+arrows; say all is NVDA+A, the current line NVDA+L and sleep mode NVDA+Shift+Z. Input help describes the laptop keys, and the agent prompt lists them for a laptop preset
- The agent prompt explains the review cursor and object navigation to presets that allow `press`
- `TestE2EReviewEverywhere`, `TestLayoutKey`, `TestSimpleReview`

### Changed
- The `Review` mode now just fixes document review, with VoiceOver off. The review keys work without it
- NVDA+Shift+Z no longer toggles sleep mode in the desktop layout. It is the laptop layout's key, as in NVDA
- NVDA's copy from browse mode (Control+C) and from the review cursor share one implementation

## [0.43.0] - 2026-12-01

### Added
- The simulated NVDA now speaks seven field properties it left out, in focus and browse mode, in NVDA's wording and order (from its `getPropertiesSpeech` / `getControlFieldSpeech`):
  - **Visited links:** "visited", for a link to a page in the tab's navigation history ("Other link visited")
  - **Same page links (browse mode only):** "same page", for a link into the page it is on, by NVDA's `isSamePageURL` rule: the same address but for the scheme and fragment ("visited same page link Home")
  - **`aria-current`:** "current page", "current step", "current location", "current date", "current time" or "current". A change while focused is spoken too
  - **`aria-details`:** "has comment", "has foot note" or "has details", by the target's kind, as Chrome's `details-roles` gives them
  - **`aria-errormessage`:** the target's text, after "invalid entry", while the field is invalid
  - **Placeholder:** read while the field is empty ("Email edit name@example.com"), in the value's place in browse mode, and silent once a value is typed. It isn't read twice when it is also the field's name
  - **Protected and multi line:** "protected" for a password field, "multi line" for a `<textarea>` or other multi-line field
- `preset.AXState` (and so `Focused`, `State.Focused` and `BrowseField`) has `current`, `placeholder`, `errorMessage`, `details`, `multiline`, `protected`, `visited` and `samePage`. `aria-current` moved there from `aria`
- `TestE2EFieldProperties`, `TestAnnounceNVDAFieldProperties`, `TestNVDABrowseEnterFieldProperties`, `TestIsSamePage`

### Changed
- Browse mode reads an empty `<textarea>` where it is ("Notes edit multi line"). Before, it had no line and was skipped
- The `/doc` test page's `#terms` link is now read as a "same page link", as NVDA reads it
- `BrowseField.Multiline` is now `AXState.Multiline`

## [0.42.0] - 2026-12-01

### Added
- `session.ActionDelay` (default 150 ms): the pause `Perform` gives the page after each action that touches it, before the screen readers announce what happened and the next action runs. The pause also waits for at least two animation frames. Set it to 0 to send actions back to back, as before, or raise it for slow apps
- `TestE2EActionDelay`: two Tabs round a modal trapped by floating-ui-style focus guards

### Changed
- `Perform` no longer sends actions back to back. Before, a second key could arrive before the page had reacted to the first, which a person never outpaces. For example, a focus guard that passes focus on in the next animation frame was skipped, and the second Tab left the modal. The readers also announced the state the page hadn't settled from yet. `wait` gets no extra pause, nor do the artifact actions and `nvdaChangeMode`, which don't touch the page. A turn now takes up to 150 ms longer per action

## [0.41.0] - 2026-12-01

### Added
- The screen readers now reach into iframes (same-origin, cross-origin and `srcdoc` alike). Before, an iframe's content was missing from NVDA's browse mode buffer, focus inside it wasn't heard, and its live regions were silent. Now:
  - **Browse mode:** the buffer includes each iframe's document inside its `<iframe>`, as NVDA's Chrome buffer does. An iframe is a frame container: "Pay frame" (named by its `title`) on entering it and "out of frame" on leaving. Its document is layout. Reading, quick navigation, activation, selection and the report commands all work in it. In native selection mode, the frame's own document gets the selection, and every other document's selection is cleared
  - **Focus:** each frame's document queues its own focus changes, and the frames' queues are read together in the order things happened. Moving focus into a frame, NVDA announces the frame and its document as ancestors it enters ("Pay frame", "Card document"). VoiceOver has no word for either
  - **Live regions:** an iframe's live regions speak, like the page's
  - **`Focused`:** with focus inside an iframe, it returns the element focused in the frame's document. Its `context` goes on through the page: the `<iframe>`'s context, then `iframe` and `frameDocument`
  - **Report commands:** NVDA+Tab, NVDA+Up arrow and the rest look at the element focused inside the frame
- `TestE2EFrames`, `TestGraftFrame`

### Changed
- `TestE2ELiveRegionTabsAndFrames` now expects a `srcdoc` iframe's live region to be heard by both screen readers
- An announcer attached to a tab installs itself in the iframes already loaded there too, not only in the top document

## [0.40.0] - 2026-12-01

### Added
- NVDA's browse mode now selects by paragraph with Shift+Control+ArrowDown / Shift+Control+ArrowUp, in browse and native selection mode, as NVDA's `selectParagraph_forward` / `selectParagraph_back` do. A paragraph is NVDA's browse mode paragraph: a line without the 100-character wrapping (virtualBuffers' `_getParagraphOffsets`), so a long paragraph is selected whole where Shift+ArrowDown selects one wrapped line. NVDA says "… selected" / "… unselected", and native selection mode mirrors it into the page
- `TestE2ESelectionWhitespaceAndParagraphs` and its `/spaces` test page, plus a wrapped-line check in `TestVbufLines`

### Fixed
- In native selection mode, the page's selection now covers exactly the text NVDA selected. Before, its ends could drift by a few characters where the DOM's whitespace differs from the accessibility text (runs of spaces and line breaks collapsed, whitespace at a line's start dropped). Selecting "big" in `<p>\n    Hello     big …</p>` selected "ell" in the page. Each end is now mapped onto the DOM's text

## [0.39.1] - 2026-12-01

### Fixed
- The simulated NVDA now speaks `aria-checked` on tree items and options ("checked", "not checked", "half checked"), as real NVDA does for anything that can be checked. Before, it spoke the checked state only on check boxes, radio buttons and checkable menu items, so a checkable tree was silent about its checks and agents swapped `aria-checked` for `aria-selected` to work around it. VoiceOver already spoke it.

### Added
- `TestE2ECheckableTreeItems`, plus tree item and option cases in `TestAnnounceNVDARoles`

## [0.39.0] - 2026-12-01

### Added
- NVDA's report commands now work in browse and focus mode alike (and in review mode, as in the mode NVDA was in). In browse mode they look at the browse mode cursor, otherwise at the focused element. They change nothing, the key doesn't reach the page, and they speak in on-demand speech mode. Before, each was "NVDA command not simulated". Now:
  - **NVDA+Up arrow:** the current line, or "blank"
  - **NVDA+Shift+Up arrow:** "… selected", "N characters selected" from 512 characters on, or "No selection"
  - **NVDA+Tab:** the focused element alone, or its active descendant, with its role always spoken. "<title> document" when nothing is focused
  - **NVDA+T:** "<title> - Google Chrome"
  - **NVDA+K:** the link's address, "Link has no apparent destination" or "Not a link."
  - **NVDA+F:** one message in NVDA's order, such as "Times New Roman 12 pt black on white bold align left"
  - **NVDA+D:** the text of the first `aria-details` target, or "No additional details"
  - **NVDA+C:** the last text NVDA or the page copied, "There is no text on the clipboard", or the character count from 1024 on. The system clipboard itself is never read
- `preset.NVDAReportFocus`: what NVDA says on NVDA+Tab
- `preset.NVDAFormatting`, `preset.TextFormat`, `preset.RGB` and `preset.NVDAColorName`: NVDA's formatting report and its color names, ported from NVDA's `colors.py`
- The announcer records text the page puts on the clipboard: a copy or cut event, with the page's own `clipboardData` if a handler set it, else the selection; or `navigator.clipboard.writeText`
- The agent prompt explains the report commands to presets that allow `press`
- `TestE2EReportCommands`, `TestNVDAColorName`, `TestNVDAFormatting`, `TestNVDAReportFocus`, `TestReportCommandOf` and `TestSelectedMessage`

## [0.38.0] - 2026-12-01

### Added
- NVDA's input help mode now describes every NVDA keyboard command in the desktop layout, word for word from NVDA's source, including the ones the simulation doesn't perform. Before, it described only the simulated commands, and any other key got just its name. Now:
  - **Global commands:** described in every mode, such as NVDA+Tab "Reports the object with focus…", NVDA+T for the title, the numpad review and navigator keys, and NVDA's settings dialogs
  - **Browse mode commands:** described when input help was turned on from browse mode, ahead of the global ones as in NVDA, such as NVDA+F7 for the elements list, NVDA+Control+F / NVDA+F3 for find, `,` / `<` for containers, and NVDA+F5 for refreshing the document. NVDA+F7 is described in focus mode too, as NVDA runs it there
  - **Not performed:** a command input help describes but the simulation doesn't perform still does nothing when pressed outside input help. The agent prompt says so
- `TestCommandDocIndex` checks that every gesture in the tables has its own key, and that Playwright's key names match NVDA's

### Changed
- Input help says numpad keys by NVDA's names, with NumLock off: "numpad 8", "numpad plus", "numpad delete", instead of "numpad8"

## [0.37.0] - 2026-11-30

### Added
- **The readers now hear a native `<select>`'s dropdown.** Before, opening it and moving through it were silent, because Chromium draws the dropdown outside the page and the simulated readers follow the page. Real screen readers read it, so a check could flag a working native `<select>` for that silence. Now:
  - **Opening:** VoiceOver says "expanded, Apples, selected, 1 of 6" and NVDA says "expanded, Apples, 1 of 6"
  - **Moving:** each highlighted option is announced the same way
  - **Closing:** "Dates, collapsed", or just "collapsed" when the value didn't change
  - **What the readers see:** while the dropdown is open, the focused element is `expanded`, and the highlighted option is its active descendant (role `option`, selected, with its position among the options)
- `session/testdata/select.golden` records both readers on a native `<select>`, the same on every platform. `TestE2ENativeSelect` now checks against it. `TestE2ENativeSelectLinux` (on Linux only) checks Chromium's own `<select>` against `select_linux.golden`. `TestSelectGoldensSamePage`, which needs no browser, checks that the two give the page the same values, focus and events at every step

### Changed
- The native `<select>` emulation from 0.36.0 now runs for Chromium on every platform, not only macOS, so the dropdown sounds the same everywhere. For the page, a `<select>` still behaves exactly as Chromium's own does on Linux. `NativeSelectMenus` now keeps Chromium's own dropdowns on every platform
- In the emulation, the focused `<select>`'s value no longer follows the highlighted option while the dropdown is open: the highlighted option is the active descendant instead
- `TestE2ENativeSelectEmulated` is removed: `TestE2ENativeSelect` now checks the emulation on every platform

## [0.36.0] - 2026-11-30

### Added
- Native `<select>` parity on macOS. In Chromium on macOS, a native single-choice `<select>` now behaves as Chromium does on Linux and Windows, so a check gives the same result wherever it runs. Before, macOS's Chromium opened a native menu on the arrow keys, Space, Enter and a click. In an automated browser that menu isn't shown and gets no keys, so the agent heard nothing, nothing changed, and it reported a working control as broken. Now:
  - **Closed:** the arrow keys, Home / End and Page Up / Page Down change the value, skipping disabled options, and fire `input` and `change`. Both readers say the new value. Space, Enter, F4, Alt+ArrowDown / ArrowUp and a click open the dropdown, silently
  - **Open:** the dropdown takes every key, so the page gets none. The arrow keys, Home / End, Page Up / Page Down and letters move the highlight, silently. Enter, Escape, Tab, Shift+Tab and Alt+ArrowUp / ArrowDown choose the highlighted option and close the dropdown, with focus staying on the `<select>`. Space does nothing. Moving focus away, or a click, closes it unchanged
  - **What the readers see:** while the dropdown is open, the focused element is `expanded`, with the highlighted option as its value, as in Linux's accessibility tree
  - **Not affected:** list boxes (`multiple`, or `size` over 1), custom combo boxes, Firefox and other platforms
- `Options.NativeSelectMenus` and `session.Opts.NativeSelectMenus` turn this off, keeping macOS's own menus
- `TestE2ENativeSelect`, with its Linux recording `session/testdata/select_linux.golden`, checks a native `<select>`'s keys, speech, values, events and accessibility state step by step. `TestE2ENativeSelectEmulated` checks the emulation against the same recording on any platform, and on Linux that means against Chromium's own behaviour

## [0.35.0] - 2026-11-30

### Added
- `preset.NVDAShouldPassThroughOnActivate(fe)`: whether activating `fe` in browse mode focuses it and switches to focus mode instead of clicking it. This is NVDA's `shouldPassThrough` with no reason: an editable field, or a widget NVDA can't operate in browse mode (a combo box, list box, slider, tree, …). Radio buttons, tabs, menu items, options and buttons in a toolbar are clicked, since NVDA only switches to focus mode for them when focus lands on them

### Fixed
- Enter or Space in NVDA's browse mode on a field or widget NVDA can't operate there now focuses it and switches to focus mode, with the focus mode sound, as NVDA's `_activatePosition` does. Before, it only focused the element, so nothing happened when the element already had focus, and the action's result still said NVDA had activated it. The result now says NVDA switched to focus mode. Focus mode entered this way ends when focus moves on, or with Escape, as the automatic one does

## [0.34.0] - 2026-11-30

### Added
- `session.SetNVDAModes(b, modes)`: the NVDA modes a key may put the simulated NVDA in (nil: all of them). `Run` passes the preset's (`preset.AllowedNVDAModes`), so a key can't enter a mode the preset leaves out, just as `nvdaChangeMode` can't. Under `Blind()`, NVDA+Shift+S and NVDA+Shift+Z no longer put NVDA to sleep: they do nothing, say nothing and don't reach the page

### Fixed
- `NVDA+S`, written with a capital S as NVDA and the prompt write it, now cycles NVDA's speech mode instead of putting NVDA to sleep. A capital letter after a modifier was read as Shift plus the letter. Now Shift applies only when written, or to a capital letter on its own (`H` is still Shift+H). The same fix makes `Control+C` copy browse mode's selection, where it was read as Control+Shift+C

## [0.33.0] - 2026-11-29

### Added
- NVDA+Shift+Z, the laptop layout's sleep key (NVDA's `toggleCurrentAppSleepMode` gesture), now toggles sleep mode just as NVDA+Shift+S does, and also wakes NVDA from sleep mode. Input help describes it too. The simulated keyboard layout is otherwise still desktop

## [0.32.0] - 2026-11-28

### Added
- `preset.NVDAUtterances(cur, prev)`: how many separate utterances (NVDA speak calls) make up `AnnounceNVDA(cur, prev)`. That is one for each ancestor focus enters (NVDA's `focusEntered` events), one for the element (its `gainFocus`, or the change), and one for its active descendant

### Changed
- In NVDA's `beeps` speech mode, NVDA now beeps once per speak call, as NVDA's `speech.speak` does, instead of once per announcement: a focus change into a field inside a main landmark and a form is three `(beep)`s (the two ancestors entered, then the field). A line, a quick navigation jump or a message is still one

## [0.31.0] - 2026-11-28

### Added
- NVDA's sleep mode. The `Sleep` mode, or NVDA+Shift+S (as NVDA's `toggleCurrentAppSleepMode`), makes NVDA say "Sleep mode on" and then ignore the page entirely: it says nothing about it (and VoiceOver is off), and every key reaches the page, browse mode's and NVDA's commands included, except NVDA+Shift+S, the one command NVDA allows in sleep mode. NVDA+Shift+S, or `nvdaChangeMode`, wakes it: "Sleep mode off", the focused element is announced again in full (wherever keys moved focus while asleep), and NVDA is back in the mode it was in. Every NVDA mode is now simulated
- Input help describes NVDA+Shift+S ("Toggles sleep mode on and off for the active application.")

### Changed
- `DefaultInitialPrompt` explains sleep mode to a preset that allows it, and no longer names any mode as only turning VoiceOver off. `Blind()` still leaves `Sleep` out

## [0.30.0] - 2026-11-28

### Added
- NVDA's speech mode, as its own setting next to the mode, as NVDA's `speech.SpeechMode` is. NVDA+S (with the `press` action, in any NVDA mode) cycles it in NVDA's order, as its `script_speechMode` does: `off`, `beeps`, `talk` (the default), `on-demand`. NVDA says "Speech mode on-demand" and so on in talk mode as it switches, and browse, focus or review mode stays as it was:
  - `off` records nothing from NVDA
  - `beeps` records one `(beep)` per utterance instead
  - `on-demand` records NVDA only for the commands that report something (`speakOnDemand` in NVDA's source: say all, the review cursor's current line, word and character and its say all, input help)
- It changes only NVDA: VoiceOver goes on talking, and NVDA's browse / focus mode sounds play in any speech mode
- `preset.NVDASpeechMode` (`NVDASpeechOff`, `NVDASpeechBeeps`, `NVDASpeechTalk`, `NVDASpeechOnDemand`) with `preset.NVDASpeechModes`, `session.NVDASpeechMode` and `State.NVDASpeechMode`. While it isn't `talk`, `DescribeAnnouncement` reminds the agent first, every turn (`NVDA's speech mode is "on-demand" (NVDA+S changes it): …`)
- `Preset.NVDASpeechModes` limits the speech modes NVDA+S cycles through, as NVDA's `excludedSpeechModes` setting does (nil: all of them; it must include `talk`), with `preset.AllowedNVDASpeechModes`; `Run` and `Loop` pass it to the session through the new `session.SetNVDASpeechModes`
- Input help describes NVDA+S ("Cycles between speech modes.")

### Changed
- **Breaking:** `Speech` is no longer an NVDA mode: `action.NVDAModeSpeech` is gone, and `nvdaChangeMode` refuses `"Speech"`. Use NVDA+S
- `Blind()` cycles NVDA's speech mode between `talk` and `on-demand` only, as `off` and `beeps` leave a blind user nothing to hear. It still leaves out the `Sleep` mode
- `DefaultInitialPrompt` explains NVDA+S to a preset that can cycle to more than `talk`. Of the modes, only `Sleep` is now named as only turning VoiceOver off

## [0.29.0] - 2026-11-28

### Added
- Text selection in NVDA's browse mode, as NVDA's cursorManager and `speech.speakSelectionChange` do it:
  - Shift+ArrowRight / Shift+ArrowLeft select by character, Shift+Control+ArrowRight / ArrowLeft by word, Shift+ArrowDown / Shift+ArrowUp by line, Shift+PageDown / Shift+PageUp by 25 lines, Shift+Home / Shift+End to the line's start / end, Shift+Control+Home / Shift+Control+End to the top / bottom, and Control+A everything
  - NVDA says what became selected ("ead selected") or unselected ("ad unselected"), spelling a single character ("space selected"). Moving the cursor without Shift drops the selection ("Read unselected", after reading where it moved)
  - Control+C copies the selection to the clipboard and says "Copied to clipboard: …" (the number of characters past 1024), "No selection" or "Unable to copy". Pasting into a field later pastes it
- NVDA's native selection mode. The `Native selection` mode, or NVDA+Shift+F10 in browse mode (as NVDA's `toggleNativeAppSelectionMode`, which its Chrome buffer supports), is browse mode with native selection on: NVDA says "Native app selection mode enabled" / "disabled", mirrors its selection into the page's own selection, and lets Control+C reach the page, which copies the selection itself (its copy handlers run). It lasts across switches to focus mode and back; setting `Browse` turns it off. `session.NVDAMode` reports it as `Native selection` while in browse mode
- Input help describes NVDA+Shift+F10 ("Toggles native selection mode on and off"); the selection keys and Control+C have no description in NVDA's source, so only their name is said

### Changed
- `DefaultInitialPrompt` explains selecting and copying in browse mode, and native selection to a preset that allows it. A preset that allows every NVDA mode is told that only `Speech` and `Sleep` aren't simulated; `Blind()`, which allows neither, isn't told about any

## [0.28.0] - 2026-11-27

### Added
- NVDA's review cursor. The `Review` mode turns on document review (NVDA says "Document review"): a review cursor that reads the virtual buffer without moving focus, the page or the browse mode cursor, with NVDA's review commands on its desktop keyboard layout, as its `script_review_*` commands do:
  - Numpad7 / Numpad8 / Numpad9 the previous / current / next line, Numpad4 / 5 / 6 the word, Numpad1 / 2 / 3 the character
  - Shift+Numpad7 / Shift+Numpad9 the top / bottom line, Shift+Numpad1 / Shift+Numpad3 the start / end of the line
  - NumpadAdd say all; NVDA+PageUp / NVDA+PageDown say "Movement by page not supported", as a virtual buffer has no page unit
- At the edges NVDA says "Top" / "Bottom" (lines and words) or "Left" / "Right" (characters, which stay on the line) and reads what's there again. Each review command's result says focus, the page and the browse mode cursor didn't move
- Other keys in review mode do what they did in the mode NVDA was in (browse mode's quick navigation, or keys reaching the page), and the review cursor follows focus and the browse mode cursor (NVDA's `followFocus` / `followCaret`, on by default). VoiceOver stays off throughout. Setting another mode leaves it

### Changed
- `DefaultInitialPrompt` explains review mode to a preset that allows it

## [0.27.0] - 2026-11-27

### Added
- NVDA's input help. The `Input help` mode, or NVDA+1 (as NVDA's `toggleInputHelp`), makes NVDA say "input help on. Press insert+1 again to turn it off.", and from then on every key, and every character of a `type` action, says what it would do instead of doing it, as NVDA's `_handleInputHelp` does:
  - the key's name as NVDA says it ("shift+h", "ctrl+home", "down arrow", "insert+f2"), from NVDA's key labels
  - the character it would type when that's different ("H")
  - the description of the command bound to it in the mode NVDA was in, word for word from NVDA's source ("moves to the next heading", "Moves to the next heading at level 2", "Activates the current object in the document", and those of NVDA+Space, NVDA+F2, NVDA+1 and say all). The cursor movement keys have no description there, so only their name is said
- Nothing happens and no key reaches the page while input help is on, and the action's result says so. NVDA+1 again, or `nvdaChangeMode`, turns it off ("input help off"), back in the mode NVDA was in

### Changed
- `DefaultInitialPrompt` explains input help to a preset that allows it

### Fixed
- In browse mode, the heading-level quick navigation keys (1–6) now say "No next heading at level 2" / "No previous heading at level 2", as NVDA does, instead of "no next heading at level 2"

## [0.26.0] - 2026-11-27

### Added
- NVDA's one-key pass-through. The `One-key pass-through` mode, or NVDA+F2 in any mode (as NVDA's `passNextKeyThrough`), lasts one key: NVDA says "Pass next key through", the next key goes straight to the page whatever NVDA would do with it (in browse mode, a letter types instead of jumping, an arrow key reaches the page), and NVDA is then back in the mode it was in, including whether it had entered focus mode by itself. With `type`, the first character goes through and the rest go to NVDA again. The action's result says the key was passed through and which mode NVDA is back in

### Changed
- `DefaultInitialPrompt` explains one-key pass-through to a preset that allows it, and names the modes that still only turn VoiceOver off (`Speech`, `Sleep`, `Input help`, `Review`, `Native selection`) instead of "the other modes"

## [0.25.0] - 2026-11-27

### Added
- NVDA's browse mode. In the `Browse` mode, the simulated NVDA reads the page as NVDA users do, following NVDA's own source (`browseMode`, `cursorManager`, its speech and presentation rules) with its defaults. Its virtual buffer is the active tab's main frame as lines, built from Chromium's accessibility tree and each element's CSS `display`, wrapping at 100 characters. With the `press` action:
  - ArrowDown / ArrowUp read the next / previous line, ArrowRight / ArrowLeft a character, Control+ArrowRight / Control+ArrowLeft a word, Home / End the line's ends, PageDown / PageUp move 25 lines, Control+Home / Control+End go to the top / bottom, and NVDA+ArrowDown reads to the end (say all, up to 200 lines per key press)
  - quick navigation: H, 1–6, K, F, E, B, X, R, C, L, I, G, D, T, S and Q jump to the next heading, heading of a level, link, form field, edit field, button, check box, radio button, combo box, list, list item, graphic, landmark, table, separator or block quote (with Shift, the previous one), or say "no next heading", …
  - Enter and Space activate what the cursor is on (a link or button is clicked, a field is focused)
- What NVDA says in browse mode: line reading puts a field's role and states before its content ("link", "terms"), quick navigation and focus changes put the content first ("terms", "link"). Containers are announced on entry ("list", "with 2 items", "main landmark", tables "with 3 rows and 4 columns") and, except landmarks, on exit ("out of list"); list bullets are read as "bullet"
- Browse mode keeps its keys from the page: those above, and any other character key, as NVDA traps keys with no command. The action's result says so. `type` in browse mode sends each character to NVDA, so letters jump around instead of typing, and the result says how many characters NVDA took. Tab, Escape, function keys and Control/Alt shortcuts still reach the page
- Automatic switching, as NVDA's `shouldPassThrough` does it: from browse mode, NVDA switches to focus mode by itself when focus lands on a text field or a widget it can't operate in browse mode (combo box, list box, option, slider, tab list, menu, menu item, tree, tree item, spin button, grid cell, radio button, tab, or anything in a toolbar), with VoiceOver back on. It switches back to browse mode when focus moves on to something else, or on Escape. NVDA+Space (`Insert+`, `CapsLock+` too) switches by hand. Focus mode set by hand stays until changed. Each switch between the two plays NVDA's sound, recorded in the NVDA feed as `(sound: focus mode)` / `(sound: browse mode)`
- `preset.BrowseField`, `preset.BrowseCategory`, `preset.BrowseReason`, `preset.NVDABrowseCategory`, `preset.NVDABrowseEnter`, `preset.NVDABrowseExit` and `preset.NVDAShouldPassThrough`: NVDA's browse mode wording and switching rules
- `DefaultInitialPrompt` explains browse mode's keys and switching to a preset that allows the `Browse` mode

### Changed
- Entering browse mode puts NVDA's reading cursor where focus is; switching tabs or loading another document starts it at the top

## [0.24.0] - 2026-11-27

### Added
- A `nvdaChangeMode` action (`action.TypeNVDAChangeMode`, payload `action.NVDAChangeMode`) that sets the simulated NVDA's mode: `Focus` (the default, also for an empty `mode`), `Browse`, `One-key pass-through`, `Speech`, `Sleep`, `Input help`, `Review` or `Native selection` (`action.NVDAMode`, with `action.NVDAModes` and `action.ResolveNVDAMode`). Any mode but `Focus` turns VoiceOver off, since VoiceOver has no such modes: from the switch on, only what NVDA says is recorded, as NVDA's alone, until the mode is `Focus` again. What was said before the switch keeps both readers. Only the mode and VoiceOver are simulated so far: NVDA goes on speaking as in focus mode, and the agent is told so
- `session.NVDAMode(b)` and `State.NVDAMode`: the simulated NVDA's mode, filled each turn with `State.Announcement`
- Every turn VoiceOver is off, `DescribeAnnouncement` says so first (`VoiceOver is off because NVDA's mode is set to "Browse", not "Focus". Set it back to "Focus" with nvdaChangeMode to hear VoiceOver again.`), then what VoiceOver said before it was turned off, if anything, then NVDA's feed in full
- `Preset.NVDAModes`: the modes a preset's `nvdaChangeMode` may set (nil: all of them; it must include `Focus`), with `preset.AllowedNVDAModes`. `preset.Check` refuses the others and `preset.Schema` doesn't offer them
- `action.IsScreenReader`, which tells the screen-reader action apart from the page actions

### Changed
- `Blind()` allows `nvdaChangeMode`, with every mode but `Sleep` and `Speech`: both silence NVDA, which, with VoiceOver off, would leave a blind user with no speech at all
- `Default()` and `Full()` leave out `nvdaChangeMode`, as they hear no screen reader, so `Full()` is now everything but that action. `preset.Validate` refuses `nvdaChangeMode` for a preset that doesn't perceive the focused element
- `DefaultInitialPrompt` explains `nvdaChangeMode` and the modes the preset allows, only for a preset that allows it

## [0.23.0] - 2026-11-27

### Added
- `preset.AnnounceNVDA(cur, prev)`: a focus announcement in NVDA's own wording and order, taken from NVDA's source (its role and state labels and speech rules) and from how Chrome exposes each ARIA role to it on Windows. The order is name, role, value, states, description, keyboard shortcut (`aria-keyshortcuts`), position, level. Its words include "edit", "check box", "checked" / "not checked" / "half checked" (radios too), "toggle button" with "pressed" / "not pressed", "menu button" with "subMenu" / "opens dialog" / "opens list", "combo box" for a native `<select>` too, "unavailable", "invalid entry", "has auto complete", "tool bar", "tree view", "graphic", and "main landmark" / "navigation landmark" / … for landmarks. It doesn't speak the role of a named option, menu item or tree item, says a tree item's level first when it changes, and says nothing for unnamed groupings, list items, rows and cells it passes through. NVDA has one English locale, so it takes no `Language`

### Changed
- The NVDA feed now uses NVDA's wording and order everywhere, from `AnnounceNVDA`, instead of VoiceOver's. The VoiceOver feed is unchanged. `preset.AnnounceAll` merges the two by aligning them, so an item both say (a name, a position, a live region's text) is one item for both, and a word only one of them uses is marked for that one
- The NVDA feed no longer says "selected" on arriving at a selected option, tree item or menu item, as NVDA's state rules leave it out on focus; it still says "selected" when the item becomes selected, and "not selected" as before
- `DefaultInitialPrompt` tells the agent that the two screen readers word things differently, and that a difference in wording alone isn't a finding

## [0.22.0] - 2026-11-27

### Added
- The NVDA feed now says "not selected" for a selectable item that isn't selected, as NVDA's own state rules do: an option, tree item, row, grid cell or column / row header whose `aria-selected` is false, and an option with no `aria-selected` at all (as documented for NVDA). It is said when focus (or the active descendant) lands on the item, and when the item is deselected while focused (e.g. Space in a multi-select list), whether or not the list is multi-selectable. The VoiceOver feed is unchanged: VoiceOver says nothing for an unselected item, so deselecting an option used to be silent in both feeds, which made correct `aria-selected="false"` markup look unannounced
- `preset.AnnounceAll(cur, prev, language)`: `Announce` for both screen readers, as `[]Announcement` marked with who says each item. `Announce` still returns VoiceOver's feed

### Changed
- `DefaultInitialPrompt` tells the agent about NVDA's "not selected", and that VoiceOver's silence for an unselected item isn't a defect

## [0.21.0] - 2026-11-24

### Added
- A second screen reader, NVDA, next to the VoiceOver one. The blind preset, and any preset that perceives the focused element, hears both every turn. The two feeds are the same except for one thing: in a live region, nodes replaced by nodes with identical text (e.g. a re-render that remounts every message in a chat log) are spoken by NVDA and not by VoiceOver, since NVDA in Chrome reads every node inserted into a live region while VoiceOver skips a change whose text is identical. Such an item is spoken like any other addition: the added text, or the whole `aria-atomic` element. Setting a text node to the same value stays silent in both. Both feeds use the VoiceOver-modelled wording
- `preset.Announcement` (`Text`, `VoiceOver`, `NVDA`): one spoken item and which screen readers spoke it, with `preset.VoiceOverSaid` and `preset.NVDASaid`, which give each feed

### Changed
- **Breaking:** `State.Announcement` is now `[]preset.Announcement` instead of `[]string`, one ordered list with each item marked with who spoke it, and `session.TakeAnnouncements` returns `[]preset.Announcement`. Use `preset.VoiceOverSaid(s.Announcement)` for the old `[]string`
- `DescribeAnnouncement` renders VoiceOver's feed (`VoiceOver said, in order:`), then NVDA's: `NVDA said the same.` when it did, otherwise its full list. When neither said anything, it says `VoiceOver and NVDA said nothing this turn.` instead of `The screen reader said nothing this turn.`
- `DefaultInitialPrompt` tells the agent it hears two screen readers and how they differ, and that content repeated only in the NVDA feed is a real finding. Everything it says about screen readers and the focused element now comes from a new `{screen_reader}` placeholder (`agent.PlaceholderScreenReader`), filled only for a preset that perceives the focused element, so the Default and Motor agents are no longer told about screen readers they don't hear

## [0.20.0] - 2026-11-21

### Added
- `agent.StartSession(request, preset)`, which opens an aclio-go session for a whole task, with the agent's tools and the preset's response schema fixed as for a single turn, and `InitialRequest.Session` / `SubsequentRequest.Session`, which run a turn on it. With a session, `SubsequentRequest.SessionID` isn't needed. Close it with `aclio.CloseSession`

### Changed
- `Run` and `Loop` run a whole task on one session. With Claude, one `claude` process serves every turn instead of a new process resuming the conversation each turn, so later turns skip the process start and transcript reload; if the process dies, the conversation is resumed in a new one. With Codex, each turn is still a run resuming the previous thread. `Result`'s cost and tokens are still summed over every turn, each turn counting only its own
- Requires aclio-go v0.13.0

## [0.19.0] - 2026-11-21

### Added
- The screen reader now speaks live regions, as a real one does: what the page announces without moving focus, such as search result counts ("3 results available", "No matching users or groups."), "Saved" toasts and form errors. They go into `State.Announcement` in order with the focus announcements, as the text alone. A live region is an element with `aria-live="polite"` / `"assertive"` or the role `status` / `log` (polite) or `alert` (assertive), inherited from the nearest ancestor that sets one; an explicit `aria-live` wins over the role. Only a change `aria-relevant` covers (by default `additions text`) that changes what is rendered is spoken: with `aria-atomic` (true by default for `alert` and `status`) as the whole region, otherwise as the change alone. Changes in one region from one task are spoken once. Hidden content, blank text, `aria-live="off"` and regions inserted already filled stay silent, except an inserted, revealed or newly assigned `alert`. So does replacing text with identical text, compared exactly, so a repeat an app forces with an NBSP or a thin space is spoken. A known limit: a removed node's CSS can't be read, so removing stylesheet-hidden text from a region whose `aria-relevant` lists `removals` is spoken. A region under `aria-busy="true"` is silent and is spoken once, whole, when it stops being busy. Each announcement is capped at 1024 characters. Only the active tab's main frame is heard: background tabs and iframes are silent. Nothing changes for presets that don't perceive the focused element

### Changed
- `DefaultInitialPrompt` tells the agent that the screen reader also speaks messages the page announces without moving focus

## [0.18.1] - 2026-11-21

### Fixed
- In the network log's default (`failures`) mode, a request whose error response was recorded and that then failed (e.g. midway through its body) now gets its `requestfailed` record with the response's `id`, as in `all` mode, instead of a new one
- A response body fetch that times out now keeps its place in the body queue until it actually ends, so `NetworkLogOpts.QueueSize` also caps fetches still hanging after their timeout. Before, each one freed its place at once, so fetches stuck on a slow server could pile up without limit

## [0.18.0] - 2026-11-21

### Added
- A network log. `Run` writes the browser's failed network requests to `{stamp}-{name}-network.jsonl` in the debug dir, as it happens, with the console log's guarantees: unbuffered, so it survives the process being killed; best-effort; never seen by an agent; Chromium and Firefox. By default it records a `response` for every status of 400 or above, with allowlisted headers and `ttfbMs`, and a `requestfailed` for every request that got no response, with `failure` and `aborted`, from every tab, popup, worker and service worker. For a text error response (`text/*`, JSON, XML, `+json` / `+xml`), the first 8 KiB of the body follow in a `responsebody` record with the same `id`. Bodies are fetched off Playwright's dispatch goroutine, through a bounded queue (64, 5 s per body), so a slow body never holds anything up: past the queue, a response gets `bodySkipped`. `Close` gives queued bodies 2 s to arrive, and `closed` reports how many were still `pending`. A fetch cancelled because its page navigated away isn't reported by Playwright, so it isn't logged
- `Options.NoNetworkLog`, to turn the network log off, and `Options.NetworkLogAll`, to record every request too: a `response` for every response and a `finished` record with `durationMs` for every request
- `session.Opts.NetworkLog` (the log's absolute path; `""` keeps none) and `session.Opts.Network` (`session.NetworkLogOpts`: `Mode` (`session.NetworkLogFailures` or `session.NetworkLogAll`), `BodyCap`, `BodyTimeout`, `QueueSize`, `Headers`, `RequestBodyURLs`, `FieldCap`, `MaxBytes`), with `session.DefaultNetworkLogBodyCap`, `DefaultNetworkLogBodyTimeout` and `DefaultNetworkLogQueueSize`
- Headers are recorded only from an allowlist: `content-type`, `content-length`, `location`, anything with `trace`, `request-id` or `correlation` in its name, plus `NetworkLogOpts.Headers`. `Authorization`, `Proxy-Authorization`, `Cookie`, `Set-Cookie`, `X-Api-Key` and `X-Auth-Token` are never recorded. Request bodies are recorded only for URLs matching `NetworkLogOpts.RequestBodyURLs`

### Changed
- URLs in the console log are now redacted too, like the network log's: the values of sensitive query and fragment parameters (`code`, `state`, `token`, `access_token`, `password`, `secret`, `api_key`, `signature`, `session`, any name containing `token` or `secret`, …) become `REDACTED`
- The console log and the network log share their tab ids, tab records (`pageopen`, `pageclose`, `navigation`, `active`, `crash`) and `turn` markers; `session.LogTurn` writes to both

## [0.17.0] - 2026-11-21

### Added
- A console log. `Run` writes every console message (all levels, from pages, workers and service workers), uncaught page error and page crash to `{stamp}-{name}-console.jsonl` in the debug dir, as JSON Lines, from the moment the browser opens until it closes. It covers every tab, including inactive tabs and tabs the page opens by itself, and also records tabs opening and closing, main-frame navigations, the active tab changing, and one `turn` marker per snapshot. Each record carries `time` (UTC), `stamp` (matching the per-turn dump names) and `kind`, plus a stable `tab` id and the `page` URL where it applies. Each record is written straight to the file, unbuffered, so it survives the process being killed. Text, error names, messages, stacks and URLs are capped at 16 KiB each (flagged `truncated`), and the file at 50 MiB: past it, one `dropped` record is written and every later record is only counted, in the final `closed` record. It is best-effort and never fails a run. No agent sees it, whatever its preset. Works on Chromium and Firefox
- `Options.NoConsoleLog`, to turn the console log off
- `session.Opts.ConsoleLog` (the log's absolute path; `""` keeps none), `session.Opts.ConsoleLogFieldCap` and `session.Opts.ConsoleLogMaxBytes`, with `session.DefaultConsoleLogFieldCap` and `session.DefaultConsoleLogMaxBytes`, for callers that open the browser themselves
- `session.LogTurn(b, n)`, which writes a turn marker to the console log, or does nothing when there is none

## [0.16.0] - 2026-11-18

### Added
- Screen reader announcements. `State.Announcement` is everything a screen reader said since the previous turn, one spoken item per string, in order, e.g. `main`, `Prefs`, `form`, `Sort by`, `group`, `Ascending`, `selected`, `radio button`, `1 of 2`. Like a real screen reader, it speaks only about what happened. When focus moves, it says the context focus has just entered (landmarks, groups, … not shared with the previous focus), then the element (name, value, states, role, position, description), then its active descendant. When focus stays on the same element, it says only what changed (the new value, the states it gained, e.g. `checked` after Space, or the new item when arrowing through a listbox). Otherwise it says nothing. The wording is modelled on VoiceOver ("edit text", "pop-up button", "dimmed", "heading level 2")
- `preset.Language`, a string-based enum for the announcement's wording: `preset.LanguageEnUS` (`"en-US"`, the default: "checkbox", "checked") and `preset.LanguageEnGB` (`"en-GB"`: "tick box", "ticked"), with `preset.Languages`, `preset.ResolveLanguage` and `preset.DefaultLanguage`. Set it on the new `Preset.Language`; `preset.Validate` refuses an unsupported one
- `preset.Announce(cur, prev, language)`, which builds one announcement from the element focused now and the one focused just before
- `session.StartAnnouncing(b, language)` and `session.TakeAnnouncements(b)`, which record what a screen reader says as it happens and hand it over, emptying the store. The page queues the element focused at every `focusin`, and at every change to the focused element or its active descendant (`input`, `change`, and the attributes a screen reader announces). Go turns each into an announcement in the background as the page signals, after each action `Perform` runs, and when the announcements are taken. So a batch of actions (Tab, Tab, Space, …) is heard step by step, and so are changes the page makes by itself, such as a dialog taking focus. Switching tabs announces where focus is in the new tab. `Run` and `Loop` start it for a preset that perceives the focused element, and each snapshot takes what was said into `State.Announcement`. Chromium only. Focus inside iframes isn't heard yet
- `preset.DescribeAnnouncement`, which renders `State.Announcement` for the agent, one item per line, or says the screen reader said nothing
- `PosInSet` / `SetSize` on `FocusedElement` and `ActiveDescendant` (`posInSet` / `setSize`): the position a screen reader announces ("2 of 5"). They come from `aria-posinset` / `aria-setsize` when the page sets them, otherwise they are counted from the DOM (radios with the same name in the same form, or visible siblings with the same role), since Chromium's accessibility tree doesn't report them. `aria-posinset` and `aria-setsize` are gone from `Aria`
- `NodeID` on `FocusedElement` and `ActiveDescendant`: Chromium's id for the element's DOM node, which tells whether focus moved. It isn't part of the JSON

### Changed
- `Blind()` is now told only what a screen reader said (`DescribeAnnouncement`), plus the open tabs, instead of the focused element as JSON. The raw fields stay in `State.Focused`, and `DescribeFocused` still renders them for custom presets. `DefaultInitialPrompt` explains the announcement to the agent
- `session.Focused` now reads the focused element and its accessibility node in one go, so a page that moves focus mid-read can no longer mismatch them

## [0.15.1] - 2026-11-18

### Fixed
- The focused element's `role` (and its active descendant's) no longer leaks Chromium's internal role names, such as `Date` for a date input. Where Chromium gives one of its own roles instead of an ARIA one, the nearest ARIA role is reported: `textbox` for the date and time inputs (`date`, `time`, `datetime-local`, `month`, `week`), `button` for `<summary>` and `<input type=color>`, and `generic` for elements with no corresponding ARIA role (`<label>`, `<abbr>`, `<video>`, `<audio>`, `<canvas>`, `<iframe>`, `<object>`, `<embed>`). An internal role not in this mapping is left out rather than guessed

## [0.15.0] - 2026-11-18

### Changed
- `preset.FocusedElement.DescribedBy` and `preset.ActiveDescendant.DescribedBy` are now `Description` (`description` in JSON), the accessible description from Chromium's own accessibility tree, the one a screen reader reads after the rest. It is the text of the `aria-describedby` targets (even hidden ones), else `aria-description`, else a `title` the name didn't already use, so a button with text and `title="Saves the draft"` now has that description, and `aria-description` is no longer ignored. It used to be worked out by our own JS from `aria-describedby` only. `aria-description` is gone from `Aria`. `DefaultInitialPrompt` explains `description` to the agent

## [0.14.0] - 2026-11-18

### Removed
- `preset.FocusedElement.Legend` and the `legend` field of the focused-element view. A fieldset's `<legend>` is in `Context`, as the `group` it names (e.g. `{"role":"group","name":"Sort by"}`), the way a screen reader gets it

## [0.13.0] - 2026-11-18

### Added
- `preset.FocusedElement.Context` and `preset.ContextItem`: the focused element's ancestors in Chromium's own accessibility tree, outermost first, as `{role, name}`. These are the landmarks, groups, lists, tables and dialogs a screen reader announces as context when focus moves into them, e.g. `main`, `form` "Prefs", then `group` "Sort by" for a radio in a fieldset, or `banner`, `navigation` "Primary", `list`, `listitem` for a nav link. Generic wrappers, ignored nodes and the document itself are left out. A screen reader announces only the contexts focus has just entered; `Context` has the whole chain every turn. The active descendant has no `Context` of its own (its context is the focused container). `DefaultInitialPrompt` explains `context` to the agent

## [0.12.0] - 2026-11-18

### Added
- `preset.AXState.Ignored` and `IgnoredReasons`: whether Chromium's accessibility tree leaves the element out, so a screen reader announces nothing for it, and why (Chromium's reason names, e.g. `ariaHiddenElement`, `ariaHiddenSubtree`, `notRendered`). An ignored element is reported as only `{"ignored": true, "ignoredReasons": [...]}`, with no role, name, text or other fields. Chromium never leaves out the element that has focus, even inside `aria-hidden` (it exposes it so a screen reader can announce it), so in practice this shows up on an `ActiveDescendant`: a listbox pointing at an `aria-hidden` or `display:none` item. `DefaultInitialPrompt` explains `ignored` to the agent

### Changed
- An ignored active descendant used to come back with no role or name but with its DOM text and attributes, which looked like an announced item with no name. It is now reported as ignored, with its reasons
- `aria-hidden` is gone from `Aria`. When it takes effect, `ignored` and its reasons show it; on the focused element Chromium disregards it, so a screen reader never gets it

## [0.11.0] - 2026-11-18

### Added
- `preset.AXState`, an element's states and properties as Chromium's own accessibility tree reports them, embedded in `FocusedElement` and `ActiveDescendant` (so its fields sit at their top level in JSON): `checked` and `pressed` (`"true"`, `"false"` or `"mixed"`), `selected`, `expanded`, `disabled`, `readOnly`, `required`, `invalid` (`"true"`, `"grammar"` or `"spelling"`), `level`, `hasPopup`, `multiselectable`, `orientation`, `valueMin`, `valueMax`, `valueText`, `autocomplete`, `keyShortcuts`, `roleDescription` and `modal`. Native and ARIA markup give the same states (a native indeterminate checkbox and `aria-checked="mixed"` are both `checked: "mixed"`), and they reflect what the user did. Chromium leaves `required` out for some controls (e.g. a required checkbox), so the DOM's `required` / `aria-required` stands in then. `DefaultInitialPrompt` explains the states to the agent

### Changed
- `Checked` is now a `*string` (`"true"`, `"false"` or `"mixed"`) instead of a `*bool`, and covers `aria-checked` as well as native checkboxes and radios. `Selected`, `Disabled`, `ReadOnly` and `Required` now come from the accessibility tree, so they cover ARIA too (`aria-selected`, `aria-disabled`, …)
- `Aria` keeps only the aria-* attributes no other field covers (e.g. `aria-current`, `aria-valuetext`, `aria-setsize` / `aria-posinset`, `aria-controls`), which the accessibility tree doesn't report. Those it covers (`aria-label`, `aria-labelledby`, `aria-describedby`, `aria-activedescendant`, `aria-valuenow`, `aria-checked`, `aria-expanded`, …) are gone from it

### Removed
- `preset.FocusedElement.Indeterminate` and `preset.ActiveDescendant.Indeterminate`: a mixed checkbox is now `checked: "mixed"`

## [0.10.0] - 2026-11-18

### Added
- `preset.ActiveDescendant.Value`, following the same rules as `FocusedElement.Value`

### Changed
- The focused element's `value` now comes from Chromium's own accessibility tree, like `role` and `name`: it is the value a screen reader announces. That is the text typed into a field (masked for a password), a drop-down `<select>`'s selected text (`Large`, not its option's `value` attribute), or a slider's, spinbutton's or progress bar's number, written out (e.g. `"7"`). It is omitted when the element has none: an empty field, a checkbox, a radio, a button or a link, so a checkbox's meaningless `"on"` and a button's `""` are gone. `DefaultInitialPrompt` explains `value` to the agent
- `selectedText` is now set only for a list-style `<select>` (`multiple`, or `size` > 1), which has no value in the accessibility tree. For a drop-down `<select>` it repeated `value` and is gone

## [0.9.0] - 2026-11-18

### Added
- `preset.FocusedElement.Name` / `NameSources` and `preset.ActiveDescendant.Name` / `NameSources`, read from Chromium's own accessibility tree like `Role`. `name` is the one accessible name a screen reader announces, as Chromium computes it in the spec's order of precedence (`aria-labelledby`, `aria-label`, a `<label>`, contents, `title`, `placeholder`, …); `""` means the element has no accessible name. `nameSources` lists every source that had a value, in that order, as `{from, value, superseded}`, so it shows where the name came from and what it outranked (e.g. `{"from":"labelfor","value":"Asc"}`, then `{"from":"title","value":"t","superseded":true}`). Both are omitted when the element is left out of the accessibility tree
- `preset.NameSource`
- `DefaultInitialPrompt` explains `role`, `name` and `nameSources` to the agent

### Removed
- `preset.FocusedElement.Label`, `LabelledBy`, `Title` and `Placeholder`, and `preset.ActiveDescendant.LabelledBy`. Each one's value is in `NameSources` whenever it is present (`labelfor` / `labelwrapped`, `aria-labelledby`, `title`, `placeholder`), outranked or not

## [0.8.0] - 2026-11-18

### Removed
- `preset.FocusedElement.Tag`, `preset.FocusedElement.Type` and `preset.ActiveDescendant.Tag`, and the `tag` / `type` fields of the focused-element view (e.g. in the `Blind` preset). A screen reader is never given an element's tag name or input type, only its role, which `Role` now carries. Some native elements that used to be told apart by tag or type now look the same, as they do to a screen reader: every text-like input is `textbox`, for example. On blind runs the full DOM is still saved to the debug dir

## [0.7.0] - 2026-11-18

### Changed
- The focused element's `role` (and its active descendant's) is now the computed role, read from Chromium's own accessibility tree: the one a screen reader is given. It is the explicit `role` attribute when valid, otherwise the element's implicit role (a `<button>` is `button`, a radio input `radio`, a `<select>` `combobox`, a plain `<div>` `generic`). It used to be only the raw `role` attribute, so native elements had none. An invalid role token is skipped as browsers do (`role="bogus button"` is `button`), and a focusable `role="presentation"` is `generic`. `role` is omitted when the element is left out of the accessibility tree. Nothing else in the focused-element view changes
- `session.Focused` now needs Chromium and returns an error on Firefox, since the roles come from Chromium's accessibility tree

## [0.6.0] - 2026-11-18

### Changed
- `Run` and `Loop` refuse Firefox for a preset that perceives the focused element (e.g. `Blind`). Its screen-reader view is to come from Chromium's own accessibility tree, which Firefox doesn't expose. `Run` refuses before creating any directory or launching the browser; `Loop` refuses before the first turn. Presets that don't perceive the focused element (`Default`, `Full`, `Motor`) still run on Firefox

## [0.5.0] - 2026-11-18

### Added
- When the preset doesn't perceive the DOM (e.g. `Blind`), `Run` and `Loop` still save the DOM at each snapshot, before the first turn and after every turn, to the agent's debug dir, out of the agent's reach. The file is named `{stamp}-{name}-dom.html` like aclio-go's own debug dumps (local time, millisecond precision, the normalised run name), so it sorts among them in order, and is formatted exactly like a perceived DOM snapshot. The debug dir is `{WorkingDir}/debug` unless you set `ClaudeOpts.TempDir` / `CodexOpts.TempDir`. Writing it is best-effort, like the CLI's dumps: a failure never fails the run. Presets that perceive the DOM are unchanged
- `session.WriteDOM`, which writes the active tab's DOM to a path, formatted exactly as `Snapshot` formats it

## [0.4.0] - 2026-11-17

### Added
- `preset.FocusedElement` reports native labelling and state: `Label` (the text of its `<label>`s, `for=` or wrapping), `Legend` (the nearest enclosing fieldset's `<legend>`), `SelectedText` (a `<select>`'s selected options) and `Checked`, `Indeterminate`, `Selected`, `Disabled`, `Required` and `ReadOnly`. `ActiveDescendant` gets the same states. States come from the live DOM properties, so they reflect what the user did. `Checked` and `Selected` are `*bool` and set only on checkboxes, radios and `<option>`s, where `false` means unchecked or unselected; the other flags are omitted when false. `DefaultInitialPrompt` explains the new fields to the agent

### Fixed
- The focused-element view (e.g. in the `Blind` preset) no longer shows a natively labelled control as unnamed and stateless: a radio with a `<label for>` and `checked` used to come back with no name and no checked state, because only text content, `aria-labelledby` and `aria-*` attributes were read
- A focused `<select>` no longer reports every option as its `text`; what is chosen is in `SelectedText`

## [0.3.0] - 2026-11-14

### Changed
- `goTo` (and `action.ValidateURL`) now allows `about:blank`, an empty page, as well as http(s) and relative URLs. Only exactly `about:blank` is allowed: every other `about:` page (e.g. Firefox's `about:config`) is still refused, as are `javascript:`, `file:`, `data:` and every other scheme. A relative `goTo` still needs an http(s) page to resolve against. The `goTo` action's schema description now mentions `about:blank`

## [0.2.0] - 2026-11-14

### Changed
- Claude's agent now gets the Grep tool as well as Read, both limited to its working directory (`Grep(./**)` alongside `Read(./**)`), so it can find what it needs in a large DOM snapshot before reading around it. As before, the agent's tools are fixed whatever the request asks for. `DefaultInitialPrompt` now tells the agent to grep a large DOM first, then read in chunks around the matches. Codex is unchanged (read-only sandbox)

## [0.1.3] - 2026-11-14

### Fixed
- DOM snapshots are formatted again, with each element on its own indented line (via `github.com/yosssi/gohtml`). Pages often come back from the browser as a few enormous lines, which the agent couldn't read by line range: Claude's `Read` tool cuts long lines short, so most of such a page was invisible to it. Whitespace inside text (e.g. in `<pre>`) may be re-indented; the structure is unchanged

## [0.1.2] - 2026-11-14

### Changed
- Bumped `github.com/agenticcliorchestra/aclio-go` from v0.11.3 to v0.12.0. No API changes here, and the agent's log output is unchanged. aclio-go's new event handlers work through the existing `Request.Agent`: set `Agent.EventHandlerFactory` to filter or rewrite the agent's log lines. Each agent turn is a separate CLI run, so the factory is called once per turn, not once per task

## [0.1.1] - 2026-11-14

### Changed
- Bumped `github.com/agenticcliorchestra/aclio-go` from v0.11.0 to v0.11.3, which parses Claude's stream events into typed events internally. No API changes; the agent's log output is unchanged except that a malformed Claude `init` event is now logged raw instead of as the `[system] init` marker

## [0.1.0] - 2026-11-12

### Added
- Module `github.com/agenticcliorchestra/aclio-go-browser`, depending on `github.com/agenticcliorchestra/aclio-go` v0.11.0
- `browser.Run` — one call does a whole task: checks the request before touching the disk or launching anything, resolves the dirs, opens the browser and the `StartURLs` (one tab each), runs the agent turn by turn until it reports the task done or `MaxTurns` (default 50, `ErrTurnLimit`) is reached, and always closes the browser. `Request` takes the task, an optional `Preset` (default `preset.Default()`), the agent's `aclio.Request` (provider, model, name, streaming, `LogWriter`, `Stderr`, …) and optional prompt templates (ours by default). `Result` reports `Completed`, `Answer`, `Turns`, `SessionID`, `Dirs` and the cost and tokens summed over every turn, filled in as far as the run got even on error
- `browser.Loop` (the same loop on a browser the caller opens and closes) and `browser.Perform` (every action goes through `preset.Check`; the first refused one is reported back as `refused: <reason>` and stops the batch)
- `session` package — one live browser and the only package that talks to Playwright: `Open` (Chromium or Firefox; a persistent context with `UserDataDir`, otherwise one with no profile dir at all; Playwright video always recorded; options checked before launching) and `Close`; `Perform` (validates every action, stops at the first failure, reports failures as reasons rather than errors, waits for the load event after page actions); `Snapshot` (captures only what the preset perceives, writing no files for a preset that perceives no screenshot or DOM); `Tabs`, `Focused` and `Navigate`. Artifacts are reached only through an `os.Root`, so names and symlinks can't escape the artifacts dir; creates are exclusive; `readArtifact` refuses binary files and files over 1 MB. A relative `goTo` must resolve to http(s). No package-level state
- `agent` package — the agent's side of each turn: `Initial` and `Subsequent` (the prompt template is required; `DefaultInitialPrompt` / `DefaultSubsequentPrompt` are ours), `RenderInitial` / `RenderSubsequent`, `ResponseSchema`, `Response` (`taskComplete`, `actions`, `answer`), exported placeholder constants (a template may use any subset; unknown placeholders are an error), and `DefaultExamples` / `ExamplesFor` / `RenderExamples`, with examples filtered by `preset.Check`. The agent's tools are fixed whatever the request asks for: Claude gets only `Read(./**)` and Codex a read-only sandbox, and snapshot paths outside the agent's working dir fail the turn
- `action` package — every action an agent may request (`click`, `doubleClick`, `hover`, `mouseDown`, `mouseUp`, `scroll`, `type`, `fill`, `press`, `wait`, `goTo`, `tabOpen`, `tabSwitch`, `tabClose`, `javascript`, `screenshot`, `createArtifact`, `readArtifact`, `listArtifacts`) as a `{type, data}` union with one payload shape per type and camelCase JSON throughout; a shared `Target` (CSS selector or viewport point); `Schema` for any mix of types under a `Targeting`; `Validate`, which every caller should run before performing an action (target shape, wait bounds, http(s)-only `goTo` URLs, plain artifact file names that can't escape their directory); `CheckTargeting`; `Compact`. Artifacts are create-only: no action edits, overwrites or deletes one
- `preset` package — the public `Preset` type (actions, targeting, perception, state description) with `Validate`, `Schema`, `Allows`, `Check`, `UsesArtifacts` and `WithArtifacts`; built-ins `Default` (everything in-browser, including javascript), `Full` (`Default` plus the artifact actions), `Blind` and `Motor` (keyboard only), each returned fresh; page-state types (`State`, `Tab`, `FocusedElement`) and reusable `Describe*` renderers with `Combine`
- `engine` package — the string-based `Browser` enum (`Chromium`, `Firefox`; zero value means `Chromium`) with `All` and `Resolve`; re-exported from the root package as `browser.Browser`, `browser.Chromium` and `browser.Firefox`
- `Options` and `ResolveDirs`. `Browser` selects Chromium (default) or Firefox. `WorkingDir`, `ArtifactsDir` and `UserDataDir` are optional `*string`; `Headed` is off by default; `Viewport` is an optional `*Size`, nil meaning `DefaultViewport()` (1280x720). `Size` is re-exported from `session`. A nil `WorkingDir` creates `aclio-go-browser-{UTC timestamp}-{random}` under the system temp dir, so the names sort chronologically. A nil `ArtifactsDir` means `{WorkingDir}/artifacts`, created on the first write. A nil `UserDataDir` means an anonymous, non-persistent session with no profile directory. Every run keeps Playwright's video recording in the working dir. Nothing a run writes is ever deleted
- `browserinstall` package — opt-in `Ensure` that installs the Playwright driver and the requested browsers (Chromium by default, Firefox on request, never WebKit) only when missing (`playwright-go` v0.6401.0), with optional Linux system deps. Calls are serialised, and it never redirects the caller's global `log` output
- `README.md`
- MIT `LICENSE`
- CI: PR checks (Go build, vet + test, changelog and version validation) and a post-merge release pipeline (git tag, GitHub release with the version's changelog entry, Go proxy trigger)

[0.405.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.405.0...v0.405.1
[0.405.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.404.0...v0.405.0
[0.404.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.403.5...v0.404.0
[0.403.5]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.403.4...v0.403.5
[0.403.4]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.403.3...v0.403.4
[0.403.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.403.2...v0.403.3
[0.403.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.403.1...v0.403.2
[0.403.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.403.0...v0.403.1
[0.403.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.402.1...v0.403.0
[0.402.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.402.0...v0.402.1
[0.402.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.401.0...v0.402.0
[0.401.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.400.1...v0.401.0
[0.400.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.400.0...v0.400.1
[0.400.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.399.2...v0.400.0
[0.399.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.399.1...v0.399.2
[0.399.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.399.0...v0.399.1
[0.399.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.398.1...v0.399.0
[0.398.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.398.0...v0.398.1
[0.398.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.397.1...v0.398.0
[0.397.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.397.0...v0.397.1
[0.397.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.396.2...v0.397.0
[0.396.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.396.1...v0.396.2
[0.396.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.396.0...v0.396.1
[0.396.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.395.2...v0.396.0
[0.395.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.395.1...v0.395.2
[0.395.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.395.0...v0.395.1
[0.395.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.394.0...v0.395.0
[0.394.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.393.1...v0.394.0
[0.393.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.393.0...v0.393.1
[0.393.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.392.0...v0.393.0
[0.392.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.391.0...v0.392.0
[0.391.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.390.0...v0.391.0
[0.390.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.389.0...v0.390.0
[0.389.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.388.0...v0.389.0
[0.388.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.387.1...v0.388.0
[0.387.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.387.0...v0.387.1
[0.387.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.22...v0.387.0
[0.386.22]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.21...v0.386.22
[0.386.21]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.20...v0.386.21
[0.386.20]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.19...v0.386.20
[0.386.19]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.18...v0.386.19
[0.386.18]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.17...v0.386.18
[0.386.17]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.16...v0.386.17
[0.386.16]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.15...v0.386.16
[0.386.15]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.14...v0.386.15
[0.386.14]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.13...v0.386.14
[0.386.13]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.12...v0.386.13
[0.386.12]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.11...v0.386.12
[0.386.11]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.10...v0.386.11
[0.386.10]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.9...v0.386.10
[0.386.9]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.8...v0.386.9
[0.386.8]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.7...v0.386.8
[0.386.7]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.6...v0.386.7
[0.386.6]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.5...v0.386.6
[0.386.5]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.4...v0.386.5
[0.386.4]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.3...v0.386.4
[0.386.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.2...v0.386.3
[0.386.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.1...v0.386.2
[0.386.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.386.0...v0.386.1
[0.386.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.385.1...v0.386.0
[0.385.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.385.0...v0.385.1
[0.385.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.384.0...v0.385.0
[0.384.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.383.0...v0.384.0
[0.383.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.382.4...v0.383.0
[0.382.4]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.382.3...v0.382.4
[0.382.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.382.2...v0.382.3
[0.382.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.382.1...v0.382.2
[0.382.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.382.0...v0.382.1
[0.382.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.381.0...v0.382.0
[0.381.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.380.0...v0.381.0
[0.380.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.379.0...v0.380.0
[0.379.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.378.0...v0.379.0
[0.378.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.377.1...v0.378.0
[0.377.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.377.0...v0.377.1
[0.377.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.376.0...v0.377.0
[0.376.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.375.0...v0.376.0
[0.375.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.374.0...v0.375.0
[0.374.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.373.1...v0.374.0
[0.373.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.373.0...v0.373.1
[0.373.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.372.0...v0.373.0
[0.372.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.371.1...v0.372.0
[0.371.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.371.0...v0.371.1
[0.371.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.370.1...v0.371.0
[0.370.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.370.0...v0.370.1
[0.370.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.369.0...v0.370.0
[0.369.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.368.0...v0.369.0
[0.368.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.367.0...v0.368.0
[0.367.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.366.0...v0.367.0
[0.366.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.365.0...v0.366.0
[0.365.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.364.0...v0.365.0
[0.364.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.363.0...v0.364.0
[0.363.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.362.0...v0.363.0
[0.362.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.361.0...v0.362.0
[0.361.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.360.1...v0.361.0
[0.360.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.360.0...v0.360.1
[0.360.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.359.0...v0.360.0
[0.359.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.358.0...v0.359.0
[0.358.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.357.0...v0.358.0
[0.357.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.356.0...v0.357.0
[0.356.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.355.0...v0.356.0
[0.355.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.354.0...v0.355.0
[0.354.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.353.0...v0.354.0
[0.353.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.352.0...v0.353.0
[0.352.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.351.0...v0.352.0
[0.351.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.350.0...v0.351.0
[0.350.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.349.0...v0.350.0
[0.349.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.348.0...v0.349.0
[0.348.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.347.0...v0.348.0
[0.347.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.346.0...v0.347.0
[0.346.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.345.0...v0.346.0
[0.345.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.344.1...v0.345.0
[0.344.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.344.0...v0.344.1
[0.344.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.343.0...v0.344.0
[0.343.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.342.0...v0.343.0
[0.342.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.341.0...v0.342.0
[0.341.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.340.0...v0.341.0
[0.340.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.339.0...v0.340.0
[0.339.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.338.0...v0.339.0
[0.338.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.337.0...v0.338.0
[0.337.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.336.1...v0.337.0
[0.336.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.336.0...v0.336.1
[0.336.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.335.0...v0.336.0
[0.335.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.334.1...v0.335.0
[0.334.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.334.0...v0.334.1
[0.334.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.333.0...v0.334.0
[0.333.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.332.0...v0.333.0
[0.332.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.331.1...v0.332.0
[0.331.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.331.0...v0.331.1
[0.331.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.330.3...v0.331.0
[0.330.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.330.2...v0.330.3
[0.330.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.330.1...v0.330.2
[0.330.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.330.0...v0.330.1
[0.330.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.329.1...v0.330.0
[0.329.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.329.0...v0.329.1
[0.329.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.328.0...v0.329.0
[0.328.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.327.0...v0.328.0
[0.327.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.326.0...v0.327.0
[0.326.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.325.1...v0.326.0
[0.325.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.325.0...v0.325.1
[0.325.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.324.2...v0.325.0
[0.324.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.324.1...v0.324.2
[0.324.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.324.0...v0.324.1
[0.324.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.323.0...v0.324.0
[0.323.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.322.0...v0.323.0
[0.322.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.321.2...v0.322.0
[0.321.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.321.1...v0.321.2
[0.321.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.321.0...v0.321.1
[0.321.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.320.1...v0.321.0
[0.320.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.320.0...v0.320.1
[0.320.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.319.0...v0.320.0
[0.319.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.318.0...v0.319.0
[0.318.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.317.0...v0.318.0
[0.317.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.316.1...v0.317.0
[0.316.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.316.0...v0.316.1
[0.316.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.315.0...v0.316.0
[0.315.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.314.0...v0.315.0
[0.314.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.313.0...v0.314.0
[0.313.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.312.0...v0.313.0
[0.312.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.311.0...v0.312.0
[0.311.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.310.0...v0.311.0
[0.310.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.309.0...v0.310.0
[0.309.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.308.0...v0.309.0
[0.308.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.307.0...v0.308.0
[0.307.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.306.0...v0.307.0
[0.306.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.305.0...v0.306.0
[0.305.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.304.0...v0.305.0
[0.304.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.303.0...v0.304.0
[0.303.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.302.0...v0.303.0
[0.302.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.301.0...v0.302.0
[0.301.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.300.0...v0.301.0
[0.300.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.299.0...v0.300.0
[0.299.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.298.0...v0.299.0
[0.298.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.297.0...v0.298.0
[0.297.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.296.0...v0.297.0
[0.296.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.295.1...v0.296.0
[0.295.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.295.0...v0.295.1
[0.295.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.294.0...v0.295.0
[0.294.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.293.3...v0.294.0
[0.293.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.293.2...v0.293.3
[0.293.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.293.1...v0.293.2
[0.293.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.293.0...v0.293.1
[0.293.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.292.0...v0.293.0
[0.292.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.291.0...v0.292.0
[0.291.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.290.0...v0.291.0
[0.290.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.289.0...v0.290.0
[0.289.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.288.0...v0.289.0
[0.288.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.287.0...v0.288.0
[0.287.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.286.0...v0.287.0
[0.286.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.285.0...v0.286.0
[0.285.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.284.0...v0.285.0
[0.284.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.283.0...v0.284.0
[0.283.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.282.0...v0.283.0
[0.282.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.281.0...v0.282.0
[0.281.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.280.0...v0.281.0
[0.280.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.279.0...v0.280.0
[0.279.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.278.0...v0.279.0
[0.278.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.277.1...v0.278.0
[0.277.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.277.0...v0.277.1
[0.277.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.276.2...v0.277.0
[0.276.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.276.1...v0.276.2
[0.276.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.276.0...v0.276.1
[0.276.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.275.1...v0.276.0
[0.275.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.275.0...v0.275.1
[0.275.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.274.0...v0.275.0
[0.274.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.273.0...v0.274.0
[0.273.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.272.0...v0.273.0
[0.272.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.271.0...v0.272.0
[0.271.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.270.2...v0.271.0
[0.270.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.270.1...v0.270.2
[0.270.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.270.0...v0.270.1
[0.270.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.269.2...v0.270.0
[0.269.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.269.1...v0.269.2
[0.269.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.269.0...v0.269.1
[0.269.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.268.0...v0.269.0
[0.268.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.267.2...v0.268.0
[0.267.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.267.1...v0.267.2
[0.267.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.267.0...v0.267.1
[0.267.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.266.0...v0.267.0
[0.266.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.265.0...v0.266.0
[0.265.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.264.0...v0.265.0
[0.264.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.263.1...v0.264.0
[0.263.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.263.0...v0.263.1
[0.263.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.262.1...v0.263.0
[0.262.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.262.0...v0.262.1
[0.262.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.261.0...v0.262.0
[0.261.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.260.0...v0.261.0
[0.260.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.259.0...v0.260.0
[0.259.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.258.0...v0.259.0
[0.258.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.257.0...v0.258.0
[0.257.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.256.0...v0.257.0
[0.256.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.255.0...v0.256.0
[0.255.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.254.0...v0.255.0
[0.254.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.253.0...v0.254.0
[0.253.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.252.0...v0.253.0
[0.252.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.251.0...v0.252.0
[0.251.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.250.0...v0.251.0
[0.250.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.249.0...v0.250.0
[0.249.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.248.0...v0.249.0
[0.248.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.247.1...v0.248.0
[0.247.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.247.0...v0.247.1
[0.247.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.246.0...v0.247.0
[0.246.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.245.1...v0.246.0
[0.245.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.245.0...v0.245.1
[0.245.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.244.0...v0.245.0
[0.244.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.243.0...v0.244.0
[0.243.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.242.0...v0.243.0
[0.242.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.241.0...v0.242.0
[0.241.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.240.0...v0.241.0
[0.240.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.239.1...v0.240.0
[0.239.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.239.0...v0.239.1
[0.239.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.238.1...v0.239.0
[0.238.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.238.0...v0.238.1
[0.238.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.237.4...v0.238.0
[0.237.4]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.237.3...v0.237.4
[0.237.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.237.2...v0.237.3
[0.237.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.237.1...v0.237.2
[0.237.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.237.0...v0.237.1
[0.237.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.236.0...v0.237.0
[0.236.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.235.0...v0.236.0
[0.235.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.234.3...v0.235.0
[0.234.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.234.2...v0.234.3
[0.234.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.234.1...v0.234.2
[0.234.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.234.0...v0.234.1
[0.234.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.233.1...v0.234.0
[0.233.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.233.0...v0.233.1
[0.233.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.232.1...v0.233.0
[0.232.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.232.0...v0.232.1
[0.232.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.231.0...v0.232.0
[0.231.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.230.4...v0.231.0
[0.230.4]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.230.3...v0.230.4
[0.230.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.230.2...v0.230.3
[0.230.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.230.1...v0.230.2
[0.230.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.230.0...v0.230.1
[0.230.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.229.2...v0.230.0
[0.229.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.229.1...v0.229.2
[0.229.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.229.0...v0.229.1
[0.229.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.228.0...v0.229.0
[0.228.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.227.1...v0.228.0
[0.227.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.227.0...v0.227.1
[0.227.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.226.0...v0.227.0
[0.226.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.225.0...v0.226.0
[0.225.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.224.1...v0.225.0
[0.224.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.224.0...v0.224.1
[0.224.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.223.0...v0.224.0
[0.223.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.222.0...v0.223.0
[0.222.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.221.0...v0.222.0
[0.221.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.220.0...v0.221.0
[0.220.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.219.0...v0.220.0
[0.219.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.218.0...v0.219.0
[0.218.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.217.0...v0.218.0
[0.217.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.216.0...v0.217.0
[0.216.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.215.0...v0.216.0
[0.215.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.214.0...v0.215.0
[0.214.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.213.0...v0.214.0
[0.213.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.212.0...v0.213.0
[0.212.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.211.0...v0.212.0
[0.211.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.210.0...v0.211.0
[0.210.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.209.0...v0.210.0
[0.209.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.208.0...v0.209.0
[0.208.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.207.1...v0.208.0
[0.207.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.207.0...v0.207.1
[0.207.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.206.1...v0.207.0
[0.206.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.206.0...v0.206.1
[0.206.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.205.0...v0.206.0
[0.205.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.204.0...v0.205.0
[0.204.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.203.1...v0.204.0
[0.203.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.203.0...v0.203.1
[0.203.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.202.0...v0.203.0
[0.202.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.201.1...v0.202.0
[0.201.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.201.0...v0.201.1
[0.201.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.200.1...v0.201.0
[0.200.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.200.0...v0.200.1
[0.200.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.199.0...v0.200.0
[0.199.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.198.4...v0.199.0
[0.198.4]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.198.3...v0.198.4
[0.198.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.198.2...v0.198.3
[0.198.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.198.1...v0.198.2
[0.198.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.198.0...v0.198.1
[0.198.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.197.0...v0.198.0
[0.197.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.196.1...v0.197.0
[0.196.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.196.0...v0.196.1
[0.196.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.195.0...v0.196.0
[0.195.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.194.0...v0.195.0
[0.194.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.193.0...v0.194.0
[0.193.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.192.0...v0.193.0
[0.192.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.191.0...v0.192.0
[0.191.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.190.0...v0.191.0
[0.190.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.189.0...v0.190.0
[0.189.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.188.0...v0.189.0
[0.188.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.187.0...v0.188.0
[0.187.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.186.0...v0.187.0
[0.186.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.185.0...v0.186.0
[0.185.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.184.0...v0.185.0
[0.184.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.183.0...v0.184.0
[0.183.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.182.0...v0.183.0
[0.182.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.181.0...v0.182.0
[0.181.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.180.0...v0.181.0
[0.180.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.179.0...v0.180.0
[0.179.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.178.0...v0.179.0
[0.178.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.177.0...v0.178.0
[0.177.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.176.0...v0.177.0
[0.176.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.175.0...v0.176.0
[0.175.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.174.0...v0.175.0
[0.174.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.173.0...v0.174.0
[0.173.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.172.0...v0.173.0
[0.172.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.171.0...v0.172.0
[0.171.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.170.0...v0.171.0
[0.170.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.169.0...v0.170.0
[0.169.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.168.0...v0.169.0
[0.168.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.167.0...v0.168.0
[0.167.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.166.0...v0.167.0
[0.166.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.165.0...v0.166.0
[0.165.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.164.0...v0.165.0
[0.164.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.163.0...v0.164.0
[0.163.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.162.0...v0.163.0
[0.162.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.161.0...v0.162.0
[0.161.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.160.0...v0.161.0
[0.160.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.159.0...v0.160.0
[0.159.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.158.0...v0.159.0
[0.158.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.157.0...v0.158.0
[0.157.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.156.0...v0.157.0
[0.156.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.155.0...v0.156.0
[0.155.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.154.0...v0.155.0
[0.154.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.153.0...v0.154.0
[0.153.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.152.0...v0.153.0
[0.152.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.151.0...v0.152.0
[0.151.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.150.0...v0.151.0
[0.150.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.149.0...v0.150.0
[0.149.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.148.0...v0.149.0
[0.148.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.147.0...v0.148.0
[0.147.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.146.0...v0.147.0
[0.146.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.145.0...v0.146.0
[0.145.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.144.0...v0.145.0
[0.144.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.143.0...v0.144.0
[0.143.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.142.0...v0.143.0
[0.142.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.141.0...v0.142.0
[0.141.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.140.0...v0.141.0
[0.140.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.139.0...v0.140.0
[0.139.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.138.0...v0.139.0
[0.138.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.137.0...v0.138.0
[0.137.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.136.0...v0.137.0
[0.136.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.135.0...v0.136.0
[0.135.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.134.1...v0.135.0
[0.134.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.134.0...v0.134.1
[0.134.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.133.1...v0.134.0
[0.133.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.133.0...v0.133.1
[0.133.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.132.0...v0.133.0
[0.132.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.131.0...v0.132.0
[0.131.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.130.0...v0.131.0
[0.130.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.129.0...v0.130.0
[0.129.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.128.0...v0.129.0
[0.128.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.127.1...v0.128.0
[0.127.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.127.0...v0.127.1
[0.127.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.126.3...v0.127.0
[0.126.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.126.2...v0.126.3
[0.126.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.126.1...v0.126.2
[0.126.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.126.0...v0.126.1
[0.126.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.125.0...v0.126.0
[0.125.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.124.0...v0.125.0
[0.124.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.123.1...v0.124.0
[0.123.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.123.0...v0.123.1
[0.123.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.122.1...v0.123.0
[0.122.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.122.0...v0.122.1
[0.122.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.121.2...v0.122.0
[0.121.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.121.1...v0.121.2
[0.121.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.121.0...v0.121.1
[0.121.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.120.0...v0.121.0
[0.120.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.119.0...v0.120.0
[0.119.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.118.2...v0.119.0
[0.118.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.118.1...v0.118.2
[0.118.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.118.0...v0.118.1
[0.118.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.117.0...v0.118.0
[0.117.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.116.0...v0.117.0
[0.116.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.115.0...v0.116.0
[0.115.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.114.0...v0.115.0
[0.114.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.113.0...v0.114.0
[0.113.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.112.0...v0.113.0
[0.112.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.111.0...v0.112.0
[0.111.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.110.0...v0.111.0
[0.110.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.109.0...v0.110.0
[0.109.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.108.0...v0.109.0
[0.108.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.107.0...v0.108.0
[0.107.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.106.1...v0.107.0
[0.106.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.106.0...v0.106.1
[0.106.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.105.0...v0.106.0
[0.105.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.104.0...v0.105.0
[0.104.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.103.0...v0.104.0
[0.103.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.102.0...v0.103.0
[0.102.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.101.0...v0.102.0
[0.101.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.100.0...v0.101.0
[0.100.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.99.0...v0.100.0
[0.99.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.98.0...v0.99.0
[0.98.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.97.0...v0.98.0
[0.97.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.96.0...v0.97.0
[0.96.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.95.0...v0.96.0
[0.95.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.94.0...v0.95.0
[0.94.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.93.0...v0.94.0
[0.93.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.92.0...v0.93.0
[0.92.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.91.0...v0.92.0
[0.91.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.90.0...v0.91.0
[0.90.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.89.0...v0.90.0
[0.89.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.88.0...v0.89.0
[0.88.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.87.0...v0.88.0
[0.87.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.86.0...v0.87.0
[0.86.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.85.0...v0.86.0
[0.85.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.84.0...v0.85.0
[0.84.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.83.0...v0.84.0
[0.83.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.82.0...v0.83.0
[0.82.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.81.0...v0.82.0
[0.81.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.80.0...v0.81.0
[0.80.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.79.0...v0.80.0
[0.79.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.78.0...v0.79.0
[0.78.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.77.0...v0.78.0
[0.77.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.76.0...v0.77.0
[0.76.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.75.0...v0.76.0
[0.75.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.74.0...v0.75.0
[0.74.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.73.0...v0.74.0
[0.73.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.72.0...v0.73.0
[0.72.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.71.0...v0.72.0
[0.71.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.70.0...v0.71.0
[0.70.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.69.0...v0.70.0
[0.69.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.68.0...v0.69.0
[0.68.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.67.0...v0.68.0
[0.67.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.66.0...v0.67.0
[0.66.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.65.0...v0.66.0
[0.65.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.64.0...v0.65.0
[0.64.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.63.0...v0.64.0
[0.63.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.62.0...v0.63.0
[0.62.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.61.0...v0.62.0
[0.61.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.60.0...v0.61.0
[0.60.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.59.0...v0.60.0
[0.59.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.58.0...v0.59.0
[0.58.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.57.0...v0.58.0
[0.57.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.56.0...v0.57.0
[0.56.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.55.0...v0.56.0
[0.55.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.54.0...v0.55.0
[0.54.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.53.0...v0.54.0
[0.53.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.8...v0.53.0
[0.52.8]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.7...v0.52.8
[0.52.7]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.6...v0.52.7
[0.52.6]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.5...v0.52.6
[0.52.5]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.4...v0.52.5
[0.52.4]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.3...v0.52.4
[0.52.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.2...v0.52.3
[0.52.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.1...v0.52.2
[0.52.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.52.0...v0.52.1
[0.52.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.51.0...v0.52.0
[0.51.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.50.0...v0.51.0
[0.50.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.49.0...v0.50.0
[0.49.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.48.0...v0.49.0
[0.48.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.47.0...v0.48.0
[0.47.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.46.0...v0.47.0
[0.46.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.45.1...v0.46.0
[0.45.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.45.0...v0.45.1
[0.45.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.44.0...v0.45.0
[0.44.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.43.0...v0.44.0
[0.43.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.42.0...v0.43.0
[0.42.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.41.0...v0.42.0
[0.41.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.40.0...v0.41.0
[0.40.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.39.1...v0.40.0
[0.39.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.39.0...v0.39.1
[0.39.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.38.0...v0.39.0
[0.38.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.37.0...v0.38.0
[0.37.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.36.0...v0.37.0
[0.36.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.34.0...v0.35.0
[0.34.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.33.0...v0.34.0
[0.33.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.32.0...v0.33.0
[0.32.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.31.0...v0.32.0
[0.31.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.18.1...v0.19.0
[0.18.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.15.1...v0.16.0
[0.15.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.1.3...v0.2.0
[0.1.3]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/AgenticCLIOrchestra/aclio-go-browser/releases/tag/v0.1.0
