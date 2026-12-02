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
	// With headers off and no coordinates, a cell is read as its text.
	s := preset.NVDADefaults()
	s.ReportTableHeaders, s.ReportTableCellCoords = preset.NVDATableHeadersOff, false
	SetNVDASettings(b, &s)
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"3"}) {
		t.Errorf("headers and coordinates off: NVDA %q, want 3", nvda)
	}
}
