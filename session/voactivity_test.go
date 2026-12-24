package session

import (
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// An activity's included settings apply over the session's own; leaving it
// gives them back, and the settings it leaves out keep what they became
// meanwhile (the Verbosity rotor's change). NVDA's state isn't touched.
func TestVoiceOverActivitySwitch(t *testing.T) {
	off := false
	a := &announcer{
		voText:     voTextSettings{punctuation: preset.VoiceOverPunctuationSome, typing: preset.VoiceOverTypingWords},
		voWeb:      voWebSettings{images: preset.VoiceOverImagesAlways},
		voAnnounce: voAnnounceSettings{sizeUnits: preset.VoiceOverSizeMillimeters},
		voActivities: []preset.VoiceOverActivity{
			{Name: "Docs", Websites: []string{"http://127.0.0.1:8080"}, Punctuation: preset.VoiceOverPunctuationAll,
				Hints: &off, DetectLanguages: &off, NavigateBy: preset.VoiceOverNavigateGrouping, HelpTags: preset.VoiceOverHelpTagsDoNothing},
			{Name: "Quiet", TypingEcho: preset.VoiceOverTypingNothing, SpeechVerbosity: preset.VoiceOverSpeechVerbosityLow, SizeUnits: preset.VoiceOverSizePoints},
		},
	}
	if !voSwitchActivity(a, "Docs") || a.voAct.current != "Docs" || a.voAct.prev != "" {
		t.Fatalf("switch to Docs: state %+v", a.voAct)
	}
	if a.voText.punctuation != preset.VoiceOverPunctuationAll || a.voText.typing != preset.VoiceOverTypingWords || !a.hintsOff ||
		!a.voDetectLangsOff || a.voWeb.navigateBy != preset.VoiceOverNavigateGrouping || a.voWeb.images != preset.VoiceOverImagesAlways ||
		a.helpTags != preset.VoiceOverHelpTagsDoNothing {
		t.Errorf("in Docs: text %+v, hints off %v, detect off %v, web %+v, help tags %q", a.voText, a.hintsOff, a.voDetectLangsOff, a.voWeb, a.helpTags)
	}
	if voSwitchActivity(a, "Docs") {
		t.Error("switching to the activity in force changed something")
	}
	a.voText.typing = preset.VoiceOverTypingCharacters // the rotor, meanwhile: Docs doesn't include it
	// Docs to Quiet: Docs's settings come back, Quiet's apply.
	voSwitchActivity(a, "Quiet")
	if a.voText.punctuation != preset.VoiceOverPunctuationSome || a.hintsOff || a.voDetectLangsOff || a.voWeb.navigateBy != "" || a.helpTags != "" ||
		a.voText.typing != preset.VoiceOverTypingNothing || a.voText.speech != preset.VoiceOverSpeechVerbosityLow || a.voAnnounce.sizeUnits != preset.VoiceOverSizePoints || a.voAct.prev != "Docs" {
		t.Errorf("in Quiet: text %+v, hints off %v, web %+v, state %+v", a.voText, a.hintsOff, a.voWeb, a.voAct)
	}
	// Back to VoiceOver's own settings: the rotor's typing echo is kept.
	voSwitchActivity(a, "")
	if a.voText.typing != preset.VoiceOverTypingCharacters || a.voText.speech != "" || a.voAnnounce.sizeUnits != preset.VoiceOverSizeMillimeters || a.voAct.base != nil || a.voAct.prev != "Quiet" {
		t.Errorf("default: text %+v, size units %q, state %+v", a.voText, a.voAnnounce.sizeUnits, a.voAct)
	}
	// An unknown name is VoiceOver's own settings.
	if voSwitchActivity(a, "Nope") || a.voAct.current != "" {
		t.Errorf("unknown activity: state %+v", a.voAct)
	}
	if voActivityName("") != "Default" || voActivityName("Docs") != "Docs" {
		t.Error("voActivityName")
	}
	// No page: nothing to match, nothing changes.
	voSyncActivity(a)
	if a.voAct.current != "" || len(a.said) != 0 {
		t.Errorf("no page: activity %q, said %q", a.voAct.current, voSaid(a))
	}
	// A page moving onto the activity's site: VoiceOver "identifies the
	// activity" by its name, VoiceOver's own, NVDA saying nothing.
	page := &fakePage{url: "http://127.0.0.1:8080/a"}
	a.page = page
	voSyncActivity(a)
	if a.voAct.current != "Docs" || !slices.Equal(voSaid(a), []string{"Docs"}) || len(a.said) != 1 || !a.said[0].Own {
		t.Errorf("onto Docs's site: activity %q, said %+v", a.voAct.current, a.said)
	}
	// Another page of the site: the same activity, nothing said.
	a.said = nil
	page.url = "http://127.0.0.1:8080/b"
	voSyncActivity(a)
	if a.voAct.current != "Docs" || len(a.said) != 0 {
		t.Errorf("same site: activity %q, said %q", a.voAct.current, voSaid(a))
	}
	// A choice by hand still in force on the same page: nothing said, the
	// choice kept.
	voUseActivity(a, "", "chosen")
	a.said = nil
	voSyncActivity(a)
	if a.voAct.current != "" || !a.voAct.chosen || len(a.said) != 0 {
		t.Errorf("choice in force: state %+v, said %q", a.voAct, voSaid(a))
	}
	// A reload ends it: the site's activity again, named.
	voPageActivity(a)
	if a.voAct.current != "Docs" || !slices.Equal(voSaid(a), []string{"Docs"}) {
		t.Errorf("reloaded: activity %q, said %q", a.voAct.current, voSaid(a))
	}
	// Leaving the site for VoiceOver's own settings says nothing.
	a.said = nil
	page.url = "http://other/"
	voSyncActivity(a)
	if a.voAct.current != "" || len(a.said) != 0 {
		t.Errorf("left the site: activity %q, said %q", a.voAct.current, voSaid(a))
	}
	// At Low speech verbosity the switch is silent; at Medium it is named.
	for _, c := range []struct {
		level preset.VoiceOverSpeechVerbosity
		want  []string
	}{{preset.VoiceOverSpeechVerbosityLow, nil}, {preset.VoiceOverSpeechVerbosityMedium, []string{"Docs"}}, {"", []string{"Docs"}}} {
		a.voText.speech, a.said = c.level, nil
		page.url = "http://127.0.0.1:8080/c"
		voSyncActivity(a)
		if a.voAct.current != "Docs" || !slices.Equal(voSaid(a), c.want) {
			t.Errorf("speech verbosity %q: activity %q, said %q, want %q", c.level, a.voAct.current, voSaid(a), c.want)
		}
		page.url = "http://other/"
		voSyncActivity(a)
	}
	// An activity setting Low itself: the level in force after the switch
	// counts, so it isn't named.
	a.voText.speech, a.said = "", nil
	a.voActivities[1].Websites = []string{"http://quiet"}
	page.url = "http://quiet/"
	voSyncActivity(a)
	if a.voAct.current != "Quiet" || len(a.said) != 0 {
		t.Errorf("onto Quiet's site: activity %q, said %q", a.voAct.current, voSaid(a))
	}
	if voSiteActivitySaid(voTextSettings{speech: preset.VoiceOverSpeechVerbosityLow}) || !voSiteActivitySaid(voTextSettings{}) ||
		!voSiteActivitySaid(voTextSettings{speech: preset.VoiceOverSpeechVerbosityMedium}) {
		t.Error("voSiteActivitySaid")
	}
}

// An activity's Verbosity > Announcements options and per-control speech
// verbosity apply over the session's own, read where VoiceOver reads them
// (the status watcher's speech, a checkbox's Custom order), and leaving it
// gives them back; the options it leaves out stay the session's.
func TestVoiceOverActivitySwitchAnnouncements(t *testing.T) {
	on, off := true, false
	session := map[string]preset.VoiceOverControlSetting{"button": {Verbosity: preset.VoiceOverControlLow}}
	order := []preset.VoiceOverSpeechPart{preset.VoiceOverPartStatus, preset.VoiceOverPartName}
	act := preset.VoiceOverActivity{Name: "Quiet", StatusChanges: preset.VoiceOverStatusDoNothing,
		ProgressChanges: preset.VoiceOverProgressPlayTone, RowChanges: preset.VoiceOverRowsDoNothing,
		ModifierKeys: &on, CapsLock: &off, TableRowHeader: &off, DialogText: &off, SpeakUnderMouse: &off,
		ControlVerbosity: map[string]preset.VoiceOverControlSetting{"checkbox": {Verbosity: preset.VoiceOverControlCustom, Order: order}}}
	a := &announcer{
		voAnnounce:   voAnnounceSettings{status: preset.VoiceOverStatusSpeakText, sizeUnits: preset.VoiceOverSizePoints},
		voControls:   session,
		voActivities: []preset.VoiceOverActivity{act},
	}
	before := a.voAnnounce
	voSwitchActivity(a, "Quiet")
	want := voAnnounceSettings{status: preset.VoiceOverStatusDoNothing, progress: preset.VoiceOverProgressPlayTone, rows: preset.VoiceOverRowsDoNothing,
		modifierKeys: true, capsLockOff: true, rowHeaderOff: true, dialogTextOff: true, underMouseOff: true, sizeUnits: preset.VoiceOverSizePoints}
	if a.voAnnounce != want {
		t.Errorf("in Quiet: announce %+v, want %+v", a.voAnnounce, want)
	}
	if got := voStatusSpeech(a.voAnnounce, "Saved", false); got != nil {
		t.Errorf("in Quiet: status speech %q, want nothing", got)
	}
	if c, ok := a.voControls["checkbox"]; !ok || c.Verbosity != preset.VoiceOverControlCustom || !slices.Equal(c.Order, order) || len(a.voControls) != 1 {
		t.Errorf("in Quiet: controls %+v", a.voControls)
	}
	a.voActivities[0].ControlVerbosity["checkbox"] = preset.VoiceOverControlSetting{} // the caller's map: the activity in force keeps its own copy
	if a.voControls["checkbox"].Verbosity != preset.VoiceOverControlCustom {
		t.Errorf("in Quiet after the caller's change: controls %+v", a.voControls)
	}
	voSwitchActivity(a, "")
	if a.voAnnounce != before || !slices.Equal(voStatusSpeech(a.voAnnounce, "Saved", false), []string{"Saved"}) {
		t.Errorf("left Quiet: announce %+v, want %+v", a.voAnnounce, before)
	}
	if len(a.voControls) != 1 || a.voControls["button"].Verbosity != preset.VoiceOverControlLow {
		t.Errorf("left Quiet: controls %+v, want the session's", a.voControls)
	}
	// An activity without them leaves them the session's.
	if got := voActivityValues(voActivityGet(a), preset.VoiceOverActivity{Name: "Text", Punctuation: preset.VoiceOverPunctuationAll}); got.announce != before || len(got.controls) != 1 {
		t.Errorf("activity without them: announce %+v, controls %+v", got.announce, got.controls)
	}
}

// An activity with HotSpots keeps its own hot spots while in force, per tab
// and URL, for the session; the session's own are back once it isn't. A
// watched hot spot of the set not in force isn't said. One without
// HotSpots uses the session's.
func TestVoiceOverActivitySwitchHotSpots(t *testing.T) {
	on, off := true, false
	a := &announcer{
		vo:   &voState{},
		page: &fakePage{url: "http://site/a#x"},
		voActivities: []preset.VoiceOverActivity{
			{Name: "Spots", HotSpots: &on},
			{Name: "Text", Punctuation: preset.VoiceOverPunctuationAll, HotSpots: &off},
		},
	}
	voHotSpotsOf(a)[1] = voHotSpot{backend: 10, watched: true}
	voSwitchActivity(a, "Spots")
	if got := *voHotSpotsOf(a); got != (voHotSpots{}) || voHotSpotWatched(a, 10) {
		t.Errorf("in Spots: hot spots %+v, 10 watched %v; want none", got, voHotSpotWatched(a, 10))
	}
	voHotSpotsOf(a)[2] = voHotSpot{backend: 20, watched: true}
	if !voHotSpotWatched(a, 20) {
		t.Errorf("in Spots: 20 not watched")
	}
	voSwitchActivity(a, "")
	if got := *voHotSpotsOf(a); got[1].backend != 10 || got[2].backend != 0 || !voHotSpotWatched(a, 10) || voHotSpotWatched(a, 20) {
		t.Errorf("left Spots: hot spots %+v, watched 10 %v 20 %v; want the session's", got, voHotSpotWatched(a, 10), voHotSpotWatched(a, 20))
	}
	voSwitchActivity(a, "Text")
	if got := *voHotSpotsOf(a); got[1].backend != 10 {
		t.Errorf("in Text (HotSpots false): hot spots %+v, want the session's", got)
	}
	voSwitchActivity(a, "Spots")
	if got := *voHotSpotsOf(a); got[2].backend != 20 || got[1].backend != 0 {
		t.Errorf("back in Spots: hot spots %+v, want its own", got)
	}
	a.page = &fakePage{url: "http://site/b"} // another URL: the activity's set there is empty
	if got := *voHotSpotsOf(a); got != (voHotSpots{}) {
		t.Errorf("in Spots at another URL: hot spots %+v", got)
	}
	// SetVoiceOverActivities with no VoiceOver state yet: nothing to swap.
	b := &Browser{announcer: &announcer{page: &fakePage{url: "http://site/"}, voActivities: a.voActivities}}
	voSwitchActivity(b.announcer, "Spots")
	SetVoiceOverActivities(b, nil)
	if VoiceOverActivity(b) != "" {
		t.Errorf("after clearing without VoiceOver state: activity %q", VoiceOverActivity(b))
	}
}

// SetVoiceOverActivities keeps the activities for the announcer to come,
// and gives an announcer's settings back before replacing them.
func TestSetVoiceOverActivities(t *testing.T) {
	b := &Browser{}
	acts := []preset.VoiceOverActivity{{Name: "Docs", Punctuation: preset.VoiceOverPunctuationNone}}
	SetVoiceOverActivities(b, acts)
	acts[0].Name = "changed"
	if len(b.voiceOverActivities) != 1 || b.voiceOverActivities[0].Name != "Docs" {
		t.Errorf("kept %+v", b.voiceOverActivities)
	}
	b.announcer = &announcer{voActivities: b.voiceOverActivities}
	voSwitchActivity(b.announcer, "Docs")
	SetVoiceOverActivities(b, nil)
	if a := b.announcer; a.voText.punctuation != "" || a.voAct.current != "" || a.voActivities != nil || VoiceOverActivity(b) != "" {
		t.Errorf("after clearing: text %+v, state %+v", a.voText, a.voAct)
	}
	// Setting activities while the page is on one's site puts it in force
	// silently: configuration, not the user opening the site.
	b.announcer.page = &fakePage{url: "http://site/"}
	SetVoiceOverActivities(b, []preset.VoiceOverActivity{{Name: "Docs", Websites: []string{"http://site"}, Punctuation: preset.VoiceOverPunctuationNone}})
	if a := b.announcer; VoiceOverActivity(b) != "Docs" || len(a.said) != 0 {
		t.Errorf("set on the site: activity %q, said %q", VoiceOverActivity(b), voSaid(a))
	}
}

// A Verbosity rotor change is "for the session": made while an activity that
// includes the setting is in force, it outlives that activity.
func TestVoiceOverActivityRotorOutlives(t *testing.T) {
	a := &announcer{
		vo:     &voState{},
		voText: voTextSettings{punctuation: preset.VoiceOverPunctuationSome},
		voActivities: []preset.VoiceOverActivity{
			{Name: "Mail", Punctuation: preset.VoiceOverPunctuationAll},
		},
	}
	voSwitchActivity(a, "Mail")
	list := slices.IndexFunc(voVerbosityLists, func(l voVerbosityList) bool { return l.name == "Punctuation" })
	m := &voMenu{verbosity: true, list: list}
	a.vo.menu = m
	voShowVerbosity(a, m)
	l := voVerbosityLists[list]
	m.sel = slices.Index(l.labels, "None")
	voVerbosityKey(a, parseKey("Space"))
	if a.voText.punctuation != preset.VoiceOverPunctuationNone {
		t.Fatalf("in Mail after the rotor: punctuation %q", a.voText.punctuation)
	}
	voSwitchActivity(a, "")
	if a.voText.punctuation != preset.VoiceOverPunctuationNone {
		t.Errorf("after leaving Mail: punctuation %q, want the rotor's None", a.voText.punctuation)
	}
	// The rotor's Verbosity Low, for the session, outlives Mail too: going
	// back onto Mail's site then names nothing; Medium names it.
	a.voActivities[0].Websites = []string{"http://mail"}
	page := &fakePage{url: "http://mail/"}
	a.page = page
	for _, c := range []struct {
		label string
		want  []string
	}{{"Low", nil}, {"Medium", []string{"Mail"}}} {
		list := slices.IndexFunc(voVerbosityLists, func(l voVerbosityList) bool { return l.name == "Verbosity" })
		m := &voMenu{verbosity: true, list: list}
		a.vo.menu = m
		voShowVerbosity(a, m)
		m.sel = slices.Index(voVerbosityLists[list].labels, c.label)
		r := voVerbosityKey(a, parseKey("Space"))
		a.vo.menu, a.said = nil, nil
		page.url = "http://mail/" + c.label
		voSyncActivity(a)
		if a.voAct.current != "Mail" || !slices.Equal(voSaid(a), c.want) {
			t.Errorf("Verbosity %s: activity %q, said %q, want %q (rotor %q)", c.label, a.voAct.current, voSaid(a), c.want, r)
		}
		page.url = "http://other/"
		voSyncActivity(a)
	}
}

// voSaid is what VoiceOver alone said on a, its own wording, as text.
func voSaid(a *announcer) []string {
	var said []string
	for _, s := range a.said {
		if s.VoiceOver && !s.NVDA {
			said = append(said, s.Text)
		}
	}
	return said
}
