package session

import (
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Configuration Profiles dialog (gui/configProfiles.py's
// ProfilesDialog), a window of NVDA's own: its menu's "Configuration
// profiles..." and NVDA+Control+P (activateConfigProfilesDialog,
// onConfigProfilesCommand). It runs on the settings dialog's machinery
// (settingspanel.go: its controls, focus, message boxes and report commands;
// nvdawindow.go: NVDA's global commands work in it as in NVDA's other
// windows), a settingsPanel whose profiles is set. It is a singleton:
// opening it while it is open leaves it as it is; opening it alongside
// another of NVDA's windows isn't simulated. Like NVDA's settings dialogs it
// suspends profile triggers while it has the focus
// (shouldConfigProfileTriggersBeSuspended): the profiles active as it opened
// stay so, but for what it changes itself.
//
// Titled "Configuration Profiles", its controls, in tab order:
//   - The profile list (a wx.ListBox in an unlabelled group box, so with no
//     name), read as it is built (getProfileDisplay with getProfileStates):
//     "(normal configuration)", then the profiles' names (listProfiles'
//     order: the files' names, ignoring case), each followed by its states,
//     " (editing, manual, triggered)": editing for the one on top of the
//     stack (config.conf.profiles[-1], the normal configuration when none is
//     active), manual and triggered for a profile activated by hand or by a
//     trigger. The item being edited is selected, focused (SetFocus). The
//     arrows, Home and End choose another (onProfileListChoice), F2 renames
//     and Delete deletes a profile (onCharHook); its context menu
//     (onContextMenu: Applications, Shift+Applications, Shift+F10; see
//     popupmenu.go) has "&New" and "&Triggers...", then, on a profile,
//     "Manual activate" (or "Manual deactivate"), "&Rename" and "&Delete",
//     doing what the buttons do. A list box item has no position information
//     unless "Guess object position information when unavailable" is on
//     (its MSAA child id and the list's child count). The Triggers list has
//     no context menu.
//   - "Manual activate", or "Manual deactivate" for a profile activated by
//     hand, the dialog's default button (Enter elsewhere than on a button),
//     disabled on the normal configuration: it activates the profile by hand
//     (manualActivateProfile, the one activated before taken off), or
//     deactivates it, and closes the dialog (Close's way).
//   - "&New": NewProfileDialog, "New Profile": "Profile name:" (an edit,
//     focused), "Use this profile for:" (a radio box: Manual activation,
//     "Current application (chrome)", Say all; choosing one fills the name
//     with "chrome" or "Say all" while it holds what the last choice put
//     there: onTriggerChoice), OK and Cancel. OK (onOk) asks first, for a
//     trigger another profile has ("Warning": "This trigger is already
//     associated with another profile. …", Yes and No), then refuses an empty
//     name ("You must choose a name for this profile.", "Error", focus back
//     on the name) and one a profile has, ignoring case ("That profile
//     already exists. Please choose a different name.", "Error"); the name
//     filtered as a file's (api.filterFileName), the profile is created,
//     empty, and gets its trigger. For manual activation and say all, NVDA
//     asks ("Manual Activation": "To edit this profile, you will need to
//     manually activate it. …", Yes and No): Yes activates it by hand and
//     closes both dialogs; No goes back to the profile list, the new profile
//     its last item, selected. For the current application, triggers are
//     enabled and both dialogs close (Chrome's trigger then entering it as
//     focus comes back). Cancel goes back to the Configuration Profiles
//     dialog.
//   - "&Rename", disabled on the normal configuration: "Rename Profile" (a
//     wx.TextEntryDialog: "New name:", the profile's name, selected; OK and
//     Cancel). An empty name says "A profile cannot have an empty name."
//     ("Error") and asks again; a name another profile has (ignoring case)
//     "That profile already exists. Please choose a different name."
//     ("Error"). Renamed, its triggers follow it, its item showing the new
//     name, focus on the list.
//   - "&Delete", disabled on the normal configuration: "Confirm Deletion",
//     "The profile {name} will be permanently deleted. This action cannot be
//     undone." (OK and Cancel, Cancel the default); OK deletes it and its
//     triggers, deactivating it, the normal configuration then selected.
//   - "&Triggers...": TriggersDialog, "Profile Triggers": the "Triggers"
//     list ("Current application (chrome)", "Say all"), then the "Profile"
//     choice of the selected trigger's profile ("(normal configuration)" for
//     none, then the profile list's names), then Close (Enter and Escape
//     too), which saves the triggers (saveProfileTriggers) and goes back to
//     the Configuration Profiles dialog. A trigger given another profile
//     applies the next time it enters: Chrome's as focus comes back to the
//     document.
//   - "Temporarily d&isable all triggers" (a check box, checked while
//     triggers are disabled).
//
// Then Close (Escape too, and the change state button), which disables the
// triggers with the check box checked, else enables them (onClose), focus
// going back to the document, where Chrome's trigger enters anew.
//
// VoiceOver hears none of it.

// profilesSub is which of the dialog's windows has the focus: the
// Configuration Profiles dialog, or one it opened.
type profilesSub int

const (
	profilesMain profilesSub = iota
	profilesNew
	profilesRename
	profilesTriggers
)

// profilesDialog is the open Configuration Profiles dialog: its profile
// list's profiles (items, profileNames: nil for the normal configuration)
// and strings as they were made (labels), the window that has the focus
// (sub) with the Configuration Profiles dialog's page under it (under), the
// New Profile dialog's last filled name (auto, autoProfileName), the profile
// Rename Profile renames (renaming) and the Profile Triggers dialog's
// triggers (trig).
type profilesDialog struct {
	st       *nvdaState
	items    []*nvdaProfile
	labels   []string
	sub      profilesSub
	under    *dictPage
	auto     string
	renaming int
	trig     []profileTrigItem
	// buf is the document focus goes back to as the dialog closes.
	buf *vbuf
}

// profileTrigItem is one of the Profile Triggers dialog's triggers
// (TriggerInfo): its spec and its profile (nil for none).
type profileTrigItem struct {
	spec    preset.NVDAProfileTrigger
	profile *nvdaProfile
}

// profilesAppName is the current application's name (currentAppName, the
// app module's appName): Chrome's.
const profilesAppName = "chrome"

// The Configuration Profiles dialog's controls, by index.
const (
	profList = iota
	profActivate
	profDeactivate
	profNew
	profRename
	profDelete
	profTriggers
	profDisable
)

// The New Profile dialog's controls, the Rename Profile dialog's and the
// Profile Triggers dialog's.
const (
	profNewName  = 0
	profNewUse   = 1
	profRenameTo = 0
	profTrigList = 0
	profTrigUse  = 1
)

// The Configuration Profiles dialogs' labels (msgids).
const (
	profActivateLabel   = "Manual activate"
	profDeactivateLabel = "Manual deactivate"
	profDisableLabel    = "Temporarily d&isable all triggers"
	profNormalLabel     = "(normal configuration)"
	profAppTrigLabel    = "Current application (%s)"
)

// profilesCtls are ProfilesDialog's controls, in tab order (Close after
// them).
var profilesCtls = func() []panelCtl {
	selected := func(d *settingsPanel) bool { return d.sel[profList] > 0 }
	manual := func(d *settingsPanel) bool { return profileManualAt(d.profiles, d.sel[profList]) }
	return []panelCtl{
		{kind: ctlListBox, get: noGet, set: noSet},
		{kind: ctlButton, label: profActivateLabel, get: noGet, set: noSet, act: profilesChangeState, enabled: selected,
			shown: func(d *settingsPanel) bool { return !manual(d) }},
		{kind: ctlButton, label: profDeactivateLabel, get: noGet, set: noSet, act: profilesChangeState, enabled: selected, shown: manual},
		{kind: ctlButton, label: "&New", get: noGet, set: noSet, act: openNewProfile},
		{kind: ctlButton, label: "&Rename", get: noGet, set: noSet, act: openRenameProfile, enabled: selected},
		{kind: ctlButton, label: "&Delete", get: noGet, set: noSet, act: profilesDelete, enabled: selected},
		{kind: ctlButton, label: "&Triggers...", get: noGet, set: noSet, act: openProfileTriggers},
		{kind: ctlCheck, label: profDisableLabel, get: noGet, set: noSet},
	}
}()

// newProfileTriggers are the New Profile dialog's choices' triggers
// (Manual activation's none, then getSimpleTriggers'), and whether each is
// edited by activating the profile by hand (manualEdit).
var newProfileTriggers = []struct {
	spec       preset.NVDAProfileTrigger
	manualEdit bool
}{{"", true}, {preset.NVDATriggerChrome, false}, {preset.NVDATriggerSayAll, true}}

// newProfileCtls are NewProfileDialog's controls (OK and Cancel after
// them).
var newProfileCtls = []panelCtl{
	{kind: ctlEdit, label: "Profile name:", get: noGet, set: noSet},
	{kind: ctlRadioBox, label: "Use this profile for:", get: noGet, set: noSet, changed: newProfileTriggerChoice,
		choices: []panelChoice{{id: "Manual activation"}, {id: profAppTrigLabel}, {id: "Say all"}}},
}

// renameProfileCtls are RenameProfileDialog's (a wx.TextEntryDialog: its
// edit named by the message above it; OK and Cancel after it).
var renameProfileCtls = []panelCtl{{kind: ctlEdit, label: "New name:", get: noGet, set: noSet}}

// profileTriggersCtls are TriggersDialog's (Close after them).
var profileTriggersCtls = []panelCtl{
	{kind: ctlListBox, label: "Triggers", get: noGet, set: noSet},
	{kind: ctlCombo, label: "Profile", get: noGet, set: noSet, changed: profileTriggerChosen,
		choicesOf: func(d *settingsPanel) []panelChoice {
			var out []panelChoice
			for _, p := range d.profiles.items {
				out = append(out, profileChoice(p))
			}
			return out
		}},
}

// profileChoice is p's option in the Profile choice (getProfileDisplay
// without states).
func profileChoice(p *nvdaProfile) panelChoice {
	if p == nil {
		return panelChoice{id: profNormalLabel}
	}
	return panelChoice{id: p.name, raw: true}
}

// NodeIDs of the dialogs' objects.
const (
	nodeProfClose       = 750
	nodeNewProfOK       = 751
	nodeNewProfCancel   = 752
	nodeRenameOK        = 753
	nodeRenameCancel    = 754
	nodeTrigClose       = 755
	nodeProfControl     = 80000   // + the window * 1000 + a control's index * 100 (+ 1 + a radio button's)
	nodeProfListItem    = 4000000 // + the item's place
	nodeTrigListItem    = 4100000 // + the trigger's place
	nodeProfStateButton = nodeProfControl + profActivate*100
)

// profileManualAt reports whether item i of pd's list is a profile
// activated by hand (isProfileManual).
func profileManualAt(pd *profilesDialog, i int) bool {
	if pd == nil || i <= 0 || i >= len(pd.items) {
		return false
	}
	return pd.items[i].manual
}

// profileDisplay is p's item in loc (getProfileDisplay with includeStates):
// its name, "(normal configuration)" for nil, then its states.
func profileDisplay(loc *nvdalocale.Locale, st *nvdaState, p *nvdaProfile) string {
	disp := nvdalocale.T(loc, "", profNormalLabel)
	if p != nil {
		disp = p.name
	}
	var states []string
	if editedProfile(st) == p {
		states = append(states, nvdalocale.T(loc, "", "editing"))
	}
	if p != nil && p.manual {
		states = append(states, nvdalocale.T(loc, "", "manual"))
	}
	if p != nil && p.triggered {
		states = append(states, nvdalocale.T(loc, "", "triggered"))
	}
	if len(states) > 0 {
		disp += " (" + strings.Join(states, ", ") + ")"
	}
	return disp
}

// profilesTitle is the title of pd's window that has the focus, in loc.
func profilesTitle(loc *nvdalocale.Locale, pd *profilesDialog) string {
	switch pd.sub {
	case profilesNew:
		return nvdalocale.T(loc, "", "New Profile")
	case profilesRename:
		return nvdalocale.T(loc, "", "Rename Profile")
	case profilesTriggers:
		return nvdalocale.T(loc, "", "Profile Triggers")
	}
	return nvdalocale.T(loc, "", "Configuration Profiles")
}

// profilesOpen reports whether the Configuration Profiles dialog is open in
// st.
func profilesOpen(st *nvdaState) bool {
	return st.settingsPanel != nil && st.settingsPanel.profiles != nil
}

// profilesHasOK reports whether d's window that has the focus has OK and
// Cancel (the New Profile and Rename Profile dialogs), not Close alone.
func profilesHasOK(d *settingsPanel) bool {
	return d.profiles.sub == profilesNew || d.profiles.sub == profilesRename
}

// profilesCommand is gui's onConfigProfilesCommand (NVDA+Control+P, the
// menu's item): the dialog, unless it is open (the singleton is shown
// again, as it is) or another of NVDA's windows is (opening it alongside
// isn't simulated). It returns the result.
func profilesCommand(a *announcer, buf *vbuf) string {
	st := a.nvda
	if profilesOpen(st) {
		return "NVDA's Configuration Profiles dialog is already open (ProfilesDialog is a singleton): it stays as it is, and the key didn't reach the page."
	}
	if nvdaWindowOpen(st) || st.message != nil {
		return "NVDA would open its Configuration Profiles dialog alongside " + nvdaWindowName(st) + ", which isn't simulated: nothing was opened, back in " + returnFocus(a, buf) + "."
	}
	openProfilesDialog(a)
	st.settingsPanel.profiles.buf = buf
	return profilesOpened(st.settingsPanel)
}

// openProfilesDialog opens the dialog, focus on the list's item being
// edited.
func openProfilesDialog(a *announcer) {
	st := a.nvda
	syncProfiles(st)
	sortProfiles(st) // listProfiles: the profiles directory's files
	pd := &profilesDialog{st: st, items: append([]*nvdaProfile{nil}, st.profiles.list...)}
	loc := localeOf(a)
	for _, p := range pd.items {
		pd.labels = append(pd.labels, profileDisplay(loc, st, p))
	}
	sel := max(0, slices.Index(pd.items, editedProfile(st)))
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(st), voiceDict: voiceDictFile(st), profiles: pd, nvda: st}
	vals := make([]int, len(profilesCtls))
	vals[profDisable] = boolInt(st.profiles.disabled)
	sels := make([]int, len(profilesCtls))
	sels[profList] = sel
	setDictPage(d, dictPage{ctls: profilesCtls, vals: vals, texts: make([]string, len(profilesCtls)), sel: sels, focus: profList})
	st.settingsPanel = d
	saySettingsControl(a, d)
}

// profilesOpened is the result for the agent of opening d.
func profilesOpened(d *settingsPanel) string {
	pd := d.profiles
	names := make([]string, 0, len(pd.items))
	for _, l := range pd.labels {
		names = append(names, strconv.Quote(l))
	}
	return "NVDA's Configuration Profiles dialog is open: keys go to it (its profile list, focused, has " + strings.Join(names, ", ") +
		"; the arrows choose a profile, F2 renames it, Delete deletes it, the Applications key or Shift+F10 opens its context menu (New, Triggers..., and on a profile Manual activate or deactivate, Rename, Delete); Tab moves to Manual activate / Manual deactivate, New, Rename, Delete, Triggers..., " +
		"the Temporarily disable all triggers check box and Close; Enter is Manual activate (or deactivate), Escape or Alt+F4 is Close)."
}

// profilesWindowName is d's window that has the focus, for the agent.
func profilesWindowName(d *settingsPanel) string {
	return "NVDA's " + profilesTitle(nil, d.profiles) + " dialog"
}

// profilesControlElement is d's focused control (one of the dialog's
// windows') as NVDA sees it, in loc.
func profilesControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	pd := d.profiles
	ctx := []preset.ContextItem{{Role: "dialog", Name: profilesTitle(loc, pd)}}
	button := func(label string, id int) *preset.FocusedElement {
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", label)), NodeID: id, Context: ctx}
	}
	switch d.focus {
	case panelOK:
		if pd.sub == profilesRename {
			return button("OK", nodeRenameOK)
		}
		return button("OK", nodeNewProfOK)
	case panelCancel:
		switch pd.sub {
		case profilesNew:
			return button("Cancel", nodeNewProfCancel)
		case profilesRename:
			return button("Cancel", nodeRenameCancel)
		case profilesTriggers:
			return button("Close", nodeTrigClose)
		}
		return button("Close", nodeProfClose)
	}
	c := d.ctls[d.focus]
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	id := nodeProfControl + int(pd.sub)*1000 + d.focus*100
	if d.focus == profDeactivate && pd.sub == profilesMain {
		id = nodeProfStateButton // the same button, relabelled
	}
	v := d.vals[d.focus]
	switch c.kind {
	case ctlListBox:
		// A wx.ListBox: its selected item, focused; a list box item has
		// position information only as guessed (its child id).
		items, base := pd.labels, nodeProfListItem
		if pd.sub == profilesTriggers {
			items, base = nil, nodeTrigListItem
			for _, t := range pd.trig {
				items = append(items, profileTriggerDisplay(loc, t.spec))
			}
		}
		list := preset.ContextItem{Role: "list", Name: name}
		i := d.sel[d.focus]
		selected := true
		fe := &preset.FocusedElement{Role: str("listitem"), Name: str(items[i]), NodeID: base + i, Context: append(ctx, list)}
		fe.Selected = &selected
		if preset.NVDAInertOf(pd.st.settings, preset.NVDAGuessPositionInfo) != 0 {
			fe.PosInSet, fe.SetSize, fe.NVDAPosInSet, fe.NVDASetSize = num(i+1), num(len(items)), i+1, len(items)
		}
		return fe
	case ctlRadioBox:
		// A wx.RadioBox: its static box a grouping, focus on the radio
		// button chosen.
		ch := newProfileChoiceLabel(loc, v)
		fe := &preset.FocusedElement{Role: str("radio"), Name: str(ch), NodeID: id + 1 + v,
			PosInSet: num(v + 1), SetSize: num(len(c.choices)), NVDAPosInSet: v + 1, NVDASetSize: len(c.choices),
			Context: append(ctx, preset.ContextItem{Role: "group", Name: name})}
		fe.Checked = str("true")
		return fe
	}
	fe := &preset.FocusedElement{Name: str(name), NodeID: id, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	switch c.kind {
	case ctlCheck:
		fe.Role, fe.Checked = str("checkbox"), str(strconv.FormatBool(v == 1))
	case ctlButton:
		fe.Role = str("button")
	case ctlEdit:
		fe.Role, fe.Value = str("textbox"), str(d.texts[d.focus])
	case ctlCombo:
		collapsed := false
		fe.Role, fe.Value, fe.Expanded, fe.Win32 = str("combobox"), str(choiceLabel(loc, d, ctlChoices(d, c)[v])), &collapsed, true
	}
	return fe
}

// newProfileChoiceLabel is the New Profile dialog's radio button i's label
// in loc.
func newProfileChoiceLabel(loc *nvdalocale.Locale, i int) string {
	if i == 1 {
		return nvdalocale.TF(loc, "", profAppTrigLabel, profilesAppName)
	}
	return nvdalocale.T(loc, "", newProfileCtls[profNewUse].choices[i].id)
}

// profileTriggerDisplay is trigger t as the Profile Triggers dialog lists
// it, in loc (getSimpleTriggers' display).
func profileTriggerDisplay(loc *nvdalocale.Locale, t preset.NVDAProfileTrigger) string {
	if t == preset.NVDATriggerSayAll {
		return nvdalocale.T(loc, "", "Say all")
	}
	return nvdalocale.TF(loc, "", profAppTrigLabel, profilesAppName)
}

// profilesControls are the windows' objects, as profilesControlElement
// makes them: the list's items (one each), the other controls, a disabled
// one unavailable, the radio buttons each, then OK and Cancel or Close.
func profilesControls(loc *nvdalocale.Locale, d *settingsPanel) (*preset.FocusedElement, []*preset.FocusedElement) {
	at := func(focus int) *settingsPanel {
		c := *d
		c.focus, c.msg, c.menu = focus, nil, nil
		return &c
	}
	var ctls []*preset.FocusedElement
	for i, ctl := range d.ctls {
		if !ctlShown(d, ctl) {
			continue
		}
		disabled := ctl.enabled != nil && !ctl.enabled(d)
		switch ctl.kind {
		case ctlListBox:
			n := len(d.profiles.labels)
			if d.profiles.sub == profilesTriggers {
				n = len(d.profiles.trig)
			}
			for j := range n {
				c := at(i)
				c.sel = slices.Clone(d.sel)
				c.sel[i] = j
				fe := profilesControlElement(loc, c)
				if j != d.sel[i] {
					fe.Selected = nil
				}
				ctls = append(ctls, fe)
			}
			continue
		case ctlRadioBox:
			for j := range ctl.choices {
				c := at(i)
				c.vals = slices.Clone(d.vals)
				c.vals[i] = j
				fe := profilesControlElement(loc, c)
				if j != d.vals[i] {
					checked := "false"
					fe.Checked = &checked
				}
				ctls = append(ctls, fe)
			}
			continue
		}
		fe := profilesControlElement(loc, at(i))
		fe.Disabled = disabled
		ctls = append(ctls, fe)
	}
	if profilesHasOK(d) {
		ctls = append(ctls, profilesControlElement(loc, at(panelOK)))
	}
	last := profilesControlElement(loc, at(panelCancel))
	return windowRoot(last), append(ctls, last)
}

// profilesKey handles k in the dialog's windows before the settings
// dialog's machinery does; ok is false for a key it leaves to it.
func profilesKey(a *announcer, d *settingsPanel, k key) (string, bool) {
	pd := d.profiles
	name := profilesWindowName(d)
	if gestureID(k) == gestureID(parseKey("NVDA+control+p")) {
		return "NVDA's Configuration Profiles dialog is already open (ProfilesDialog is a singleton): nothing changed, and the key didn't reach the page.", true
	}
	listAt := (pd.sub == profilesMain && d.focus == profList) || (pd.sub == profilesTriggers && d.focus == profTrigList)
	if listAt && contextMenuKey(k) {
		if pd.sub == profilesTriggers {
			return name + ": the Triggers list has no context menu (TriggersDialog binds none): nothing happened.", true
		}
		return profilesContextMenu(a, d), true
	}
	if listAt && k.plain() {
		n := len(pd.labels)
		if pd.sub == profilesTriggers {
			n = len(pd.trig)
		}
		i := d.sel[d.focus]
		to := -1
		switch k.base {
		case "ArrowDown":
			to = min(i+1, n-1)
		case "ArrowUp":
			to = max(i-1, 0)
		case "Home":
			to = 0
		case "End":
			to = n - 1
		}
		if to >= 0 {
			if to == i {
				return name + ": no more items that way in the list.", true
			}
			d.sel[d.focus] = to
			if pd.sub == profilesTriggers {
				profileTriggerSelected(d)
			}
			saySettingsControl(a, d)
			return name + ": moved to another item in the list.", true
		}
		if pd.sub == profilesMain && d.sel[profList] > 0 {
			// onCharHook.
			switch k.base {
			case "F2":
				return openRenameProfile(a, d), true
			case "Delete":
				return profilesDelete(a, d), true
			}
		}
	}
	if pd.sub == profilesMain && k.base == "Enter" && !k.ctrl && !k.alt && !k.nvda && !k.meta &&
		d.focus >= 0 && d.ctls[d.focus].kind != ctlButton {
		// The default button, the change state button, when it is enabled.
		if d.sel[profList] <= 0 {
			return name + ": Enter presses Manual activate, which is disabled on the normal configuration: nothing happened.", true
		}
		return profilesChangeState(a, d), true
	}
	return "", false
}

// profilesContextMenu is the profile list's context menu (onContextMenu):
// "&New" (onNew) and "&Triggers..." (onTriggers), then, with a profile
// selected (Selection > 0), "Manual deactivate" for one activated by hand
// (isProfileManual), else "Manual activate" (onChangeState), "&Rename"
// (onRename) and "&Delete" (onDelete).
func profilesContextMenu(a *announcer, d *settingsPanel) string {
	act := func(f func(*announcer, *settingsPanel) string) func(*announcer) string {
		return func(a *announcer) string { return f(a, d) }
	}
	labels := []string{"&New", "&Triggers..."}
	acts := []func(*announcer) string{act(openNewProfile), act(openProfileTriggers)}
	if i := d.sel[profList]; i > 0 {
		state := profActivateLabel
		if profileManualAt(d.profiles, i) {
			state = profDeactivateLabel
		}
		labels = append(labels, state, "&Rename", "&Delete")
		acts = append(acts, act(profilesChangeState), act(openRenameProfile), act(profilesDelete))
	}
	return openContextMenu(a, d, "list", labels, acts, "")
}

// profilesChangeState is the change state button (onChangeState): the
// selected profile activated by hand, or deactivated when it is, then the
// dialog closed as Close does.
func profilesChangeState(a *announcer, d *settingsPanel) string {
	st := a.nvda
	pd := d.profiles
	p := pd.items[d.sel[profList]]
	what := "activated the " + p.name + " profile by hand"
	if p.manual {
		p, what = nil, "deactivated the "+p.name+" profile"
	}
	manualActivate(st, p)
	return "NVDA " + what + " (Manual " + map[bool]string{true: "activate", false: "deactivate"}[p != nil] + ") and " + closeProfiles(a, d)
}

// closeProfiles closes the Configuration Profiles dialog (onClose): the
// triggers disabled with its check box checked, else enabled; focus goes
// back to the document. It returns the rest of the result.
func closeProfiles(a *announcer, d *settingsPanel) string {
	st := a.nvda
	if d.vals[profDisable] == 1 {
		disableTriggers(st)
	} else {
		st.profiles.disabled = false
	}
	return closeProfilesWindows(a, d)
}

// closeProfilesWindows closes the dialog's windows (parent.Destroy, which
// doesn't run onClose), focus going back to the document, and returns the
// rest of the result.
func closeProfilesWindows(a *announcer, d *settingsPanel) string {
	st := a.nvda
	st.settingsPanel = nil
	if buf := d.profiles.buf; buf != nil {
		returnToDocument(a, buf)
	} else if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
	} else {
		returnToChrome(st)
	}
	triggers := "enabled"
	if st.profiles.disabled {
		triggers = "disabled"
	}
	return "closed its Configuration Profiles dialog, back in the document (" + activeProfileNote(st) + "; triggers are " + triggers + ")."
}

