package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver on a grid whose cells take focus (roving tabindex): each cell is
// read as a focused cell (preset's gridFocusVoiceOver), its text, its column
// number and its row by name (in a grid Chromium names a row by its content,
// the spans' text run together), then, tabbing in, the table's name, "table"
// and size, aria-rowcount giving the rows counted; no header text, with
// "Speak header when navigating across a table row" on or off. The
// VoiceOver cursor keeps the table navigation wording: the row and its header
// when the row changes, the column header, the text, then the column when
// the column changes. NVDA's speech is its own, as before.
func TestE2EVoiceOverGridCells(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div role="grid" aria-label="People" aria-rowcount="10" id="g">'
		+ '<div role="row" aria-rowindex="1"><span role="columnheader">Name</span><span role="columnheader">Age</span><span role="columnheader">City</span></div>'
		+ '<div role="row" aria-rowindex="2"><span role="rowheader">Ann</span><span role="gridcell" tabindex="0">30</span><span role="gridcell" tabindex="-1">Oslo</span></div>'
		+ '<div role="row" aria-rowindex="3"><span role="rowheader">Bob</span><span role="gridcell" tabindex="-1">41</span><span role="gridcell" tabindex="-1">Rome</span></div>'
		+ '</div>';
		document.getElementById('g').addEventListener('keydown', e => {
			const cell = e.target, row = cell.parentElement;
			const col = [...row.children].indexOf(cell);
			let next = null;
			if (e.key === 'ArrowRight') next = cell.nextElementSibling;
			if (e.key === 'ArrowLeft') next = cell.previousElementSibling;
			if (e.key === 'ArrowDown') next = row.nextElementSibling && row.nextElementSibling.children[col];
			if (e.key === 'ArrowUp') next = row.previousElementSibling && row.previousElementSibling.children[col];
			if (!next) return;
			e.preventDefault();
			cell.tabIndex = -1;
			next.tabIndex = 0;
			next.focus();
		});`))
	TakeAnnouncements(b)
	for _, c := range []struct {
		key      string
		vo, nvda []string
	}{
		{"Tab", []string{"30", "column 2, row Ann30Oslo", "People", "table", "3 columns, 10 rows"},
			[]string{"People", "table", "30", "Ann", "row 2", "Age", "column 2"}},
		{"ArrowRight", []string{"Oslo", "column 3, row Ann30Oslo"}, []string{"Oslo", "City", "column 3"}},
		{"ArrowDown", []string{"Rome", "column 3, row Bob41Rome"}, []string{"Rome", "Bob", "row 3"}},
		{"ArrowLeft", []string{"41", "column 2, row Bob41Rome"}, []string{"41", "Age", "column 2"}},
	} {
		do(t, b, press(c.key))
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
	}

	// The VoiceOver cursor, following focus to "41", moves up its column
	// (focus following it onto "30", said by both readers), left onto the
	// unfocusable row header and down to the next one (VoiceOver alone),
	// then right onto "41", focus following: VoiceOver goes on from the
	// row header it spoke, so the column (its header and number) is said
	// and the row isn't; NVDA goes on from the cell it last spoke, as before.
	for _, c := range []struct {
		key      string
		vo, nvda []string
	}{
		{"VO+ArrowUp", []string{"row 2 of 10", "Ann", "30"}, []string{"30", "Ann", "row 2"}},
		{"VO+ArrowLeft", []string{"Name", "Ann", "column 1 of 3", onIn("row header", "table")}, nil},
		{"VO+ArrowDown", []string{"row 3 of 10", "Bob", onIn("row header", "table")}, nil},
		{"VO+ArrowRight", []string{"Age", "41", "column 2 of 3"}, []string{"41", "Bob", "row 3"}},
	} {
		do(t, b, press(c.key))
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) && !(len(nvda) == 0 && len(c.nvda) == 0) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
	}

	// VoiceOver's "Speak header when navigating across a table row" off:
	// focus moving across the row leaves the column header out; moving up
	// the column still says the row's. NVDA's speech is as before.
	SetVoiceOverTableRowHeader(b, false)
	for _, c := range []struct {
		key      string
		vo, nvda []string
	}{
		{"ArrowRight", []string{"Rome", "column 3, row Bob41Rome"}, []string{"Rome", "City", "column 3"}},
		{"ArrowUp", []string{"Oslo", "column 3, row Ann30Oslo"}, []string{"Oslo", "Ann", "row 2"}},
		{"ArrowLeft", []string{"30", "column 2, row Ann30Oslo"}, []string{"30", "Age", "column 2"}},
	} {
		do(t, b, press(c.key))
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("header off, %s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("header off, %s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
	}
}

// The issue's case 40, a pivot table whose cells take focus (roving
// tabindex, the page setting aria-selected on the focused cell), each
// described by aria-describedby: VoiceOver says a cell's description
// first, then its text, "column C, row" and its row's name (its cells'
// text: the rows have no name of their own), no "selected", and the table
// after the cell tabbing in. Case 48, an aria-activedescendant grid whose
// active row has an aria-description: its name, then its description,
// then "row" and the table. As real VoiceOver with Chrome says them
// (macOS 26.7.3 and 27.2.1); "and" and no "$" here, as VoiceOver names "&"
// and "$" at its punctuation level (voiceover_punctuation.go).
func TestE2EVoiceOverGridFocusedCellDescriptions(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button>Refresh</button><span id="drill" hidden>Drillable, press Enter to drill</span>'
		+ '<div role="grid" aria-label="Product sales" id="g">'
		+ '<div role="row"><div role="columnheader">Product category</div><div role="columnheader">Product brand</div><div role="columnheader">Sales</div></div>'
		+ '<div role="row"><div role="gridcell" tabindex="0" aria-describedby="drill">Audio and Video Accessories</div><div role="gridcell" tabindex="-1" aria-describedby="drill">Alpine</div><div role="gridcell" tabindex="-1" aria-describedby="drill">318.9 K</div></div>'
		+ '<div role="row"><div role="gridcell" tabindex="-1" aria-describedby="drill">Audio and Video Accessories</div><div role="gridcell" tabindex="-1" aria-describedby="drill">Bose</div><div role="gridcell" tabindex="-1" aria-describedby="drill">201.4 K</div></div>'
		+ '</div>'
		+ '<div role="grid" tabindex="0" aria-label="List of scheduled exports" aria-activedescendant="r1">'
		+ '<div role="row"><div role="columnheader">Name</div><div role="columnheader">Format</div></div>'
		+ '<div role="row" id="r1" aria-labelledby="n1" aria-description="Press Enter to open details"><div role="gridcell" id="n1">Audit walkthrough schedule</div><div role="gridcell">PDF</div></div>'
		+ '</div>';
		const g = document.getElementById('g');
		g.addEventListener('focusin', e => {
			g.querySelectorAll('[aria-selected]').forEach(c => c.removeAttribute('aria-selected'));
			e.target.setAttribute('aria-selected', 'true');
		});
		g.addEventListener('keydown', e => {
			const cell = e.target, row = cell.parentElement;
			const col = [...row.children].indexOf(cell);
			let next = null;
			if (e.key === 'ArrowRight') next = cell.nextElementSibling;
			if (e.key === 'ArrowDown') next = row.nextElementSibling && row.nextElementSibling.children[col];
			if (!next) return;
			e.preventDefault();
			cell.tabIndex = -1;
			next.tabIndex = 0;
			next.focus();
		});
		document.querySelector('button').focus();`))
	TakeAnnouncements(b)
	const drill = "Drillable, press Enter to drill"
	for _, c := range []struct {
		key string
		vo  []string
	}{
		{"Tab", []string{drill, "Audio and Video Accessories", "column 1, row Audio and Video Accessories Alpine 318.9 K", "Product sales", "table", "3 columns, 3 rows"}},
		{"ArrowDown", []string{drill, "Audio and Video Accessories", "column 1, row Audio and Video Accessories Bose 201.4 K"}},
		{"ArrowRight", []string{drill, "Bose", "column 2, row Audio and Video Accessories Bose 201.4 K"}},
		{"Tab", []string{"Audit walkthrough schedule", "Press Enter to open details", "row", "List of scheduled exports", "table", "2 columns, 2 rows"}},
	} {
		do(t, b, press(c.key))
		if vo, _ := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
	}
}

