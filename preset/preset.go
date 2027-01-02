// Package preset defines agent personas: which actions an agent may take, how
// it may target elements, what page state it perceives each turn, and how that
// state is described to it.
//
// The built-ins (Default, Full, Blind, Motor) are functions that return a
// fresh Preset, so a caller can start from one and change it freely:
//
//	p := preset.Default()
//	p.Name = "no-scripts"
//	p.Actions = slices.DeleteFunc(p.Actions, func(t action.Type) bool {
//	    return t == action.TypeJavascript
//	})
//
// or build one from scratch with any mix of action types. Call Validate before
// using a hand-built Preset.
package preset

import (
	"errors"
	"fmt"
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
	"github.com/agenticcliorchestra/aclio-go/jsonschema"
)

// Preset is an agent persona. A preset shapes what the agent is offered (its
// schema, prompt and perceived state); Check is how a caller enforces it on
// the actions that come back.
type Preset struct {
	// Name labels the preset in logs and prompts.
	Name string
	// Actions are the action types the agent may emit, in schema order.
	Actions []action.Type
	// Targeting says how the agent may pick elements.
	Targeting action.Targeting
	// Perceive says which page state is captured each turn.
	Perceive Perception
	// Describe renders the captured State as the text the agent is given
	// about the page each turn.
	Describe func(State) string
	// Language is the English VoiceOver's announcement (State.Announcement)
	// is worded in, for a preset that perceives the focused element: "en-US"
	// or "en-GB" (Languages). Another language is VoiceOverLocale; NVDA's is
	// NVDALocale. The zero value means DefaultLanguage (US English).
	Language Language
	// VoiceOverLocale is the language the simulated VoiceOver speaks in, for a
	// preset that perceives the focused element, as the Mac's system
	// language: the words Chrome hands it, from Chromium's own files for it
	// (see voiceoverlocale.Load). nil is English. The words macOS and
	// VoiceOver supply themselves stay Language's. The words Chrome gives NVDA
	// for an unlabeled image (its prompt and Windows' role "Unlabeled
	// graphic", NVDAUnlabeledImageRoleIn) follow it too, as Chrome's
	// language; the rest of NVDA's are NVDALocale's.
	VoiceOverLocale *voiceoverlocale.Locale
	// VoiceOverHintsOff turns VoiceOver's hints off, for a preset that
	// perceives the focused element: VoiceOver Utility's Verbosity > Hints
	// with "Speak instructions for using the item in the VoiceOver cursor"
	// off and "When an item has a help tag" set to Do Nothing, both at once
	// (VoiceOverInstructionsOff turns the first off alone). VoiceOver then
	// no longer speaks an item's instructions and help tag after a pause on
	// it (VoiceOverHint); VO+Shift+N and VO+Shift+H still read them. The
	// zero value is VoiceOver's default: hints on.
	VoiceOverHintsOff bool
	// VoiceOverBraille turns on a simulated refreshable braille display for
	// VoiceOver, for a preset that perceives the focused element: each item
	// the VoiceOver cursor or focus lands on is shown on it as well as
	// spoken, as an Announcement with Braille set (rendered "VoiceOver
	// braille: …" by DescribeAnnouncement). As VoiceOver's default, the
	// line shows multiple items: the item and its neighbours VO+Left /
	// VO+Right walk to on the same visual line of the page, each the parts
	// VoiceOver speaks of it joined by spaces, with the name replaced by
	// the element's aria-braillelabel and the role word by its
	// aria-brailleroledescription when present (Chromium gives both to
	// VoiceOver verbatim: AXBrailleLabel, AXBrailleRoleDescription); dots 7
	// and 8 under the cursor's item. Braille Keyboard Input's panning
	// chords (VO+Y, then d+Space / k+Space) pan along it,
	// VoiceOverBrailleCells cells at a time, a word never split, on to the
	// next or previous line at its end. VoiceOverBrailleLayout sets
	// VoiceOver Utility's Braille > Layout. Apple prints no cell contents,
	// so beyond the two attributes the rendering is low confidence
	// (preset/voiceover_braille.go). NVDA is unaffected. The zero value is
	// off: no braille display, and nothing changes.
	VoiceOverBraille bool
	// VoiceOverBrailleLayout is VoiceOver Utility's Braille > Layout, for
	// VoiceOverBraille's display: "Show multiple items", "Use dots 7 and 8
	// to indicate VoiceOver cursor" and "Use word wrap". The zero value is
	// Apple's default, each on. Without VoiceOverBraille it does nothing.
	VoiceOverBrailleLayout VoiceOverBrailleLayout
	// NVDABraille turns on a simulated refreshable braille display for
	// NVDA, for a preset that perceives the focused element, the
	// counterpart of VoiceOverBraille: what NVDA reports on focus, in
	// browse mode (by line, quick navigation, say all), with its review
	// cursor and for a live region is shown on it too, as an Announcement
	// with NVDABraille set (rendered "NVDA braille: …" by
	// DescribeAnnouncement, after NVDA's feed). It is worded as NVDA's
	// braille is (preset/nvda_braille.go, from NVDA's braille/labels.py and
	// regions/properties.py): abbreviated roles ("btn", "lnk", "edt",
	// "h2"), state cells ("⣏⣿⣹" checked, "⣏⣀⣹" not checked), the author's
	// aria-brailleroledescription in place of the role, and on focus the
	// ancestors that changed first (focusContextPresentation's
	// "changedContext"). NVDA never reads aria-braillelabel. VoiceOver is
	// unaffected. The zero value is off: no braille display, and nothing
	// changes. The display is NVDABrailleCells wide: the announcement is
	// the window NVDA's BrailleBuffer shows, which the display keys (a
	// press action's "braille:scrollForward", "braille:routing3",
	// "braille:dots1+2") pan, route and type braille on.
	NVDABraille bool
	// NVDABrailleCells is how many cells NVDABraille's display has: 0 is
	// NVDA's brailleViewer.defaultCellCount, 40 (NVDABrailleDefaultCells);
	// 20 to 160 as configSpec takes it. Without NVDABraille it does
	// nothing.
	NVDABrailleCells int
	// VoiceOverInstructionsOff turns off VoiceOver Utility's Verbosity >
	// Hints > "Speak instructions for using the item in the VoiceOver
	// cursor" ("Have VoiceOver automatically read instructions, if
	// available, for the item") alone, for a preset that perceives the
	// focused element: the hint after a pause on an item then holds only
	// its help tag as VoiceOverHelpTags has it
	// (VoiceOverInstructionlessHint), nothing with Do Nothing. Where the
	// item is ("You are currently on a button.") and its access key
	// ("Access key available: S") are taken for instructions and left out
	// too (low confidence: Apple doesn't say).
	// VO+Shift+N and VO+Shift+H still read the whole hint and the help tag.
	// The zero value is VoiceOver's default: instructions on.
	// VoiceOverHintsOff turns them off as well.
	VoiceOverInstructionsOff bool
	// VoiceOverHelpTags is VoiceOver Utility's Verbosity > Hints > "When an
	// item has a help tag", for a preset that perceives the focused element:
	// what VoiceOver's hint after a pause has for an item's help tag
	// (VoiceOverHint). "speak help" (the zero value, taken as VoiceOver's
	// default; low confidence) speaks it; "speak notification" has
	// VoiceOverHelpTagNotification, "this item has a help tag", in its place
	// (AppleVis's wording: medium confidence); "do nothing" leaves it out.
	// VO+Shift+N and VO+Shift+H read it either way; VoiceOverHintsOff
	// silences the whole hint, VoiceOverInstructionsOff leaves the help tag
	// alone in it.
	VoiceOverHelpTags VoiceOverHelpTags
	// VoiceOverCustomActions is VoiceOver Utility's Verbosity > Hints >
	// "When an item has custom actions", for a preset that perceives the
	// focused element: what VoiceOver's hint after a pause has for an item
	// with custom actions, which Chrome on macOS gives an element for its
	// aria-actions targets (VoiceOverHintWith). "speak actions" (the zero
	// value, taken as VoiceOver's default; low confidence) says
	// VoiceOverActionsAvailable, "Actions available" (low confidence: Apple
	// doesn't print it); "play sound" plays VoiceOverActionsSound in its
	// place (low confidence); "do nothing" leaves it out. VO+Shift+N reads
	// it either way, and VO+Command+Space's Actions menu lists the actions
	// whatever the setting; VoiceOverHintsOff silences the whole hint.
	// NVDA is unaffected.
	VoiceOverCustomActions VoiceOverCustomActions
	// VoiceOverMoreContent is VoiceOver Utility's Verbosity > Hints > "When
	// an item has more content", for a preset that perceives the focused
	// element: what VoiceOver says with an item for its custom content, the
	// description Chrome on macOS sends from aria-describedby or
	// aria-description (VoiceOverCustomContent). It has no effect on that
	// description: Chrome marks it high importance so VoiceOver speaks it
	// automatically, which Apple's "how you hear that more content is
	// available" doesn't cover, so it is said with the item under all three
	// values ("speak custom content" is the zero value, taken as VoiceOver's
	// default; low confidence). VO+Command+Slash reads it either way, and a
	// help tag is VoiceOverHelpTags's. The setting is kept until a recording
	// of real VoiceOver with Chrome shows it matters. NVDA is unaffected.
	VoiceOverMoreContent VoiceOverMoreContent
	// VoiceOverPhoneticCharacters turns on VoiceOver Utility's Verbosity >
	// Hints > "Append phonetic pronunciation to single characters", for a
	// preset that perceives the focused element: "when VoiceOver reads text
	// by character, it says 'a alpha n november t tango.'" Each single
	// character VoiceOver says (VO+C, VO+W's spelling, VO+Fn+F3's character,
	// the typing echo, a character passed or deleted in a field) is followed
	// by its phonetic word ("a alpha", "1 one"); one with none (punctuation,
	// a space) is said as before. Off by default (the zero value). NVDA is
	// unaffected.
	VoiceOverPhoneticCharacters bool
	// VoiceOverSpeakSummary turns on VoiceOver Utility's Web > General >
	// "When loading a new webpage: Speak webpage summary", for a preset that
	// perceives the focused element: when a page loads (and VoiceOver is
	// on), after the page's title and "web content", VoiceOver counts
	// the items of each of its rotor's lists ("The Shop page has 3 headers
	// 12 links", medium confidence on the wording). Apple doesn't state the
	// default; it is taken to be off (low confidence), so the zero value
	// says the title alone.
	VoiceOverSpeakSummary bool
	// VoiceOverAutoSpeak turns on VoiceOver Utility's Web > General > "When
	// loading a new webpage: Automatically speak the webpage", for a preset
	// that perceives the focused element: when a page loads (and VoiceOver
	// is on), after the title (and summary), VoiceOver reads the page from
	// the top as VO+A does, its cursor ending on the last item read. Apple
	// doesn't state the default; it is taken to be off (low confidence).
	VoiceOverAutoSpeak bool
	// VoiceOverPageLoading is VoiceOver Utility's Web > General > "While a
	// webpage loads", for a preset that perceives the focused element: the
	// zero value is Speak Progress, Apple's stated default ("VoiceOver
	// speaks the percentage of the webpage that is loaded"). The active
	// tab's top document taking over about a second to load has VoiceOver
	// (on) say "<N> percent loaded" about every second until it has loaded,
	// each cut off by the next and by the load's own speech ("<title>",
	// "web content"); medium-low confidence on the wording, and the
	// percentage approximates Chromium's load progress from the page's
	// timing. "play tone" plays "(sound: page loading tone)" instead (low
	// confidence on the name); "do nothing" says nothing. A faster load
	// says nothing extra. NVDA is unaffected.
	VoiceOverPageLoading VoiceOverPageLoading
	// VoiceOverPunctuation is VoiceOver Utility's Verbosity > Text >
	// Punctuation, for a preset that perceives the focused element: the zero
	// value is VoiceOver's default, Some (the text as it is). All names each
	// punctuation mark in the text VoiceOver reads (its text commands,
	// VO+L / P / S, and what it echoes in a field passing or pasting text):
	// "Hello comma world period"; None leaves the marks out, except between
	// letters or digits ("don't", "3.5"). It may also name one of
	// VoiceOverPunctuationGroups.
	VoiceOverPunctuation VoiceOverPunctuation
	// VoiceOverPunctuationGroups are VoiceOver Utility's custom punctuation
	// groups (Verbosity > Text > Punctuation > Customize), for a preset that
	// perceives the focused element: each named, based on All, Some or None
	// and inheriting that level's entries, with entries that Ignore (leave
	// the symbol unnamed, as written), Replace (say the given text instead)
	// or Remove (drop) a symbol. VoiceOverPunctuation names the one in use;
	// the Verbosity rotor's Punctuation list offers them after None.
	VoiceOverPunctuationGroups []VoiceOverPunctuationGroup
	// VoiceOverPronunciations are VoiceOver Utility's Speech > Pronunciation
	// substitutions, for a preset that perceives the focused element: in
	// the page's text VoiceOver reads (wherever its punctuation level
	// applies), each whole-word match of an entry's Text (case-sensitive
	// unless IgnoreCase; a symbol wherever it is) is said as its
	// Substitution, before the punctuation level. VoiceOver's own wording
	// and a single character named alone (VO+C, a typed character's echo)
	// keep theirs. Apple ships some ("certain emoticons, numbers, and
	// abbreviations") but doesn't list them, so none is simulated by
	// default. NVDA is unaffected.
	VoiceOverPronunciations []VoiceOverPronunciation
	// VoiceOverTypingEcho is VoiceOver Utility's Verbosity > Text > "While
	// typing speak", for a preset that perceives the focused element: the
	// zero value is VoiceOver's default, Characters and Words (each typed
	// character, and the word a space or punctuation finishes). Characters
	// echoes only each character, Words only each finished word, Nothing
	// nothing.
	VoiceOverTypingEcho VoiceOverTypingEcho
	// VoiceOverCapitals is VoiceOver Utility's Verbosity > Text > "When
	// reading a capital letter", for a preset that perceives the focused
	// element: the zero value is VoiceOver's default, Change Pitch (a
	// higher pitch, marked by a "(higher pitch)" item before a single
	// capital letter VoiceOver says: typed, passed or deleted in a field,
	// read by VO+C, spelled by VO+W). Speak Cap says "cap" before it
	// ("cap H"); Play Tone says "(sound: capital tone)" before it; Do
	// Nothing adds nothing.
	VoiceOverCapitals VoiceOverCapitals
	// VoiceOverDeleting is VoiceOver Utility's Verbosity > Text > "When
	// deleting text", for a preset that perceives the focused element: the
	// zero value is VoiceOver's default, Change Pitch (the deleted text, in a
	// lower pitch, after a "(lower pitch)" item). Speak says the deleted
	// text after "deleting"; Play Tone says "(sound: delete tone)" in its
	// place; Do Nothing says nothing.
	VoiceOverDeleting VoiceOverDeleting
	// VoiceOverLinks is VoiceOver Utility's Verbosity > Text > "When
	// encountering a link/attachment", for a preset that perceives the
	// focused element: the zero value is Speak, taken as VoiceOver's default
	// (medium confidence), "link" before a link's text in VO+L, VO+P and
	// VO+S. Change Pitch says "(different pitch)" in its place, Play Tone
	// "(sound: link tone)"; Do Nothing drops it.
	VoiceOverLinks VoiceOverLinks
	// VoiceOverTextAttributes is VoiceOver Utility's Verbosity > Text >
	// "When text attributes change", for a preset that perceives the
	// focused element: the zero value is Do Nothing, taken as VoiceOver's
	// default (Apple doesn't state it; low confidence). Speak Attributes
	// says what changed ("bold", "not italic", "24 point") before text whose
	// bold, italic, underline or font size differs from the text read
	// before (VO+arrows, VO+A, VO+L, the caret's echo in a field); Play
	// Tone says "(sound: attribute tone)" there instead. Chromium gives
	// VoiceOver no font name, so a font family change isn't one.
	VoiceOverTextAttributes VoiceOverTextAttributes
	// VoiceOverRepeatedPunctuation is VoiceOver Utility's Verbosity >
	// Text > "Repeated punctuation", for a preset that perceives the
	// focused element: the zero value is Always, taken as VoiceOver's
	// default (Apple doesn't state it; low confidence), each mark of a run
	// ("!!!") as the punctuation setting has it. With a Count says the run
	// as "3 exclamation points"; A Specific Number of Times says no more
	// than 3 of it (VoiceOver Utility's chosen number isn't simulated).
	VoiceOverRepeatedPunctuation VoiceOverRepeatedPunctuation
	// VoiceOverRepeatedSpaces is VoiceOver Utility's Verbosity > Text >
	// "Repeated spaces", for a preset that perceives the focused element:
	// the zero value is Do Nothing, taken as VoiceOver's default (low
	// confidence). Speak Count says a run of spaces inside text as "4
	// spaces"; Play Tone says "(sound: spaces tone)" there.
	VoiceOverRepeatedSpaces VoiceOverRepeatedSpaces
	// VoiceOverIndentation is VoiceOver Utility's Verbosity > Text > "Line
	// Indentation", for a preset that perceives the focused element: the
	// zero value is Do Nothing, taken as VoiceOver's default (low
	// confidence). Before the line the caret arrives on in a field (or
	// VoiceOver reads there by line), Speak Spaces and Tabs says its
	// leading white space ("4 spaces", "1 tab"); Speak Level its
	// indentation level ("indent level 1", a tab or 4 spaces a level);
	// Play Level Tone "(sound: indent level 1)".
	VoiceOverIndentation VoiceOverIndentation
	// VoiceOverMovingCursor is VoiceOver Utility's Verbosity > Text >
	// "When moving the cursor", for a preset that perceives the focused
	// element: the zero value is Speak Text the Cursor Passes, taken as
	// VoiceOver's default (low confidence). Speak Text to the Right of the
	// Cursor says, after an arrow in a field, the character (after a word
	// move or Home / End, the word; after a line move, the line) to the
	// right of the caret instead of the text it passed.
	VoiceOverMovingCursor VoiceOverMovingCursor
	// VoiceOverMisspelled is VoiceOver Utility's Verbosity > Text > "When
	// encountering a misspelled word", for a preset that perceives the
	// focused element: the zero value is Do Nothing, taken as VoiceOver's
	// default (low confidence). Speak Attributes says "misspelled" before a
	// misspelled word VoiceOver reads or the caret passes (a spelling
	// marker, as VO+T has it); Play Tone says "(sound: misspelled tone)"
	// there; Change Pitch ("Lower the pitch") says "(lower pitch)" there.
	VoiceOverMisspelled VoiceOverMisspelled
	// VoiceOverNumbers is VoiceOver Utility's Verbosity > Text > "Read
	// numbers as", for a preset that perceives the focused element: the
	// zero value is Words, taken as VoiceOver's default (low confidence).
	// Digits says each digit of a number: "123" is "1 2 3".
	VoiceOverNumbers VoiceOverNumbers
	// VoiceOverSpeechVerbosity is VoiceOver Utility's Verbosity > Speech >
	// "Default Speech Verbosity", for a preset that perceives the focused
	// element: "Choose the default verbosity level—High, Medium, or Low—for
	// items on the screen." The zero value is High, VoiceOver's default ("By
	// default, VoiceOver provides a high level of detail"). Apple documents
	// one thing Low leaves out, the activity's name as a website switches
	// to it (VoiceOverActivities). Users report two more (AppleVis,
	// medium-low confidence), for a control at Default: Low leaves out a
	// radio button's selection state and "clickable" on text
	// (VoiceOverControlText); below High, a table's blank columns are passed
	// over (the table verbosity at Default, VoiceOverControlTable). No source
	// says what else Medium leaves out, so VoiceOver speaks as at High for
	// it, and for Low otherwise; the
	// setting is kept, and the Verbosity rotor (VO+V) shows and changes
	// it. NVDA is unaffected.
	VoiceOverSpeechVerbosity VoiceOverSpeechVerbosity
	// VoiceOverControlVerbosity is VoiceOver Utility's Verbosity > Speech >
	// "Additional options", for a preset that perceives the focused element:
	// each control's own verbosity level, keyed by the control
	// (VoiceOverControls: "checkbox", "radio button", "button", "link",
	// "text field", "pop-up button", "text", …). Default, Low, Medium or
	// High: the level is kept (Default follows VoiceOverSpeechVerbosity),
	// and speech stays as at High, as for the default level, but for a
	// radio button at Low leaving out its selection state and text at Low
	// leaving out "clickable". "table" (VoiceOverControlTable) is the table
	// verbosity: below High VoiceOver's cursor passes over a table's blank
	// columns, at High it stops in them (medium-low confidence); Custom
	// fails validation for it.
	// Custom ("To customize or reorder the information VoiceOver provides
	// (for example, to hear Status first), choose Custom") says the
	// control's parts (VoiceOverSpeechParts, VoiceOver's own list as
	// AppleVis gives it: name, status, content, type; "role" and "value"
	// are kept as aliases of type and content, "position" and
	// "description" fail validation) in its Order, as focus reaches it and
	// in the rotor and Item Chooser: Order {status, name} says a checkbox as
	// "checked", "Agree". Content applies only to a link, text field or
	// text area; position, description and key shortcuts are always said,
	// after the ordered parts. The zero value (no entries) keeps
	// VoiceOver's own order. NVDA is unaffected.
	VoiceOverControlVerbosity map[string]VoiceOverControlSetting
	// VoiceOverStatusChanges is VoiceOver Utility's Verbosity >
	// Announcements > "When status text changes under VoiceOver cursor", for
	// a preset that perceives the focused element: the zero value is Speak
	// Text, VoiceOver's default per Apple's "Hear changes in progress or
	// status" (vo14110: announced by default, Speak taken over Play Tone;
	// medium-low confidence), the text of a status (role="status") the
	// VoiceOver cursor is in, as it changes, when its live region doesn't
	// speak it already (aria-live="off"). Play Tone says "(sound: status
	// tone)" instead; Do Nothing nothing.
	VoiceOverStatusChanges VoiceOverStatusChanges
	// VoiceOverProgressChanges is Verbosity > Announcements > "When progress
	// indicator changes under VoiceOver cursor", for a preset that perceives
	// the focused element: the zero value is Speak Update, VoiceOver's
	// default per Apple's "Hear changes in progress or status" (vo14110;
	// medium-low confidence, kept over TetraLogical's note that VoiceOver
	// didn't announce a progress bar's new value, which doesn't say where
	// the VoiceOver cursor was), the new value of the progress bar under the
	// VoiceOver cursor (its aria-valuetext, else its value), when it isn't
	// focused (focus speech says that). Play Tone says "(sound: progress
	// tone)" instead; Do Nothing nothing.
	VoiceOverProgressChanges VoiceOverProgressChanges
	// VoiceOverRowChanges is Verbosity > Announcements > "When number of
	// rows change under VoiceOver cursor", for a preset that perceives the
	// focused element: the zero value is Speak Update, taken as VoiceOver's
	// default (low confidence), "5 rows added" or "2 rows removed" when the
	// row count of the table the VoiceOver cursor is in changes. Play Tone says "(sound: rows tone)"
	// instead; Do Nothing nothing.
	VoiceOverRowChanges VoiceOverRowChanges
	// VoiceOverSizeUnits is Verbosity > Announcements > "Speak size and
	// position in": Inches, Millimeters or Points, for a preset that
	// perceives the focused element. The zero value is Inches, taken as
	// VoiceOver's default (Apple's own example, "Insertion point is two
	// inches right, five inches down from top-left corner of edit text";
	// medium-low confidence). It words VO+Fn+F4 twice (the insertion
	// point), VO+Fn+F5 twice and three times (the pointer) and
	// VO+Fn+Command+F3 / F2 (an item's or the window's size and position),
	// a CSS pixel being a point (1/72 inch); inches to two decimals,
	// millimeters to one, points whole, trailing zeros dropped:
	// "width 3 inches, height 1 inch". NVDA is unaffected.
	VoiceOverSizeUnits VoiceOverSizeUnits
	// VoiceOverCapsLockOff turns off VoiceOver Utility's Verbosity >
	// Announcements > "Announce when the Caps Lock key is pressed" ("Hear
	// when you press the key that makes all letters uppercase"), for a
	// preset that perceives the focused element. Apple doesn't state the
	// default; it is taken to be on (medium-low confidence), so the zero
	// value says "caps lock on" / "caps lock off" as Caps Lock toggles while
	// VoiceOver is on. NVDA's own report of the key is unaffected.
	VoiceOverCapsLockOff bool
	// VoiceOverModifierKeys turns on Verbosity > Announcements > "Announce
	// when a modifier key is pressed" ("Hear when you press a modifier
	// key"), for a preset that perceives the focused element: a lone Shift,
	// Control, Option (Alt) or Command (Meta) press says "shift",
	// "control", "option" or "command" (low confidence). Apple doesn't
	// state the default; it is taken to be off, the zero value. NVDA is
	// unaffected.
	VoiceOverModifierKeys bool
	// VoiceOverModifier is VoiceOver Utility's General > "VoiceOver
	// modifier": "caps lock or control option", "control option" or "caps
	// lock" (see VoiceOverModifier). Apple's default is either key, but
	// the zero value here is "control option", today's keys: Caps Lock is
	// the keyboard's, toggling it says "caps lock on" in NVDA too, and
	// NVDA's behaviour mustn't change by default. With Caps Lock one of
	// VoiceOver's keys and NVDASettings.CapsLockNVDAKey off,
	// CapsLock+ArrowRight is VO+ArrowRight (reaching neither NVDA nor the
	// page), a lone Caps Lock does nothing, and two lone presses in a row
	// toggle Caps Lock. With CapsLockNVDAKey on, Caps Lock stays NVDA's.
	VoiceOverModifier VoiceOverModifier
	// VoiceOverTableRowHeaderOff turns off Verbosity > Announcements >
	// "Speak header when navigating across a table row" ("Hear header text
	// in a table row"; taken to be on by default), for a preset that
	// perceives the focused element: a table cell reached across a row (on
	// focus, as an active descendant, or by the VoiceOver cursor) no longer
	// says its column's header text. VO+C still says it. NVDA's table
	// speech is unaffected.
	VoiceOverTableRowHeaderOff bool
	// VoiceOverDialogTextOff turns off Verbosity > Announcements >
	// "Automatically speak text in dialog boxes" ("Hear labels and other
	// text in dialogs"; taken to be on by default), for a preset that
	// perceives the focused element: a JavaScript dialog, the file chooser's
	// Open dialog (and its "File not found" box) and Chrome's permission
	// bubble no longer say, as they open, their title, "dialog" and their
	// text; VoiceOver says only the focused control, as any focus change
	// ("OK", "button"). VO+ArrowRight / VO+ArrowLeft still reach the text.
	// Apple prints no words for off: medium-low confidence. NVDA's dialog
	// speech is unaffected.
	VoiceOverDialogTextOff bool
	// VoiceOverSpeakUnderMouseOff turns off Verbosity > Announcements >
	// "Speak text under mouse after delay" ("Have VoiceOver wait for several
	// seconds before speaking the text that's under the pointer"), for a
	// preset that perceives the focused element. Apple doesn't state the
	// default; it is taken to be on (medium-low confidence: a High Sierra
	// setup guide has users uncheck it so VoiceOver stays quiet as the mouse
	// moves), so the zero value has a hover, with VoiceOverMousePointer
	// "ignores" (the default) or "follows", say the item under the pointer
	// as VO+Fn+F5 does ("Settings", "heading level 1"), the VoiceOver cursor
	// and focus staying put; the same item again, or only the web area
	// there, says nothing (low confidence). With "moves" the hover already
	// says the item. Set to true, a hover is silent for VoiceOver unless the
	// pointer moves its cursor. NVDA's mouse tracking is unaffected.
	VoiceOverSpeakUnderMouseOff bool
	// VoiceOverNavigateBy is VoiceOver Utility's Web > Navigation >
	// "Navigate webpages by", for a preset that perceives the focused
	// element: the zero value is VoiceOver's default, DOM order. Grouping
	// items ("Move the VoiceOver cursor from one group of information to the
	// next, such as from one paragraph to the next paragraph") has
	// VO+ArrowRight / VO+ArrowLeft move by paragraph-level groups (a
	// paragraph, heading, list item, cell, or a run of text between block
	// boundaries), each read whole as VO+P reads it, and VO+ArrowUp /
	// VO+ArrowDown to the group above or below on the screen;
	// VO+Shift+ArrowDown reaches a group's links and controls one by one;
	// a list of more than one item is one stop, entered by interacting
	// with it. The Commands menu's "Toggle Web Navigation DOM or Group"
	// switches it for the session (session/voweb.go).
	// Apple prints no words for it: low confidence. NVDA is unaffected.
	VoiceOverNavigateBy VoiceOverNavigateBy
	// VoiceOverNavigateImages is VoiceOver Utility's Web > Navigation >
	// "Navigate Images", for a preset that perceives the focused element:
	// the zero value is VoiceOver's default, With Descriptions (the
	// VoiceOver cursor stops only on an image with a description: its alt
	// text, or for an <img> without it the tail of its src Chrome hands
	// VoiceOver, session/voiceover.go's voImageURLTail). Never stops on no
	// image (a focusable one aside, as any element that takes focus); Always
	// stops on an image without a description too (an unlabelled <svg>),
	// said as "image". The rotor's Images list and Quick Nav's G are
	// unchanged.
	VoiceOverNavigateImages VoiceOverNavigateImages
	// VoiceOverWebAnnouncementsOff turns off VoiceOver Utility's Web >
	// Navigation > "Enable Web Announcements" ("Have VoiceOver speak
	// automatic updates on webpages, such as live scores or messages"), for
	// a preset that perceives the focused element: VoiceOver then says
	// nothing for a live region's change (a status under the VoiceOver
	// cursor aside: "When status text changes under VoiceOver cursor"
	// speaks it) or an ariaNotify call, and its
	// Notifications menu (VO+N) doesn't list them. On by default (Apple:
	// "Web Announcements are turned on by default"), so the zero value
	// speaks them. The Commands menu's "Toggle announcements for web
	// region" silences one live region or the whole page instead, for the
	// site (session/voweb.go). NVDA is unaffected.
	VoiceOverWebAnnouncementsOff bool
	// VoiceOverRowColumnNumbersOff turns off VoiceOver Utility's Web >
	// Navigation > "Speak column and row numbers" (on by default), for a
	// preset that perceives the focused element: a table cell VoiceOver
	// speaks (on focus, or reached by the VoiceOver cursor) no longer ends
	// with "row 2 of 3, column 2 of 2". VO+Shift+T still says them. NVDA's
	// table speech is unaffected.
	VoiceOverRowColumnNumbersOff bool
	// VoiceOverGroupTableItems turns on VoiceOver Utility's Web >
	// Navigation > "When navigating web tables: Group items within" (off by
	// default; "Hear a summary of a table and a summary of each cell as you
	// navigate the table using the arrow keys"), for a preset that perceives
	// the focused element: VO+ArrowRight / VO+ArrowLeft then take a table as
	// one item, said by its name, "table" and its size, and step over it;
	// only VO+Shift+ArrowDown enters it. VO+Command+= turns it on or off for
	// the table the cursor is in, during the session. NVDA is unaffected.
	VoiceOverGroupTableItems bool
	// VoiceOverAlwaysAllowKeyboardNav turns on VoiceOver Utility's Web >
	// Navigation > "Always allow keyboard commands to navigate websites",
	// for a preset that perceives the focused element. Apple states no
	// default; its wording makes it an opt-in, so the zero value is off
	// (low confidence): Quick Nav then leaves a key to the page while focus
	// is in a widget that handles it itself, every Quick Nav key in a
	// role="application" and the arrows in a composite widget that moves
	// with them (list box, grid, tree grid, tree, menu, menu bar, tab list,
	// radio group, slider, spin button, combo box; low confidence). On,
	// Quick Nav takes them there too ("websites that use keyboard commands
	// may not function as expected"). VO keys are VoiceOver's either way.
	// NVDA is unaffected: a key Quick Nav leaves reaches it as with Quick
	// Nav off.
	VoiceOverAlwaysAllowKeyboardNav bool
	// VoiceOverWebRotor is VoiceOver Utility's Web > Web Rotor, for a preset
	// that perceives the focused element: which lists the rotor (VO+U,
	// VO+Command+ArrowLeft / ArrowRight) shows, in that order. nil is
	// VoiceOver's default (VoiceOverRotorDefault: Headings, Links, Window
	// Spots, Form Controls, Tables, Landmarks, Frames, Web Spots, Articles);
	// when set, it must name at least one list, each once, of
	// VoiceOverRotorListsAll (Visited Links, Images, Buttons, Text
	// Fields, Checkboxes, Radio Groups, Lists, Static Text and Live Regions
	// are off by default; Apple doesn't say whether Live Regions is: low
	// confidence). Every included list stays in the rotor even when the page
	// has none of its items; the menu then says "No items in", "<Name>
	// menu". Apple: "The items you include in the VoiceOver rotor determine
	// the details VoiceOver speaks in the webpage summary", so the page
	// load summary and VO+Shift+I count every list included, Window Spots
	// and Web Spots too, in the rotor's order, leaving out those without items.
	// VO+ArrowUp / VO+ArrowDown move by the rotor's list; single-key Quick
	// Nav, the find commands and VO+Command+N / F are unaffected, as is
	// NVDA's Elements List.
	VoiceOverWebRotor []VoiceOverRotorList
	// VoiceOverCommands is VoiceOver Utility's Commands > "Command set" at
	// User ("Use your custom VoiceOver commands"), for a preset that
	// perceives the focused element: the inputs its Command Assignments
	// browser gives commands. nil is Built-in ("Use the default VoiceOver
	// commands"). Each assignment names a command by its description in
	// VoiceOver's Commands menu (VoiceOverCommandNames: "Open the VoiceOver
	// rotor", its earlier "Open the rotor" too, or a Quick Nav find target,
	// "Find the next heading") and gives it an
	// input: a VO key ("key", "VO+Shift+Y"), an Option-key command
	// ("optionKey", "Option+J"), a Quick Nav key ("quickNav", "y",
	// "Shift+Y", "ArrowLeft+ArrowDown") or a modified trackpad gesture
	// ("trackpad", "Command+flickRight"; the standard gestures can't be
	// changed). An input replaces what its key did by default and adds to
	// the command's own keys, which keep working: a Quick Nav key overrides
	// or extends single-key or arrow-key Quick Nav's, a VO key runs its
	// command, an Option-key command runs while VO+Shift+K has turned
	// Option-key commands on. Keyboard help (VO+K) and the Commands menu
	// (VO+H+H) describe them. NVDA is unaffected: VO keys and Quick Nav keys
	// never reach it, and its gestures are NVDASettings.Gestures.
	VoiceOverCommands []VoiceOverCommandAssignment
	// VoiceOverQuickNavTypingOff turns off VoiceOver Utility's Commands >
	// Quick Nav > "Always allow typing in text fields" ("Type text instead
	// of entering commands when the VoiceOver cursor is focused on a text
	// area"), for a preset that perceives the focused element. Apple states
	// no default; the zero value is on (low confidence), typed characters
	// reaching a focused text field whatever Quick Nav does. Off, while
	// single-key Quick Nav is on a character key in a focused text field is
	// VoiceOver's Quick Nav key, as anywhere else, unless VoiceOver is
	// interacting with the field (VO+Shift+ArrowDown); the type action then
	// goes key by key through VoiceOver. NVDA is unaffected: its modes that
	// take the keys keep them.
	VoiceOverQuickNavTypingOff bool
	// VoiceOverQuickNavLeftRight is VoiceOver Utility's Commands > Quick Nav
	// > "Left and right arrow keys", for a preset that perceives the focused
	// element: what pressing ArrowLeft and ArrowRight together does. Apple
	// states no default; the zero value is "arrow" (toggle arrow-key Quick
	// Nav, low confidence); "single" toggles single-key Quick Nav, "both"
	// both, "nothing" nothing (the arrows then are as any two arrows).
	VoiceOverQuickNavLeftRight VoiceOverQuickNavLeftRight
	// VoiceOverQuickNavToggleTone sets VoiceOver Utility's Commands > Quick
	// Nav > "When toggling Quick Nav" to Play Tone, for a preset that
	// perceives the focused element: turning single-key or arrow-key Quick
	// Nav on or off (VO+Q, VO+Shift+Q, ArrowLeft+ArrowRight) plays
	// "(sound: quick nav on)" / "(sound: quick nav off)" (low confidence in
	// the names) in place of the words; VoiceOverMuteSounds mutes it. Apple
	// states no default; the zero value is Speak (low confidence).
	VoiceOverQuickNavToggleTone bool
	// VoiceOverTrackpadScrollContent turns on VoiceOver Utility's Commands >
	// Trackpad Options > "Scroll gesture moves content instead of scroll
	// bar", for a preset that allows the voGesture action (Trackpad
	// Commander). Apple states no default; the zero value is off (Apple: "by
	// default content moves in the opposite direction of the direction
	// you're scrolling"), a three-finger flick down scrolling the page down.
	// On, the content follows the finger: a flick down scrolls up, a flick
	// right scrolls left, and so on. NVDA is unaffected: gestures never
	// reach it.
	VoiceOverTrackpadScrollContent bool
	// VoiceOverTrackpadAutoSelect turns on VoiceOver Utility's Commands >
	// Trackpad Options > "Automatically select items in lists and tables",
	// for a preset that allows the voGesture action: a touch, tap or drag on
	// an option, row, grid cell or tree item of a list box, grid, tree grid
	// or tree selects it as the finger lifts (a click, as VO+Return selects;
	// a Command-click adding it while VoiceOver is selecting multiple items
	// there). Flicks and VO keys don't. Apple states no default; the zero
	// value is off (low confidence). NVDA is unaffected.
	VoiceOverTrackpadAutoSelect bool
	// VoiceOverTrackpadPauseSpeech turns on VoiceOver Utility's Commands >
	// Trackpad Options > "Pause speech when not touching the trackpad", for
	// a preset that allows the voGesture action: a drag's speech is paused as
	// its finger lifts (as a two-finger tap pauses it), and resumed by the
	// next touch, drag (which pauses it again as it lifts) or two-finger tap
	// before VoiceOver says anything new.
	// Apple states no default; the zero value is off (low confidence). NVDA
	// is unaffected.
	VoiceOverTrackpadPauseSpeech bool
	// VoiceOverOptionKeyCommands turns on VoiceOver Utility's Commands >
	// "Also control VoiceOver with" Option Key ("Use an Option key to
	// control VoiceOver"), for a preset that perceives the focused element:
	// the session starts with Option-key commands on, as VO+Shift+K turns
	// them on (and VO+Shift+K still turns them off and on again). Apple
	// states no default; the zero value is off, today's behaviour.
	// VoiceOverWhichOptionKey picks the side. NVDA is unaffected: it hears
	// every Option key VoiceOver doesn't take, as before.
	VoiceOverOptionKeyCommands bool
	// VoiceOverWhichOptionKey is VoiceOver Utility's Commands > "Which
	// option key": the Option key whose assigned Option-key commands run
	// while they are on. Apple: "By default, use the right Option key"; ""
	// is "right" too, "left" and "either" the others. The other side's
	// Option keys stay typed keys, reaching the page and NVDA (Left
	// Option+E still types under "right"). A bare Alt+ or Option+ is the
	// left key (RightOption+ or AltRight+ the right).
	VoiceOverWhichOptionKey VoiceOverWhichOptionKey
	// VoiceOverNumPadCommander turns on VoiceOver Utility's Commands > "Also
	// control VoiceOver with" NumPad ("Use NumPad keys to control
	// VoiceOver"), for a preset that perceives the focused element: the
	// session starts with NumPad Commander on, as VO+Clear turns it on (and
	// VO+Clear still turns it off and on again). Apple states no default;
	// the zero value is off, today's behaviour. While on, the keypad's keys
	// are VoiceOver's and reach neither NVDA nor the page, as after
	// VO+Clear.
	VoiceOverNumPadCommander bool
	// VoiceOverTrackpadCommander turns on VoiceOver Utility's Commands >
	// "Also control VoiceOver with" Trackpad ("Use trackpad gestures to
	// control VoiceOver"), for a preset that allows the voGesture action:
	// the session starts with Trackpad Commander on, as VO with a two-finger
	// rotate clockwise turns it on (and the VO rotations still turn it off
	// and on). Apple states no default; the zero value is off, today's
	// behaviour. NVDA is unaffected: gestures never reach it.
	VoiceOverTrackpadCommander bool
	// VoiceOverInitialPosition is VoiceOver Utility's Navigation > "Initial
	// position of VoiceOver cursor", for a preset that perceives the focused
	// element: the zero value is "keyboard focused item" (taken as the
	// default; Apple doesn't state it). "first item in window" puts the
	// VoiceOver cursor on the page's first item, saying it after the web
	// area, when a page loads or a tab is entered with nothing focused.
	// Low confidence. NVDA is unaffected.
	VoiceOverInitialPosition VoiceOverInitialPosition
	// VoiceOverGrouping is VoiceOver Utility's Navigation > "Grouping
	// behavior", for a preset that perceives the focused element: the zero
	// value is Standard (taken as the default), today's behaviour: the
	// cursor stops on a group, then goes into it. "bookend groups" ("marks
	// where an area or group starts and ends"), "announce groups"
	// ("announces when you enter or leave an area or group") and "ignore
	// groups" ("doesn't identify or announce areas or groups") step over no
	// group: VO+ArrowRight / VO+ArrowLeft go straight to its items, Bookend
	// saying "<role>" on entering and "end of <role>" on leaving it,
	// Announce "<role>" and "out of <role>", Ignore nothing. "Tables always
	// require interaction": a table is one item, entered by
	// VO+Shift+ArrowDown. Apple prints no words: low confidence. NVDA is
	// unaffected.
	VoiceOverGrouping VoiceOverGrouping
	// VoiceOverCursorTrackingOff turns off VoiceOver Utility's Navigation >
	// "Synchronize keyboard focus and VoiceOver cursor" (taken to be on by
	// default), for a preset that perceives the focused element: each tab
	// starts with cursor tracking off, as VO+Shift+Fn+F3 turns it off (which
	// turns it on again). NVDA is unaffected.
	VoiceOverCursorTrackingOff bool
	// VoiceOverMousePointer is VoiceOver Utility's Navigation > "Mouse
	// pointer", for a preset that perceives the focused element: the zero
	// value is "ignores" (Ignores VoiceOver cursor, Apple's stated
	// default). "follows" moves the real pointer to each item the VoiceOver
	// cursor moves to, as VO+Fn+Command+F5 does; "moves" has a hover move
	// the VoiceOver cursor to the item under the pointer and say it, as
	// VO+Shift+Fn+F5 does. NVDA is unaffected (its mouse tracking hears a
	// hover as ever, not VoiceOver's pointer moves).
	VoiceOverMousePointer VoiceOverMousePointer
	// VoiceOverCursorWrapping turns on VoiceOver Utility's Navigation >
	// "Allow cursor wrapping" (taken to be off by default), for a preset
	// that perceives the focused element: VO+ArrowRight / VO+ArrowLeft (and
	// with Shift) on the last / first item go to the first / last one, and
	// VO+ArrowDown / VO+ArrowUp on the last / first group when navigating by
	// grouping items likewise, rather than playing the boundary sound. Low
	// confidence. NVDA is unaffected.
	VoiceOverCursorWrapping bool
	// VoiceOverSkipRedundantLabels turns on VoiceOver Utility's Navigation >
	// "Skip redundant labels" (taken to be off by default), for a preset
	// that perceives the focused element: a control whose name VoiceOver
	// has just said (its label's text, read by the VoiceOver cursor) is said
	// without it. Low confidence. NVDA is unaffected.
	VoiceOverSkipRedundantLabels bool
	// VoiceOverTabInteractOff turns off VoiceOver Utility's Navigation >
	// "Automatically interact when using tab key", for a preset that
	// perceives the focused element. It is on by default, as Apple's Tab key
	// page says (https://support.apple.com/guide/voiceover/vo2753/mac: "you
	// immediately interact with the item", and to stop it, "uncheck
	// 'Automatically interact when using tab key'"): Tab focusing a control
	// VoiceOver interacts with (a slider, stepper, splitter or text field)
	// starts interacting with it, with the interact sound, as
	// VO+Shift+ArrowDown would. Off, Tab only focuses it, the VO arrows
	// moving on to other items. Medium-high confidence. NVDA is unaffected.
	VoiceOverTabInteractOff bool
	// VoiceOverFastSearching turns on VoiceOver Utility's Navigation >
	// "Enable fast searching" (taken to be off by default), for a preset
	// that perceives the focused element: Command+letter (Meta+letter) out
	// of a text field, on the Command key VoiceOverFastSearchKey picks,
	// moves the VoiceOver cursor to the next item whose text starts with
	// that letter, with Shift the previous one; the key reaches neither
	// NVDA nor the page. The other Command key behaves normally. Low
	// confidence.
	VoiceOverFastSearching bool
	// VoiceOverFastSearchKey is "Enable fast searching"'s key pop-up, "Left
	// Command Key" or "Right Command Key": "left" (the default, "" too; low
	// confidence, Apple states none) or "right". Only that side's
	// Command+letter searches; the other side's goes on as with fast
	// searching off, to Chrome's shortcut (Command+L the address bar) or the
	// page. A bare Meta+ or Command+ (LeftCommand+, MetaLeft+) is the left
	// key, RightCommand+ (RightCmd+, CommandRight+, MetaRight+, RightMeta+)
	// the right. NVDA is unaffected.
	VoiceOverFastSearchKey VoiceOverFastSearchKey
	// VoiceOverMuteSounds turns on VoiceOver Utility's Sound > "Mute sound
	// effects" ("Turn off VoiceOver sound effects. This option doesn't
	// affect VoiceOver speech or the audio of other apps"; off by default),
	// for a preset that perceives the focused element: VoiceOver's
	// "(sound: …)" items (boundary, not found, interact, secure character,
	// …, and, low confidence as Apple doesn't say, the tones its Play Tone
	// settings and "speak notification" help tags play) are left out of
	// its feed. Its speech and NVDA's sounds and beeps are unaffected.
	VoiceOverMuteSounds bool
	// VoiceOverMacSelectKeys gives a closed native <select> the keys Chrome
	// gives it on macOS (session.Opts.MacSelectKeys; off by default):
	// ArrowUp / ArrowDown, Space, F4 and Alt+ArrowUp / ArrowDown open its
	// menu, VoiceOver saying "menu", its count of items and the highlighted
	// option ("menu, 3 items, Medium, checkmark"), and the value (with its
	// input and change events) changes only when an option is chosen there;
	// ArrowLeft / ArrowRight, Home / End and Page Up / Page Down don't
	// change or open it (they scroll), and Enter doesn't open it (it submits
	// its form by the form's first enabled submit button, if any). Off, a
	// closed <select> changes its value on the arrow keys, as Chrome on
	// Windows and Linux does. It is the page's behaviour, not a VoiceOver
	// setting: on, NVDA (which has no Mac version) hears the page behave as
	// on a Mac, in its own unchanged words.
	VoiceOverMacSelectKeys bool
	// VoiceOverMacColorPanel has an <input type="color"> open AppKit's
	// shared Colors panel, as Chrome on macOS does
	// (session.Opts.MacColorPanel; off by default), in place of Windows'
	// Color dialog: a non-modal window, "Colors", "window", with Red, Green
	// and Blue sliders (0 to 255) and a "Hex Color #" field (AppKit's RGB
	// Sliders mode: low confidence), and no OK or Cancel. Each change
	// gives the input its colour at once (input); closing the panel
	// (Command+W or Escape) or a click back in the page ends the chooser
	// (change, if the value changed). Off, both readers get Windows' Color
	// dialog, as before. It is the browser's behaviour, not a VoiceOver
	// setting: on, NVDA (which has no Mac version) hears the panel and the
	// page behave as on a Mac, in its own unchanged words. It needs
	// Perceive.Focused: with no screen reader listening, no chooser opens.
	VoiceOverMacColorPanel bool
	// VoiceOverMacPrintPreview has Chrome's print preview (window.print(),
	// Control+P, Command+P, File > Print…) be the Mac's version
	// (session.Opts.MacPrintPreview; off by default): "Save as PDF" as its
	// destination (medium-low confidence: a Mac with no printer installed),
	// so its action button is "Save", where focus lands first, and Cancel
	// before Save (button_strip.html.ts's <if expr="not is_win">), in the
	// tab order (Destination, Cancel, Save) and VoiceOver's VO+ArrowRight
	// walk alike. Off, both readers get Windows' version ("Microsoft Print
	// to PDF", Print before Cancel), as before. It is the browser's
	// behaviour, not a VoiceOver setting: on, NVDA (which has no Mac
	// version) hears the Mac dialog in its own unchanged words. It needs
	// Perceive.Focused: with no screen reader listening, no print preview
	// opens.
	VoiceOverMacPrintPreview bool
	// VoiceOverDetectLanguagesOff turns off VoiceOver Utility's Speech >
	// Voices > "Detect Languages" ("When VoiceOver recognizes the language
	// of the text that it's reading, it automatically switches to a voice
	// for that language"), for a preset that perceives the focused element.
	// Apple states no default; it is taken to be on (low-medium confidence),
	// so the zero value has VoiceOver mark, before the page's text in a
	// language other than its own (the text's nearest lang, else its
	// document's, as Chromium gives it as AXLanguage, from Blink's
	// AXObject::Language), the voice it switches
	// to, "(voice: French)", and "(voice: English)" as it switches back for
	// its own wording or text in English. Apple prints no words for the
	// switch, so the marker is low confidence; it isn't speech VO+Z repeats
	// or VO+Shift+C copies. Off, no markers. NVDA is unaffected.
	VoiceOverDetectLanguagesOff bool
	// VoiceOverActivities are VoiceOver Utility's Activities, for a preset
	// that perceives the focused element: each a named set of settings
	// ("Select the checkbox for the settings (such as Verbosity or Voices)
	// you want to include in the activity") tied to websites ("Apps and
	// Websites: Choose apps and websites to associate with an activity").
	// While the active tab's top document is on one of an activity's
	// websites, its settings apply over the session's own; leaving the site
	// restores them. VO+X opens the Activity Chooser (the activities and the
	// default), VO+X+X switches to the previous activity. See
	// VoiceOverActivity. nil for none. NVDA is unaffected: its configuration
	// profiles (NVDASettings.Profiles) are separate.
	VoiceOverActivities []VoiceOverActivity
	// NVDAModes are the modes an nvdaChangeMode action may set, for a preset
	// that allows it; nil means every mode (action.NVDAModes). When set, it
	// must include action.NVDAModeFocus, the default, so VoiceOver can always
	// be turned back on.
	NVDAModes []action.NVDAMode
	// NVDASpeechModes are the speech modes NVDA+S cycles through, for a
	// preset that perceives the focused element, as NVDA's
	// excludedSpeechModes setting limits them; nil means all of them
	// (NVDASpeechModes()). When set, it must include NVDASpeechTalk, the
	// default.
	NVDASpeechModes []NVDASpeechMode
	// NVDAKeyboardLayout is the simulated NVDA's keyboard layout, for a
	// preset that perceives the focused element: NVDAKeyboardDesktop (the
	// zero value) or NVDAKeyboardLaptop, as NVDA's keyboardLayout setting.
	NVDAKeyboardLayout NVDAKeyboardLayout
	// NVDALocale is the language the simulated NVDA speaks in, for a preset
	// that perceives the focused element, as NVDA's language setting: its
	// wording, symbol names and character descriptions from NVDA's own
	// files for it (see nvdalocale.Load). nil is NVDA's own English. It is
	// separate from VoiceOverLocale, which words VoiceOver.
	NVDALocale *nvdalocale.Locale
	// NVDATextLocales are the locales NVDA reads text in another language
	// with (a page's lang attribute), by NVDA's language code ("de", "fr"):
	// their symbols, as NVDA's autoLanguageSwitching processes such text
	// with that language's. Text in a language not here is read with
	// English's symbols. Like NVDALocale, they come from NVDA's own files.
	NVDATextLocales map[string]*nvdalocale.Locale
	// NVDASettings are the simulated NVDA's verbosity settings, for a preset
	// that perceives the focused element, as NVDA's settings dialog has
	// them; nil is NVDA's defaults (NVDADefaults). To change a few, start
	// from NVDADefaults().
	NVDASettings *NVDASettings
	// BrowserSpellcheckOff turns off the emulation of Chrome's own spell
	// checker, for a preset that perceives the focused element, as turning
	// off Chrome's Settings > Languages > Spell check does. On (the zero
	// value) is Chrome's default: Chrome checks the words of editable fields
	// (a <textarea>, a contenteditable, a text <input>) without
	// spellcheck="false", once focus has been in them and a word is
	// finished, and gives its markers to NVDA as spelling errors, which
	// NVDA reports as its NVDASettings say (ReportSpellingErrors,
	// SpellingErrorReport, AlertForSpellingErrors): "(sound: text error)"
	// typing a space after "teh", "spelling error" reading it; and to
	// VoiceOver as misspelled text: VO+T's "misspelled", VO+Command+E, and
	// VoiceOverMisspelled's mark. Turning it off silences both. The page's
	// CSS spelling-error highlights are reported either way. It is separate
	// from NVDASettings, being Chrome's.
	BrowserSpellcheckOff bool
}