// backToProfiles shows the Configuration Profiles dialog's page again, its
// window closed, focus where it was, and speaks it with say.
func backToProfiles(a *announcer, d *settingsPanel, say bool) {
	pd := d.profiles
	pd.sub = profilesMain
	setDictPage(d, *pd.under)
	pd.under = nil
	if say {
		saySettingsControl(a, d)
	}
}

// openNewProfile is New (onNew): the New Profile dialog, focus on its name
// (SetFocus).
func openNewProfile(a *announcer, d *settingsPanel) string {
	pd := d.profiles
	pd.under = &dictPage{ctls: d.ctls, vals: d.vals, texts: d.texts, sel: d.sel, focus: d.focus}
	pd.sub, pd.auto = profilesNew, ""
	setDictPage(d, dictPage{ctls: newProfileCtls, vals: []int{0, 0}, texts: []string{"", ""}, sel: []int{0, 0}, focus: profNewName})
	d.setFocus = true
	saySettingsControl(a, d)
	return profilesWindowName(d) + " is open: keys go to it (type the profile's name in its Profile name edit; Tab to the Use this profile for radio buttons (arrows choose Manual activation, Current application (chrome) or Say all), OK and Cancel; Enter is OK, creating the profile, Escape or Alt+F4 is Cancel)."
}

