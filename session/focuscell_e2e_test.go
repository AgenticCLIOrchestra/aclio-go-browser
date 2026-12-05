package session

import (
	"reflect"
	"testing"
)

// focusCellPage is a data table of buttons, with column and row headers,
// and an ARIA grid whose cells take focus by a roving tabindex.
const focusCellPage = `<!doctype html><title>Cells</title>
<table>
  <caption>People</caption>
  <tr><th>Name</th><th>Action</th></tr>
  <tr><th>Alice</th><td><button>Edit</button></td></tr>
  <tr><th>Bob</th><td><button>Edit</button></td></tr>
</table>
<div role="grid" aria-label="Mail">
  <div role="row"><span role="columnheader">From</span><span role="columnheader">Subject</span></div>
  <div role="row"><span role="gridcell" tabindex="0">Ann</span><span role="gridcell" tabindex="-1">Hello</span></div>
</div>
<script>
const cells = [...document.querySelectorAll('[role=gridcell]')];
document.querySelector('[role=grid]').addEventListener('keydown', (e) => {
  const i = cells.indexOf(e.target);
  const to = { ArrowRight: i + 1, ArrowLeft: i - 1 }[e.key];
  if (to !== undefined && cells[to]) {
    e.target.tabIndex = -1; cells[to].tabIndex = 0; cells[to].focus(); e.preventDefault();
  }
});
</script>`

// In focus mode, NVDA says a table cell's row and column, with their
// headers, as focus enters it (an unnamed cell around a button is a focus
// ancestor it presents) or lands on it, each only when it changed.
// VoiceOver says what it said before.
func TestE2EFocusTableCells(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, focusCellPage), "/")
	for _, c := range []struct {
		key      string
		nvda, vo []string
	}{
		// The cell around the button is named by its content, as Chromium
		// names a cell and gives NVDA that name.
		{"Tab", []string{"People", "table", "Edit", "Alice", "row 2", "Action", "column 2", "Edit", "button"}, []string{"People", "table", "Edit", "button"}},
		// Down a row, in the same column: the row alone.
		{"Tab", []string{"Edit", "Bob", "row 3", "Edit", "button"}, []string{"Edit", "button"}},
		{"Tab", []string{"Mail", "table", "Ann", "row 2", "From", "column 1"}, []string{"Mail", "grid", "Ann"}},
		// Right, in the same row: the column alone.
		{"ArrowRight", []string{"Hello", "Subject", "column 2"}, []string{"Hello"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: NVDA %q, VoiceOver %q; want NVDA %q, VoiceOver %q", c.key, nvda, vo, c.nvda, c.vo)
		}
	}
}
