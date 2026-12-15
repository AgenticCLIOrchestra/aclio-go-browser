package session

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's configuration profiles (config/__init__.py's ConfigManager), from
// preset.NVDASettings.Profiles:
//   - config.conf is a stack: the normal configuration (nvda.ini) at the
//     bottom, the active profiles over it, the last activated on top. A
//     setting is the topmost active profile's that has it, else the normal
//     configuration's (AggregatedSection). st.settings are always these
//     effective settings: what NVDA reads everywhere.
//   - A setting changed (a key, the settings dialog's OK, …) is written to
//     the profile on top, the one being edited (profiles[-1]), only when it
//     differs from its value now (AggregatedSection.__setitem__). The
//     simulation finds those changes as the stack changes, saves or reverts
//     (syncProfiles), comparing the settings to what it last computed.
//   - The speech section isn't one of BASE_ONLY_SECTIONS: the synthesizer
//     (speech.synth) and OneCore's settings (speech.oneCore: the synth
//     settings ring's voice, rate, rate boost, pitch, volume and natural
//     pause after punctuation) are a profile's too, written by the ring's
//     keys, the Speech panel and the Select Synthesizer dialog as the rest
//     is. The synthesizer saves them to the stack it was loaded under before
//     the stack changes (handlePreConfigProfileSwitch, saveSettings over an
//     AggregatedSection: a value written where it differs), then switches to
//     the new stack's synthesizer or loads its settings
//     (handlePostConfigProfileSwitch), so the voice dictionary (keyed by the
//     voice) and No speech's silence follow the profiles (voiceConf).
//   - manualActivateProfile keeps one manually activated profile on top; a
//     triggered profile goes under it (_triggerProfileEnter), else on top,
//     and leaves as its trigger exits (_triggerProfileExit). Both do nothing
//     with triggers disabled (profileTriggersEnabled), which takes the
//     triggered profiles off (disableProfileTriggers); enabling them again
//     (enableProfileTriggers) applies none by itself.
//   - Chrome's trigger (app:chrome, AppProfileTrigger) is entered as the
//     preset sets the settings (Chrome has the focus) and as focus comes
//     back to the document from NVDA's windows, which suspend triggers while
//     they have the focus (shouldConfigProfileTriggersBeSuspended), so its
//     profile stays on under them; handleAppSwitch then exits the old trigger
//     and enters a new one (resumeProfileTriggers). Say all's (sayAll,
//     SayAllProfileTrigger) is entered as say all starts reading and exited
//     as it stops (see sayAllProfile).
//   - save() writes nvda.ini and the profiles: NVDA+Control+C saves the
//     normal configuration and the profiles' settings; a profile created,
//     renamed or deleted, and the triggers, are written at once
//     (createProfile, saveProfileTriggers). reset() (NVDA+Control+R, factory
//     defaults too) empties the stack and drops the profiles' unsaved
//     changes (_profileCache.clear()): the normal configuration alone is
//     active until a trigger enters again or a profile is activated by hand.
//
// VoiceOver doesn't read NVDASettings, nor NVDA's synthesizer: no profile
// changes it.

// nvdaProfile is one of NVDA's configuration profiles: its name, its
// settings in memory (cur, its _profileCache ConfigObj) and in its file
// (disk), and whether it is active by hand (manual) or by a trigger
// (triggered).
type nvdaProfile struct {
	name              string
	cur, disk         profileValues
	manual, triggered bool
}

// profileValues are the settings a profile has: keys (preset.NVDAProfileKeys)
// with their values in settings, and voiceKeys (voiceConfKeys: speech.synth
// and OneCore's settings) with their values in voice.
type profileValues struct {
	settings  preset.NVDASettings
	keys      []string
	voice     voiceConf
	voiceKeys []string
}

// clone is a copy of v that doesn't share its keys.
func (v profileValues) clone() profileValues {
	return profileValues{settings: v.settings, keys: slices.Clone(v.keys), voice: v.voice, voiceKeys: slices.Clone(v.voiceKeys)}
}

