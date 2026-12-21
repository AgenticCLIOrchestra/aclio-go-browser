package session

import (
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The braille display (preset's VoiceOverBraille): a line shown from its
// start, panned along by the chords, nothing with it off.
func TestVOBraillePanned(t *testing.T) {
	left, _ := voBrailleChordOf("d+Space")
	right, _ := voBrailleChordOf("k+Space")
	lcmd, _ := voBrailleCommandOf(left)
	rcmd, _ := voBrailleCommandOf(right)
	if lcmd.kind != voBraillePan || rcmd.kind != voBraillePan {
		t.Fatalf("d+Space %+v, k+Space %+v: want the pan commands", lcmd, rcmd)
	}

	off := &announcer{}
	voShowBraille(off, "Okay button")
	if len(off.said) != 0 {
		t.Errorf("display off: shown %+v, want nothing", off.said)
	}

	a := &announcer{brailleOut: true}
	if got := voBraillePanned(a, right, rcmd); !strings.Contains(got, "shows nothing yet") || len(a.said) != 0 {
		t.Errorf("nothing shown: %q, %+v", got, a.said)
	}
	line := strings.Repeat("x", preset.VoiceOverBrailleCells) + " end"
	voShowBraille(a, line)
	want := preset.Announcement{Text: strings.Repeat("x", preset.VoiceOverBrailleCells), Braille: true}
	if len(a.said) != 1 || a.said[0] != want {
		t.Fatalf("shown %+v, want %+v", a.said, want)
	}
	a.said = nil
	if got := voBraillePanned(a, left, lcmd); !strings.Contains(got, "already shows the start") || len(a.said) != 0 {
		t.Errorf("pan left at the start: %q, %+v", got, a.said)
	}
	if got := voBraillePanned(a, right, rcmd); !strings.Contains(got, "panned to cells 41-44 of the line's 44") || len(a.said) != 1 || a.said[0].Text != " end" || !a.said[0].Braille || a.said[0].VoiceOver || a.said[0].NVDA {
		t.Errorf("pan right: %q, %+v", got, a.said)
	}
	if got := voBraillePanned(a, right, rcmd); !strings.Contains(got, "already shows the end") {
		t.Errorf("pan right at the end: %q", got)
	}
	a.said = nil
	if got := voBraillePanned(a, left, lcmd); !strings.Contains(got, "panned to cells 1-40") || len(a.said) != 1 {
		t.Errorf("pan left: %q, %+v", got, a.said)
	}
}