// newProfileTriggerChoice is the New Profile dialog's onTriggerChoice: the
// name filled for the trigger chosen (none for manual activation, the
// application's name, "Say all"), while the name is what the last choice
// filled.
func newProfileTriggerChoice(d *settingsPanel) {
	pd := d.profiles
	name := ""
	switch newProfileTriggers[d.vals[profNewUse]].spec {
	case preset.NVDATriggerChrome:
		name = profilesAppName
	case preset.NVDATriggerSayAll:
		name = nvdalocale.T(pd.st.locale, "", "Say all")
	}
	if d.texts[profNewName] == pd.auto {
		d.texts[profNewName] = name
	}
	pd.auto = name
}

// closeNewProfile is the New Profile dialog's OK (onOk) and Cancel.
func closeNewProfile(a *announcer, d *settingsPanel, ok bool) string {
	st := a.nvda
	loc := localeOf(a)
	if !ok {
		backToProfiles(a, d, true)
		return "NVDA closed its New Profile dialog without creating a profile (Cancel), back in its Configuration Profiles dialog."
	}
	trig := newProfileTriggers[d.vals[profNewUse]]
	if _, taken := st.profiles.triggers[trig.spec]; trig.spec != "" && taken {
		text := nvdalocale.T(loc, "", "This trigger is already associated with another profile. "+
			"If you continue, it will be removed from that profile and associated with this one.\n"+
			"Are you sure you want to continue?")
		openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Warning"), text: text, yesNo: true,
			after: func(no bool) string {
				if no {
					saySettingsControl(a, d)
					return "NVDA's \"Warning\" message box: answered No, back in its New Profile dialog."
				}
				return createNewProfile(a, d)
			}})
		return "NVDA's \"Warning\" message box says the trigger is already another profile's and asks whether to continue (Yes gives it to the new profile, No goes back to the New Profile dialog)."
	}
	return createNewProfile(a, d)
}

