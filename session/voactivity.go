package session

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's Activities, from Apple's Activities category of VoiceOver
// Utility (https://support.apple.com/guide/voiceover/activities-category-cpvouactivities/mac)
// and its interaction commands (https://support.apple.com/guide/voiceover/cpvokys07/mac):
//
//   - An activity is a named set of settings ("Select the checkbox for the
//     settings (such as Verbosity or Voices) you want to include in the
//     activity") tied to websites ("Apps and Websites: Choose apps and
//     websites to associate with an activity"): preset.VoiceOverActivity,
//     set with SetVoiceOverActivities. It carries the Verbosity settings
//     (Text, Speech with its per-control "Additional options",
//     Announcements and Hints: medium confidence, as Apple doesn't list the
//     category setting by setting), Voices' Detect Languages, Web > Navigation
//     and, as Apple's 10.9 appendix lists them, Hot Spots: its own set of hot
//     spots, in use while it is in force (vohotspot.go's voHotSetName; low
//     confidence, as Apple prints nothing more).
//   - While the active tab's top document is on one of an activity's
//     websites (checked as a page loads, the tab changes or the page
//     navigates: voSyncActivity), its included settings apply over the
//     session's own; leaving the site restores them. A setting it doesn't
//     include stays the session's, as changed meanwhile (the Verbosity
//     rotor's changes too).
//   - VO-X ("Open the Activity Chooser") opens a menu like the Hot Spot
//     Chooser of VoiceOver's own settings (preset.VoiceOverActivityDefault)
//     and the activities, the one in force selected; Return or Space uses
//     the selected one until the page changes (another URL, or a reload),
//     when the site's own is used again.
//   - VO-X-X ("Switch to the previous activity"): X again, VO still down,
//     goes back to the activity in force before the current one, the same
//     way.
//
// Apple prints no words for the chooser or a switch: "Activity Chooser",
// the activity's name (and "Default") said on switching are low confidence
// (voWords). A switch by site to an activity says its name: VoiceOver
// "identifies the activity" as you "switch to or open an app or website
// that you associated an activity with", "if verbosity is set to Medium or
// High" (voSiteActivitySaid). On a page load it comes before the page's
// title and "web content" (Apple gives no order: low confidence). Leaving
// the site, the same activity staying in force, a choice by hand still in
// force and SetVoiceOverActivities say nothing. NVDA hears none of it, and
// its own configuration profiles (profiles.go) are separate and silent.

// voActivitySettings are the settings an activity can carry, as the
// announcer holds them.
type voActivitySettings struct {
	text           voTextSettings
	hintsOff       bool
	helpTags       preset.VoiceOverHelpTags
	customActions  preset.VoiceOverCustomActions
	moreContent    preset.VoiceOverMoreContent
	detectLangsOff bool
	web            voWebSettings
	// announce is Verbosity > Announcements; controls Verbosity > Speech >
	// "Additional options", the per-control verbosity.
	announce voAnnounceSettings
	controls map[string]preset.VoiceOverControlSetting
}

// voActivityState is the activity in force on an announcer.
type voActivityState struct {
	// current is the activity in force by name, "" for VoiceOver's own
	// settings; prev the one in force before it (VO-X-X).
	current, prev string
	// base are the session's own settings while an activity is in force:
	// its included ones are restored from them on leaving it.
	base *voActivitySettings
	// url is the active tab's page (without its fragment) the activity was
	// last chosen for; chosen is set when the user chose it (VO-X, VO-X-X),
	// kept until the page changes.
	url    string
	chosen bool
}

// SetVoiceOverActivities sets VoiceOver Utility's Activities for b
// (preset.Preset's VoiceOverActivities; nil for none): the activity whose
// website the active tab's page is on applies its settings over the
// session's own, set by the other SetVoiceOver… calls before it. NVDA is
// unaffected.
func SetVoiceOverActivities(b *Browser, acts []preset.VoiceOverActivity) {
	acts = slices.Clone(acts)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		voSwitchActivity(a, "") // back to the session's own settings
		a.voActivities = acts
		a.voAct = voActivityState{}
		voSiteActivity(a, false) // configuration: nothing is said
		a.mu.Unlock()
	}
	b.voiceOverActivities = acts
}