// voiceConf is config.conf's speech section as far as the synthesizer goes:
// speech.synth (synth) and OneCore's settings (speech.oneCore: the synth
// settings ring's values, ring, its position unused). Unlike NVDASettings
// they are the session's (see synthring.go, synthdialog.go), but a profile
// overrides them as it does the rest of the speech section, which isn't one
// of BASE_ONLY_SECTIONS.
type voiceConf struct {
	synth synthDriver
	ring  synthRing
}

// voiceConfKeys are voiceConf's settings, by their config.conf keys.
var voiceConfKeys = []string{"speech.synth", "speech.oneCore.voice", "speech.oneCore.rate", "speech.oneCore.rateBoost",
	"speech.oneCore.pitch", "speech.oneCore.volume", "speech.oneCore.punctuationSilence"}

// copyVoiceKey sets key k (one of voiceConfKeys) in dst to its value in src.
func copyVoiceKey(dst *voiceConf, src voiceConf, k string) {
	switch k {
	case "speech.synth":
		dst.synth = src.synth
	case "speech.oneCore.voice":
		dst.ring.voice = src.ring.voice
	case "speech.oneCore.rate":
		dst.ring.rate = src.ring.rate
	case "speech.oneCore.rateBoost":
		dst.ring.rateBoost = src.ring.rateBoost
	case "speech.oneCore.pitch":
		dst.ring.pitch = src.ring.pitch
	case "speech.oneCore.volume":
		dst.ring.volume = src.ring.volume
	case "speech.oneCore.punctuationSilence":
		dst.ring.noPunctuationPause = src.ring.noPunctuationPause
	}
}

// voiceConfDiff are the voiceConfKeys whose values differ between a and b.
func voiceConfDiff(a, b voiceConf) []string {
	var out []string
	for _, k := range voiceConfKeys {
		c := a
		copyVoiceKey(&c, b, k)
		if c != a {
			out = append(out, k)
		}
	}
	return out
}

// voiceConfOf is st's synthesizer and OneCore's settings as they are now
// (NVDA's defaults for a ring never used).
func voiceConfOf(st *nvdaState) voiceConf {
	r := ringNow(st)
	r.current = 0 // the ring's position isn't configuration
	return voiceConf{synth: st.synth, ring: r}
}

// applyVoiceConf makes v st's synthesizer and its settings after the
// profile stack changed (handlePostConfigProfileSwitch): another
// synthesizer is switched to (setSynth: No speech's ring has no settings,
// OneCore after it starts on its initial setting); OneCore's settings that
// differ are loaded (loadSettings(onlyChanged=True)), the ring staying where
// it is. An open settings dialog's Cancel then loads these.
func applyVoiceConf(st *nvdaState, v voiceConf) {
	if v.synth != st.synth {
		if v.synth == synthSilence && st.ring.set {
			st.ring.current = ringInitial
		}
		st.synth = v.synth
	}
	if now := voiceConfOf(st); now.ring != v.ring {
		st.ring = ringValuesFrom(ringNow(st), v.ring)
	}
	if d := st.settingsPanel; d != nil {
		d.ringConf = ringValuesFrom(ringNow(&nvdaState{ring: d.ringConf}), v.ring)
	}
}

// profileState is NVDA's configuration profiles: all of them, in
// listProfiles' order (list), the active ones, bottom to top (stack, above
// the normal configuration), the triggers' profiles by spec (triggers,
// triggersToProfiles), the profile each trigger entered (entered, its
// _profile), whether triggers are disabled, the normal configuration's
// settings (base, baseVoice) and the settings as last computed (shown,
// shownVoice).
type profileState struct {
	list     []*nvdaProfile
	stack    []*nvdaProfile
	triggers map[preset.NVDAProfileTrigger]string
	entered  map[preset.NVDAProfileTrigger]*nvdaProfile
	disabled bool
	base     preset.NVDASettings
	shown    preset.NVDASettings
	// baseVoice and shownVoice are the same for the synthesizer and its
	// settings (voiceConf).
	baseVoice, shownVoice voiceConf
}

// profileNamed is st's profile named name, nil for none.
func profileNamed(st *nvdaState, name string) *nvdaProfile {
	for _, p := range st.profiles.list {
		if p.name == name {
			return p
		}
	}
	return nil
}