// createNewProfile is the rest of the New Profile dialog's onOk: the name
// checked, the profile created with its trigger, then activated by hand
// when asked (manual activation, say all) or left to its trigger.
func createNewProfile(a *announcer, d *settingsPanel) string {
	st := a.nvda
	loc := localeOf(a)
	pd := d.profiles
	trig := newProfileTriggers[d.vals[profNewUse]]
	errorBox := func(text string, onOK func()) string {
		openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Error"), text: nvdalocale.T(loc, "", text), onOK: onOK})
		return "NVDA didn't create the profile: its \"Error\" message box says " + strconv.Quote(text) + " (Enter closes it, back in the New Profile dialog)."
	}
	name := d.texts[profNewName]
	if name == "" {
		return errorBox("You must choose a name for this profile.", func() { d.focus, d.setFocus = profNewName, true })
	}
	name = preset.NVDAFilterFileName(name)
	if profileExists(st, name) {
		return errorBox("That profile already exists. Please choose a different name.", nil)
	}
	p := createProfile(st, name)
	if trig.spec != "" {
		setTrigger(st, trig.spec, name)
	}
	if !trig.manualEdit {
		// Ensure triggers are enabled so the user can edit the profile.
		st.profiles.disabled = false
		return "NVDA created the " + name + " profile, used for the current application (Chrome), and " + closeProfilesWindows(a, d)
	}
	text := nvdalocale.T(loc, "", "To edit this profile, you will need to manually activate it. "+
		"Once you have finished editing, you will need to manually deactivate it to resume normal usage.\n"+
		"Do you wish to manually activate it now?")
	openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Manual Activation"), text: text, yesNo: true,
		after: func(no bool) string {
			if !no {
				manualActivate(st, p)
				return "NVDA activated the new " + name + " profile by hand (settings changed now go to it) and " + closeProfilesWindows(a, d)
			}
			// Back to the Profiles dialog, the new profile its last item.
			backToProfiles(a, d, false)
			pd.items = append(pd.items, p)
			pd.labels = append(pd.labels, name)
			d.sel[profList], d.focus = len(pd.items)-1, profList
			saySettingsControl(a, d)
			return "NVDA's \"Manual Activation\" message box: answered No; back in its Configuration Profiles dialog, on the new " + name + " profile."
		}})
	what := "used by hand"
	if trig.spec == preset.NVDATriggerSayAll {
		what = "used for say all"
	}
	return "NVDA created the " + name + " profile, " + what + ", and its \"Manual Activation\" message box asks whether to activate it by hand now (Yes activates it and closes the dialogs, No goes back to the profile list)."
}

