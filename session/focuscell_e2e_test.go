package session

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
)

// In focus mode, NVDA says a focused grid cell's row and column headers and
// numbers, the row's only when the row changed and the column's only when
// the column did; a column header's sort changing as the button in it is
// pressed (a focus ancestor's state) and a description's text changing are
// spoken; a button's text changing isn't. VoiceOver reads its focused cells
// as focused cells, its row by name (TestE2EVoiceOverGridCells), and none of
// the rest.
func TestE2EFocusGridCells(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div role="grid" aria-label="People">'
		+ '<div role="row"><span role="columnheader">Name</span>'
		+ '<span role="columnheader" id="h"><button id="sort" onclick="document.getElementById(\'h\').setAttribute(\'aria-sort\', \'ascending\')">Age</button></span></div>'
		+ '<div role="row"><span role="rowheader" tabindex="-1" id="ann">Ann</span><span role="gridcell" tabindex="-1" id="a30">30</span></div>'
		+ '<div role="row"><span role="rowheader" tabindex="-1" id="bob">Bob</span><span role="gridcell" tabindex="-1" id="b41">41</span></div>'
		+ '</div><button id="save" aria-describedby="hint">Save</button><span id="hint">Unsaved changes</span>'
		+ '<button id="play" onclick="this.textContent = \'Pause\'">Play</button>'
		+ '<div role="grid" tabindex="0" id="scores" aria-label="Scores" aria-activedescendant="s1"><div role="row">'
		+ '<div role="gridcell" id="s1">1</div><div role="gridcell" id="s2">2</div></div></div>'`))
	TakeAnnouncements(b)
	focus := func(id string) {
		t.Helper()
		do(t, b, js(`document.getElementById('`+id+`').focus()`))
	}
	for _, c := range []struct {
		id       string
		vo, nvda []string
	}{
		{"a30", []string{"30", "column 2, row Ann30", "People", "table", "2 columns, 3 rows"}, []string{"People", "table", "30", "Ann", "row 2", "Age", "column 2"}},
		{"b41", []string{"41", "column 2, row Bob41"}, []string{"41", "Bob", "row 3"}},
		{"bob", []string{"Bob", "row header", onIn("row header", "table")}, []string{"Bob", "row header", "Name", "column 1"}},
		{"ann", []string{"Ann", "row header", onIn("row header", "table")}, []string{"Ann", "row header", "row 2"}},
	} {
		focus(c.id)
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.id, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.id, nvda, c.nvda)
		}
	}

	// The sort button: pressing it sorts its column header.
	focus("sort")
	TakeAnnouncements(b)
	do(t, b, press("Enter"))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"sorted ascending"}) {
		t.Errorf("sorted: VoiceOver %q, NVDA %q, want only NVDA's \"sorted ascending\"", vo, nvda)
	}
	// Its sort removed: NVDA says "not sorted" (#10890), VoiceOver nothing.
	do(t, b, js(`document.getElementById('h').removeAttribute('aria-sort')`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"not sorted"}) {
		t.Errorf("unsorted: VoiceOver %q, NVDA %q, want only NVDA's \"not sorted\"", vo, nvda)
	}

	// The description's text changes.
	focus("save")
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('hint').textContent = 'All saved'`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"All saved"}) {
		t.Errorf("description: VoiceOver %q, NVDA %q, want only NVDA's \"All saved\"", vo, nvda)
	}

	// An icon button whose aria-describedby tooltip repeats its label:
	// Chromium gives it that description (AXNodeObject::Description doesn't
	// compare aria-describedby with the name), NVDA's focus drops it
	// (getObjectPropertiesSpeech, "prevent duplicate speech due to
	// description matching name"), VoiceOver says it as before.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<button id="close" aria-label="Close" aria-describedby="tip">×</button><span id="tip">Close</span>')`))
	TakeAnnouncements(b)
	focus("close")
	wantVO := []string{"Close", "button", "Close", "You are currently on a button.", "To click this button, press Control-Option-Space."}
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, wantVO) || !reflect.DeepEqual(nvda, []string{"Close", "button"}) {
		t.Errorf("description equal to the name: VoiceOver %q, NVDA %q, want %q and \"Close\", \"button\"", vo, nvda, wantVO)
	}
	// Its tooltip changed to other text and back: a change NVDA speaks
	// either way (OutputReason.CHANGE keeps one equal to the name).
	do(t, b, js(`document.getElementById('tip').textContent = 'Close the panel'`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"Close the panel"}) {
		t.Errorf("description changed: VoiceOver %q, NVDA %q, want only NVDA's \"Close the panel\"", vo, nvda)
	}
	do(t, b, js(`document.getElementById('tip').textContent = 'Close'`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"Close"}) {
		t.Errorf("description changed to the name: VoiceOver %q, NVDA %q, want only NVDA's \"Close\"", vo, nvda)
	}

	// A grid's active descendant cell, as it moves along the row: to
	// VoiceOver a focused cell (gridFocusVoiceOver), its row named by its
	// content.
	focus("scores")
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"1", "column 1, row 1 2", "Scores", "table", "2 columns, 1 row"}) ||
		!reflect.DeepEqual(nvda, []string{"Scores", "table", "1", "row 1", "column 1"}) {
		t.Errorf("active descendant: VoiceOver %q, NVDA %q", vo, nvda)
	}
	do(t, b, js(`document.getElementById('scores').setAttribute('aria-activedescendant', 's2')`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"2", "column 2, row 1 2"}) || !reflect.DeepEqual(nvda, []string{"2", "column 2"}) {
		t.Errorf("active descendant moved: VoiceOver %q, NVDA %q", vo, nvda)
	}

	// A button named by its text: "Play" becoming "Pause" isn't a name
	// change NVDA hears; with nothing else queued, VoiceOver hears nothing
	// either.
	focus("play")
	TakeAnnouncements(b)
	do(t, b, press("Enter"))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || len(nvda) != 0 {
		t.Errorf("Play to Pause: VoiceOver %q, NVDA %q, want nothing", vo, nvda)
	}

	// A treegrid with focusable rows (APG's pattern): NVDA enters it as a
	// table (ia2Web's Treegrid), its size only on NVDA+Tab; a row is a tree
	// view item, its role unspoken, its level first when it changed; a
	// cell says its place, its row (no focus ancestor NVDA presents) not
	// at all. VoiceOver's "tree grid" and its rows are unchanged; a focused
	// cell is read as a grid's (gridFocusVoiceOver), the table said again
	// after a row.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<table role="treegrid" aria-label="Files">'
		+ '<thead><tr><th>Name</th><th>Size</th></tr></thead><tbody>'
		+ '<tr role="row" tabindex="0" id="src" aria-level="1" aria-posinset="1" aria-setsize="2" aria-expanded="true"><td role="gridcell">src</td><td role="gridcell" tabindex="-1" id="srcsize">4 KB</td></tr>'
		+ '<tr role="row" tabindex="-1" id="docs" aria-level="1" aria-posinset="2" aria-setsize="2" aria-expanded="false"><td role="gridcell">docs</td><td role="gridcell">1 KB</td></tr>'
		+ '</tbody></table>')`))
	focus("save")
	TakeAnnouncements(b)
	for _, c := range []struct {
		id       string
		vo, nvda []string
	}{
		{"src", []string{"Files", "tree grid", "2 columns, 3 rows", "src 4 KB", "expanded"}, []string{"Files", "table", "level 1", "src 4 KB", "expanded", "1 of 2"}},
		{"docs", []string{"docs 1 KB", "collapsed"}, []string{"docs 1 KB", "collapsed", "2 of 2", "level 1"}},
		{"srcsize", []string{"4 KB", "column 2, row src 4 KB", "Files", "tree grid", "2 columns, 3 rows"}, []string{"4 KB", "row 2", "Size", "column 2"}},
	} {
		focus(c.id)
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("treegrid %s: VoiceOver %q, want %q", c.id, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("treegrid %s: NVDA %q, want %q", c.id, nvda, c.nvda)
		}
	}
	focus("src")
	TakeAnnouncements(b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"src 4 KB", "tree view item", "focused", "expanded", "1 of 2", "level 1"}) {
		t.Errorf("treegrid row, NVDA+Tab: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Numpad8")); !reflect.DeepEqual(nvda, []string{"Files", "table"}) {
		t.Errorf("treegrid, NVDA+Numpad8: NVDA %q", nvda)
	}

	// A selected cell: NVDA's focus drops "selected" while it is the only
	// selected cell of its grid (getObjectPropertiesSpeech, the grid's
	// getSelectedItemsCount being Chromium's nSelectedCells), says it once
	// a second cell is selected too. VoiceOver says it neither time, as for
	// any focused grid cell.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div role="grid" aria-label="Picks"><div role="row">'
		+ '<span role="gridcell" tabindex="-1" id="p1" aria-selected="true">Ann</span>'
		+ '<span role="gridcell" tabindex="-1" id="p2" aria-selected="false">Bob</span></div></div>')`))
	focus("save")
	TakeAnnouncements(b)
	focus("p1")
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"Ann", "column 1, row AnnBob", "Picks", "table", "2 columns, 1 row"}) ||
		!reflect.DeepEqual(nvda, []string{"Picks", "table", "Ann", "row 1", "column 1"}) {
		t.Errorf("only selected cell: VoiceOver %q, NVDA %q", vo, nvda)
	}
	do(t, b, js(`document.getElementById('p2').setAttribute('aria-selected', 'true')`))
	time.Sleep(300 * time.Millisecond)
	TakeAnnouncements(b)
	focus("p2")
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"Bob", "column 2, row AnnBob"}) ||
		!reflect.DeepEqual(nvda, []string{"Bob", "selected", "column 2"}) {
		t.Errorf("two selected cells: VoiceOver %q, NVDA %q", vo, nvda)
	}

	// Blink takes any aria-selected but "", "false" and "undefined" as true,
	// ignoring case: "TRUE" on the only selected cell drops "selected"; a
	// second cell with "True" makes two.
	do(t, b, js(`document.getElementById('p2').setAttribute('aria-selected', 'false');
		document.getElementById('p1').setAttribute('aria-selected', 'TRUE')`))
	time.Sleep(300 * time.Millisecond)
	focus("save")
	TakeAnnouncements(b)
	focus("p1")
	if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, []string{"Picks", "table", "Ann", "column 1"}) {
		t.Errorf("only selected cell, aria-selected=TRUE: NVDA %q", nvda)
	}
	do(t, b, js(`document.getElementById('p2').setAttribute('aria-selected', 'True')`))
	time.Sleep(300 * time.Millisecond)
	TakeAnnouncements(b)
	focus("p2")
	if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, []string{"Bob", "selected", "column 2"}) {
		t.Errorf("two selected cells, aria-selected=True: NVDA %q", nvda)
	}
}