const voTablePage = `<!doctype html><title>Scores</title>
<table><caption>Scores</caption>
<tr><th>Name</th><th>Math</th><th>Art</th></tr>
<tr><th>Ann</th><td>90</td><td>80</td></tr>
<tr><th>Bob</th><td>70</td><td>60</td></tr>
</table>
<table><caption>Gaps</caption>
<tr><th>A</th><th></th><th>C</th></tr>
<tr><td>1</td><td></td><td>3</td></tr>
</table>`

// VO-Right walking into a table (VoiceOver entering the page's groups on its
// own, not interacting) walks on cell by cell, stopping on no row, then on
// "end of table" after the last cell and out (VO-Left comes back onto that
// end first), each cell said with the row and header that changed;
// VO-Down still moves down the column, and VO-Right then walks on from
// there.
func TestE2EVoiceOverCursorWalksThroughTable(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Walk</title>
<h1>Scores</h1>
<table>
<tr><th>Name</th><th>Age</th></tr>
<tr><th>Ann</th><td>30</td></tr>
<tr><th>Bob</th><td>70</td></tr>
</table>
<p>After</p>`), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Scores", "heading level 1", onPage("heading level 1")}},
		{"VO+ArrowRight", []string{"table", "2 columns, 3 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}},
		{"VO+ArrowRight", []string{"Name", "column 1 of 2", onIn("column header", "table")}}, // no stop on the row
		{"VO+ArrowRight", []string{"Age", "column 2 of 2", onIn("column header", "table")}},
		{"VO+ArrowRight", []string{"row 2 of 3", "Name", "Ann", "column 1 of 2", onIn("row header", "table")}}, // no boundary at the first row's end
		{"VO+ArrowDown", []string{"row 3 of 3", "Bob", onIn("row header", "table")}},
		{"VO+ArrowDown", []string{voSoundBoundary}}, // the bottom of the column: boundary
		{"VO+ArrowRight", []string{"Age", "70", "column 2 of 2"}},
		{"VO+ArrowRight", []string{"end of table"}}, // a stop of its own after the last cell
		{"VO+ArrowRight", []string{"After"}},
		{"VO+ArrowLeft", []string{"end of table"}},               // back onto the table's end first
		{"VO+ArrowLeft", []string{"Age", "70", "column 2 of 2"}}, // then into the table: no row, as entering it
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) && !(len(vo) == 0 && len(c.want) == 0) {
			t.Errorf("%s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA %q, want nothing (VO keys never reach it)", c.key, nvda)
		}
		if c.want == nil && len(results) == 1 && strings.Contains(results[0], "boundary") && c.key == "VO+ArrowRight" {
			t.Errorf("%s: stopped at a boundary: %q", c.key, results)
		}
	}
}

// The issue's case 24, as real VoiceOver with Chrome said it (macOS 27.2.1):
// VO-Right from the heading before a captioned table goes to the table
// (named by its caption), then straight to its first cell, cell by cell,
// stopping on neither the caption nor a row. Each cell, header cells
// included, says "row R of N" when the row changed, its column's header
// (not for a column header itself), its text, then "column C of M". VO-Down
// moving down a column says the row and its header, no column. With
// "Speak column and row numbers" off, the numbers are left out. NVDA hears
// none of it.
func TestE2EVoiceOverCursorCaptionedTable(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Case 24</title>
<h2>Quarterly revenue</h2>
<table>
<caption>Revenue by quarter</caption>
<tr><th scope="col">Region</th><th scope="col">Q1</th><th scope="col">Q2</th></tr>
<tr><th scope="row">Europe</th><td>1,000</td><td>1,200</td></tr>
<tr><th scope="row">America</th><td>2,000</td><td>2,400</td></tr>
</table>
<p>After</p>`), "/")
	header := onIn("column header", "table")
	steps := []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Quarterly revenue", "heading level 2", onPage("heading level 2")}},
		{"VO+ArrowRight", []string{"Revenue by quarter", "table", "3 columns, 3 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}},
		{"VO+ArrowRight", []string{"Region", "column 1 of 3", header}},
		{"VO+ArrowRight", []string{"Q1", "column 2 of 3", header}},
		{"VO+ArrowRight", []string{"Q2", "column 3 of 3", header}},
		{"VO+ArrowRight", []string{"row 2 of 3", "Region", "Europe", "column 1 of 3", onIn("row header", "table")}},
		{"VO+ArrowRight", []string{"Q1", "1,000", "column 2 of 3"}},
		{"VO+ArrowRight", []string{"Q2", "1,200", "column 3 of 3"}},
		{"VO+ArrowRight", []string{"row 3 of 3", "Region", "America", "column 1 of 3", onIn("row header", "table")}},
		{"VO+ArrowRight", []string{"Q1", "2,000", "column 2 of 3"}},
		{"VO+ArrowUp", []string{"row 2 of 3", "Europe", "1,000"}},
		{"VO+ArrowLeft", []string{"Region", "Europe", "column 1 of 3", onIn("row header", "table")}},
		{"VO+ArrowLeft", []string{"row 1 of 3", "Q2", "column 3 of 3", header}},
	}
	for _, c := range steps {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA said %q", c.key, nvda)
		}
	}

	// "Speak column and row numbers" off: the headers and text alone.
	SetVoiceOverRowColumnNumbers(b, false)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Region", "Europe", onIn("row header", "table")}},
		{"VO+ArrowRight", []string{"Q1", "1,000"}},
		{"VO+ArrowDown", []string{"America", "2,000"}},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("numbers off, %s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
	}
}

