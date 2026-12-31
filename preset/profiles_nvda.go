package preset

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// NVDAProfile is one of NVDA's configuration profiles (config.conf's
// profiles, a profiles\<name>.ini file next to nvda.ini): a name, the
// settings it overrides and what activates it by itself (its triggers,
// profileTriggers.ini's triggersToProfiles). An active profile's settings
// override the normal configuration's (config.conf stacks them, the last
// activated on top), the others coming from the normal configuration.
type NVDAProfile struct {
	// Name is the profile's name, its file's: not empty, without the
	// characters a Windows file name can't hold (api.filterFileName's
	// :?*\|<>/"), told apart from the other profiles' ignoring case.
	Name string
	// Settings holds the values of the settings the profile overrides,
	// those Override names; the rest of it is ignored.
	Settings NVDASettings
	// Override names the settings the profile overrides, as
	// NVDAProfileKeys names them: an NVDASettings field ("SymbolLevel",
	// "ReportLinks"), or one of NVDAInertSettings ("reportEmphasis"). The
	// settings of NVDA's base-only sections (BASE_ONLY_SECTIONS: General's,
	// Math's, the screen curtain's) can't be, nor what isn't nvda.ini (the speech dictionaries'
	// entries, UserSymbols, Gestures, OneCoreVoiceLanguages).
	Override []string
	// Triggers activate the profile by themselves: NVDATriggerSayAll while
	// say all reads, NVDATriggerChrome while Chrome has the focus (NVDA's
	// own windows suspend triggers, so it stays on under them). A trigger
	// belongs to one profile at most. None: the profile is activated by
	// hand (manual activation).
	Triggers []NVDAProfileTrigger
}

// NVDAProfileTrigger is a configuration profile trigger's spec
// (config.ProfileTrigger.spec).
type NVDAProfileTrigger string

const (
	// NVDATriggerSayAll is say all (speech.sayAll's SayAllProfileTrigger):
	// its profile is active while say all reads.
	NVDATriggerSayAll NVDAProfileTrigger = "sayAll"
	// NVDATriggerChrome is the current application, Chrome
	// (appModuleHandler's AppProfileTrigger, "app:chrome").
	NVDATriggerChrome NVDAProfileTrigger = "app:chrome"
)

// nvdaProfileCompanions are the unexported halves of a setting an NVDA key
// holds whole, which go with their exported field.
var nvdaProfileCompanions = map[string]string{
	"UnicodeNormalization": "unicodeNormalizationEnabled",
	"FindHistory":          "findHistoryEnabled",
	"ReportFontAttributes": "fontAttributesBraille",
	"ReportSpellingErrors": "spellingErrorsBraille",
}

// nvdaModifierKeyFields are the NVDASettings fields that hold NVDA's one
// keyboard.NVDAModifierKeys bit mask: a profile overrides it whole, so
// overriding one of them overrides the three, and a profile that changes
// one of them names the three.
var nvdaModifierKeyFields = map[string]bool{"CapsLockNVDAKey": true, "NumpadInsertNVDAKey": true, "InsertNVDAKey": true}

// nvdaNotProfileFields are NVDASettings' fields a profile can't override:
// what isn't nvda.ini (the speech dictionaries' .dic files, the user symbols
// files, gestures.ini, the profiles themselves, the OneCore voices Windows
// has installed, the touch screen the machine has, Windows' Sticky Keys)
// and the base-only math and screen curtain sections.
var nvdaNotProfileFields = map[string]bool{
	"DefaultDictionary": true, "VoiceDictionaries": true, "TemporaryDictionary": true,
	"UserSymbols": true, "Gestures": true, "Math": true, "Profiles": true, "OneCoreVoiceLanguages": true,
	"ScreenCurtainWarnOnLoad": true, "ScreenCurtainPlayToggleSounds": true, "TouchScreen": true,
	"StickyKeys": true, "StickyKeysAudibleFeedback": true, "StickyKeysLockModifiers": true,
}