// openRenameProfile is Rename (onRename): the Rename Profile dialog on the
// selected profile, its name selected.
func openRenameProfile(a *announcer, d *settingsPanel) string {
	pd := d.profiles
	pd.renaming = d.sel[profList]
	pd.under = &dictPage{ctls: d.ctls, vals: d.vals, texts: d.texts, sel: d.sel, focus: d.focus}
	showRenameProfile(a, d)
	return profilesWindowName(d) + " is open: keys go to it (type the new name in its New name edit, the old one selected; Enter is OK, Escape or Alt+F4 is Cancel)."
}

// showRenameProfile shows a new Rename Profile dialog on the profile
// renamed, its name selected in the edit.
func showRenameProfile(a *announcer, d *settingsPanel) {
	pd := d.profiles
	pd.sub = profilesRename
	setDictPage(d, dictPage{ctls: renameProfileCtls, vals: []int{0}, texts: []string{pd.items[pd.renaming].name}, sel: []int{0}, focus: profRenameTo})
	d.last = nil
	saySettingsControl(a, d)
}

// closeRenameProfile is the Rename Profile dialog's OK and Cancel, and
// what onRename does with the name.
func closeRenameProfile(a *announcer, d *settingsPanel, ok bool) string {
	st := a.nvda
	loc := localeOf(a)
	pd := d.profiles
	newName := d.texts[profRenameTo]
	backToProfiles(a, d, false)
	if !ok {
		saySettingsControl(a, d)
		return "NVDA closed its Rename Profile dialog without renaming (Cancel), back in its Configuration Profiles dialog."
	}
	p := pd.items[pd.renaming]
	if newName == "" {
		openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Error"), text: nvdalocale.T(loc, "", "A profile cannot have an empty name."),
			after: func(bool) string {
				pd.under = &dictPage{ctls: d.ctls, vals: d.vals, texts: d.texts, sel: d.sel, focus: d.focus}
				showRenameProfile(a, d)
				return "NVDA closed its \"Error\" message box and asks for the name again: its Rename Profile dialog is open anew."
			}})
		return "NVDA didn't rename the profile: its \"Error\" message box says \"A profile cannot have an empty name.\" (Enter closes it, and the Rename Profile dialog asks again)."
	}
	newName = preset.NVDAFilterFileName(newName)
	if newName != p.name && !strings.EqualFold(newName, p.name) && profileExists(st, newName) {
		openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Error"),
			text: nvdalocale.T(loc, "", "That profile already exists. Please choose a different name.")})
		return "NVDA didn't rename the profile: its \"Error\" message box says \"That profile already exists. Please choose a different name.\" (Enter closes it, back in the Configuration Profiles dialog)."
	}
	old := p.name
	renameProfile(st, p, newName)
	pd.labels[pd.renaming] = profileDisplay(loc, st, p)
	d.sel[profList], d.focus = pd.renaming, profList
	saySettingsControl(a, d)
	return "NVDA renamed the " + old + " profile to " + newName + " (its triggers follow it), back in its Configuration Profiles dialog, on its item."
}