// A caption with a link in it: the caption's text isn't a stop, but the link
// is still reached by VO-Right.
func TestE2EVoiceOverCursorCaptionLink(t *testing.T) {
	e2e(t)
	for _, caption := range []string{
		`Sales <a href="#more">details</a>`,
		`<strong>Sales</strong> <a href="#more">details</a>`,
	} {
		b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Caption link</title>
<table>
<caption>`+caption+`</caption>
<tr><td>A</td><td>B</td></tr>
</table>
<p>After</p>`), "/")
		// The caption's text is the table's name, no stop; its link is.
		for i, c := range []struct {
			key   string
			first string
			next  string
		}{
			{"VO+ArrowRight", "Sales details", ""},
			{"VO+ArrowRight", "Sales details", "link"}, // enters the table: name, then the link
			{"VO+ArrowRight", "A", "column 1 of 2"},
			{"VO+ArrowLeft", "details", "link"},
		} {
			_, vo, _ := browseStep(t, b, press(c.key))
			if len(vo) == 0 || !strings.HasPrefix(vo[0], c.first) || (c.next != "" && !slices.Contains(vo, c.next)) {
				t.Errorf("%q step %d (%s): got %q, want %q then %q", caption, i, c.key, vo, c.first, c.next)
			}
			if slices.Contains(vo, "Sales") {
				t.Errorf("%q step %d said the caption text alone: %q", caption, i, vo)
			}
		}
	}
}

// VoiceOver's "Group items within" (web tables) on: VO-Right / VO-Left take
// the table as one item, said by its name, "table" and size, and step over
// it; only VO-Shift-Down enters it, its cells said as before.
// VO-Command-Equals (or Playwright's Equal) turns it off and on again,
// saying so: off, VO-Right walks into the table. NVDA hears none of it.
func TestE2EVoiceOverGroupTableItems(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Group</title>
<h1>Scores</h1>
<table aria-label="Ages">
<tr><th>Name</th><th>Age</th></tr>
<tr><th>Ann</th><td>30</td></tr>
<tr><th>Bob</th><td>70</td></tr>
</table>
<p>After</p>`), "/")
	SetVoiceOverGroupTableItems(b, true)
	const hint = "To enter this table, press Control-Option-Shift-Down Arrow."
	table := []string{"Ages", "table", "2 columns, 3 rows", onPage("table"), hint}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Scores", "heading level 1", onPage("heading level 1")}},
		{"VO+ArrowRight", table},
		{"VO+ArrowRight", []string{"After"}}, // over the table
		{"VO+ArrowLeft", table},
		{"VO+ArrowLeft", []string{"Scores", "heading level 1", onPage("heading level 1")}},
		{"VO+ArrowRight", table},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Name", "column 1 of 2", onIn("column header", "table")}},
		{"VO+ArrowRight", []string{"Age", "column 2 of 2", onIn("column header", "table")}},
		{"VO+ArrowRight", []string{voSoundBoundary}}, // the row's end
		{"VO+ArrowDown", []string{"row 2 of 3", "Ann", "30"}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of table"}},
		{"VO+ArrowRight", []string{"After"}},
		{"VO+Command+=", []string{}}, // off a table, it does nothing
		{"VO+ArrowLeft", table},
		{"VO+Command+=", []string{"Table item grouping off"}},                                // this table only
		{"VO+ArrowRight", []string{"Name", "column 1 of 2", onIn("column header", "table")}}, // into the table: its first cell
		{"VO+Command+Equal", []string{"Table item grouping on"}},
		{"VO+ArrowRight", []string{"After"}}, // out of the table, from it
		{"VO+ArrowLeft", table},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA said %q", c.key, nvda)
		}
	}
}

