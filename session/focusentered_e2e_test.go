package session

import (
	"reflect"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Tabbing into a menu bar's item: NVDA says nothing for the menu bar
// (event_focusEntered cancels its speech instead), so what it was saying in
// the same batch is cut off; VoiceOver still says it.
func TestE2EFocusEnteredMenuBar(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="before">Before</button>'
		+ '<div role="menubar" aria-label="Main"><div role="menuitem" tabindex="0">File</div><div role="menuitem" tabindex="-1">Edit</div></div>'`))
	do(t, b, js(`document.getElementById('before').focus()`))
	TakeAnnouncements(b)
	do(t, b, press("Tab"))
	vo, nvda := heardBoth(t, b, "File", 2*time.Second)
	if slices.Contains(nvda, "menu bar") || len(nvda) == 0 || nvda[0] != "File" {
		t.Errorf("into the menu bar: NVDA %q, want no menu bar, File first", nvda)
	}
	if !slices.Contains(vo, "menu bar") {
		t.Errorf("into the menu bar: VoiceOver %q, want its menu bar", vo)
	}

	// In one batch: what NVDA said for the button before is cut off as focus
	// enters the menu bar.
	do(t, b, js(`document.getElementById('before').blur()`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('before').focus()`), press("Tab"))
	cut := map[string]bool{}
	for _, a := range TakeAnnouncements(b) {
		if a.NVDA {
			cut[a.Text] = a.NVDACutOff
		}
	}
	if c, ok := cut["Before"]; !ok || !c {
		t.Errorf("Before: heard %v, cut off %v; want cut off (%v)", ok, c, cut)
	}
	if c, ok := cut["File"]; !ok || c {
		t.Errorf("File: heard %v, cut off %v; want heard whole (%v)", ok, c, cut)
	}

	// A menu item in a menu that opens a submenu: VoiceOver's role word is
	// "submenu" (preset.voSubmenuWord), its expanded state kept; NVDA's words
	// are its own: in focus mode, no role for a menu item, and its submenu
	// state. A menu bar's item that opens a menu stays a "menu item".
	// VoiceOver with Chrome says the menu or menu bar entered after the
	// item, with its name, and no count of menu items; the item keeps its "N
	// of M" (preset.voMenuAfterItem); NVDA is unchanged.
	do(t, b, js(`document.getElementById('before').insertAdjacentHTML('afterend',
		'<div role="menu" id="more"><div role="menuitem" tabindex="-1">Cut</div>'
		+ '<div role="menuitem" id="facts" aria-haspopup="menu" aria-expanded="false" tabindex="-1">Facts</div></div>')`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('facts').focus()`))
	vo, nvda = heardBoth(t, b, "Facts", 2*time.Second)
	if want := []string{"Facts", "collapsed", "submenu", "2 of 2", "menu", onIn("submenu", "menu"), menuItemHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("submenu item: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"Facts", "sub Menu", "2 of 2"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("submenu item: NVDA %q, want %q", nvda, want)
	}
	do(t, b, js(`document.querySelector('[role=menubar]').insertAdjacentHTML('beforeend',
		'<div role="menuitem" id="view" aria-haspopup="menu" aria-expanded="false" tabindex="-1">View</div>')`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('view').focus()`))
	vo, _ = heardBoth(t, b, "View", 2*time.Second)
	if want := []string{"View", "collapsed", "menu item", "3 of 3", "menu bar", "Main", onIn("menu item", "menu bar"), menuItemHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("menu bar item with a popup: VoiceOver %q, want %q", vo, want)
	}
}

