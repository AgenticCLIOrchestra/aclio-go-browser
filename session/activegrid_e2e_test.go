package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// activeGridPage is a grid (or tree grid) keeping DOM focus, its active row
// or cell set with aria-activedescendant: the arrows move it down and up
// the rows, Right into the cells and along them, Left back out to the row.
// Its rows are named by their first cell. active is the active descendant
// it starts with.
func activeGridPage(role, active string) string {
	return `document.body.innerHTML = '<main><div role="` + role + `" tabindex="0" id="g" aria-label="Scheduled exports" aria-activedescendant="` + active + `">'
		+ '<div role="rowgroup"><div role="row"><span role="columnheader" aria-sort="ascending">Name</span><span role="columnheader">Recipients</span><span role="columnheader">Format</span></div></div>'
		+ '<div role="rowgroup">'
		+ '<div role="row" id="r0" aria-labelledby="r0c0"><span role="gridcell" id="r0c0">Weekly revenue</span><span role="gridcell" id="r0c1">3 people</span><span role="gridcell" id="r0c2">CSV</span></div>'
		+ '<div role="row" id="r1" aria-labelledby="r1c0"><span role="gridcell" id="r1c0">Monthly costs</span><span role="gridcell" id="r1c1">1 person</span><span role="gridcell" id="r1c2">PDF</span></div>'
		+ '<div role="row" id="r2" aria-labelledby="r2c0"><span role="gridcell" id="r2c0">Quarterly board pack</span><span role="gridcell" id="r2c1">12 people</span><span role="gridcell" id="r2c2">PDF</span></div>'
		+ '</div></div></main>';
		window.escapes = 0;
		const g = document.getElementById('g');
		let r = 0, c = -1;
		g.addEventListener('keydown', e => {
			if (e.key === 'Escape') { window.escapes++; return; }
			if (e.key === 'ArrowDown') r = Math.min(r + 1, 2);
			else if (e.key === 'ArrowUp') r = Math.max(r - 1, 0);
			else if (e.key === 'ArrowRight') c = Math.min(c + 1, 2);
			else if (e.key === 'ArrowLeft') c = Math.max(c - 1, -1);
			else return;
			e.preventDefault();
			g.setAttribute('aria-activedescendant', c < 0 ? 'r' + r : 'r' + r + 'c' + c);
		});`
}

// Tab into a grid whose active descendant is a row switches NVDA to focus
// mode, as its focus object, the row, is always passed through
// (ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES), and the arrows reach the grid:
// NVDA reads the active row or cell, not the browse mode cursor's line.
// Escape on an active cell reaches the page, NVDA staying in focus mode.
func TestE2ENVDAActiveDescendantGridPassThrough(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	browseStep(t, b, js(activeGridPage("grid", "r0")), nvdaMode(action.NVDAModeBrowse))
	nvda, _, _ := browseStep(t, b, press("Tab"))
	if want := []string{"(sound: focus mode)", "main landmark", "Scheduled exports", "table", "Weekly revenue", "row"}; NVDAMode(b) != action.NVDAModeFocus || !reflect.DeepEqual(nvda, want) {
		t.Fatalf("Tab: mode %q, NVDA %q, want %q", NVDAMode(b), nvda, want)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"Monthly costs", "row"}},
		{"ArrowDown", []string{"Quarterly board pack", "row"}},
		// "row 4": the rows (in a rowgroup, so with no table to NVDA) said no
		// row number, so the first cell says its own (speech.getPropertiesSpeech
		// with no row number spoken before in the table). The issue's recording
		// left it out, NVDA having said row 4 before it.
		{"ArrowRight", []string{"Quarterly board pack", "row 4", "Name", "column 1"}},
		{"ArrowRight", []string{"12 people", "Recipients", "column 2"}},
		{"ArrowUp", []string{"1 person", "row 3"}},
		{"ArrowUp", []string{"3 people", "row 2"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); NVDAMode(b) != action.NVDAModeFocus || !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: mode %q, NVDA %q, want %q", c.key, NVDAMode(b), nvda, c.want)
		}
	}
	nvda, _, _ = browseStep(t, b, press("Escape"))
	if v, _ := b.active.Evaluate(`() => String(window.escapes)`); NVDAMode(b) != action.NVDAModeFocus || v != "1" || slices.Contains(nvda, "(sound: browse mode)") {
		t.Errorf("Escape on an active cell: mode %q, escapes %v, NVDA %q", NVDAMode(b), v, nvda)
	}

	// A tree grid's active row, a tree view item to NVDA, switches too.
	browseStep(t, b, js(activeGridPage("treegrid", "r1")), nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Tab")); NVDAMode(b) != action.NVDAModeFocus || len(nvda) == 0 || nvda[0] != "(sound: focus mode)" {
		t.Errorf("Tab into a tree grid: mode %q, NVDA %q", NVDAMode(b), nvda)
	}

	// A grid whose active descendant is missing stays in browse mode, as
	// Chromium's focus stays on the grid, a table.
	browseStep(t, b, js(activeGridPage("grid", "nowhere")), nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Tab")); NVDAMode(b) != action.NVDAModeBrowse || slices.Contains(nvda, "(sound: focus mode)") {
		t.Errorf("Tab into a grid with a missing active descendant: mode %q, NVDA %q", NVDAMode(b), nvda)
	}

	// The active descendant moving by script in browse mode: Chromium's
	// focus event for the new row, which NVDA switches on.
	if nvda, _, _ := browseStep(t, b, js(`document.getElementById('g').setAttribute('aria-activedescendant', 'r2')`)); NVDAMode(b) != action.NVDAModeFocus || len(nvda) == 0 || nvda[0] != "(sound: focus mode)" {
		t.Errorf("active descendant set in browse mode: mode %q, NVDA %q", NVDAMode(b), nvda)
	}
}

// Alt+ArrowDown in browse mode on a tree grid whose active row is collapsed:
// NVDA focuses the grid, and its focus object, the active row, is collapsed
// (_collapseOrExpandControl_scriptHelper reads api.getFocusObject().states),
// so it switches to focus mode while the page gets the key.
func TestE2ENVDAExpandActiveDescendantRow(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	browseStep(t, b, js(`document.body.innerHTML = '<main><p>Files</p><div role="treegrid" tabindex="0" id="g" aria-label="Folders" aria-activedescendant="r0">'
		+ '<div role="row" id="r0" aria-level="1" aria-expanded="false"><span role="gridcell">Reports</span></div>'
		+ '<div role="row" id="r1" aria-level="1" aria-expanded="false"><span role="gridcell">Archive</span></div></div></main>';
		window.alts = 0;
		document.getElementById('g').addEventListener('keydown', e => {
			if (e.altKey && e.key === 'ArrowDown') { window.alts++; e.preventDefault(); document.getElementById('r0').setAttribute('aria-expanded', 'true'); }
		});`), nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browseStep(t, b, press("t"))
	nvda, _, _ := browseStep(t, b, press("Alt+ArrowDown"))
	if v, _ := b.active.Evaluate(`() => String(window.alts)`); NVDAMode(b) != action.NVDAModeFocus || v != "1" || len(nvda) == 0 || nvda[0] != "(sound: focus mode)" {
		t.Errorf("Alt+ArrowDown on a collapsed active row: mode %q, alts %v, NVDA %q", NVDAMode(b), v, nvda)
	}
}