// profilesDelete is Delete (onDelete): asked first ("Confirm Deletion",
// Cancel the default), OK deletes the selected profile.
func profilesDelete(a *announcer, d *settingsPanel) string {
	st := a.nvda
	loc := localeOf(a)
	pd := d.profiles
	i := d.sel[profList]
	p := pd.items[i]
	text := nvdalocale.TNamed(loc, "", "The profile {name} will be permanently deleted. This action cannot be undone.", map[string]string{"name": p.name})
	openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Confirm Deletion"), text: text, yesNo: true, okCancel: true, no: true,
		after: func(cancel bool) string {
			if cancel {
				saySettingsControl(a, d)
				return "NVDA's \"Confirm Deletion\" message box: Cancel, nothing deleted; back in its Configuration Profiles dialog."
			}
			deleteProfile(st, p)
			pd.items = slices.Delete(pd.items, i, i+1)
			pd.labels = slices.Delete(pd.labels, i, i+1)
			pd.labels[0] = profileDisplay(loc, st, nil)
			d.sel[profList], d.focus = 0, profList
			saySettingsControl(a, d)
			return "NVDA deleted the " + p.name + " profile and its triggers (" + activeProfileNote(st) + "); back in its Configuration Profiles dialog, on the normal configuration."
		}})
	return "NVDA's \"Confirm Deletion\" message box asks to confirm deleting the " + p.name + " profile (focus on Cancel, the default; OK deletes it)."
}