// An unnamed row is layout to NVDA: its first state change, focus staying
// on a cell in it, says all its states; after that NVDA compares with the
// states it had. The row being unselected says nothing: event_stateChange
// speaks a focus ancestor with OutputReason.CHANGE, and the row isn't
// FOCUSED, which _processNegativeStates needs for "not selected"; selected
// again, it says "selected". (A row with text is named by it, so the row
// here has none.) VoiceOver says nothing of it.
func TestE2EFocusLayoutRowStates(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div role="grid" aria-label="Mail">'
		+ '<div role="row" id="r" aria-selected="false"><span role="gridcell" tabindex="-1" id="c"></span></div>'
		+ '</div>'`))
	do(t, b, js(`document.getElementById('c').focus()`))
	TakeAnnouncements(b)
	for _, c := range []struct {
		selected string
		want     []string
	}{
		{"true", []string{"selected"}},
		{"false", nil},
		{"true", []string{"selected"}},
	} {
		do(t, b, js(`document.getElementById('r').setAttribute('aria-selected', '`+c.selected+`')`))
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(nvda, c.want) && (len(nvda) != 0 || len(c.want) != 0) {
			t.Errorf("aria-selected=%s: NVDA %q, want %q", c.selected, nvda, c.want)
		}
		if len(vo) != 0 {
			t.Errorf("aria-selected=%s: VoiceOver %q, want nothing", c.selected, vo)
		}
	}
}

// A grid's roving tabindex and selection moving, as an arrow key does, isn't
// a change to its cells' places, nor is a "selected" class moving between
// rows; a row added, shown or hidden, or a row index set is.
func TestE2ETableChangedRovingTabindex(t *testing.T) {
	e2e(t)
	// Not announcing: focus speech would ask tableChanged itself.
	b, _ := open(t, engine.Chromium)
	if err := Navigate(b, liveServer(t).URL+"/blank"); err != nil {
		t.Fatal(err)
	}
	do(t, b, js(`document.head.insertAdjacentHTML('beforeend',
			'<style>.gone, .filtered #r2 { display: none } .selected { background: yellow }</style>');
		document.body.innerHTML = '<div id="wrap"><div role="grid" aria-label="Mail" id="mail">'
		+ '<div role="row" id="r1"><span role="gridcell" tabindex="0" id="a">A</span><span role="gridcell" tabindex="-1" id="b">B</span></div>'
		+ '<div role="row" id="r2"><span role="gridcell" tabindex="-1">C</span></div>'
		+ '</div></div>'`))
	s, err := b.context.NewCDPSession(b.active)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Detach()
	var obj struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := cdpSend(s, "Runtime.evaluate", map[string]any{"expression": `document.getElementById('mail')`}, &obj); err != nil {
		t.Fatal(err)
	}
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if err := cdpSend(s, "DOM.describeNode", map[string]any{"objectId": obj.Result.ObjectID}, &desc); err != nil {
		t.Fatal(err)
	}
	table := desc.Node.BackendNodeID
	if !tableChanged(s, table) {
		t.Error("first call: false, want true (the watch starts)")
	}
	for _, c := range []struct {
		name, js string
		want     bool
	}{
		{"nothing", ``, false},
		{"roving tabindex and selection", `const a = document.getElementById('a'), b = document.getElementById('b');
			a.tabIndex = -1; b.tabIndex = 0; b.setAttribute('aria-selected', 'true'); b.className = 'current'; b.focus()`, false},
		{"cell style", `document.getElementById('a').style.outline = '1px solid'`, false},
		{"selected class on a row", `document.getElementById('r1').classList.add('selected')`, false},
		{"selected class moved", `document.getElementById('r1').classList.remove('selected'); document.getElementById('r2').classList.add('selected')`, false},
		{"table style hiding no rows", `document.getElementById('mail').style.color = 'red'`, false},
		{"row hidden by class", `document.getElementById('r2').classList.add('gone')`, true},
		{"row shown again", `document.getElementById('r2').classList.remove('gone')`, true},
		{"row hidden by the table's class", `document.getElementById('mail').className = 'filtered'`, true},
		{"row hidden by style", `document.getElementById('mail').className = ''; document.getElementById('r1').style.display = 'none'`, true},
		{"row hidden by a wrapper's class", `document.getElementById('wrap').className = 'filtered'`, true},
		{"wrapper's class hiding no other rows", `document.getElementById('wrap').classList.add('selected')`, false},
		{"row index", `document.getElementById('r2').setAttribute('aria-rowindex', '5')`, true},
		{"row added", `document.getElementById('mail').insertAdjacentHTML('beforeend', '<div role="row"><span role="gridcell">C</span></div>')`, true},
	} {
		if c.js != "" {
			do(t, b, js(c.js))
		}
		if got := tableChanged(s, table); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// A row hidden by CSS (a filtered grid), by its own class or by a class on
// a wrapper around the grid, leaves the grid: the cell after it moves up
// into the row the last cell spoken was in, so NVDA says no row.
func TestE2EFocusGridCellsAfterRowHidden(t *testing.T) {
	e2e(t)
	for _, c := range []struct{ name, hide string }{
		{"row's class", `document.getElementById('hirow').className = 'gone'`},
		{"wrapper's class", `document.getElementById('wrap').className = 'filtered'`},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := openAnnouncing(t, liveServer(t), "/blank")
			do(t, b, js(`document.head.insertAdjacentHTML('beforeend', '<style>.gone, .filtered #hirow { display: none }</style>');
				document.body.innerHTML = '<div id="wrap"><div role="grid" aria-label="Mail">'
				+ '<div role="row"><span role="columnheader">Subject</span></div>'
				+ '<div role="row" id="hirow"><span role="gridcell" tabindex="-1" id="hi">Hi</span></div>'
				+ '<div role="row"><span role="gridcell" tabindex="-1" id="yo">Yo</span></div>'
				+ '</div></div>'`))
			TakeAnnouncements(b)
			do(t, b, js(`document.getElementById('hi').focus()`))
			if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !slices.Contains(nvda, "row 2") {
				t.Errorf("first cell: NVDA %q, want \"row 2\"", nvda)
			}
			do(t, b, js(c.hide))
			TakeAnnouncements(b)
			do(t, b, js(`document.getElementById('yo').focus()`))
			if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, []string{"Mail", "table", "Yo"}) {
				t.Errorf("after the row was hidden: NVDA %q, want [\"Mail\" \"table\" \"Yo\"]", nvda)
			}
		})
	}
}

// A grid's cell places are kept between focuses, but a row added to the
// grid since moves the cells after it: NVDA says the row a cell is in now.
func TestE2EFocusGridCellsAfterChange(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div role="grid" aria-label="Mail" id="mail">'
		+ '<div role="row"><span role="columnheader">Subject</span></div>'
		+ '<div role="row"><span role="gridcell" tabindex="-1" id="hi">Hi</span></div>'
		+ '<div role="row"><span role="gridcell" tabindex="-1" id="yo">Yo</span></div>'
		+ '</div>'`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('hi').focus()`))
	if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !slices.Contains(nvda, "row 2") {
		t.Errorf("first cell: NVDA %q, want \"row 2\"", nvda)
	}
	do(t, b, js(`const r = document.createElement('div'); r.setAttribute('role', 'row');
		r.innerHTML = '<span role="gridcell">New</span>';
		document.getElementById('mail').children[0].after(r)`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('yo').focus()`))
	if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !slices.Contains(nvda, "row 4") {
		t.Errorf("after a row was added: NVDA %q, want \"row 4\"", nvda)
	}
}