// NVDAKeyboardLayout is which of NVDA's keyboard layouts its keys follow:
// the desktop one (the numpad for the review cursor and objects) or the
// laptop one (the same commands on letters and arrows, for keyboards with no
// numpad).
type NVDAKeyboardLayout string

const (
	NVDAKeyboardDesktop NVDAKeyboardLayout = "desktop"
	NVDAKeyboardLaptop  NVDAKeyboardLayout = "laptop"
)

// NVDASpeechMode is how the simulated NVDA speaks (NVDA's speech.SpeechMode),
// in whatever mode it is in. NVDA+S cycles through them.
type NVDASpeechMode string

const (
	NVDASpeechOff      NVDASpeechMode = "off"       // NVDA says nothing
	NVDASpeechBeeps    NVDASpeechMode = "beeps"     // a beep instead of each utterance
	NVDASpeechTalk     NVDASpeechMode = "talk"      // the default
	NVDASpeechOnDemand NVDASpeechMode = "on-demand" // speech only for commands that report something
)

// NVDASpeechModes returns every NVDASpeechMode, in NVDA's order (the order
// NVDA+S cycles in).
func NVDASpeechModes() []NVDASpeechMode {
	return []NVDASpeechMode{NVDASpeechOff, NVDASpeechBeeps, NVDASpeechTalk, NVDASpeechOnDemand}
}