// openProfileTriggers is Triggers... (onTriggers): the Profile Triggers
// dialog, focus on its list's first trigger.
func openProfileTriggers(a *announcer, d *settingsPanel) string {
	st := a.nvda
	pd := d.profiles
	pd.under = &dictPage{ctls: d.ctls, vals: d.vals, texts: d.texts, sel: d.sel, focus: d.focus}
	pd.sub, pd.trig = profilesTriggers, nil
	for _, t := range preset.NVDAProfileTriggers {
		pd.trig = append(pd.trig, profileTrigItem{spec: t, profile: profileNamed(st, st.profiles.triggers[t])})
	}
	setDictPage(d, dictPage{ctls: profileTriggersCtls, vals: []int{0, 0}, texts: []string{"", ""}, sel: []int{0, 0}, focus: profTrigList})
	profileTriggerSelected(d)
	saySettingsControl(a, d)
	return profilesWindowName(d) + " is open: keys go to it (its Triggers list, focused, has Current application (chrome) and Say all: the arrows choose one; Tab to its Profile combo box, whose arrows give the trigger another profile, and Close; Enter, Escape or Alt+F4 closes it, saving the triggers)."
}

// profileTriggerSelected is the Profile Triggers dialog's
// onTriggerListChoice: the Profile choice on the selected trigger's
// profile (the normal configuration, none, for one the list hasn't).
func profileTriggerSelected(d *settingsPanel) {
	pd := d.profiles
	t := &pd.trig[d.sel[profTrigList]]
	i := slices.Index(pd.items, t.profile)
	if i < 0 {
		i, t.profile = 0, nil
	}
	d.vals[profTrigUse] = i
}

