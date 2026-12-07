package session

import (
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const titleChangePage = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Home – App</title></head><body><p>Start</p><button id="b">Save</button></body></html>`

// A script changing document.title: Chromium sends NVDA no name-change event
// for the root web area (AXEventGenerator skips the tree's root; the title
// change becomes DOCUMENT_TITLE_CHANGED, unused on Windows), so neither NVDA
// nor VoiceOver says anything, in browse mode or in focus mode with nothing
// focused.
func TestE2EDocumentTitleChange(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, titleChangePage), "/")

	for i, mode := range []action.NVDAMode{action.NVDAModeBrowse, action.NVDAModeFocus} {
		browseStep(t, b, nvdaMode(mode))
		title := []string{"Settings – App", "Inbox (3) – App"}[i]
		do(t, b, js(`document.title = '`+title+`'`))
		vo, nvda := heardBoth(t, b, "", 1500*time.Millisecond)
		if len(nvda) != 0 || len(vo) != 0 {
			t.Errorf("mode %v: NVDA %q, VoiceOver %q, want nothing", mode, nvda, vo)
		}
		if got, _ := b.active.Title(); got != title {
			t.Errorf("title %q, want %q", got, title)
		}
	}
}