// Focus landing on an element with an aria-activedescendant: Chromium fires
// the focus event on the active descendant, so NVDA's focus is the item and
// the element an ancestor focus enters. A menu says nothing (NVDA cancels
// its speech, cutting off the dialog entered before it); a list box and a
// grid are said as ancestors entered.
func TestE2EFocusEnteredActiveDescendantContainer(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="before">Before</button>'
		+ '<div role="menu" id="drill" aria-label="Choose drill action" tabindex="0" aria-activedescendant="rating">'
		+ '<div role="group" aria-label="Drill down"><div role="menuitem" id="rating" aria-haspopup="dialog">Product rating</div>'
		+ '<div role="menuitem">Price</div></div></div>'
		+ '<div role="dialog" aria-label="Column chart"><div role="menu" id="opts" aria-label="Options" tabindex="0" aria-activedescendant="sum">'
		+ '<div role="menuitem" id="sum" aria-posinset="1" aria-setsize="5">Summarize</div></div></div>'
		+ '<div role="listbox" id="fruit" aria-label="Fruit" tabindex="0" aria-activedescendant="apple">'
		+ '<div role="option" id="apple" aria-selected="true">Apple</div><div role="option" aria-selected="false">Pear</div></div>'
		+ '<div role="grid" id="files" aria-label="Files" tabindex="0" aria-activedescendant="lib">'
		+ '<div role="row"><div role="gridcell" id="lib">lib</div><div role="gridcell">src</div></div></div>'`))
	do(t, b, js(`document.getElementById('before').focus()`))
	TakeAnnouncements(b)

	do(t, b, js(`document.getElementById('drill').focus()`))
	_, nvda := heardBoth(t, b, "1 of 2", 2*time.Second)
	if want := []string{"Drill down", "grouping", "Product rating", "opens dialog", "1 of 2"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("drill menu: NVDA %q, want %q", nvda, want)
	}

	do(t, b, js(`document.getElementById('opts').focus()`))
	cut := map[string]bool{}
	deadline := time.Now().Add(2 * time.Second)
	for _, heard := cut["Summarize"]; !heard && time.Now().Before(deadline); _, heard = cut["Summarize"] {
		for _, a := range TakeAnnouncements(b) {
			if a.NVDA {
				cut[a.Text] = a.NVDACutOff
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, ok := cut["Options"]; ok {
		t.Errorf("widget menu: NVDA said its name (%v)", cut)
	}
	if c, ok := cut["Summarize"]; !ok || c {
		t.Errorf("widget menu: Summarize heard %v, cut off %v; want heard whole (%v)", ok, c, cut)
	}
	if c, ok := cut["Column chart"]; !ok || !c {
		t.Errorf("widget menu: the dialog heard %v, cut off %v; want cut off (%v)", ok, c, cut)
	}

	do(t, b, js(`document.getElementById('fruit').focus()`))
	vo, nvda := heardBoth(t, b, "1 of 2", 2*time.Second)
	if want := []string{"Fruit", "list", "Apple", "1 of 2"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("list box: NVDA %q, want %q", nvda, want)
	}
	// VoiceOver's focus is the option too (Chromium posts its focus change
	// for it on macOS), said as a focused option, the list box unsaid
	// (preset.voDescendantFocus, preset.voUnsaidOnEntry).
	if want := []string{"Apple", "selected", "1 of 2"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("list box: VoiceOver %q, want %q", vo, want)
	}

	do(t, b, js(`document.getElementById('files').focus()`))
	_, nvda = heardBoth(t, b, "", 2*time.Second)
	if len(nvda) < 2 || nvda[0] != "Files" || nvda[1] != "table" || !slices.Contains(nvda, "lib") {
		t.Errorf("grid: NVDA %q, want Files · table, then lib", nvda)
	}
}

// Tabbing to a link in a data table's cell: NVDA says the cell as focus
// enters it, before the link: its name (Chromium names a cell from its
// contents, and NVDA leaves a named cell's role unsaid), its row's and
// column's headers and numbers (the row's only when the row changed); the
// row itself is silent. VoiceOver says none of it, and gives each link its
// hint (hints.go).
func TestE2EFocusEnteredTableCell(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button><table aria-label="People">'
		+ '<tr><th>Name</th><th>Mail</th></tr>'
		+ '<tr><td><a href="#ann">Ann</a></td><td><a href="#ann-mail">Write</a></td></tr>'
		+ '<tr><td><a href="#bob">Bob</a></td><td>none</td></tr>'
		+ '</table>'`))
	do(t, b, js(`document.getElementById('start').focus()`))
	TakeAnnouncements(b)
	for _, s := range []struct {
		vo, nvda []string
	}{
		{[]string{"People", "table", "2 columns, 3 rows", "link", "Ann", onIn("link", "table"), linkHint}, []string{"People", "table", "Ann", "row 2", "Name", "column 1", "Ann", "link"}},
		{[]string{"link", "Write", onIn("link", "table"), linkHint}, []string{"Write", "Mail", "column 2", "Write", "link"}},
		{[]string{"link", "Bob", onIn("link", "table"), linkHint}, []string{"Bob", "row 3", "Name", "column 1", "Bob", "link"}},
	} {
		do(t, b, press("Tab"))
		last := s.nvda[len(s.nvda)-1]
		vo, nvda := heardBoth(t, b, last, 2*time.Second)
		if !reflect.DeepEqual(nvda, s.nvda) {
			t.Errorf("NVDA %q, want %q", nvda, s.nvda)
		}
		if !reflect.DeepEqual(vo, s.vo) {
			t.Errorf("VoiceOver %q, want %q", vo, s.vo)
		}
	}
	// A grid cell focus enters with aria-selected="false", though it can
	// take focus: no "not selected", as event_focusEntered speaks it with
	// OutputReason.FOCUSENTERED, which _processNegativeStates gives none.
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<div role="grid" aria-label="Mail"><div role="row"><div role="gridcell" tabindex="-1" aria-selected="false"><a href="#x">Open</a></div></div></div>';
		document.getElementById('start').focus()`))
	time.Sleep(300 * time.Millisecond)
	TakeAnnouncements(b)
	do(t, b, press("Tab"))
	vo, nvda := heardBoth(t, b, "link", 2*time.Second)
	if want := []string{"Mail", "table", "Open", "row 1", "column 1", "Open", "link"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("unselected cell entered: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Mail", "table", "1 column, 1 row", "link", "Open", onIn("link", "table"), linkHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("unselected cell entered: VoiceOver %q, want %q", vo, want)
	}
	// NVDA+Tab on a focused grid says its size, which only a query does
	// (getPropertiesSpeech's rowCount and columnCount).
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div role="grid" id="g" tabindex="0" aria-label="Scores">'
		+ '<div role="row"><div role="columnheader">A</div><div role="columnheader">B</div></div>'
		+ '<div role="row"><div role="gridcell" id="c1" tabindex="-1">1</div><div role="gridcell">2</div></div>'
		+ '<div role="row"><div role="gridcell">3</div><div role="gridcell">4</div></div></div>');
		document.getElementById('g').focus()`))
	time.Sleep(300 * time.Millisecond)
	TakeAnnouncements(b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Scores", "table", "focused", "with 3 rows and 2 columns"}) {
		t.Errorf("NVDA+Tab on the grid: NVDA %q", nvda)
	}
}