// nvdaBaseOnlyInert are the NVDAInertSettings of NVDA's base-only sections
// (general, update, math, development).
var nvdaBaseOnlyInert = map[NVDAInertSetting]bool{
	NVDALanguage: true, NVDASaveConfigurationOnExit: true, NVDAAskToExit: true, NVDAPlayStartAndExitSounds: true,
	NVDAAutoCheckForUpdates: true, NVDAUpdateStartupNotify: true, NVDAPreventDisplayTurningOff: true,
	NVDALoggingLevel: true, NVDAAllowUsageStats: true,
	NVDAMathDecimalSeparator: true, NVDAMathBrailleCode: true, NVDAMathBrailleNavHighlight: true, NVDAMathUseWordNativeMath: true,
	NVDAEnableScratchpadDir: true,
}

// nvdaProfileKeys are NVDAProfileKeys, nvdaProfileKeySet the same as a set.
var nvdaProfileKeys, nvdaProfileKeySet = func() ([]string, map[string]bool) {
	var keys []string
	t := reflect.TypeOf(NVDASettings{})
	for i := range t.NumField() {
		f := t.Field(i)
		if f.IsExported() && !nvdaNotProfileFields[f.Name] {
			keys = append(keys, f.Name)
		}
	}
	for _, in := range nvdaInertSettings {
		if !nvdaBaseOnlyInert[in.key] {
			keys = append(keys, string(in.key))
		}
	}
	set := map[string]bool{}
	for _, k := range keys {
		set[k] = true
	}
	return keys, set
}()

// NVDAProfileKeys are the settings a configuration profile can override, as
// NVDAProfile.Override names them: NVDASettings' fields, then the
// NVDAInertSettings, those of NVDA's sections a profile has (not General's,
// Math's or what isn't nvda.ini).
func NVDAProfileKeys() []string { return slices.Clone(nvdaProfileKeys) }

// IsNVDAProfileKey reports whether k is one of NVDAProfileKeys.
func IsNVDAProfileKey(k string) bool { return nvdaProfileKeySet[k] }

// inertKeyIndex is key k's place in nvdaInertSettings, -1 for a key that
// isn't one of NVDAInertSettings.
func inertKeyIndex(k string) int {
	for i, x := range nvdaInertSettings {
		if string(x.key) == k {
			return i
		}
	}
	return -1
}

// copyNVDAField copies field name (with its companion) from src to dst.
func copyNVDAField(dst *NVDASettings, src NVDASettings, name string) {
	reflect.ValueOf(dst).Elem().FieldByName(name).Set(reflect.ValueOf(src).FieldByName(name))
	switch nvdaProfileCompanions[name] {
	case "unicodeNormalizationEnabled":
		dst.unicodeNormalizationEnabled = src.unicodeNormalizationEnabled
	case "findHistoryEnabled":
		dst.findHistoryEnabled = src.findHistoryEnabled
	case "fontAttributesBraille":
		dst.fontAttributesBraille = src.fontAttributesBraille
	case "spellingErrorsBraille":
		dst.spellingErrorsBraille = src.spellingErrorsBraille
	}
}

// ApplyNVDAProfile sets in dst the settings keys (NVDAProfileKeys) name to
// their values in src, as an active profile overrides them.
func ApplyNVDAProfile(dst *NVDASettings, src NVDASettings, keys []string) {
	for _, k := range keys {
		if i := inertKeyIndex(k); i >= 0 {
			dst.inert[i] = src.inert[i]
			continue
		}
		if nvdaProfileKeySet[k] {
			copyNVDAField(dst, src, k)
			if nvdaModifierKeyFields[k] {
				// keyboard.NVDAModifierKeys is one key: the three go together.
				dst.CapsLockNVDAKey, dst.NumpadInsertNVDAKey, dst.InsertNVDAKey = src.CapsLockNVDAKey, src.NumpadInsertNVDAKey, src.InsertNVDAKey
			}
		}
	}
}

// NVDAProfileDiff are the NVDAProfileKeys whose settings differ between a
// and b, in NVDAProfileKeys' order.
func NVDAProfileDiff(a, b NVDASettings) []string {
	var out []string
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	for _, k := range nvdaProfileKeys {
		if inertKeyIndex(k) >= 0 {
			if NVDAInertOf(a, NVDAInertSetting(k)) != NVDAInertOf(b, NVDAInertSetting(k)) {
				out = append(out, k)
			}
			continue
		}
		differ := !reflect.DeepEqual(va.FieldByName(k).Interface(), vb.FieldByName(k).Interface())
		if nvdaModifierKeyFields[k] {
			differ = a.CapsLockNVDAKey != b.CapsLockNVDAKey || a.NumpadInsertNVDAKey != b.NumpadInsertNVDAKey || a.InsertNVDAKey != b.InsertNVDAKey
		}
		switch nvdaProfileCompanions[k] {
		case "unicodeNormalizationEnabled":
			differ = differ || a.unicodeNormalizationEnabled != b.unicodeNormalizationEnabled
		case "findHistoryEnabled":
			differ = differ || a.findHistoryEnabled != b.findHistoryEnabled
		case "fontAttributesBraille":
			differ = differ || a.fontAttributesBraille != b.fontAttributesBraille
		case "spellingErrorsBraille":
			differ = differ || a.spellingErrorsBraille != b.spellingErrorsBraille
		}
		if differ {
			out = append(out, k)
		}
	}
	return out
}

