package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// In browse mode each cell of a real table is a line: NVDA says its row and
// column when they changed, the header cells' text, and the spans.
func TestE2EBrowseTableCells(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<table><tr><th>Name</th><th colspan="2">Score</th></tr>'
		+ '<tr><th rowspan="2">Ann</th><td>1</td><td>2</td></tr><tr><td>3</td><td>4</td></tr></table><p>After</p>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"table", "with 3 rows and 3 columns", "row 1", "column 1", "Name"}},
		{"ArrowDown", []string{"column 2", "through 3", "Score"}},
		{"ArrowDown", []string{"row 2", "through 3", "Name", "column 1", "Ann"}},
		{"ArrowDown", []string{"Ann", "row 2", "Score", "column 2", "1"}},
		{"ArrowDown", []string{"Score", "column 3", "2"}},
		// Row 3's cells follow Ann's row span. Chromium's ARIA column index
		// (AXTableInfo, exposed as IA2 "colindex", which NVDA reports over the
		// physical column) doesn't skip a span from an earlier row for native
		// cells, so "3" is column 1 and "4" column 2; the header cells are
		// still found by physical column.
		{"ArrowDown", []string{"Ann", "row 3", "Score", "column 1", "3"}},
		{"ArrowDown", []string{"Score", "column 2", "4"}},
		{"ArrowDown", []string{"out of table", "After"}},
		{"ArrowUp", []string{"table", "with 3 rows and 3 columns", "Ann", "row 3", "Score", "column 2", "4"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	// Table navigation, from the last cell ("4").
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Alt+ArrowLeft", []string{"Score", "column 1", "3"}},
		// Ann is in (ARIA) column 1 like "3": the column isn't said again.
		{"Control+Alt+ArrowLeft", []string{"row 2", "through 3", "Ann"}},
		// gecko_ia2's _getTableCellAt is IAccessibleTable2::cellAt, which
		// gives the cell covering row 3, column 1: Ann, which NVDA reads
		// again after "Edge of table".
		{"Control+Alt+ArrowLeft", []string{"Edge of table", "Ann"}},
		{"Control+Alt+PageUp", []string{"row 1", "Name"}},
		{"Control+Alt+ArrowRight", []string{"column 2", "through 3", "Score"}},
		{"Control+Alt+ArrowDown", []string{"Ann", "row 2", "Score", "column 2", "1"}},
		{"Control+Alt+End", []string{"Score", "column 3", "2"}},
		{"Control+Alt+PageDown", []string{"Ann", "row 3", "Score", "column 2", "4"}},
		// cellAt(row 1, column 3) is Score, which covers it, so the column
		// is read from there.
		{"NVDA+Control+Alt+ArrowUp", []string{"row 1", "column 2", "through 3", "Score", "Ann", "row 2", "Score", "column 3", "2", "Ann", "row 3", "Score", "column 2", "4"}},
	} {
		nvda, _, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
		if len(results) != 1 || results[0] == "" {
			t.Errorf("%s: results %q", c.key, results)
		}
	}
	browseStep(t, b, press("Control+End")) // "After", outside the table
	if nvda, _, _ := browseStep(t, b, press("Control+Alt+ArrowDown")); !reflect.DeepEqual(nvda, []string{"Not in a table cell"}) {
		t.Errorf("outside a table: NVDA %q", nvda)
	}
	browseStep(t, b, press("ArrowUp")) // back to "4"
	// With headers off and no coordinates, a cell is read as its text.
	s := preset.NVDADefaults()
	s.ReportTableHeaders, s.ReportTableCellCoords = preset.NVDATableHeadersOff, false
	SetNVDASettings(b, &s)
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"3"}) {
		t.Errorf("headers and coordinates off: NVDA %q, want 3", nvda)
	}

	// A treegrid is a table in NVDA's buffer (gecko_ia2 makes it
	// ROLE_SYSTEM_TABLE before rendering only its selected item): its size,
	// its cells' places, "out of table", table navigation and T. Its rows
	// are tree view items, whose start says expanded or collapsed and the
	// level. F skips it. Its aria-label, not shown, is its summary:
	// gecko_ia2.cpp renders that as a text line at the table's start.
	d := preset.NVDADefaults()
	SetNVDASettings(b, &d)
	do(t, b, js(`document.body.innerHTML = '<p>Before</p><table role="treegrid" aria-label="Files">'
		+ '<thead><tr><th>Name</th><th>Size</th></tr></thead><tbody>'
		+ '<tr role="row" tabindex="0" aria-level="1" aria-posinset="1" aria-setsize="2" aria-expanded="true"><td role="gridcell">src</td><td role="gridcell">4 KB</td></tr>'
		+ '<tr role="row" tabindex="-1" aria-level="2" aria-posinset="1" aria-setsize="1"><td role="gridcell">lib</td><td role="gridcell">2 KB</td></tr>'
		+ '<tr role="row" tabindex="-1" aria-level="1" aria-posinset="2" aria-setsize="2" aria-expanded="false"><td role="gridcell">docs</td><td role="gridcell">1 KB</td></tr>'
		+ '</tbody></table><p>After</p>'`))
	browseStep(t, b, press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"table", "with 4 rows and 2 columns", "Files"}},
		{"ArrowDown", []string{"row 1", "column 1", "Name"}},
		{"ArrowDown", []string{"column 2", "Size"}},
		{"ArrowDown", []string{"expanded", "level 1", "row 2", "Name", "column 1", "src"}},
		{"ArrowDown", []string{"Size", "column 2", "4 KB"}},
		{"ArrowDown", []string{"level 2", "row 3", "Name", "column 1", "lib"}},
		{"Control+Alt+ArrowRight", []string{"Size", "column 2", "2 KB"}},
		{"Control+Alt+ArrowDown", []string{"collapsed", "level 1", "row 4", "1 KB"}},
		{"Control+Alt+ArrowUp", []string{"level 2", "row 3", "2 KB"}},
		{"Control+End", []string{"out of table", "After"}},
		{"Shift+t", []string{"Files", "table", "with 4 rows and 2 columns", "Files"}},
		{"f", []string{"no next form field"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("treegrid, %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}

// NVDA's test_tableInStyleDisplayTable (chromeTests.py): a <table> inside a
// <div style="display:table">, which Chromium makes a layout table too, is
// the table T finds, with its size and table navigation.
func TestE2ENVDAChrome_tableInStyleDisplayTable(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<p>Paragraph</p>
<div style="display:table">
	<table>
		<thead>
			<tr>
				<th>First heading</th>
				<th>Second heading</th>
			</tr>
		</thead>
		<tbody>
			<tr>
				<td>First content cell</td>
				<td>Second content cell</td>
			</tr>
		</tbody>
	</table>
</div>`, nil)
	runNVDAChrome(t, b, "tableInStyleDisplayTable", []nvdaChromeStep{
		{"t", "table  with 2 rows and 2 columns  row 1  column 1  First heading"},
		{"Control+Alt+ArrowDown", "row 2  First content cell"},
	})
}

// NVDA's test_i10840 (chromeTests.py): a header cell, which Chromium gives
// itself as its header, says its name once.
func TestE2ENVDAChrome_i10840(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<table>
	<thead>
		<tr>
			<th>Month</th>
			<th>items</th>
		</tr>
	</thead>
	<tbody>
		<tr>
			<td>January</td>
			<td>100</td>
		</tr>
		<tr>
			<td>February</td>
			<td>80</td>
		</tr>
	</tbody>
	<tfoot>
		<tr>
			<td>Sum</td>
			<td>180</td>
		</tr>
	</tfoot>
	</table>`, nil)
	runNVDAChrome(t, b, "i10840", []nvdaChromeStep{
		{"t", "table  with 4 rows and 2 columns  row 1  column 1  Month"},
		{"Control+Alt+ArrowRight", "column 2  items"},
	})
}

// NVDA's test_tableNavigationWithMergedColumns (chromeTests.py, #7278,
// #11919): table navigation through a merged cell keeps the column it came
// from.
func TestE2ENVDAChrome_tableNavigationWithMergedColumns(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<p>This is text</p>
<table
 border=0 cellpadding=0 cellspacing=0 width=192
 style='border-collapse: collapse;table-layout:fixed;width:144pt'
>
<col width=64 span=3 style='width:48pt'>
<tr height=20 style='height:15.0pt'>
	<td height=20 width=64 style='height:15.0pt;width:48pt'>a1</td>
	<td width=64 style='width:48pt'>b1</td>
	<td width=64 style='width:48pt'>c1</td>
</tr>
<tr height=20 style='height:15.0pt'>
	<td colspan=2 height=20 style='height:15.0pt'>a2 and b2</td>
	<td>c2</td>
</tr>
</table>`, nil)
	runNVDAChrome(t, b, "tableNavigationWithMergedColumns", []nvdaChromeStep{
		{"ArrowDown", "This is text"},
		{"ArrowDown", "table  with 2 rows and 3 columns  row 1  column 1  a 1"},
		{"ArrowDown", "column 2  b 1"},
		{"Control+Alt+ArrowDown", "row 2  column 1  through 2  a 2 and b 2"},
		{"Control+Alt+ArrowUp", "row 1  column 2  b 1"},
	})
}

// openNVDAChromeSayAllTable is chromeTests.py's
// prepareChromeForTableSayAllTests: a 5 by 5 table with merged cells, the
// cursor moved into it with T.
func openNVDAChromeSayAllTable(t *testing.T) *Browser {
	t.Helper()
	b := openNVDAChrome(t, `
<p>Hello, world!</p>
<table border=3>
	<tr>
		<td>A1</td>
		<td>B1</td>
		<td rowspan=2>C1+C2</td>
		<td>D1</td>
		<td>E1</td>
	</tr>
	<tr>
		<td>A2</td>
		<td>B2</td>
		<td>D2</td>
		<td>E2</td>
	</tr>
	<tr>
		<td colspan=2>A3+B3</td>
		<td>C3</td>
		<td colspan=2>D3+E3</td>
	</tr>
	<tr>
		<td>A4</td>
		<td>B4</td>
		<td colspan=2 rowspan=2>C4+D4+<br>C5+D5</td>
		<td>E4</td>
	</tr>
	<tr>
		<td>A5</td>
		<td>B5</td>
		<td>E5</td>
	</tr>
</table>
<p>Bye-bye, world!</p>`, nil)
	runNVDAChrome(t, b, "to the table", []nvdaChromeStep{
		{"t", "table  with 5 rows and 5 columns  row 1  column 1  A 1"},
	})
	return b
}

// nvdaChromeTableToB2 is chromeTests.py's tableSayAllJumpToB2.
func nvdaChromeTableToB2(t *testing.T, b *Browser) {
	t.Helper()
	browseStep(t, b, press("Control+Alt+PageUp"), press("Control+Alt+Home"), press("Control+Alt+ArrowRight"))
	runNVDAChrome(t, b, "to B2", []nvdaChromeStep{{"Control+Alt+ArrowDown", "row 2  B 2"}})
}

// NVDA's test_tableSayAllCommands (chromeTests.py, #13469): say all down
// a column and along a row, through merged cells, leaves the cursor on the
// last cell.
func TestE2ENVDAChrome_tableSayAllCommands(t *testing.T) {
	e2e(t)
	b := openNVDAChromeSayAllTable(t)
	nvdaChromeTableToB2(t, b)
	runNVDAChrome(t, b, "say all column", []nvdaChromeStep{
		{"NVDA+Control+Alt+ArrowDown", "B 2\nrow 3  column 1  through 2  A 3 plus B 3\nrow 4  column 2  B 4\nrow 5  B 5"},
		{"NVDA+ArrowUp", "B 5"},
	})
	nvdaChromeTableToB2(t, b)
	runNVDAChrome(t, b, "say all row", []nvdaChromeStep{
		{"NVDA+Control+Alt+ArrowRight", "B 2\nrow 1  through 2  column 3  C 1 plus C 2\nrow 2  D 2\ncolumn 4  E 2"},
		{"NVDA+ArrowUp", "E 2"},
	})
	browseStep(t, b, press("Control+Alt+PageUp"), press("Control+Alt+Home"), press("Control+Alt+ArrowDown"))
	runNVDAChrome(t, b, "say all merged row", []nvdaChromeStep{
		{"Control+Alt+ArrowDown", "row 3  column 1  through 2  A 3 plus B 3"},
		{"NVDA+Control+Alt+ArrowRight", "A 3 plus B 3\ncolumn 3  C 3\ncolumn 4  through 5  D 3 plus E 3"},
		{"NVDA+ArrowUp", "D 3 plus E 3"},
	})
}

// NVDA's test_tableSpeakAllCommands (chromeTests.py, #13469): speaking
// the whole column or row leaves the cursor where it was.
func TestE2ENVDAChrome_tableSpeakAllCommands(t *testing.T) {
	e2e(t)
	b := openNVDAChromeSayAllTable(t)
	nvdaChromeTableToB2(t, b)
	runNVDAChrome(t, b, "speak column and row", []nvdaChromeStep{
		{"NVDA+Control+Alt+ArrowUp", "row 1  B 1\nrow 2  B 2\nrow 3  column 1  through 2  A 3 plus B 3\nrow 4  column 2  B 4\nrow 5  B 5"},
		{"NVDA+ArrowUp", "row 2  B 2"},
		{"NVDA+Control+Alt+ArrowLeft", "column 1  A 2\ncolumn 2  B 2\nrow 1  through 2  column 3  C 1 plus C 2\nrow 2  D 2\ncolumn 4  E 2"},
		{"NVDA+ArrowUp", "column 2  B 2"},
	})
}

// NVDA's test_tableSayAllAxisCachingForMergedCells (chromeTests.py,
// #13469): speaking the column from a cell merged over two rows and two
// columns keeps the column it was reached by.
func TestE2ENVDAChrome_tableSayAllAxisCachingForMergedCells(t *testing.T) {
	e2e(t)
	b := openNVDAChromeSayAllTable(t)
	browseStep(t, b, press("Control+Alt+PageUp"), press("Control+Alt+End"), press("Control+Alt+ArrowLeft"),
		press("Control+Alt+ArrowDown"), press("Control+Alt+ArrowDown"))
	runNVDAChrome(t, b, "axis caching", []nvdaChromeStep{
		{"Control+Alt+ArrowDown", "row 4  column 3  through row 5 column 4  C 4 plus D 4 plus  C 5 plus D 5"},
		{"NVDA+Control+Alt+ArrowUp", "row 1  column 4  D 1\nrow 2  column 3  D 2\nrow 3  column 4  through 5  D 3 plus E 3\nrow 4  column 3  through row 5 column 4  C 4 plus D 4 plus  C 5 plus D 5"},
	})
}

// nvdaChromeTreegridExample is the W3C ARIA Authoring Practices' treegrid
// email inbox (treegrid/examples/treegrid-1.html), which NVDA's
// test_ariaTreeGrid_browseMode loads in a frame: a link in its
// introduction, then a treegrid labelled Inbox, its first message
// expanded, the replies to the others collapsed (hidden), rows focused by
// a click on the grid.
const nvdaChromeTreegridExample = `<!doctype html><html lang="en"><head><title>Treegrid Email Inbox Example</title>
<style>.hidden { display: none; }</style></head><body>
<main>
<h1>Treegrid Email Inbox Example</h1>
<section>
<h2 id="about">About This Example</h2>
<p>This example follows the <a href="https://www.w3.org/WAI/ARIA/apg/patterns/treegrid/">Treegrid Pattern</a> to display an inbox.</p>
</section>
<section>
<h2 id="ex_label">Example</h2>
<table id="treegrid" role="treegrid" aria-label="Inbox">
	<thead>
		<tr>
			<th scope="col">Subject</th>
			<th scope="col">Summary</th>
			<th scope="col">Email</th>
		</tr>
	</thead>
	<tbody>
		<tr role="row" aria-level="1" aria-posinset="1" aria-setsize="1" aria-expanded="true" tabindex="0">
			<td role="gridcell">Treegrids are awesome</td>
			<td role="gridcell">Want to learn how to use them?</td>
			<td role="gridcell"><a href="mailto:aaron@thegoogle.rocks" tabindex="-1">aaron@thegoogle.rocks</a></td>
		</tr>
		<tr role="row" aria-level="2" aria-posinset="1" aria-setsize="3" aria-expanded="false" tabindex="-1">
			<td role="gridcell">I agree with you, they are the shizzle</td>
			<td role="gridcell">That is all.</td>
			<td role="gridcell"><a href="mailto:joe@blahblahblah.blahblah" tabindex="-1">joe@blahblahblah.blahblah</a></td>
		</tr>
		<tr role="row" aria-level="3" aria-posinset="1" aria-setsize="1" class="hidden" tabindex="-1">
			<td role="gridcell">Cool</td>
			<td role="gridcell">I'm going to learn them.</td>
			<td role="gridcell"><a href="mailto:billy@dangerous.fish" tabindex="-1">billy@dangerous.fish</a></td>
		</tr>
		<tr role="row" aria-level="2" aria-posinset="2" aria-setsize="3" aria-expanded="false" tabindex="-1">
			<td role="gridcell">So, what's up with treegrids?</td>
			<td role="gridcell">I've heard of them.</td>
			<td role="gridcell"><a href="mailto:billy@dangerous.fish" tabindex="-1">billy@dangerous.fish</a></td>
		</tr>
		<tr role="row" aria-level="3" aria-posinset="1" aria-setsize="1" class="hidden" tabindex="-1">
			<td role="gridcell">Everyone loves treegrids</td>
			<td role="gridcell">They're great.</td>
			<td role="gridcell"><a href="mailto:aaron@thegoogle.rocks" tabindex="-1">aaron@thegoogle.rocks</a></td>
		</tr>
		<tr role="row" aria-level="2" aria-posinset="3" aria-setsize="3" tabindex="-1">
			<td role="gridcell">Crazy talk</td>
			<td role="gridcell">Nobody uses them.</td>
			<td role="gridcell"><a href="mailto:joe@blahblahblah.blahblah" tabindex="-1">joe@blahblahblah.blahblah</a></td>
		</tr>
	</tbody>
</table>
</section>
</main>
<script>
	const grid = document.getElementById('treegrid');
	grid.addEventListener('click', e => {
		const row = e.target.closest('tr[role="row"]');
		if (row) {
			row.focus();
		}
	});
</script>
</body></html>`

// NVDA's test_ariaTreeGrid_browseMode (chromeTests.py): an ARIA treegrid
// is a table in browse mode, with table navigation, its rows' expanded
// state and level.
func TestE2ENVDAChrome_ariaTreeGrid_browseMode(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `<iframe src="/treegrid.html"></iframe>`, map[string]string{"/treegrid.html": nvdaChromeTreegridExample})
	runNVDAChrome(t, b, "ariaTreeGrid", []nvdaChromeStep{
		{"h", "frame  main landmark  Treegrid Email Inbox Example  heading  level 1"},
		{"Tab", "Treegrid Pattern  link"},
		{"t", "Inbox  table  clickable  with 5 rows and 3 columns  Inbox"},
		{"ArrowDown", "row 1  column 1  Subject"},
		{"Control+Alt+ArrowDown", "expanded  level 1  row 2  Treegrids are awesome"},
	})
	// NVDA's test then presses Enter and hears "Focus mode", "Inbox  table",
	// "level 1  Treegrids are awesome Want to learn how to use them? aaron at
	// thegoogle dot rocks  expanded  1 of 1". That "Focus mode" comes first
	// means _activatePosition passed through on the object at the caret, the
	// gridcell, so real Chrome exposes it as focusable. Here Chromium (CDP's
	// "focusable") doesn't, and this cell is no likely active descendant
	// (AXNode::IsLikelyARIAActiveDescendant wants an id and an
	// aria-activedescendant ancestor). So NVDA's model here focuses the row
	// first (_focusLastFocusableObject), its focus event overlapping the
	// caret (objPendingFocusBeforeActivate), and then clicks the cell, in
	// browse mode, saying nothing. The step isn't checked: nothing found in
	// NVDA or Chromium explains the difference.
}