// profileExists reports whether a profile has name in st, ignoring case
// (Windows' file names).
func profileExists(st *nvdaState, name string) bool {
	for _, p := range st.profiles.list {
		if strings.EqualFold(p.name, name) {
			return true
		}
	}
	return false
}

// editedProfile is the profile being edited, the one on top, nil for the
// normal configuration.
func editedProfile(st *nvdaState) *nvdaProfile {
	if n := len(st.profiles.stack); n > 0 {
		return st.profiles.stack[n-1]
	}
	return nil
}

// editedProfileName is the edited profile's name, "" for the normal
// configuration.
func editedProfileName(st *nvdaState) string {
	if p := editedProfile(st); p != nil {
		return p.name
	}
	return ""
}

// syncProfiles writes what changed in st's settings since they were last
// computed to the edited profile (the normal configuration when none is
// active): the synthesizer and its settings too, as the synthesizer saves
// them (handlePreConfigProfileSwitch, saveSettings: each written where it
// differs).
func syncProfiles(st *nvdaState) {
	ps := &st.profiles
	p := editedProfile(st)
	v := voiceConfOf(st)
	if p == nil {
		ps.base, ps.shown = st.settings, st.settings
		ps.baseVoice, ps.shownVoice = v, v
		return
	}
	for _, k := range preset.NVDAProfileDiff(ps.shown, st.settings) {
		preset.ApplyNVDAProfile(&p.cur.settings, st.settings, []string{k})
		if !slices.Contains(p.cur.keys, k) {
			p.cur.keys = append(p.cur.keys, k)
		}
	}
	for _, k := range voiceConfDiff(ps.shownVoice, v) {
		copyVoiceKey(&p.cur.voice, v, k)
		if !slices.Contains(p.cur.voiceKeys, k) {
			p.cur.voiceKeys = append(p.cur.voiceKeys, k)
		}
	}
	ps.shown, ps.shownVoice = st.settings, v
}

// computeProfiles makes st's settings the stack's: the normal
// configuration's, each active profile's over them, bottom to top. What
// isn't in a profile (the base-only sections, what isn't nvda.ini) stays.
// The synthesizer and its settings follow (applyVoiceConf).
func computeProfiles(st *nvdaState) {
	ps := &st.profiles
	s := st.settings
	v := ps.baseVoice
	preset.ApplyNVDAProfile(&s, ps.base, preset.NVDAProfileKeys())
	for _, p := range ps.stack {
		preset.ApplyNVDAProfile(&s, p.cur.settings, p.cur.keys)
		for _, k := range p.cur.voiceKeys {
			copyVoiceKey(&v, p.cur.voice, k)
		}
	}
	applyVoiceConf(st, v)
	st.settings, ps.shown, ps.shownVoice = s, s, v
}

// switchProfiles changes the stack with change, the settings changed so far
// written to the profile edited until then (_handleProfileSwitch).
func switchProfiles(st *nvdaState, change func()) {
	syncProfiles(st)
	change()
	computeProfiles(st)
}

// normalConfig are st's settings with the normal configuration's values
// for those a profile has: what nvda.ini holds.
func normalConfig(st *nvdaState) preset.NVDASettings {
	syncProfiles(st)
	s := st.settings
	preset.ApplyNVDAProfile(&s, st.profiles.base, preset.NVDAProfileKeys())
	return s
}

// normalVoice is the normal configuration's synthesizer and its settings:
// what nvda.ini's speech section holds of them.
func normalVoice(st *nvdaState) voiceConf {
	syncProfiles(st)
	return st.profiles.baseVoice
}

// initProfiles sets st's profiles to the preset's, none active, the normal
// configuration st's settings, then enters Chrome's trigger (Chrome has
// the focus).
func initProfiles(st *nvdaState, profiles []preset.NVDAProfile) {
	st.settings.Profiles = nil
	v := voiceConfOf(st)
	st.profiles = profileState{base: st.settings, shown: st.settings, baseVoice: v, shownVoice: v}
	for _, pp := range profiles {
		v := profileValues{settings: pp.Settings, keys: slices.Clone(pp.Override)}
		v.settings.Profiles = nil
		st.profiles.list = append(st.profiles.list, &nvdaProfile{name: pp.Name, cur: v, disk: v.clone()})
		for _, t := range pp.Triggers {
			if st.profiles.triggers == nil {
				st.profiles.triggers = map[preset.NVDAProfileTrigger]string{}
			}
			st.profiles.triggers[t] = pp.Name
		}
	}
	sortProfiles(st)
	triggerEnter(st, preset.NVDATriggerChrome)
}

