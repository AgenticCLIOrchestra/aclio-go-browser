package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// A rich text editor (contenteditable) in focus mode is read through its
// fields, as NVDA reads Chromium's: by line the list, its items' bullets
// and the link are announced, a paragraph's margin is no blank line; by
// character entering and leaving the link is said.
func TestE2ERichEditor(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Editor</title>
<div contenteditable="true" aria-label="Body" role="textbox" aria-multiline="true">
<h2>Notes</h2>
<p>See <a href="#x">the docs</a> now</p>
<ul><li>One</li><li>Two</li></ul>
<p>End</p>
</div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, press("Tab"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"See", "same page", "link", "the docs", "now"}},
		{"ArrowRight", []string{"e"}},
		{"ArrowRight", []string{"e"}},
		{"ArrowRight", []string{"space"}},
		{"ArrowRight", []string{"same page", "link", "t"}},
		{"ArrowLeft", []string{"out of link", "space"}},
		{"ArrowDown", []string{"list", "with 2 items", "bullet", "One"}},
		{"ArrowDown", []string{"bullet", "Two"}},
		{"ArrowDown", []string{"out of list", "End"}},
		{"ArrowUp", []string{"list", "with 2 items", "bullet", "Two"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