// AllowedNVDASpeechModes are the speech modes NVDA+S cycles through under p:
// p.NVDASpeechModes, or all of them when it is nil.
func AllowedNVDASpeechModes(p Preset) []NVDASpeechMode {
	if p.NVDASpeechModes == nil {
		return NVDASpeechModes()
	}
	return slices.Clone(p.NVDASpeechModes)
}

// Perception selects which page state is captured each turn.
type Perception struct {
	Screenshot bool // a PNG of the viewport
	DOM        bool // the full DOM as HTML
	Focused    bool // a screen-reader view of the focused element
	Tabs       bool // the open tabs, active one flagged
}

// Validate reports every problem with p: a missing name or Describe, no
// actions, unknown or duplicate action types, actions that need a target
// when Targeting allows none, an unsupported Language, and unknown NVDA or
// VoiceOver settings.
func Validate(p Preset) error {
	var errs []error
	if p.Name == "" {
		errs = append(errs, errors.New("name is empty"))
	}
	if p.Describe == nil {
		errs = append(errs, errors.New("describe is nil"))
	}
	if _, err := Schema(p, jsonschema.DialectClaude); err != nil {
		errs = append(errs, err)
	}
	if _, err := ResolveLanguage(p.Language); err != nil {
		errs = append(errs, err)
	}
	if Allows(p, action.TypeNVDAChangeMode) && !p.Perceive.Focused {
		errs = append(errs, fmt.Errorf("%s needs Perceive.Focused: without it there is no screen reader to switch", action.TypeNVDAChangeMode))
	}
	if Allows(p, action.TypeVOGesture) && !p.Perceive.Focused {
		errs = append(errs, fmt.Errorf("%s needs Perceive.Focused: without it there is no VoiceOver to hear the gesture", action.TypeVOGesture))
	}
	if Allows(p, action.TypeNVDATouch) && !p.Perceive.Focused {
		errs = append(errs, fmt.Errorf("%s needs Perceive.Focused: without it there is no NVDA to hear the gesture", action.TypeNVDATouch))
	}
	if p.VoiceOverMacColorPanel && !p.Perceive.Focused {
		errs = append(errs, errors.New("VoiceOverMacColorPanel needs Perceive.Focused: with no screen reader listening, a colour input opens no chooser"))
	}
	if p.VoiceOverMacPrintPreview && !p.Perceive.Focused {
		errs = append(errs, errors.New("VoiceOverMacPrintPreview needs Perceive.Focused: with no screen reader listening, Chrome's print preview doesn't open"))
	}
	if Allows(p, action.TypeNVDATouch) && (p.NVDASettings == nil || !p.NVDASettings.TouchScreen) {
		errs = append(errs, fmt.Errorf("%s needs NVDASettings.TouchScreen: without a touch screen NVDA takes no touch gestures", action.TypeNVDATouch))
	}
	if p.NVDAModes != nil {
		for _, m := range p.NVDAModes {
			if _, err := action.ResolveNVDAMode(m); err != nil || m == "" {
				errs = append(errs, fmt.Errorf("NVDAModes: unknown mode %q", m))
			}
		}
		if !slices.Contains(p.NVDAModes, action.NVDAModeFocus) {
			errs = append(errs, fmt.Errorf("NVDAModes must include %q, the default", action.NVDAModeFocus))
		}
	}
	if p.NVDABrailleCells != 0 && (p.NVDABrailleCells < NVDABrailleMinCells || p.NVDABrailleCells > NVDABrailleMaxCells) {
		errs = append(errs, fmt.Errorf("NVDABrailleCells: %d is out of range (%d to %d, or 0 for %d)", p.NVDABrailleCells, NVDABrailleMinCells, NVDABrailleMaxCells, NVDABrailleDefaultCells))
	}
	switch p.NVDAKeyboardLayout {
	case "", NVDAKeyboardDesktop, NVDAKeyboardLaptop:
	default:
		errs = append(errs, fmt.Errorf("NVDAKeyboardLayout: unknown layout %q", p.NVDAKeyboardLayout))
	}
	if p.NVDASpeechModes != nil {
		for _, m := range p.NVDASpeechModes {
			if !slices.Contains(NVDASpeechModes(), m) {
				errs = append(errs, fmt.Errorf("NVDASpeechModes: unknown speech mode %q", m))
			}
		}
		if !slices.Contains(p.NVDASpeechModes, NVDASpeechTalk) {
			errs = append(errs, fmt.Errorf("NVDASpeechModes must include %q, the default", NVDASpeechTalk))
		}
	}
	if p.NVDASettings != nil {
		if err := validateNVDASettings(*p.NVDASettings); err != nil {
			errs = append(errs, err)
		}
	}
	errs = append(errs, validateVoiceOverText(p)...)
	errs = append(errs, validateVoiceOverControls(p)...)
	errs = append(errs, validateVoiceOverAnnouncements(p)...)
	errs = append(errs, validateVoiceOverHints(p)...)
	errs = append(errs, validateVoiceOverWeb(p)...)
	errs = append(errs, validateVoiceOverCommands(p)...)
	errs = append(errs, validateVoiceOverActivities(p)...)
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("preset %q: %w", p.Name, err)
	}
	return nil
}