// The VoiceOver cursor moving focus onto a grid cell it is already
// interacting with (nothing focused before): focus speech enters neither the
// grid nor says the column header the cursor was just on, only the row and
// the cell; across the row, the column's header, the cell and its column.
func TestE2EVoiceOverCursorFocusableGrid(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Grid</title>
<div role="grid" aria-label="G">
<div role="row"><div role="columnheader">A</div><div role="columnheader">B</div></div>
<div role="row"><div role="gridcell" tabindex="-1">a1</div><div role="gridcell" tabindex="-1">b1</div></div>
</div>`), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"G", "table", "2 columns, 2 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "A", "column 1 of 2", onIn("column header", "table")}},
		{"VO+ArrowDown", []string{"row 2 of 2", "a1"}}, // focus moves to a1
		{"VO+ArrowRight", []string{"B", "b1", "column 2 of 2"}},
	} {
		if _, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
	}
}

// The VoiceOver cursor in a data table: interacting lands on its first
// cell; VO-Right / VO-Left move along the row (stopping in a blank column
// at the default table verbosity, High, passing it at Low),
// VO-Down / VO-Up up and down the column, each cell said with what changed
// ("row R of N" and the row's header, the column's header, the text, then
// "column C of M"; a header cell with no "column header"); the table's edge
// stops it with VoiceOver's boundary sound. VO-R / VO-C say the headers,
// VO-R-R / VO-C-C read on along the row and down the column, VO-Shift-T the
// coordinates and VO-Shift-T-T the size; VO-Command-Y / Shift-Y change
// column, VO-Home / VO-End go to the first / last cell. Outside a table VO-C
// is the character, and VO-Up / VO-Down move by the rotor's list. NVDA hears none of it, and no key reaches the page.
func TestE2EVoiceOverCursorTable(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, voTablePage), "/")
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+ArrowRight", []string{"Scores", "table", "3 columns, 3 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}, ""},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Name", "column 1 of 3", onIn("column header", "table")}, "first cell"},
		{"VO+ArrowRight", []string{"Math", "column 2 of 3", onIn("column header", "table")}, ""},
		{"VO+ArrowDown", []string{"row 2 of 3", "Ann", "90"}, ""},
		{"VO+ArrowDown", []string{"row 3 of 3", "Bob", "70"}, ""},
		{"VO+ArrowDown", []string{voSoundBoundary}, "boundary sound"},
		{"VO+R", []string{"Bob"}, "row header"},
		{"VO+C", []string{"Math"}, "column header"},
		{"VO+Shift+T", []string{"row 3 of 3, column 2 of 3"}, "row and column numbers"},
		{"VO+Shift+T", []string{"3 columns, 3 rows"}, "dimensions"},
		{"VO+R", []string{"Bob"}, "row header"},
		{"VO+R", []string{"70", "60"}, "read the row"},
		{"VO+ArrowUp", []string{"row 2 of 3", "Ann", "90"}, ""},
		{"VO+C", []string{"Math"}, "column header"},
		{"VO+C", []string{"90", "70"}, "read the column"},
		{"VO+Command+Y", []string{"Art", "80", "column 3 of 3"}, ""},
		{"VO+Command+Y", []string{voSoundBoundary}, "boundary sound"},
		{"VO+Command+Shift+Y", []string{"Math", "90", "column 2 of 3"}, ""},
		{"VO+ArrowLeft", []string{"Name", "Ann", "column 1 of 3", onIn("row header", "table")}, ""},
		{"VO+ArrowLeft", []string{voSoundBoundary}, "boundary sound"},
		{"VO+End", []string{"row 3 of 3", "Bob", "Art", "60", "column 3 of 3"}, ""},
		{"VO+Home", []string{"row 1 of 3", "Name", "column 1 of 3", onIn("column header", "table")}, ""},
		{"VO+Fn+ArrowRight", []string{"row 3 of 3", "Bob", "Art", "60", "column 3 of 3"}, ""}, // Apple's VO-Fn-Right Arrow for VO-End
		{"VO+Fn+ArrowLeft", []string{"row 1 of 3", "Name", "column 1 of 3", onIn("column header", "table")}, ""},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of table"}, ""},
		{"VO+C", []string{"(higher pitch)", "S"}, ""}, // the table's name's first character
		{"VO+R", nil, "isn't on a table cell"},
		{"VO+ArrowUp", []string{"Heading not found"}, "no previous heading"}, // off the cells, by the rotor's list (Headings): none above the table, and the cursor on none
		{"VO+Shift+ArrowRight", []string{"Gaps", "table", "3 columns, 2 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}, ""},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "A", "column 1 of 3", onIn("column header", "table")}, ""},
		{"VO+ArrowDown", []string{"row 2 of 2", "1"}, ""},
		// The table verbosity is High by default (the default speech
		// verbosity's): the cursor stops in the blank column, said as any
		// empty cell is.
		{"VO+ArrowRight", []string{"column 2 of 3"}, ""},
		{"VO+ArrowRight", []string{"C", "3", "column 3 of 3"}, ""},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA said %q, want nothing", c.key, nvda)
		}
		if !reflect.DeepEqual(vo, c.want) && !(len(vo) == 0 && len(c.want) == 0) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
		if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: result %q, want it to say %q", c.key, results, c.result)
		}
	}

	// "Speak header when navigating across a table row" off: the cursor
	// moving across a row leaves the column header out, moving up its
	// column doesn't change it; VO+C still says it. The table control at Low
	// (Additional options): the blank column is passed over.
	SetVoiceOverTableRowHeader(b, false)
	SetVoiceOverControlVerbosity(b, map[string]preset.VoiceOverControlSetting{preset.VoiceOverControlTable: {Verbosity: preset.VoiceOverControlLow}})
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowLeft", []string{"1", "column 1 of 3"}}, // the blank column passed over
		{"VO+C", []string{"A"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 {
			t.Errorf("header off, %s: NVDA said %q, want nothing", c.key, nvda)
		}
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("header off, %s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
	}

	// On a table cell keyboard help (VO+K) describes VO+C, VO+R and
	// VO+Shift+T, pressed once or twice, as Apple's interaction table does
	// (cpvokys07); VO+Shift+T+T written as one key says the dimensions.
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+K", []string{"keyboard help on"}},
		{"VO+C", []string{"Control-Option-C", "Read the column header in a table"}},
		{"VO+C+C", []string{"Control-Option-C-C", "Read the contents of a table column from the location of the VoiceOver cursor to the bottom of the column"}},
		{"VO+R", []string{"Control-Option-R", "Read the row header in a table"}},
		{"VO+R+R", []string{"Control-Option-R-R", "Read the contents of a table row from the location of the VoiceOver cursor to the end of the row"}},
		{"VO+Shift+T", []string{"Control-Option-Shift-T", "Read row and column numbers in a table"}},
		{"VO+W+W", []string{"Control-Option-W-W", "Spell the word at the cursor alphabetically"}},
		{"Escape", []string{"keyboard help off"}},
		{"VO+Shift+T+T", []string{"3 columns, 2 rows"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 {
			t.Errorf("keyboard help, %s: NVDA said %q, want nothing", c.key, nvda)
		}
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("keyboard help, %s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
	}
}

// VO-Command-Equals affects only the table the cursor is in, and
// VO-Shift-End / VO-Shift-Home treat a grouped table as one item.
func TestE2EVoiceOverGroupTableItemsPerTable(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Two</title>
<h1>Top</h1>
<table aria-label="One"><tr><th>A</th><th>B</th></tr><tr><td>a1</td><td>b1</td></tr></table>
<table aria-label="Two"><tr><th>C</th><th>D</th></tr><tr><td>c1</td><td>d1</td></tr></table>`)
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverGroupTableItems(b, true)
	hint := func(n string) []string {
		return []string{n, "table", "2 columns, 2 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Shift+End", hint("Two")},
		{"VO+Command+=", []string{"Table item grouping off"}}, // table Two only
		{"VO+ArrowLeft", hint("One")},                         // One is still grouped
		{"VO+ArrowRight", hint("Two")},
		{"VO+ArrowRight", []string{"C", "column 1 of 2", onIn("column header", "table")}}, // Two is walked into: its first cell
		{"reload", nil}, // the setting is remembered for table Two across a reload
		{"hash", nil},   // and across a hash change
		{"VO+Shift+End", []string{"D", "d1", "column 2 of 2"}}, // Two is still walked into
		{"VO+ArrowLeft", []string{"C", "c1", "column 1 of 2"}},
		{"VO+Shift+Home", []string{"Top", "heading level 1", onPage("heading level 1")}},
	} {
		if c.key == "hash" {
			browseStep(t, b, js("location.hash='x'"))
			continue
		}
		if c.key == "reload" {
			browseStep(t, b, js("window.__beforeReload = true"))
			browseStep(t, b, goTo(srv.URL+"/"), nvdaMode(action.NVDAModeFocus))
			if _, _, res := browseStep(t, b, js("String(window.__beforeReload)")); len(res) != 1 || !strings.Contains(res[0], "undefined") {
				t.Errorf("the page was not reloaded: %q", res)
			}
			continue
		}
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA said %q", c.key, nvda)
		}
	}
}