// NVDAProfileTriggers are the triggers NVDAProfile.Triggers takes, in the
// order NVDA's dialogs list them (getSimpleTriggers: the current
// application, then say all).
var NVDAProfileTriggers = []NVDAProfileTrigger{NVDATriggerChrome, NVDATriggerSayAll}

// nvdaFileNameInvalid are the characters api.filterFileName replaces.
const nvdaFileNameInvalid = `:?*\|<>/"`

// NVDAFilterFileName is name as api.filterFileName makes it a Windows file
// name: each of :?*\|<>/" replaced by "_".
func NVDAFilterFileName(name string) string {
	for _, c := range nvdaFileNameInvalid {
		name = strings.ReplaceAll(name, string(c), "_")
	}
	return name
}

// SortNVDAProfileNames sorts names as config.conf.listProfiles lists the
// profiles directory's files on NTFS: by name, ignoring case.
func SortNVDAProfileNames(names []string) {
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(strings.ToUpper(a), strings.ToUpper(b)) })
}

// validateNVDAProfiles is what is wrong with s's profiles: an empty name, a
// name a file can't have or that another profile has (ignoring case), an
// unknown or repeated key, a trigger unknown or another profile's, settings
// that, applied over s, aren't valid, and a profile's own profiles.
func validateNVDAProfiles(s NVDASettings) []error {
	var errs []error
	seen := map[string]string{}
	owner := map[NVDAProfileTrigger]string{}
	for i, p := range s.Profiles {
		at := fmt.Sprintf("NVDASettings.Profiles[%d]", i)
		switch {
		case p.Name == "":
			errs = append(errs, fmt.Errorf("%s: You must choose a name for this profile.", at))
		case NVDAFilterFileName(p.Name) != p.Name:
			errs = append(errs, fmt.Errorf("%s: the name %q has a character a file name can't (%s)", at, p.Name, nvdaFileNameInvalid))
		default:
			if other, ok := seen[strings.ToUpper(p.Name)]; ok {
				errs = append(errs, fmt.Errorf("%s: %q: That profile already exists (%q). Please choose a different name.", at, p.Name, other))
			}
			seen[strings.ToUpper(p.Name)] = p.Name
			at += " (" + p.Name + ")"
		}
		keys := map[string]bool{}
		for _, k := range p.Override {
			switch {
			case !nvdaProfileKeySet[k]:
				errs = append(errs, fmt.Errorf("%s.Override: %q isn't a setting a profile overrides (see NVDAProfileKeys)", at, k))
			case keys[k]:
				errs = append(errs, fmt.Errorf("%s.Override: %q is there twice", at, k))
			}
			keys[k] = true
		}
		for _, t := range p.Triggers {
			if !slices.Contains(NVDAProfileTriggers, t) {
				errs = append(errs, fmt.Errorf("%s.Triggers: unknown trigger %q (%q or %q)", at, t, NVDATriggerSayAll, NVDATriggerChrome))
				continue
			}
			if other, ok := owner[t]; ok {
				errs = append(errs, fmt.Errorf("%s.Triggers: %q is already the trigger of profile %q", at, t, other))
				continue
			}
			owner[t] = p.Name
		}
		if p.Settings.Profiles != nil {
			errs = append(errs, fmt.Errorf("%s.Settings.Profiles: a profile has no profiles of its own", at))
		}
		merged := s
		merged.Profiles = nil
		ApplyNVDAProfile(&merged, p.Settings, p.Override)
		if err := validateNVDASettings(merged); err != nil {
			errs = append(errs, fmt.Errorf("%s.Settings: %w", at, err))
		}
	}
	return errs
}
