// Package session owns one live browser: it launches it, performs actions on
// it, captures the page state the agent perceives, and closes it. It is the
// only package in this module that talks to Playwright.
//
// A *Browser is created by Open and must be released with Close; whoever
// calls Open owns the lifecycle. The fine-grained functions (Perform,
// Snapshot, Tabs, Navigate) never start or stop a browser.
//
// There is no package-level state: every Open starts its own Playwright
// driver and browser, so separate Browsers are fully independent and can be
// used from separate goroutines. A single *Browser must be used by one
// goroutine at a time.
package session

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
	"github.com/mxschmitt/playwright-go"
)

// Size is a width and height in CSS pixels.
type Size struct {
	Width  int
	Height int
}

// DefaultViewport returns the viewport used when Opts.Viewport is nil:
// 1280x720.
func DefaultViewport() Size {
	return Size{Width: 1280, Height: 720}
}

// Opts configures Open. Paths must be absolute; the root package's
// ResolveDirs produces them.
type Opts struct {
	// Browser to launch. The zero value means engine.Default (Chromium).
	Browser engine.Browser
	// Headed shows the browser window. The default is headless.
	Headed bool
	// Viewport is the page size, which is also the size of the recorded
	// video. nil means DefaultViewport().
	Viewport *Size
	// Locale is the browser's locale, a BCP 47 language tag such as en-GB or
	// cs-CZ: what navigator.language says, the Accept-Language header, and
	// how pages format dates, times and numbers. "" leaves the browser's own
	// (en-US).
	Locale string
	// UserDataDir is a browser profile directory, for a persistent context.
	// nil launches an anonymous, non-persistent context with no profile
	// directory at all.
	UserDataDir *string
	// VideoDir receives Playwright's recording of the browser context, which
	// every session makes. Required.
	VideoDir string
	// ArtifactsDir is where the artifact actions (screenshot,
	// createArtifact, readArtifact, listArtifacts) operate. Required; it is
	// created on the first artifact written.
	ArtifactsDir string
	// ConsoleLog is the absolute path of a JSON Lines file that receives,
	// as they happen, every console message, uncaught page error and page
	// crash, from every tab (including tabs the page opens by itself) and
	// worker, plus tab, navigation and active-tab events, and the turn
	// markers LogTurn writes. Each record is written straight to the file,
	// so it survives the process being killed. "" keeps no log. It is
	// best-effort: failing to create or write it never fails the session.
	// The text is recorded as the page logged it, secrets included.
	ConsoleLog string
	// ConsoleLogFieldCap caps each console text, error name, message and
	// stack, and each URL (page, source, worker), in bytes; a record with a
	// cut field is flagged "truncated". 0 means
	// DefaultConsoleLogFieldCap.
	ConsoleLogFieldCap int
	// ConsoleLogMaxBytes caps the console log file. Past it, one "dropped"
	// record is written and the rest are only counted, in the final
	// "closed" record. 0 means DefaultConsoleLogMaxBytes.
	ConsoleLogMaxBytes int64
	// NetworkLog is the absolute path of a JSON Lines file that receives,
	// as they happen, every response with status 400 or above (with the
	// start of a text body) and every request that got no response, from
	// every tab, popup, worker and service worker, with the same tab and
	// turn records as the console log; Network configures it (e.g. to record
	// every request). "" keeps no log. Like the console log it survives the
	// process being killed and is best-effort. URLs are redacted, only an
	// allowlist of headers is kept, and request bodies are left out unless
	// opted in; response bodies are kept as the server sent them.
	NetworkLog string
	// Network configures the network log. The zero value records failures.
	Network NetworkLogOpts
	// NativeSelectMenus keeps Chromium's own native <select> dropdowns. By
	// default, a native single-choice <select> in Chromium behaves with the
	// keyboard and the mouse as Chromium's own does on Linux, on every
	// platform, and the screen readers hear its dropdown open, move and
	// close (see selectmenu.go). Chromium's own dropdown is drawn outside the
	// page, so the readers hear nothing of it, and on macOS it is a native
	// menu that, in an automated browser, isn't shown and gets no keys. It
	// changes nothing in Firefox.
	NativeSelectMenus bool
	// MacSelectKeys gives a closed native single-choice <select> Chromium's
	// macOS keys (see selectmenu.go): ArrowUp / ArrowDown (with or without
	// Alt), Space and F4 open its dropdown, and the value changes only when
	// an option is chosen there; ArrowLeft / ArrowRight, Home / End and Page
	// Up / Page Down leave it alone (they scroll), and Enter doesn't open it
	// (it submits the form by its first enabled submit button, if any). Off
	// (the default), it takes Chromium's keys on Windows and Linux, and
	// nothing changes for either screen reader. On, the page behaves as on a Mac,
	// where VoiceOver hears the menu open; NVDA, which has no Mac version,
	// only follows the page (its wording is unchanged). It changes nothing
	// with NativeSelectMenus or in Firefox.
	MacSelectKeys bool
	// MacColorPanel has an <input type="color"> open a model of AppKit's
	// shared Colors panel (NSColorPanel), as Chrome on macOS does, in place
	// of Windows' Color dialog (see colorpanel.go): a non-modal "Colors"
	// window of Red, Green and Blue sliders and a "Hex Color #" field, with
	// no OK and no Cancel, each change given to the input at once (input),
	// and closing it (Command+W, Escape) or a click back in the page ending
	// the chooser (change, if the value changed). Off (the default), both
	// screen readers get Windows' Color dialog, as before. On, VoiceOver
	// meets the Mac panel; NVDA, which has no Mac version, hears the same
	// panel and page in its own unchanged wording. It changes nothing in
	// Firefox.
	MacColorPanel bool
	// MacPrintPreview has Chrome's print preview (window.print(),
	// Control+P, Command+P) be the Mac's version (see printpreview.go):
	// "Save as PDF" its destination, so its action button is "Save", where
	// focus lands first, and the button strip's Cancel comes before Save
	// (tab order Destination, Cancel, Save; VoiceOver's VO+ArrowRight walk
	// the same). Off (the default), both screen readers get Windows'
	// version ("Microsoft Print to PDF", Print before Cancel), as before.
	// On, VoiceOver meets the Mac dialog; NVDA, which has no Mac version,
	// hears the same dialog in its own unchanged wording. It changes
	// nothing in Firefox.
	MacPrintPreview bool
}