// VoiceOver says a sorted header's direction after its role ("sort up",
// "sort down"), NVDA its own "sorted ascending"; VO-Vertical Line (VO+|)
// takes the VoiceOver cursor to the button in its column's header, or to a
// sortable header without one, and plays the not-found sound in a column
// with neither, or off a table's cells. VO-Space then presses the button. VO-Vertical Line
// again on the button goes back to the cell it left.
func TestE2EVoiceOverSortButton(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Books</title>
<table><caption>Books</caption>
<tr><th aria-sort="ascending"><button onclick="this.parentElement.setAttribute('aria-sort', 'descending'); document.title = 'sorted'">Title</button></th><th aria-sort="descending">Year</th><th>Notes</th></tr>
<tr><td>Alpha</td><td>1999</td><td>old</td></tr>
<tr><td>Beta</td><td>2005</td><td>new</td></tr>
</table>`), "/")
	for _, c := range []struct {
		key      string
		vo, nvda []string
		result   string
	}{
		{"VO+|", []string{voSoundNotFound}, nil, "found no sort button"}, // off a table
		{"VO+ArrowRight", []string{"Books", "table", "3 columns, 3 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}, nil, ""},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Title", "column 1 of 3", "sort up", onIn("column header", "table")}, nil, "first cell"},
		{"VO+ArrowDown", []string{"row 2 of 3", "Alpha"}, nil, ""},
		{"VO+ArrowRight", []string{"Year", "1999", "column 2 of 3"}, nil, ""},
		// No button in the header: the sortable header itself.
		{"VO+|", []string{"row 1 of 3", "Year", "sort down", onIn("column header", "table")}, nil, "sort button"},
		{"VO+ArrowDown", []string{"row 2 of 3", "1999"}, nil, ""},
		{"VO+ArrowLeft", []string{"Title", "Alpha", "column 1 of 3"}, nil, ""},
		// The button: focus follows, entering only the header.
		{"VO+|", []string{"Title", "column header", "sort up", "Title", "button", onIn("button", "table"), "To click this button, press Control-Option-Space."},
			[]string{"Books", "table", "Title", "column header", "sorted ascending", "row 1", "column 1", "Title", "button"}, "sort button"},
		{"VO+Space", nil, []string{"sorted descending"}, "default action"},
		// VO+| again, the cursor still on the button: back to the cell it
		// left, said as the table cursor says a cell.
		{"VO+|", []string{"row 2 of 3", "Alpha"}, nil, "back to the cell"},
		{"VO+ArrowUp", []string{"row 1 of 3", "Title", "sort down", onIn("column header", "table")}, nil, ""},
		{"VO+ArrowRight", []string{"Year", "column 2 of 3", "sort down", onIn("column header", "table")}, nil, ""},
		{"VO+ArrowRight", []string{"Notes", "column 3 of 3", onIn("column header", "table")}, nil, ""},
		{"VO+|", []string{voSoundNotFound}, nil, "found no sort button"}, // an unsortable column
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.vo) && !(len(vo) == 0 && len(c.vo) == 0) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) && !(len(nvda) == 0 && len(c.nvda) == 0) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
		if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: result %q, want it to say %q", c.key, results, c.result)
		}
	}
	if title, err := b.active.Evaluate(`() => document.title`); err != nil || title != "sorted" {
		t.Errorf("VO+Space on the sort button: title %v (%v), want it clicked", title, err)
	}
}

// In a table with row headers too, VO-Vertical Line opens a menu of the
// cell's column header and row header (Apple: "If a row header also exists,
// pressing VO-Vertical Line displays a menu where you choose a column or row
// header"): VO-Right / VO-Left move through it, each said by its text and
// role, Space goes to the chosen header's sort button, Escape closes it, the
// cursor staying; while it is open the keys go to it. VO-Vertical Line again
// on that button goes back to the cell; moving off the header any other way
// forgets the cell. NVDA hears only the focus moves.
func TestE2EVoiceOverSortHeaderMenu(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Scores</title>
<table><caption>Scores</caption>
<tr><th>Name</th><th><button onclick="document.title = 'math'">Math</button></th></tr>
<tr><th scope="row"><button onclick="document.title = 'ann'">Ann</button></th><td>90</td></tr>
<tr><th scope="row">Bob</th><td>70</td></tr>
</table>`), "/")
	const hint = "To click this button, press Control-Option-Space."
	menu := []string{"Headers", "Math", "column header"}
	for _, c := range []struct {
		key      string
		vo, nvda []string
		result   string
	}{
		{"VO+ArrowRight", []string{"Scores", "table", "2 columns, 3 rows", onPage("table"), "To enter this table, press Control-Option-Shift-Down Arrow."}, nil, ""},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Name", "column 1 of 2", onIn("column header", "table")}, nil, "first cell"},
		{"VO+ArrowDown", []string{"row 2 of 3", "Ann", onIn("row header", "table")}, nil, ""},
		{"VO+ArrowRight", []string{"Math", "90", "column 2 of 2"}, nil, ""},
		{"VO+|", menu, nil, "header menu"},
		{"ArrowDown", nil, nil, "is open"}, // keys go to the menu
		{"Escape", nil, nil, "stayed"},
		{"VO+|", menu, nil, "header menu"}, // the cursor stayed on the cell
		{"VO+ArrowRight", []string{"Ann", "row header"}, nil, "row header"},
		{"VO+ArrowRight", nil, nil, "no header that way"},
		{"VO+ArrowLeft", []string{"Math", "column header"}, nil, "column header"},
		{"VO+ArrowRight", []string{"Ann", "row header"}, nil, "row header"},
		// Focus follows onto the button, entering only the header.
		{"Space", []string{"Ann", "row header", "Ann", "button", onIn("button", "table"), hint},
			[]string{"Scores", "table", "Ann", "row header", "row 2", "Name", "column 1", "Ann", "button"}, "row header chosen"},
		{"VO+Space", nil, nil, "default action"},
		// VO+| again: back to the cell, said as the table cursor says it.
		{"VO+|", []string{"Math", "90", "column 2 of 2"}, nil, "back to the cell"},
		{"VO+|", menu, nil, "header menu"},
		{"VO+Space", []string{"Math", "column header", "Math", "button", onIn("button", "table"), hint},
			[]string{"Math", "column header", "row 1", "column 2", "Math", "button"}, "column header chosen"},
		// Back to the cell, then to the same header's button again: focus
		// entering the button enters its header as the first time did (the cell took no focus, so it stayed on the button;
		// NVDA hears no focus move).
		{"VO+|", []string{"row 2 of 3", "Ann", "90"}, nil, "back to the cell"},
		{"VO+|", menu, nil, "header menu"},
		{"VO+Space", []string{"Math", "column header", "Math", "button", onIn("button", "table"), hint},
			nil, "column header chosen"},
		// Moving off the header any other way forgets the cell: back on the
		// header, VO+| jumps to its button again.
		{"VO+ArrowLeft", []string{"Name", "column 1 of 2", onIn("column header", "table")}, nil, ""},
		{"VO+ArrowRight", []string{"Math", "column 2 of 2", onIn("column header", "table")}, nil, ""},
		{"VO+|", []string{"Math", "button", onIn("button", "table"), hint}, nil, "sort button in the column header"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.vo) && !(len(vo) == 0 && len(c.vo) == 0) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) && !(len(nvda) == 0 && len(c.nvda) == 0) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
		if len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: result %q, want it to say %q", c.key, results, c.result)
		}
	}
	if title, err := b.active.Evaluate(`() => document.title`); err != nil || title != "ann" {
		t.Errorf("VO+Space on the row header's button: title %v (%v), want it clicked", title, err)
	}
}