// VoiceOverActivity is the name of the activity in force in b's VoiceOver,
// "" for its own settings (no activity, or none announcing).
func VoiceOverActivity(b *Browser) string {
	a := b.announcer
	if a == nil {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.voAct.current
}

// voActivityOf is a's activity named name, false for none.
func voActivityOf(a *announcer, name string) (preset.VoiceOverActivity, bool) {
	i := slices.IndexFunc(a.voActivities, func(x preset.VoiceOverActivity) bool { return x.Name == name })
	if name == "" || i < 0 {
		return preset.VoiceOverActivity{}, false
	}
	return a.voActivities[i], true
}

// voActivityGet is a's settings an activity can carry.
func voActivityGet(a *announcer) voActivitySettings {
	return voActivitySettings{text: a.voText, hintsOff: a.hintsOff, helpTags: a.helpTags, customActions: a.customActions, moreContent: a.moreContent, detectLangsOff: a.voDetectLangsOff, web: a.voWeb, announce: a.voAnnounce, controls: a.voControls}
}

// voActivityPut makes s a's settings, as their setters do.
func voActivityPut(a *announcer, s voActivitySettings) {
	a.voText, a.helpTags, a.customActions, a.moreContent, a.voWeb, a.voAnnounce, a.voControls = s.text, s.helpTags, s.customActions, s.moreContent, s.web, s.announce, s.controls
	if s.hintsOff {
		a.hint = nil
	}
	a.hintsOff = s.hintsOff
	if s.detectLangsOff != a.voDetectLangsOff && a.vo != nil {
		a.vo.voice = "" // its own voice, as it starts again
	}
	a.voDetectLangsOff = s.detectLangsOff
}

// voActivityValues are act's settings over s: those it includes are its
// own, the rest s's.
func voActivityValues(s voActivitySettings, act preset.VoiceOverActivity) voActivitySettings {
	t := &s.text
	set := func(in bool, apply func()) {
		if in {
			apply()
		}
	}
	set(act.Punctuation != "", func() { t.punctuation = act.Punctuation })
	set(act.TypingEcho != "", func() { t.typing = act.TypingEcho })
	set(act.Capitals != "", func() { t.capitals = act.Capitals })
	set(act.Deleting != "", func() { t.deleting = act.Deleting })
	set(act.Links != "", func() { t.links = act.Links })
	set(act.TextAttributes != "", func() { t.attributes = act.TextAttributes })
	set(act.RepeatedPunctuation != "", func() { t.repeatedPunct = act.RepeatedPunctuation })
	set(act.RepeatedSpaces != "", func() { t.repeatedSpaces = act.RepeatedSpaces })
	set(act.Indentation != "", func() { t.indentation = act.Indentation })
	set(act.MovingCursor != "", func() { t.cursor = act.MovingCursor })
	set(act.Misspelled != "", func() { t.misspelled = act.Misspelled })
	set(act.Numbers != "", func() { t.numbers = act.Numbers })
	set(act.SpeechVerbosity != "", func() { t.speech = act.SpeechVerbosity })
	n := &s.announce
	set(len(act.ControlVerbosity) > 0, func() { s.controls = maps.Clone(act.ControlVerbosity) })
	set(act.ModifierKeys != nil, func() { n.modifierKeys = *act.ModifierKeys })
	set(act.CapsLock != nil, func() { n.capsLockOff = !*act.CapsLock })
	set(act.TableRowHeader != nil, func() { n.rowHeaderOff = !*act.TableRowHeader })
	set(act.DialogText != nil, func() { n.dialogTextOff = !*act.DialogText })
	set(act.StatusChanges != "", func() { n.status = act.StatusChanges })
	set(act.ProgressChanges != "", func() { n.progress = act.ProgressChanges })
	set(act.RowChanges != "", func() { n.rows = act.RowChanges })
	set(act.SizeUnits != "", func() { n.sizeUnits = act.SizeUnits })
	set(act.SpeakUnderMouse != nil, func() { n.underMouseOff = !*act.SpeakUnderMouse })
	set(act.PhoneticCharacters != nil, func() { t.phonetic = *act.PhoneticCharacters })
	set(act.Hints != nil, func() { s.hintsOff = !*act.Hints })
	set(act.HelpTags != "", func() { s.helpTags = act.HelpTags })
	set(act.CustomActions != "", func() { s.customActions = act.CustomActions })
	set(act.MoreContent != "", func() { s.moreContent = act.MoreContent })
	set(act.DetectLanguages != nil, func() { s.detectLangsOff = !*act.DetectLanguages })
	set(act.NavigateBy != "", func() { s.web.navigateBy = act.NavigateBy })
	set(act.NavigateImages != "", func() { s.web.images = act.NavigateImages })
	set(act.WebAnnouncements != nil, func() { s.web.announcementsOff = !*act.WebAnnouncements })
	set(act.RowColumnNumbers != nil, func() { s.web.numbersOff = !*act.RowColumnNumbers })
	set(act.GroupTableItems != nil, func() { s.web.groupTables = *act.GroupTableItems })
	set(act.AlwaysAllowKeyboardNav != nil, func() { s.web.alwaysAllowKeys = *act.AlwaysAllowKeyboardNav })
	return s
}

// voActivityRestore is s with the settings act includes taken from base,
// the session's own: s as it was before act came into force, but for the
// settings act leaves to the session (changed meanwhile, perhaps).
func voActivityRestore(s, base voActivitySettings, act preset.VoiceOverActivity) voActivitySettings {
	b := base
	t, bt := &s.text, b.text
	set := func(in bool, apply func()) {
		if in {
			apply()
		}
	}
	set(act.Punctuation != "", func() { t.punctuation = bt.punctuation })
	set(act.TypingEcho != "", func() { t.typing = bt.typing })
	set(act.Capitals != "", func() { t.capitals = bt.capitals })
	set(act.Deleting != "", func() { t.deleting = bt.deleting })
	set(act.Links != "", func() { t.links = bt.links })
	set(act.TextAttributes != "", func() { t.attributes = bt.attributes })
	set(act.RepeatedPunctuation != "", func() { t.repeatedPunct = bt.repeatedPunct })
	set(act.RepeatedSpaces != "", func() { t.repeatedSpaces = bt.repeatedSpaces })
	set(act.Indentation != "", func() { t.indentation = bt.indentation })
	set(act.MovingCursor != "", func() { t.cursor = bt.cursor })
	set(act.Misspelled != "", func() { t.misspelled = bt.misspelled })
	set(act.Numbers != "", func() { t.numbers = bt.numbers })
	set(act.SpeechVerbosity != "", func() { t.speech = bt.speech })
	n, bn := &s.announce, b.announce
	set(len(act.ControlVerbosity) > 0, func() { s.controls = b.controls })
	set(act.ModifierKeys != nil, func() { n.modifierKeys = bn.modifierKeys })
	set(act.CapsLock != nil, func() { n.capsLockOff = bn.capsLockOff })
	set(act.TableRowHeader != nil, func() { n.rowHeaderOff = bn.rowHeaderOff })
	set(act.DialogText != nil, func() { n.dialogTextOff = bn.dialogTextOff })
	set(act.StatusChanges != "", func() { n.status = bn.status })
	set(act.ProgressChanges != "", func() { n.progress = bn.progress })
	set(act.RowChanges != "", func() { n.rows = bn.rows })
	set(act.SizeUnits != "", func() { n.sizeUnits = bn.sizeUnits })
	set(act.SpeakUnderMouse != nil, func() { n.underMouseOff = bn.underMouseOff })
	set(act.PhoneticCharacters != nil, func() { t.phonetic = bt.phonetic })
	set(act.Hints != nil, func() { s.hintsOff = b.hintsOff })
	set(act.HelpTags != "", func() { s.helpTags = b.helpTags })
	set(act.CustomActions != "", func() { s.customActions = b.customActions })
	set(act.MoreContent != "", func() { s.moreContent = b.moreContent })
	set(act.DetectLanguages != nil, func() { s.detectLangsOff = b.detectLangsOff })
	set(act.NavigateBy != "", func() { s.web.navigateBy = b.web.navigateBy })
	set(act.NavigateImages != "", func() { s.web.images = b.web.images })
	set(act.WebAnnouncements != nil, func() { s.web.announcementsOff = b.web.announcementsOff })
	set(act.RowColumnNumbers != nil, func() { s.web.numbersOff = b.web.numbersOff })
	set(act.GroupTableItems != nil, func() { s.web.groupTables = b.web.groupTables })
	set(act.AlwaysAllowKeyboardNav != nil, func() { s.web.alwaysAllowKeys = b.web.alwaysAllowKeys })
	return s
}

// voSwitchActivity puts the activity named name in force on a ("" for
// VoiceOver's own settings), with a's lock held: the one in force before
// gives back the settings it included, then name's apply, and the page
// watches the hot spot set in force (voFollowHotSpots). It reports
// whether anything changed.
func voSwitchActivity(a *announcer, name string) bool {
	st := &a.voAct
	next, ok := voActivityOf(a, name)
	if !ok {
		name = ""
	}
	if name == st.current {
		return false
	}
	s := voActivityGet(a)
	if cur, ok := voActivityOf(a, st.current); ok && st.base != nil {
		s = voActivityRestore(s, *st.base, cur)
	}
	st.base = nil
	if name != "" {
		base := s
		st.base = &base
		s = voActivityValues(s, next)
	}
	voActivityPut(a, s)
	st.prev, st.current = st.current, name
	voFollowHotSpots(a)
	return true
}

// voActivityURL is a's page's URL without its fragment, "" for none.
func voActivityURL(a *announcer) string {
	if a.page == nil {
		return ""
	}
	u, _, _ := strings.Cut(a.page.URL(), "#")
	return u
}

// voSyncActivity puts the activity of the active tab's page's site in
// force, with a's lock held, once the page (its URL without fragment) has
// changed since it was last checked: one chosen by hand ends with its page.
// A switch to a site's activity says its name (voSiteActivitySaid).
func voSyncActivity(a *announcer) {
	voSiteActivity(a, true)
}

// voSiteActivity is voSyncActivity, saying the activity's name only when
// say is set (SetVoiceOverActivities doesn't: it is configuration, not the
// user opening a site).
func voSiteActivity(a *announcer, say bool) {
	if len(a.voActivities) == 0 && a.voAct.current == "" {
		return
	}
	u := voActivityURL(a)
	if u == a.voAct.url {
		return // the same page: the activity in force (perhaps chosen by hand) stays
	}
	a.voAct.url, a.voAct.chosen = u, false
	name := ""
	if i := preset.VoiceOverActivityFor(a.voActivities, u); i >= 0 {
		name = a.voActivities[i].Name
	}
	if voSwitchActivity(a, name) && say && name != "" && voSiteActivitySaid(a.voText) {
		// "If you switch to or open an app or website that you associated
		// an activity with, VoiceOver identifies the activity (if verbosity
		// is set to Medium or High)" (Apple): by its name, as VO-X says it
		// (medium confidence: Apple prints no words). Leaving the site for
		// VoiceOver's own settings says nothing: Apple describes switching
		// to an activity alone.
		sayVOOwn(a, name)
	}
}

// voSiteActivitySaid reports whether VoiceOver names the activity a site
// put in force, under the text settings s in force after the switch: at
// High or Medium speech verbosity, not at Low. Reading the level in force
// after the switch (an activity setting Low itself is not named) is low
// confidence: Apple doesn't say which level counts.
func voSiteActivitySaid(s voTextSettings) bool {
	return voSpeechVerbosity(s) != preset.VoiceOverSpeechVerbosityLow
}

// voPageActivity is voSyncActivity for a new document (voPageLoad): a
// reload is a page change too, ending an activity chosen by hand.
func voPageActivity(a *announcer) {
	if a.voAct.chosen {
		a.voAct.url = ""
	}
	voSyncActivity(a)
}

// voActivityName is the name the Activity Chooser and a switch give
// activity name: its own, or "Default" for VoiceOver's own settings.
func voActivityName(name string) string {
	if name == "" {
		return voWords["activityDefault"]
	}
	return name
}

// voActivityKey handles VO-X: it opens the Activity Chooser; pressed again
// right after (VO-X-X written as one key, or from the Commands menu), it
// switches to the previous activity.
func voActivityKey(a *announcer) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	cur := voCursorOf(a)
	if cur.repeats%2 == 1 {
		cur.lastKey = ""
		return handled(voPreviousActivity(a))
	}
	items := []voItem{{node: -1, text: voActivityName(""), name: voActivityName("")}}
	for _, act := range a.voActivities {
		items = append(items, voItem{node: -1, text: act.Name, name: act.Name})
	}
	name := voWords["activityChooser"]
	m := &voMenu{chooser: true, activities: true, url: a.page.URL(), lists: []voList{{name: name, items: items}}}
	a.vo.menu = m
	voFilter(m)
	if i := slices.IndexFunc(items, func(it voItem) bool { return it.name == voActivityName(a.voAct.current) }); i >= 0 {
		m.sel = i // the one in force
	}
	// A VO-X after the chooser closed opens it again, not the previous
	// activity: VO-X-X is X pressed with the chooser open.
	cur.lastKey = ""
	sayVOOwn(a, name, voSelected(m))
	about := "no activities are set, so it lists VoiceOver's own settings alone"
	if len(a.voActivities) > 0 {
		about = fmt.Sprintf("VoiceOver's own settings, %q, and the activities; %q is in force", voActivityName(""), voActivityName(a.voAct.current))
	}
	return handled(fmt.Sprintf("VoiceOver opened its Activity Chooser (%s: %s): ArrowUp / ArrowDown move through it, typing filters it, Enter or Space uses the selected activity until the page changes, VO+X again switches to the previous activity, Escape closes. Keys go to it, not the page or NVDA.", voCount(m), about))
}