// Browser is one live browser session. Its fields are private: use the
// functions in this package.
type Browser struct {
	browser      playwright.Browser // nil for a persistent context
	context      playwright.BrowserContext
	active       playwright.Page
	pw           *playwright.Playwright
	announcer    *announcer // nil unless StartAnnouncing was called
	nvda         *nvdaState // the simulated NVDA's mode and reading cursor; nil until first needed
	logs         *debugLogs // nil unless Opts.ConsoleLog or NetworkLog is set (and could be opened)
	engine       engine.Browser
	artifactsDir string
	closed       bool
	selectMenus  bool // native <select> menus behave as on Linux (see selectmenu.go)
	formPopups   bool // Chrome's datalist, date and time popups are emulated (see formpopup.go)
	// printPreview is set when window.print() opens Chrome's print preview
	// (see printpreview.go); printAsked is the key that asked for it in the
	// action being done ("Control+P"), "" for none.
	printPreview bool
	printAsked   string
	// macColorPanel has a colour input open the Mac's Colors panel, not
	// Windows' Color dialog (Opts.MacColorPanel, see colorpanel.go).
	macColorPanel bool
	// macPrintPreview has Chrome's print preview be the Mac's
	// (Opts.MacPrintPreview, see printpreview.go).
	macPrintPreview bool
	// contentLangs are the documents' Content-Language headers (their first
	// language) by URL, from every response since Open (see doclang.go).
	contentLangs *sync.Map
	// voiceOverHintsOff turns VoiceOver's hints off (SetVoiceOverHints).
	voiceOverHintsOff bool
	// voiceOverBraille turns VoiceOver's braille display output on
	// (SetVoiceOverBraille, vobraille.go).
	voiceOverBraille bool
	// voiceOverBrailleLayout is VoiceOver Utility's Braille > Layout for
	// that display (SetVoiceOverBrailleLayout).
	voiceOverBrailleLayout preset.VoiceOverBrailleLayout
	// nvdaBraille turns NVDA's braille display output on (SetNVDABraille,
	// nvdabraille.go).
	nvdaBraille bool
	// nvdaBrailleCells is how many cells that display has
	// (SetNVDABrailleCells; 0: preset.NVDABrailleDefaultCells).
	nvdaBrailleCells int

	// voiceOverInstructionsOff turns VoiceOver's "Speak instructions for
	// using the item in the VoiceOver cursor" off (SetVoiceOverInstructions).
	voiceOverInstructionsOff bool
	// voiceOverHelpTags is VoiceOver's "When an item has a help tag"
	// (SetVoiceOverHelpTags).
	voiceOverHelpTags preset.VoiceOverHelpTags
	// voiceOverCustomActions is VoiceOver's "When an item has custom
	// actions" (SetVoiceOverCustomActions).
	voiceOverCustomActions preset.VoiceOverCustomActions
	// voiceOverMoreContent is VoiceOver's "When an item has more
	// content" (SetVoiceOverMoreContent).
	voiceOverMoreContent preset.VoiceOverMoreContent
	// voiceOverMuteSounds is VoiceOver's "Mute sound effects"
	// (SetVoiceOverMuteSounds).
	voiceOverMuteSounds bool
	// voiceOverModifier is VoiceOver's General > "VoiceOver modifier"
	// (SetVoiceOverModifier; see vokeyannounce.go), and voCapsPresses how
	// many lone Caps Lock presses VoiceOver has had in a row, with no
	// other action between, in this batch.
	voiceOverModifier preset.VoiceOverModifier
	voCapsPresses     int
	// voiceOverLocale is the language VoiceOver speaks in, nil for English
	// (SetVoiceOverLocale).
	voiceOverLocale *voiceoverlocale.Locale
	// voiceOverDetectLangsOff turns VoiceOver's "Detect Languages" off
	// (SetVoiceOverDetectLanguages).
	voiceOverDetectLangsOff bool
	// voiceOverLoad is what VoiceOver speaks when a page loads
	// and while it loads (SetVoiceOverSpeakSummary, SetVoiceOverAutoSpeak,
	// SetVoiceOverPageLoading).
	voiceOverLoad voLoadSettings
	// voiceOverText are VoiceOver's Verbosity > Text settings (SetVoiceOverPunctuation
	// and the others; see voverbosity.go).
	voiceOverText voTextSettings
	// voiceOverControls are VoiceOver's Verbosity > Speech > "Additional
	// options" (SetVoiceOverControlVerbosity; see voverbosity.go).
	voiceOverControls map[string]preset.VoiceOverControlSetting
	// voiceOverAnnounce are VoiceOver's Verbosity > Announcements settings
	// for changes under its cursor (SetVoiceOverStatusChanges and the
	// others; see vocursorchange.go).
	voiceOverAnnounce voAnnounceSettings
	// voiceOverWeb are VoiceOver's Web > Navigation and Web Rotor settings (SetVoiceOverNavigateImages
	// and the others; see voweb.go).
	voiceOverWeb voWebSettings
	// voiceOverCommands are VoiceOver's User command set
	// (SetVoiceOverCommands; see vocommands.go), nil for Built-in.
	voiceOverCommands []preset.VoiceOverCommandAssignment
	// voiceOverActivities are VoiceOver's Activities
	// (SetVoiceOverActivities; see voactivity.go), nil for none.
	voiceOverActivities []preset.VoiceOverActivity
	// voiceOverNav are VoiceOver's Navigation settings (SetVoiceOverGrouping
	// and the others; see vonav.go).
	voiceOverNav voNavSettings
	// voiceOverQuickNav are VoiceOver's Commands > Quick Nav options
	// (SetVoiceOverQuickNavTyping and the others; see voquicknav.go).
	voiceOverQuickNav voQuickNavSettings
	// voiceOverTrackpad are VoiceOver's Commands > Trackpad Options
	// (SetVoiceOverTrackpadScrollContent and the others; see
	// votrackpadoptions.go).
	voiceOverTrackpad voTrackpadSettings
	// voiceOverCommander are VoiceOver's Commands > "Also control VoiceOver
	// with" and "Which option key" (SetVoiceOverOptionKeyCommands and the
	// others; see vocommandscategory.go).
	voiceOverCommander voCommanderSettings
	// closedTabs are the addresses of the tabs closed (closeTab), the last
	// closed last, which Control+Shift+T reopens (see browserkeys.go).
	closedTabs []string
	// popups records the tabs opened during an action, which Chrome brings
	// to the front when the page opened them (see popups.go).
	popups *popupWatch
}