// VO-Space presses the item under the VoiceOver cursor: a cell the cursor
// walked back onto is clicked itself, not a control that kept focus in it;
// only the sort button VO-Vertical Line moved to is pressed.
func TestE2EVoiceOverSpaceOnCellWithFocusedButton(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>start</title>
<table><caption>Items</caption>
<tr><th>Title</th><th>Year</th></tr>
<tr><td onclick="document.title='cell'"><button onclick="event.stopPropagation();document.title='edit'">Edit</button> Alpha</td><td>1999</td></tr>
<tr><td>Beta</td><td>2005</td></tr>
</table>`), "/")
	for _, k := range []string{"Tab", "Tab", "VO+ArrowRight", "VO+ArrowLeft", "VO+Space"} {
		browseStep(t, b, press(k))
	}
	if title, err := b.active.Evaluate(`() => document.title`); err != nil || title != "cell" {
		t.Errorf("VO+Space on the cell: title %v (%v), want the cell clicked", title, err)
	}
}

// TestE2EVoiceOverUserCommandsTable: a User command set's table command runs
// only on a table cell (off one it says nothing), and its Text row for VO+C
// reads the character even on a cell; its sort command opens the header
// menu in a table with row headers.
func TestE2EVoiceOverUserCommandsTable(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, voTablePage), "/")
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: "Read the column header in a table", Input: preset.VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: "Read the character at the cursor phonetically", Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Y"},
		{Command: "Read the character in the VoiceOver cursor", Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Z"},
		{Command: "Jump to the sort button in a column header", Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+X"},
	})
	_, vo, res := browseStep(t, b, press("VO+Shift+Y"))
	if len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "isn't on a table cell") {
		t.Errorf("table command off a table: VoiceOver %q, results %q", vo, res)
	}
	for _, k := range []string{"VO+ArrowRight", "VO+Shift+ArrowDown", "VO+ArrowRight", "VO+ArrowDown"} {
		browseStep(t, b, press(k))
	}
	_, vo, res = browseStep(t, b, press("VO+Command+Shift+Y"))
	if len(res) != 1 || strings.Contains(res[0], "column") && strings.Contains(res[0], "from the VoiceOver cursor down") {
		t.Errorf("Text row on a cell: VoiceOver %q, results %q", vo, res)
	}
	for _, s := range vo {
		if s == "70" {
			t.Errorf("Text row on a cell read the column: %q", vo)
		}
	}
	_, vo, _ = browseStep(t, b, press("VO+Shift+Y"))
	if len(vo) == 0 || vo[0] != "Math" {
		t.Errorf("table command on a cell: VoiceOver %q, want the column header", vo)
	}
	// Two User commands on the same VO key must not share a press count.
	browseStep(t, b, press("VO+Command+Shift+Z"))
	for i := 1; i <= 2; i++ {
		_, vo, _ = browseStep(t, b, press("VO+Shift+Y"))
		if len(vo) == 0 || vo[0] != "Math" {
			t.Errorf("header command press %d after the character command: VoiceOver %q, want the column header", i, vo)
		}
	}
	// The sort command on a User key: the cell's row has a row header, so
	// it opens the header menu, whose keys work as with VO+|; Math's header
	// has no sort button, so choosing it finds none and the cursor stays.
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Command+Shift+X", []string{"Headers", "Math", "column header"}, "header menu"},
		{"VO+ArrowRight", []string{"Ann", "row header"}, "row header"},
		{"VO+ArrowLeft", []string{"Math", "column header"}, "column header"},
		{"Space", []string{voSoundNotFound}, "found no sort button in the column header chosen"},
		{"VO+Shift+Y", []string{"Math"}, ""}, // the cursor stayed on the cell
	} {
		nvda, vo, res := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) || len(nvda) != 0 {
			t.Errorf("sort command, %s: VoiceOver %q, NVDA %q, want %q and nothing", c.key, vo, nvda, c.want)
		}
		if len(res) != 1 || !strings.Contains(res[0], c.result) {
			t.Errorf("sort command, %s: result %q, want it to say %q", c.key, res, c.result)
		}
	}
}

// A VO find command landing the VoiceOver cursor on a table (VO-Command-T /
// VO-Command-Shift-T) says its name, "table" and its size, columns first, as
// real VoiceOver with Chrome does ("Scores table 3 columns, 3 rows"), from
// the browse buffer's counts. NVDA hears none of it.
func TestE2EVoiceOverFindTableSize(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, voTablePage), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+T", []string{"Scores", "table", "3 columns, 3 rows"}},
		{"VO+Command+T", []string{"Gaps", "table", "3 columns, 2 rows"}},
		{"VO+Command+Shift+T", []string{"Scores", "table", "3 columns, 3 rows"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA said %q, want nothing", c.key, nvda)
		}
		if len(vo) < len(c.want) || !reflect.DeepEqual(vo[:len(c.want)], c.want) {
			t.Errorf("%s: VoiceOver %q, want it to start with %q", c.key, vo, c.want)
		}
	}
}