// Schema returns the JSON schema of one action the agent may emit under p,
// in dialect (see action.Schema). The nvdaChangeMode mode is limited to
// p.NVDAModes when set; in jsonschema.DialectOpenAIStrict, where mode is
// nullable, its enum keeps null.
func Schema(p Preset, dialect jsonschema.Dialect) (map[string]any, error) {
	s, err := action.Schema(p.Actions, p.Targeting, dialect)
	if err != nil || p.NVDAModes == nil || !Allows(p, action.TypeNVDAChangeMode) {
		return s, err
	}
	data := schemaData(s, action.TypeNVDAChangeMode)
	if mode, ok := data["properties"].(map[string]any)["mode"].(map[string]any); ok {
		enum := make([]any, 0, len(p.NVDAModes)+1)
		for _, m := range p.NVDAModes {
			enum = append(enum, string(m))
		}
		if old, _ := mode["enum"].([]any); slices.Contains(old, nil) {
			enum = append(enum, nil)
		}
		mode["enum"] = enum
	}
	return s, nil
}

// schemaData returns the data schema t's actions have in the action schema
// s: the one data of a jsonschema.DialectClaude envelope, or the data of t's
// own variant in a jsonschema.DialectOpenAIStrict anyOf (nil if s has none).
func schemaData(s map[string]any, t action.Type) map[string]any {
	variants, ok := s["anyOf"].([]any)
	if !ok {
		data, _ := s["properties"].(map[string]any)["data"].(map[string]any)
		return data
	}
	for _, v := range variants {
		props, _ := v.(map[string]any)["properties"].(map[string]any)
		typ, _ := props["type"].(map[string]any)
		if enum, _ := typ["enum"].([]any); slices.Equal(enum, []any{string(t)}) {
			data, _ := props["data"].(map[string]any)
			return data
		}
	}
	return nil
}