// Engine reports which browser b is.
func Engine(b *Browser) engine.Browser {
	return b.engine
}

// Open launches a browser as opts describes and returns it with one blank tab
// active. The Playwright driver and the browser must already be installed
// (see the browserinstall package). On error, anything already started is
// shut down again.
func Open(opts Opts) (*Browser, error) {
	eng, err := engine.Resolve(opts.Browser)
	if err != nil {
		return nil, fmt.Errorf("session: %w", err)
	}
	if err := validateOpts(opts); err != nil {
		return nil, fmt.Errorf("session: %w", err)
	}
	size := viewport(opts.Viewport)

	// An explicit, empty RunOptions keeps playwright-go quiet and leaves the
	// caller's global log output alone.
	pw, err := playwright.Run(&playwright.RunOptions{})
	if err != nil {
		return nil, fmt.Errorf("session: starting playwright (call browserinstall.Ensure first?): %w", err)
	}
	b := &Browser{engine: eng, pw: pw, artifactsDir: opts.ArtifactsDir, contentLangs: &sync.Map{}, macColorPanel: opts.MacColorPanel, macPrintPreview: opts.MacPrintPreview}
	b.logs = startLogs(opts, eng)

	if err := launch(b, browserType(pw, eng), opts, size); err != nil {
		_ = Close(b)
		return nil, fmt.Errorf("session: launching %s: %w", eng, err)
	}
	// Before any page loads, so every document's language is known.
	listenContentLangs(b.contentLangs, b.context)
	watchPopups(b)
	if b.logs != nil {
		// Before any page loads, so the first document's events are kept.
		listenLogs(b.logs, b.context)
	}
	if err := installSelectMenus(b, opts); err != nil {
		_ = Close(b)
		return nil, fmt.Errorf("session: installing the <select> menus: %w", err)
	}
	if err := installFormPopups(b); err != nil {
		_ = Close(b)
		return nil, fmt.Errorf("session: installing the form popups: %w", err)
	}
	if err := installPrintPreview(b); err != nil {
		_ = Close(b)
		return nil, fmt.Errorf("session: installing the print preview: %w", err)
	}

	// A persistent context opens with a page already; reuse it.
	if pages := b.context.Pages(); len(pages) > 0 {
		setActive(b, pages[0])
		return b, nil
	}
	page, err := b.context.NewPage()
	if err != nil {
		_ = Close(b)
		return nil, fmt.Errorf("session: opening first tab: %w", err)
	}
	setActive(b, page)
	return b, nil
}