// profileTriggerChosen is the Profile choice's onProfileListChoice: the
// selected trigger's profile.
func profileTriggerChosen(d *settingsPanel) {
	pd := d.profiles
	pd.trig[d.sel[profTrigList]].profile = pd.items[d.vals[profTrigUse]]
}

// closeProfileTriggers is the Profile Triggers dialog's Close (onClose):
// the triggers saved, back in the Configuration Profiles dialog.
func closeProfileTriggers(a *announcer, d *settingsPanel) string {
	st := a.nvda
	pd := d.profiles
	for _, t := range pd.trig {
		name := ""
		if t.profile != nil {
			name = t.profile.name
		}
		setTrigger(st, t.spec, name)
	}
	backToProfiles(a, d, true)
	return "NVDA saved its profile triggers and closed its Profile Triggers dialog, back in its Configuration Profiles dialog (a trigger given another profile applies as it next enters: Chrome's as focus comes back to the document)."
}

// closeProfilesDialog is closeSettingsPanel for the dialog's windows: OK
// (ok) or Cancel in the New Profile and Rename Profile dialogs, Close in
// the others.
func closeProfilesDialog(a *announcer, d *settingsPanel, ok bool) string {
	switch d.profiles.sub {
	case profilesNew:
		return closeNewProfile(a, d, ok)
	case profilesRename:
		return closeRenameProfile(a, d, ok)
	case profilesTriggers:
		return closeProfileTriggers(a, d)
	}
	return "NVDA " + closeProfiles(a, d)
}

// profilesApplyNote is when a change in d takes effect, for the agent.
func profilesApplyNote(d *settingsPanel) string {
	switch d.profiles.sub {
	case profilesNew:
		return "taken by the New Profile dialog's OK"
	case profilesRename:
		return "taken by the Rename Profile dialog's OK"
	case profilesTriggers:
		return "saved by Close"
	}
	return "applied as the dialog closes"
}