// sortProfiles puts st's profiles in listProfiles' order.
func sortProfiles(st *nvdaState) {
	names := make([]string, len(st.profiles.list))
	for i, p := range st.profiles.list {
		names[i] = p.name
	}
	preset.SortNVDAProfileNames(names)
	sorted := make([]*nvdaProfile, len(names))
	for i, n := range names {
		sorted[i] = profileNamed(st, n)
	}
	st.profiles.list = sorted
}

// manualActivate activates p by hand (nil: none), taking off the profile
// activated by hand before (manualActivateProfile).
func manualActivate(st *nvdaState, p *nvdaProfile) {
	switchProfiles(st, func() {
		ps := &st.profiles
		if n := len(ps.stack); n > 0 && ps.stack[n-1].manual {
			ps.stack[n-1].manual = false
			ps.stack = ps.stack[:n-1]
		}
		if p != nil {
			p.manual = true
			ps.stack = append(ps.stack, p)
		}
	})
}

// triggerEnter enters trigger t: its profile, if it has one, is activated,
// under a profile activated by hand (_triggerProfileEnter). Nothing with
// triggers disabled.
func triggerEnter(st *nvdaState, t preset.NVDAProfileTrigger) {
	ps := &st.profiles
	p := profileNamed(st, ps.triggers[t])
	if p == nil || ps.disabled {
		return
	}
	if ps.entered == nil {
		ps.entered = map[preset.NVDAProfileTrigger]*nvdaProfile{}
	}
	ps.entered[t] = p
	switchProfiles(st, func() {
		p.triggered = true
		if n := len(ps.stack); n > 0 && ps.stack[n-1].manual {
			ps.stack = slices.Insert(ps.stack, n-1, p)
		} else {
			ps.stack = append(ps.stack, p)
		}
	})
}

// triggerExit exits trigger t: the profile it entered leaves the stack
// (_triggerProfileExit). Nothing with triggers disabled.
func triggerExit(st *nvdaState, t preset.NVDAProfileTrigger) {
	ps := &st.profiles
	p := ps.entered[t]
	if p == nil || ps.disabled {
		return
	}
	delete(ps.entered, t)
	i := slices.Index(ps.stack, p)
	p.triggered = false
	if i < 0 {
		return // not active (the configuration was reset since)
	}
	switchProfiles(st, func() { ps.stack = slices.Delete(ps.stack, i, i+1) })
}

// returnToChrome is focus coming back to Chrome from one of NVDA's windows:
// Chrome's trigger is exited and entered again (handleAppSwitch, with the
// triggers suspended under NVDA's window resumed).
func returnToChrome(st *nvdaState) {
	if st == nil || st.profiles.disabled || len(st.profiles.list) == 0 {
		return
	}
	triggerExit(st, preset.NVDATriggerChrome)
	triggerEnter(st, preset.NVDATriggerChrome)
}

// disableTriggers disables the triggers, taking the triggered profiles off
// (disableProfileTriggers).
func disableTriggers(st *nvdaState) {
	ps := &st.profiles
	if ps.disabled {
		return
	}
	switchProfiles(st, func() {
		ps.disabled = true
		for _, p := range ps.stack {
			p.triggered = false
		}
		if n := len(ps.stack); n > 0 && ps.stack[n-1].manual {
			ps.stack = ps.stack[n-1:]
		} else {
			ps.stack = nil
		}
		ps.entered = nil
	})
}

// sayAllProfile enters Say all's trigger as a say all reader starts
// (SayAllProfileTrigger, entered once the reader has its text) and returns
// what exits it as say all stops: the say all's speech, made at once, is
// said under its profile, and the next key finds it gone. In one of NVDA's
// windows triggers are suspended, its enter and exit cancelling out.
func sayAllProfile(st *nvdaState) (exit func()) {
	if st == nil || len(st.profiles.list) == 0 || nvdaWindowOpen(st) || nvdaGuiOpen(st) {
		return func() {}
	}
	triggerEnter(st, preset.NVDATriggerSayAll)
	return func() { triggerExit(st, preset.NVDATriggerSayAll) }
}

