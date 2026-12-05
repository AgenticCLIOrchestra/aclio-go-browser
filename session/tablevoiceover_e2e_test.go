package session

import (
	"reflect"
	"testing"
	"time"
)

// VoiceOver on a grid: tabbing into it says the table's name, "table" and
// size, then the cell's content, its column and row headers and its
// coordinates; arrowing to the next column says the new column's header and
// the coordinates, the row's header staying unsaid; arrowing down, the new
// row's header. aria-rowcount gives the rows counted. NVDA's speech is its
// own, as before.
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
		{"Tab", []string{"People", "table", "10 rows, 3 columns", "30", "Age", "Ann", "row 2 of 10, column 2 of 3"},
			[]string{"People", "table", "30", "Ann", "row 2", "Age", "column 2"}},
		{"ArrowRight", []string{"Oslo", "City", "row 2 of 10, column 3 of 3"}, []string{"Oslo", "City", "column 3"}},
		{"ArrowDown", []string{"Rome", "Bob", "row 3 of 10, column 3 of 3"}, []string{"Rome", "Bob", "row 3"}},
		{"ArrowLeft", []string{"41", "Age", "row 3 of 10, column 2 of 3"}, []string{"41", "Age", "column 2"}},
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
}