func validateOpts(opts Opts) error {
	var errs []error
	if opts.VideoDir == "" || !filepath.IsAbs(opts.VideoDir) {
		errs = append(errs, fmt.Errorf("VideoDir %q must be an absolute path", opts.VideoDir))
	}
	if opts.ArtifactsDir == "" || !filepath.IsAbs(opts.ArtifactsDir) {
		errs = append(errs, fmt.Errorf("ArtifactsDir %q must be an absolute path", opts.ArtifactsDir))
	}
	if opts.UserDataDir != nil && !filepath.IsAbs(*opts.UserDataDir) {
		errs = append(errs, fmt.Errorf("UserDataDir %q must be an absolute path", *opts.UserDataDir))
	}
	if v := opts.Viewport; v != nil && (v.Width <= 0 || v.Height <= 0) {
		errs = append(errs, fmt.Errorf("Viewport %dx%d must be positive", v.Width, v.Height))
	}
	if opts.Locale != "" && !ValidLocale(opts.Locale) {
		errs = append(errs, fmt.Errorf("Locale %q is no language tag (e.g. en-GB, cs-CZ)", opts.Locale))
	}
	errs = append(errs, validateConsoleLog(opts)...)
	errs = append(errs, validateNetworkLog(opts)...)
	return errors.Join(errs...)
}