// A combo box whose aria-controls list box has its options selected by
// aria-selected, with no aria-activedescendant: NVDA reports each option
// newly selected as focus (event_selection on an item inside what the focus
// controls), alone; VoiceOver says nothing. Unselecting says nothing, nor
// does selecting in a list box the focus doesn't control; once it controls
// it too, as a second aria-controls target, it does.
func TestE2EControlsSelection(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<input id="city" role="combobox" aria-label="City" aria-expanded="true" aria-controls="cities">'
		+ '<div role="listbox" id="cities" aria-label="Cities">'
		+ '<div role="option" id="o1" aria-selected="false">Paris</div>'
		+ '<div role="option" id="o2" aria-selected="false">Rome</div></div>'
		+ '<div role="listbox" id="other" aria-label="Other"><div role="option" id="x1" aria-selected="false">Oslo</div></div>'`))
	do(t, b, js(`document.getElementById('city').focus()`))
	TakeAnnouncements(b)
	sel := func(id, v string) string {
		return `document.getElementById('` + id + `').setAttribute('aria-selected', '` + v + `')`
	}
	do(t, b, js(sel("o1", "true")))
	if vo, nvda := heardBoth(t, b, "1 of 2", 2*time.Second); !reflect.DeepEqual(nvda, []string{"Paris", "1 of 2"}) || len(vo) != 0 {
		t.Errorf("Paris selected: NVDA %q, VoiceOver %q", nvda, vo)
	}
	do(t, b, js(sel("o1", "false")+`; `+sel("o2", "true")))
	if vo, nvda := heardBoth(t, b, "2 of 2", 2*time.Second); !reflect.DeepEqual(nvda, []string{"Rome", "2 of 2"}) || len(vo) != 0 {
		t.Errorf("Rome selected: NVDA %q, VoiceOver %q", nvda, vo)
	}
	do(t, b, js(sel("o2", "false")))
	do(t, b, js(sel("x1", "true")))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(nvda) != 0 || len(vo) != 0 {
		t.Errorf("unselected, or outside: NVDA %q, VoiceOver %q, want nothing", nvda, vo)
	}
	// Every aria-controls target counts, as NVDA loops over controllerFor:
	// the selection in the second one is reported.
	do(t, b, js(sel("x1", "false")+`; document.getElementById('city').setAttribute('aria-controls', 'missing cities other')`))
	TakeAnnouncements(b)
	do(t, b, js(sel("x1", "true")))
	if vo, nvda := heardBoth(t, b, "1 of 1", 2*time.Second); !reflect.DeepEqual(nvda, []string{"Oslo", "1 of 1"}) || len(vo) != 0 {
		t.Errorf("Oslo selected in the second target: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// Focus stayed on the combo box: NVDA+Tab says it.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); len(nvda) == 0 || nvda[0] != "City" {
		t.Errorf("NVDA+Tab: NVDA %q, want the combo box", nvda)
	}
}

// An ancestor focus enters says its states, aria-current and details, as
// NVDA's focusEntered speaks it, but not its keyboard shortcut; VoiceOver
// says its name and role alone, but a focused element's keyboard shortcut,
// last, before the hint, its "+" said by the punctuation level.
func TestE2EFocusEnteredStates(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<div role="radiogroup" aria-label="Size" aria-required="true" aria-current="step" aria-details="help" aria-keyshortcuts="Alt+S">'
		+ '<input type="radio" name="s" aria-label="Small"></div><div id="help">Pick one</div>'
		+ '<button aria-keyshortcuts="Control+S">Save</button>'`))
	do(t, b, js(`document.getElementById('start').focus()`))
	TakeAnnouncements(b)
	do(t, b, press("Tab"))
	vo, nvda := heardBoth(t, b, "1 of 1", 2*time.Second)
	if want := []string{"Size", "grouping", "required", "current step", "has details", "Small", "radio button", "not checked", "1 of 1"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA %q, want %q", nvda, want)
	}
	if len(vo) < 2 || vo[0] != "Size" || slices.Contains(vo, "current step") ||
		slices.Contains(vo, "Alt plus S") || slices.Contains(vo, "Alt+S") {
		t.Errorf("VoiceOver %q, want the group's name and role alone first, no shortcut", vo)
	}
	do(t, b, press("Tab"))
	vo, nvda = heardBoth(t, b, buttonHint, 2*time.Second)
	if want := []string{"Save", "button", "Control plus S"}; !reflect.DeepEqual(nvda, want) { // NVDA's symbol level, "some"
		t.Errorf("Save: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Save", "button", "Control plus S", onPage("button"), buttonHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Save: VoiceOver %q, want %q", vo, want)
	}

	// A check box focus enters, not checked: FOCUSENTERED still says "not
	// checked" (_processNegativeStates restricts it only on a change).
	// VoiceOver says its name and role.
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<div role="checkbox" tabindex="-1" aria-checked="false" aria-label="Agree"><button>Terms</button></div>';
		document.getElementById('start').focus()`))
	time.Sleep(300 * time.Millisecond)
	TakeAnnouncements(b)
	do(t, b, press("Tab"))
	vo, nvda = heardBoth(t, b, buttonHint, 2*time.Second)
	if want := []string{"Agree", "check box", "not checked", "Terms", "button"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("check box entered: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Agree", "checkbox", "Terms", "button", onPage("button"), buttonHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("check box entered: VoiceOver %q, want %q", vo, want)
	}

	// The position of an article of a feed (aria-posinset / aria-setsize)
	// and of a comment in a group (Chromium's own set), Chromium's
	// groupPosition, which NVDA says as focus enters them, with
	// reportObjectPositionInformation; a list item's isn't (not presented).
	// VoiceOver says neither.
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<div role="feed" aria-label="News"><article aria-label="Post" aria-posinset="3" aria-setsize="10"><a href="#p">Read</a></article></div>'
		+ '<div role="group" aria-label="Thread"><div role="comment" aria-label="Ann">Hi</div><div role="comment" aria-label="Bo"><button>Reply</button></div></div>'
		+ '<ul><li><a href="#l">Item</a></li><li>Two</li></ul>'`))
	do(t, b, js(`document.getElementById('start').focus()`))
	TakeAnnouncements(b)
	steps := []struct {
		last string
		nvda []string
	}{
		{"link", []string{"News", "grouping", "Post", "article", "3 of 10", "Read", "link"}},
		{"button", []string{"Thread", "grouping", "Bo", "comment", "2 of 2", "Reply", "button"}},
		{"link", []string{"list", "Item", "link"}},
	}
	for _, c := range steps {
		do(t, b, press("Tab"))
		vo, nvda := heardBoth(t, b, c.last, 2*time.Second)
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("NVDA %q, want %q", nvda, c.nvda)
		}
		if slices.ContainsFunc(vo, func(s string) bool { return positionWords.MatchString(s) }) {
			t.Errorf("VoiceOver %q, want no position", vo)
		}
	}
	noPosition := preset.NVDADefaults()
	noPosition.ReportPositionInfo = false
	SetNVDASettings(b, &noPosition)
	do(t, b, js(`document.getElementById('start').focus()`))
	TakeAnnouncements(b)
	do(t, b, press("Tab"))
	if _, nvda := heardBoth(t, b, "link", 2*time.Second); !reflect.DeepEqual(nvda, []string{"News", "grouping", "Post", "article", "Read", "link"}) {
		t.Errorf("reportObjectPositionInformation off: NVDA %q, want no position", nvda)
	}
}