// AllowedNVDAModes are the modes p lets an nvdaChangeMode action set:
// p.NVDAModes, or every mode when it is nil.
func AllowedNVDAModes(p Preset) []action.NVDAMode {
	if p.NVDAModes == nil {
		return action.NVDAModes()
	}
	return slices.Clone(p.NVDAModes)
}

// Allows reports whether p lets the agent emit action type t.
func Allows(p Preset, t action.Type) bool {
	return slices.Contains(p.Actions, t)
}

// Check reports why a can't be performed under p: a type p doesn't allow, a
// payload that fails action.Validate, or a target kind p's Targeting doesn't
// allow. It returns nil when a is fine to perform.
func Check(p Preset, a action.Action) error {
	if !Allows(p, a.Type) {
		return fmt.Errorf("%s: not allowed by preset %q", a.Type, p.Name)
	}
	if err := action.Validate(a); err != nil {
		return err
	}
	if d, ok := a.Data.(action.NVDAChangeMode); ok {
		m, _ := action.ResolveNVDAMode(d.Mode)
		if !slices.Contains(AllowedNVDAModes(p), m) {
			return fmt.Errorf("%s: mode %q not allowed by preset %q (allowed: %q)", a.Type, m, p.Name, AllowedNVDAModes(p))
		}
	}
	return action.CheckTargeting(a, p.Targeting)
}

// UsesArtifacts reports whether p allows any action that reads or writes the
// artifacts directory, so a run with p needs one configured.
func UsesArtifacts(p Preset) bool {
	return slices.ContainsFunc(p.Actions, action.IsArtifact)
}

// WithArtifacts returns a copy of p that also allows the artifact actions
// (screenshot, createArtifact, readArtifact, listArtifacts) it doesn't
// already allow.
func WithArtifacts(p Preset) Preset {
	p.Actions = slices.Clone(p.Actions)
	for _, t := range action.ArtifactTypes() {
		if !Allows(p, t) {
			p.Actions = append(p.Actions, t)
		}
	}
	return p
}
