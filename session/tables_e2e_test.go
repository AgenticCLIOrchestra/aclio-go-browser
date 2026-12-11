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
		{"ArrowDown", []string{"Ann", "row 3", "Score", "column 2", "3"}},
		{"ArrowDown", []string{"Score", "column 3", "4"}},
		{"ArrowDown", []string{"out of table", "After"}},
		{"ArrowUp", []string{"table", "with 3 rows and 3 columns", "Ann", "row 3", "Score", "column 3", "4"}},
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
		{"Control+Alt+ArrowLeft", []string{"Score", "column 2", "3"}},
		{"Control+Alt+ArrowLeft", []string{"row 2", "through 3", "Name", "column 1", "Ann"}},
		// NVDA looks for the cell it started on at row 3 (where the movement
		// along the row began), where Ann doesn't start: it raises "Unable
		// to find current cell", having said only this.
		{"Control+Alt+ArrowLeft", []string{"Edge of table"}},
		{"Control+Alt+PageUp", []string{"row 1", "Name"}},
		{"Control+Alt+ArrowRight", []string{"column 2", "through 3", "Score"}},
		{"Control+Alt+ArrowDown", []string{"Ann", "row 2", "Score", "column 2", "1"}},
		{"Control+Alt+End", []string{"Score", "column 3", "2"}},
		{"Control+Alt+PageDown", []string{"Ann", "row 3", "4"}},
		// Row 1, column 3 is Score's, which starts in column 2: NVDA's exact
		// lookup misses it and walks down, so it reads from "2".
		{"NVDA+Control+Alt+ArrowUp", []string{"Ann", "row 2", "2", "Ann", "row 3", "4"}},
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
	// level. F skips it.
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
		{"ArrowDown", []string{"table", "with 4 rows and 2 columns", "Files", "row 1", "column 1", "Name"}},
		{"ArrowDown", []string{"column 2", "Size"}},
		{"ArrowDown", []string{"expanded", "level 1", "row 2", "Name", "column 1", "src"}},
		{"ArrowDown", []string{"Size", "column 2", "4 KB"}},
		{"ArrowDown", []string{"level 2", "row 3", "Name", "column 1", "lib"}},
		{"Control+Alt+ArrowRight", []string{"Size", "column 2", "2 KB"}},
		{"Control+Alt+ArrowDown", []string{"collapsed", "level 1", "row 4", "1 KB"}},
		{"Control+Alt+ArrowUp", []string{"level 2", "row 3", "2 KB"}},
		{"Control+End", []string{"out of table", "After"}},
		{"Shift+t", []string{"Files", "table", "with 4 rows and 2 columns", "row 1", "column 1", "Name"}},
		{"f", []string{"no next form field"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("treegrid, %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}