// NVDA's roles where Chromium's Windows mapping differs from the ARIA role:
// a progress bar with no value is a busy indicator (STATE_SYSTEM_MIXED,
// transformRoleStates), with one a progress bar; a <dd> an unnamed
// grouping, unspoken as focus enters it; an <img> with a <map> an image map
// (IA2_ROLE_IMAGE_MAP). VoiceOver keeps its words.
func TestE2ENVDAChromiumRoles(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<div role="progressbar" aria-label="Loading" tabindex="0"></div>'
		+ '<div role="progressbar" aria-label="Upload" aria-valuenow="40" tabindex="0"></div>'
		+ '<dl><dt>Cat</dt><dd>A pet <a href="#x">More</a></dd></dl>'
		+ '<img alt="Floor plan" usemap="#m" width="100" height="100" src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7">'
		+ '<map name="m"><area shape="rect" coords="0,0,50,50" href="#k" alt="Kitchen"></map>'
		+ '<svg id="star" role="graphics-symbol" aria-label="Star" tabindex="0" width="10" height="10"><path d="M0 0h10v10z"/></svg>'
		+ '<article><p>Card</p><footer aria-label="Card actions"><a id="share" href="#s">Share</a></footer></article>'`))
	do(t, b, js(`document.getElementById('start').focus()`))
	TakeAnnouncements(b)
	for _, c := range []struct {
		step       func()
		last       string
		nvda       []string
		voIncludes string
	}{
		{func() { do(t, b, press("Tab")) }, "busy indicator", []string{"Loading", "busy indicator"}, "progress indicator"},
		{func() { do(t, b, press("Tab")) }, "40", []string{"Upload", "progress bar", "40"}, "40 percent"},
		{func() { do(t, b, press("Tab")) }, "link", []string{"More", "link"}, "definition"},
		{func() { do(t, b, js(`document.querySelector('area').focus()`)) }, "link", []string{"Floor plan", "image map", "Kitchen", "link"}, "image"},
		// A graphics-symbol is ROLE_SYSTEM_GRAPHIC, a graphic; a named
		// <footer> scoped to an <article> (kSectionFooter) is
		// ROLE_SYSTEM_GROUPING with no IA2 role, a grouping NVDA presents
		// as a focus ancestor.
		{func() { do(t, b, js(`document.getElementById('star').focus()`)) }, "graphic", []string{"Star", "graphic"}, "graphics symbol"},
		{func() { do(t, b, js(`document.getElementById('share').focus()`)) }, "link", []string{"article", "Card actions", "grouping", "Share", "link"}, "section footer"},
	} {
		c.step()
		vo, nvda := heardBoth(t, b, c.last, 2*time.Second)
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("NVDA %q, want %q", nvda, c.nvda)
		}
		if !slices.Contains(vo, c.voIncludes) {
			t.Errorf("VoiceOver %q, want %q in it", vo, c.voIncludes)
		}
	}

	// A focused <code> is Chromium's IA2_ROLE_TEXT_FRAME (ComputeIA2Role's
	// kCode), "text frame" to NVDA; VoiceOver's words are its own.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<p><code id="code" tabindex="0">Hello</code></p>')`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('code').focus()`))
	vo, nvda := heardBoth(t, b, "text frame", 2*time.Second)
	if !reflect.DeepEqual(nvda, []string{"Hello", "text frame"}) {
		t.Errorf("code: NVDA %q, want %q", nvda, []string{"Hello", "text frame"})
	}
	if !reflect.DeepEqual(vo, []string{"Hello"}) {
		t.Errorf("code: VoiceOver %q, want %q", vo, []string{"Hello"})
	}

	// ARIA DPUB roles and captions, by Chromium's Windows roles: a
	// doc-noteref is a link (ROLE_SYSTEM_LINK), a doc-chapter a landmark
	// with no landmark attribute (IA2_ROLE_LANDMARK: "landmark", found by
	// D), a <figcaption> a caption (IA2_ROLE_CAPTION, a container with
	// reportFigures), a doc-footnote a foot note marker, a doc-pagebreak a
	// separator (S), a doc-biblioentry a list item (I), a doc-subtitle a
	// heading (H).
	gif := "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"
	do(t, b, js(`document.body.innerHTML = '<p>Read<a role="doc-noteref" href="#fn1" id="ref">1</a></p>'
		+ '<section role="doc-chapter" aria-label="One"><p>Chapter text</p></section>'
		+ '<figure><img alt="Cat" src="`+gif+`"><figcaption>A cat</figcaption></figure>'
		+ '<p role="doc-subtitle">A tale</p>'
		+ '<div role="doc-pagebreak" aria-label="Page 2"></div>'
		+ '<div role="list"><div role="doc-biblioentry">Smith 2020</div></div>'
		+ '<aside role="doc-footnote" id="fn1"><p>The note.</p></aside>'
		+ '<section role="doc-abstract" aria-label="Summary"><p>Abstract text</p></section>'
		+ '<p>Plain <span role="doc-noteref" tabindex="0">2</span> end</p>'`))
	do(t, b, js(`document.getElementById('ref').focus()`))
	// (The document is entered first: focus was on its body.)
	if vo, nvda := heardBoth(t, b, "link", 2*time.Second); len(nvda) < 2 || !reflect.DeepEqual(nvda[len(nvda)-2:], []string{"1", "link"}) {
		t.Errorf("doc-noteref focused: NVDA %q (VoiceOver %q), want %q", nvda, vo, []string{"1", "link"})
	}
	do(t, b, js(`document.activeElement.blur()`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"Read", "same page", "link", "1"}},
		{"ArrowDown", []string{"One", "landmark", "Chapter text"}},
		{"ArrowDown", []string{"figure", "graphic", "Cat"}},
		{"ArrowDown", []string{"caption", "A cat"}},
		{"ArrowDown", []string{"out of caption", "out of figure", "heading", "A tale"}},
		{"ArrowDown", []string{"Page 2", "separator"}},
		{"ArrowDown", []string{"list", "Smith 2020"}},
		{"ArrowDown", []string{"out of list", "foot note", "The note."}},
		{"ArrowDown", []string{"Abstract text"}},
		{"Control+Home", []string{"Read", "same page", "link", "1"}},
		{"d", []string{"One", "landmark", "Chapter text"}},
		{"d", []string{"no next landmark"}},
		{"Shift+K", []string{"1", "same page", "link"}},
		{"g", []string{"figure", "Cat", "graphic"}},
		// Chromium gives a doc-subtitle no level: "heading" alone.
		{"h", []string{"A tale", "heading"}},
		{"s", []string{"Page 2", "separator"}},
		{"i", []string{"list", "Smith 2020"}},
		{"i", []string{"no next list item"}},
		// A doc-noteref with no href isn't linked (State::kLinked): K skips it.
		{"k", []string{"no next link"}},
		{"u", []string{"no next unvisited link"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", c.key, nvda, vo, c.want)
		}
	}
}

// positionWords matches a position ("3 of 10").
var positionWords = regexp.MustCompile(`\d+ of \d+`)

// VoiceOver with Chrome says the landmark focus moves into after the
// element, only the innermost one, and only when it isn't the landmark the
// VoiceOver cursor was in (which stays put when focus is lost); a toolbar
// isn't said; a dialog is said before the element with its count of items.
// The moves are those recorded with real VoiceOver on macOS 27.2.1 and
// Chrome 158 (preset.voLandmarkWords).
func TestE2EVoiceOverLandmarkOnFocus(t *testing.T) {
	e2e(t)
	landmarkWord := map[string]bool{"main": true, "banner": true, "navigation": true, "region": true, "toolbar": true,
		"Sections": true, "Filters": true, "Filters toolbar": true, "dialog": true}
	// step focuses with code and checks VoiceOver's speech starts with
	// want, no landmark word after it (its hint may follow).
	step := func(b *Browser, name, code string, want ...string) {
		t.Helper()
		_, vo, _ := browseStep(t, b, js(code))
		if len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) || len(vo) > len(want) && landmarkWord[vo[len(want)]] {
			t.Errorf("%s: VoiceOver %q, want %q first, no landmark after", name, vo, want)
		}
	}
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<header><button id="menu">Menu</button></header>'
		+ '<main><input id="note" aria-label="Note">'
		+ '<nav aria-label="Sections"><a id="home" href="#home">Home</a></nav>'
		+ '<section aria-label="Filters"><button id="date">Date</button></section>'
		+ '<div role="toolbar" aria-label="Filters toolbar"><button id="region">Region</button></div>'
		+ '<button id="back">Back</button><button id="opener">Delete dashboard</button></main>'
		+ '<div role="dialog" aria-modal="true" aria-label="Delete dashboard" id="dlg" hidden><p>This cannot be undone.</p><button id="cancel">Cancel</button></div>'`))
	TakeAnnouncements(b)
	step(b, "nothing focused, into main", `document.getElementById('note').focus()`, "Note", "edit text", "main")
	step(b, "main to banner", `document.getElementById('menu').focus()`, "Menu", "button", "banner")
	step(b, "banner to main", `document.getElementById('note').focus()`, "Note", "edit text", "main")
	step(b, "main to nav", `document.getElementById('home').focus()`, "link", "Home", "Sections", "navigation")
	step(b, "nav to region", `document.getElementById('date').focus()`, "Date", "button", "Filters", "region")
	step(b, "region to toolbar", `document.getElementById('region').focus()`, "Region", "button", "main")
	step(b, "toolbar to main", `document.getElementById('back').focus()`, "Back", "button")
	step(b, "dialog opens", `document.getElementById('dlg').hidden = false; document.getElementById('cancel').focus()`,
		"Delete dashboard", "dialog", "with 2 items", "Cancel", "button")
	step(b, "dialog closes", `document.getElementById('dlg').hidden = true; document.getElementById('opener').focus()`,
		"Delete dashboard", "button", "main")
	browseStep(t, b, js(`document.activeElement.blur()`))
	step(b, "blur, then into main", `document.getElementById('note').focus()`, "Note", "edit text")

	// Case 03: the VoiceOver cursor read into main before Tab.
	b = openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<main><p>Welcome to notes.</p><input id="note" aria-label="Note"></main>'`))
	TakeAnnouncements(b)
	browseStep(t, b, press("VO+ArrowRight"))
	if _, vo, _ := browseStep(t, b, press("Tab")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Note", "edit text"}) || slices.Contains(vo, "main") {
		t.Errorf("cursor in main, Tab: VoiceOver %q, want \"Note\", \"edit text\" first, no main", vo)
	}
}