// saveProfiles writes the profiles' settings to their files (save()'s
// dirty profiles).
func saveProfiles(st *nvdaState) {
	syncProfiles(st)
	for _, p := range st.profiles.list {
		p.disk = p.cur.clone()
	}
}

// resetProfiles is reset() for the profiles, after st's settings were put
// back: no profile is active, each one's unsaved changes dropped.
func resetProfiles(st *nvdaState) {
	ps := &st.profiles
	for _, p := range ps.list {
		p.cur, p.manual, p.triggered = p.disk.clone(), false, false
	}
	ps.stack, ps.entered = nil, nil
	ps.base, ps.shown = st.settings, st.settings
	ps.baseVoice = voiceConfOf(st)
	ps.shownVoice = ps.baseVoice
}

// createProfile creates an empty profile named name (createProfile: its
// file at once), last in the list until it is listed anew.
func createProfile(st *nvdaState, name string) *nvdaProfile {
	p := &nvdaProfile{name: name}
	st.profiles.list = append(st.profiles.list, p)
	return p
}

// renameProfile renames p to name, with its triggers (renameProfile).
func renameProfile(st *nvdaState, p *nvdaProfile, name string) {
	for t, n := range st.profiles.triggers {
		if n == p.name {
			st.profiles.triggers[t] = name
		}
	}
	p.name = name
}

// deleteProfile deletes p, its triggers and its place in the stack
// (deleteProfile).
func deleteProfile(st *nvdaState, p *nvdaProfile) {
	ps := &st.profiles
	for t, n := range ps.triggers {
		if n == p.name {
			delete(ps.triggers, t)
		}
	}
	switchProfiles(st, func() {
		ps.stack = slices.DeleteFunc(ps.stack, func(x *nvdaProfile) bool { return x == p })
	})
	for t, x := range ps.entered {
		if x == p {
			delete(ps.entered, t)
		}
	}
	ps.list = slices.DeleteFunc(ps.list, func(x *nvdaProfile) bool { return x == p })
}

// setTrigger gives trigger t to the profile named name ("" for none:
// triggersToProfiles' entry removed).
func setTrigger(st *nvdaState, t preset.NVDAProfileTrigger, name string) {
	ps := &st.profiles
	if name == "" {
		delete(ps.triggers, t)
		return
	}
	if ps.triggers == nil {
		ps.triggers = map[preset.NVDAProfileTrigger]string{}
	}
	ps.triggers[t] = name
}

// toggleProfileTriggers is globalCommands' script_toggleConfigProfileTriggers:
// enabled triggers are disabled, "Configuration profile triggers disabled";
// disabled ones enabled, Chrome's trigger then entered anew (the
// foreground object's app module: in one of NVDA's windows NVDA's own, which
// has no profile), "Configuration profile triggers enabled". It returns the
// result.
func toggleProfileTriggers(a *announcer, st *nvdaState) string {
	if !st.profiles.disabled {
		disableTriggers(st)
		sayNVDA(a, tr(a, "Configuration profile triggers disabled"))
		return "NVDA ran toggleConfigProfileTriggers, the script NVDASettings.Gestures binds this key to: it disabled its configuration profile triggers (until it restarts), so no triggered profile is active, and none will be until they are enabled again (" + activeProfileNote(st) + "). The key didn't reach the page."
	}
	st.profiles.disabled = false
	if !nvdaWindowOpen(st) && !nvdaGuiOpen(st) && st.message == nil {
		triggerEnter(st, preset.NVDATriggerChrome)
	}
	sayNVDA(a, tr(a, "Configuration profile triggers enabled"))
	return "NVDA ran toggleConfigProfileTriggers, the script NVDASettings.Gestures binds this key to: it enabled its configuration profile triggers again, Chrome's entered anew (" + activeProfileNote(st) + "). The key didn't reach the page."
}

// activeProfileNote says which profile is being edited, for the agent.
func activeProfileNote(st *nvdaState) string {
	if name := editedProfileName(st); name != "" {
		return "the " + name + " profile is active"
	}
	return "the normal configuration is active"
}