// A focused cell's aria-colindextext and aria-rowindextext: NVDA says them
// as its coordinates (IAccessible's cellCoordsText, from Chromium's IA2
// coltext and rowtext) instead of "row 2" and "column 3", its header text
// still coming as the row or column changes, on focus, NVDA+Tab and
// NVDA+Numpad5 alike. Chromium gives rowtext only to a cell (a row's
// aria-rowindextext stays on the row), so a cell with aria-colindextext
// alone says its row number. Browse mode, whose buffer doesn't take them,
// and VoiceOver are unchanged.
func TestE2EFocusGridCellsIndexText(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="save">Save</button><div role="grid" aria-label="Week">'
		+ '<div role="row"><span role="columnheader">Task</span><span role="columnheader">Hours</span></div>'
		+ '<div role="row" aria-rowindextext="Monday"><span role="gridcell" tabindex="-1" id="m1" aria-colindextext="A" aria-rowindextext="Monday">Mail</span>'
		+ '<span role="gridcell" tabindex="-1" id="m2" aria-colindextext="B">3</span></div>'
		+ '<div role="row"><span role="gridcell" tabindex="-1" id="t1">Call</span>'
		+ '<span role="gridcell" tabindex="-1" id="t2" aria-colindextext="B" aria-rowindextext="Tuesday">2</span></div>'
		+ '</div>'`))
	focus := func(id string) {
		t.Helper()
		do(t, b, js(`document.getElementById('`+id+`').focus()`))
	}
	focus("save")
	TakeAnnouncements(b)
	for _, c := range []struct {
		id       string
		vo, nvda []string
	}{
		{"m1", []string{"Mail", "column 1, row Mail3", "Week", "table", "2 columns, 3 rows"}, []string{"Week", "table", "Mail", "A Monday", "Task"}},
		{"m2", []string{"3", "column 2, row Mail3"}, []string{"3", "B 2", "Hours"}},
		{"t2", []string{"2", "column 2, row Call2"}, []string{"2", "B Tuesday"}},
		{"t1", []string{"Call", "column 1, row Call2"}, []string{"Call", "Task", "column 1"}},
	} {
		focus(c.id)
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.id, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.id, nvda, c.nvda)
		}
	}
	// The text changed: read again (the grid's watch sees the attribute).
	do(t, b, js(`document.getElementById('t2').setAttribute('aria-colindextext', 'C')`))
	focus("t2")
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"2", "C Tuesday", "Hours"}) {
		t.Errorf("t2 after its aria-colindextext changed: NVDA %q", nvda)
	}
	for _, key := range []string{"NVDA+Tab", "NVDA+Numpad5"} {
		if nvda, _, _ := browseStep(t, b, press(key)); !reflect.DeepEqual(nvda, []string{"2", "cell", "focused", "C Tuesday"}) {
			t.Errorf("%s: NVDA %q", key, nvda)
		}
	}
	// Browse mode: the numbers.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Alt+ArrowUp")); !reflect.DeepEqual(nvda, []string{"row 2", "3"}) {
		t.Errorf("browse mode, Control+Alt+ArrowUp: NVDA %q", nvda)
	}
}

// TestE2EFocusGridCellsDeprecatedIndexText: aria-coltext / aria-rowtext, the
// deprecated names Blink still reads (Google Sheets uses them), give the same
// coordinates text when the new attributes are empty or absent.
func TestE2EFocusGridCellsDeprecatedIndexText(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="save">Save</button><div role="grid" aria-label="Week">'
		+ '<div role="row"><span role="columnheader">Task</span><span role="columnheader">Hours</span></div>'
		+ '<div role="row"><span role="gridcell" tabindex="-1" id="m1" aria-coltext="A" aria-rowtext="Mon">Mail</span>'
		+ '<span role="gridcell" tabindex="-1" id="m2" aria-colindextext="" aria-coltext="B" aria-rowtext="Mon">3</span></div>'
		+ '</div>'`))
	do(t, b, js(`document.getElementById('save').focus()`))
	TakeAnnouncements(b)
	for _, c := range []struct {
		id   string
		nvda []string
	}{
		{"m1", []string{"Week", "table", "Mail", "A Mon", "Task"}},
		{"m2", []string{"3", "B Mon", "Hours"}},
	} {
		do(t, b, js(`document.getElementById('`+c.id+`').focus()`))
		if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.id, nvda, c.nvda)
		}
	}
	// The grid's watch must pick up a change to the deprecated attribute.
	do(t, b, js(`document.getElementById('save').focus()`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('m2').setAttribute('aria-coltext', 'C')`))
	for _, c := range []struct {
		id   string
		nvda []string
	}{
		{"m1", []string{"Week", "table", "Mail", "A Mon", "Task"}},
		{"m2", []string{"3", "C Mon", "Hours"}},
	} {
		do(t, b, js(`document.getElementById('`+c.id+`').focus()`))
		if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("after change, %s: NVDA %q, want %q", c.id, nvda, c.nvda)
		}
	}
}