// voChooseActivity uses the Activity Chooser m's selected activity (Return
// or Space), until the page changes, and reports it as what (m's name).
func voChooseActivity(a *announcer, m *voMenu, what string) string {
	it := m.lists[m.list].items[m.shown[m.sel]]
	name := it.name
	if m.shown[m.sel] == 0 {
		name = "" // VoiceOver's own settings
	}
	return what + " closed: " + voUseActivity(a, name, "chosen")
}

// voPreviousActivity switches to the activity in force before the current
// one (VO-X-X), until the page changes.
func voPreviousActivity(a *announcer) string {
	return "VoiceOver switched to the previous activity: " + voUseActivity(a, a.voAct.prev, "the previous one")
}

// voUseActivity puts activity name ("" for VoiceOver's own settings) in
// force by the user's choice (how, for the result), saying its name, and
// reports it.
func voUseActivity(a *announcer, name, how string) string {
	if _, ok := voActivityOf(a, name); !ok {
		name = ""
	}
	changed := voSwitchActivity(a, name)
	a.voAct.chosen, a.voAct.url = true, voActivityURL(a)
	said := voActivityName(name)
	sayVOOwn(a, said)
	const tail = " The key reached neither the page nor NVDA (NVDA's configuration profiles are separate)."
	if name == "" {
		if !changed {
			return fmt.Sprintf("VoiceOver's own settings (%q, %s) were in force already: VoiceOver said %q.%s", said, how, said, tail)
		}
		return fmt.Sprintf("VoiceOver's own settings (%q, %s) are in force until the page changes: VoiceOver said %q.%s", said, how, said, tail)
	}
	act, _ := voActivityOf(a, name)
	settings := strings.Join(act.Included(), ", ")
	if !changed {
		return fmt.Sprintf("the activity %q (%s; it sets %s) was in force already: VoiceOver said its name.%s", name, how, settings, tail)
	}
	return fmt.Sprintf("the activity %q (%s; it sets %s) is in force until the page changes, over VoiceOver's own settings: VoiceOver said its name.%s", name, how, settings, tail)
}