// localePattern is a BCP 47 language tag, as far as a browser's locale
// goes: a language, then subtags (script, region, variant), e.g. en,
// en-GB, zh-Hant-TW.
var localePattern = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// ValidLocale reports whether tag is a language tag a browser's locale can
// be set to (Opts.Locale).
func ValidLocale(tag string) bool {
	return localePattern.MatchString(tag)
}

// locale is Opts.Locale for Playwright: nil for the browser's own.
func locale(tag string) *string {
	if tag == "" {
		return nil
	}
	return playwright.String(tag)
}

func viewport(v *Size) *playwright.Size {
	s := DefaultViewport()
	if v != nil {
		s = *v
	}
	return &playwright.Size{Width: s.Width, Height: s.Height}
}

func browserType(pw *playwright.Playwright, eng engine.Browser) playwright.BrowserType {
	if eng == engine.Firefox {
		return pw.Firefox
	}
	return pw.Chromium
}

// launch starts either a persistent context (with a profile directory) or a
// browser plus a fresh, non-persistent context (with no profile directory).
func launch(b *Browser, bt playwright.BrowserType, opts Opts, size *playwright.Size) error {
	headless := playwright.Bool(!opts.Headed)
	video := &playwright.RecordVideo{Dir: playwright.String(opts.VideoDir), Size: size}

	if opts.UserDataDir != nil {
		ctx, err := bt.LaunchPersistentContext(*opts.UserDataDir, playwright.BrowserTypeLaunchPersistentContextOptions{
			Headless:    headless,
			Viewport:    size,
			Locale:      locale(opts.Locale),
			RecordVideo: video,
		})
		if err != nil {
			return err
		}
		b.context = ctx
		return nil
	}

	br, err := bt.Launch(playwright.BrowserTypeLaunchOptions{Headless: headless})
	if err != nil {
		return err
	}
	b.browser = br
	ctx, err := br.NewContext(playwright.BrowserNewContextOptions{
		Viewport:    size,
		Locale:      locale(opts.Locale),
		RecordVideo: video,
	})
	if err != nil {
		return err
	}
	b.context = ctx
	return nil
}

// Close shuts b down: the context first (which finishes writing the video),
// then the browser, then the Playwright driver. The network log's queued
// error bodies get a short window to arrive first, while the context can
// still fetch them. The debug logs are finished once the context has closed,
// so what pages log while unloading is kept. Every step runs even if an earlier one fails; the first error is
// returned. Closing an already closed Browser does nothing.
func Close(b *Browser) error {
	if b == nil || b.closed {
		return nil
	}
	b.closed = true
	stopAnnouncer(b)

	var errs []error
	drainNetwork(b.logs)
	if b.context != nil {
		errs = append(errs, b.context.Close())
	}
	stopLogs(b.logs)
	if b.browser != nil {
		errs = append(errs, b.browser.Close())
	}
	if b.pw != nil {
		errs = append(errs, b.pw.Stop())
	}
	for _, err := range errs {
		if err != nil {
			return fmt.Errorf("session: closing: %w", err)
		}
	}
	return nil
}

// Navigate points the active tab at url. It is for the caller (e.g. the
// starting page of a run), so unlike the agent's goTo action it accepts any
// URL the browser does.
func Navigate(b *Browser, url string) error {
	if err := checkOpen(b); err != nil {
		return err
	}
	if dialogOpen(gateOf(b)) {
		return errors.New("session: a JavaScript dialog is open and the page waits for it: close it first (Enter presses its focused button, Escape cancels it)")
	}
	if _, err := b.active.Goto(url); err != nil {
		return fmt.Errorf("session: navigating to %q: %w", url, err)
	}
	return nil
}

func checkOpen(b *Browser) error {
	if b == nil || b.closed {
		return errors.New("session: browser is closed")
	}
	return nil
}