// A menu with separators and items that open dialogs, as real VoiceOver with
// Chrome reads it (measured on macOS 26.7.3 and 27.2.1): the positions count
// the separators among the menu's items (1 of 7, 3 of 7, …), and an item
// with aria-haspopup="dialog" is a "button", one with "menu" a "submenu".
// NVDA keeps Chromium's numbers, which leave separators out.
func TestE2EVoiceOverMenuSeparatorsDialogItems(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="c38-btn" aria-haspopup="menu">More actions</button>'
		+ '<div role="menu" aria-labelledby="c38-btn">'
		+ '<button role="menuitem" id="sum" tabindex="-1">Summarize this tab</button>'
		+ '<div role="separator"></div>'
		+ '<button role="menuitem" id="export" aria-haspopup="menu" aria-expanded="false" tabindex="-1">Export</button>'
		+ '<button role="menuitem" id="schedule" aria-haspopup="dialog" tabindex="-1">Schedule export</button>'
		+ '<button role="menuitem" id="alert" aria-haspopup="dialog" tabindex="-1">Alert</button>'
		+ '<div role="separator"></div>'
		+ '<button role="menuitem" id="tz" aria-haspopup="dialog" tabindex="-1">Change time zone</button>'
		+ '</div><div role="menu" aria-label="Pins"><div role="separator"></div>'
		+ '<button role="menuitem" id="pinned" aria-posinset="2" aria-setsize="2" tabindex="-1">Pinned</button></div>'`))
	do(t, b, js(`document.getElementById('c38-btn').focus()`))
	TakeAnnouncements(b)
	for _, c := range []struct {
		id, name string
		vo       []string
		nvda     string
	}{
		{"sum", "Summarize this tab", []string{"Summarize this tab", "menu item", "1 of 7", "menu", "More actions"}, "1 of 5"},
		{"export", "Export", []string{"Export", "collapsed", "submenu", "3 of 7"}, "2 of 5"},
		{"schedule", "Schedule export", []string{"Schedule export", "button", "4 of 7"}, "3 of 5"},
		{"alert", "Alert", []string{"Alert", "button", "5 of 7"}, "4 of 5"},
		{"tz", "Change time zone", []string{"Change time zone", "button", "7 of 7"}, "5 of 5"},
		// Explicit aria-posinset / aria-setsize keep Chromium's numbers, not
		// the count with the separator (1 of 2).
		{"pinned", "Pinned", []string{"Pinned", "menu item", "2 of 2"}, "2 of 2"},
	} {
		do(t, b, js(`document.getElementById('`+c.id+`').focus()`))
		vo, nvda := heardBoth(t, b, c.name, 2*time.Second)
		if len(vo) < len(c.vo) || !reflect.DeepEqual(vo[:len(c.vo)], c.vo) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", c.name, vo, c.vo)
		}
		if !slices.Contains(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.name, nvda, c.nvda)
		}
	}
}

// Focus landing on a menu with an aria-activedescendant (case 50):
// VoiceOver's focus is the item (Chromium's focus on macOS), the menu a
// container entered, said after the item with its items' explicit set
// size; with no aria-setsize, no count. ArrowDown says the next item alone.
func TestE2EVoiceOverFocusedMenuActiveDescendant(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="before">More actions</button>'
		+ '<div role="dialog" aria-label="Column chart"><div role="menu" id="opts" aria-label="Options" tabindex="0" aria-activedescendant="sum">'
		+ '<div role="menuitem" id="sum" aria-posinset="1" aria-setsize="5">Summarize</div>'
		+ '<div role="menuitem" id="ask" aria-posinset="2" aria-setsize="5">Ask about this</div></div></div>'
		+ '<div role="menu" id="acts" aria-label="Actions" tabindex="0" aria-activedescendant="ren">'
		+ '<div role="menuitem" id="ren">Rename</div><div role="menuitem">Copy</div><div role="menuitem">Delete</div></div>';
		document.getElementById('opts').addEventListener('keydown', e => {
			if (e.key === 'ArrowDown') { e.preventDefault(); e.currentTarget.setAttribute('aria-activedescendant', 'ask'); }
		})`))
	do(t, b, js(`document.getElementById('before').focus()`))
	TakeAnnouncements(b)

	from := func(said []string, first string) []string {
		if i := slices.Index(said, first); i >= 0 {
			return said[i:]
		}
		return nil
	}
	do(t, b, js(`document.getElementById('opts').focus()`))
	vo, _ := heardBoth(t, b, "", 2*time.Second)
	if len(vo) < 2 || vo[0] != "Column chart" || vo[1] != "dialog" {
		t.Errorf("widget menu: VoiceOver %q, want Column chart · dialog first", vo)
	}
	if got, want := from(vo, "Summarize"), []string{"Summarize", "menu item", "1 of 5", "menu", "Options", "5 items"}; len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) {
		t.Errorf("widget menu: VoiceOver %q, want %q after the dialog", vo, want)
	}

	do(t, b, press("ArrowDown"))
	vo, _ = heardBoth(t, b, "", 2*time.Second)
	if want := []string{"Ask about this", "menu item", "2 of 5"}; len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
		t.Errorf("ArrowDown: VoiceOver %q, want %q", vo, want)
	}

	do(t, b, js(`document.getElementById('acts').focus()`))
	vo, _ = heardBoth(t, b, "", 2*time.Second)
	if got, want := from(vo, "Rename"), []string{"Rename", "menu item", "1 of 3", "menu", "Actions"}; len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) || slices.Contains(got, "3 items") {
		t.Errorf("menu with no aria-setsize: VoiceOver %q, want %q, no count", vo, want)
	}
}
