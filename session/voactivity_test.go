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
	if a.voAct.current != "" {
		t.Errorf("no page: activity %q", a.voAct.current)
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
}
