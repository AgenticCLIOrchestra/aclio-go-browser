package session

import (
	"strings"
	"sync"

	"github.com/mxschmitt/playwright-go"
)

// A document's own language, for text no lang attribute covers, as Blink
// gives its root (AXObject::Language): the <html> element's lang (a lang
// attribute like any), else the document's content language (its
// Document::ContentLanguage: the Content-Language header, overridden by a
// <meta http-equiv=content-language>, the last one), its first, else the
// browser's first accept language (navigator.languages, "en-US"). Each
// document has its own: an iframe's is its document's, not the page's.

// firstLanguage is the first language of a Content-Language value ("de,
// en" is "de"), "" for none.
func firstLanguage(v string) string {
	first, _, _ := strings.Cut(v, ",")
	return strings.TrimSpace(first)
}

// listenContentLangs records into langs, by URL, each document response's
// Content-Language header (its first language) from ctx, which Blink takes
// as the document's language when it has no lang. Headers() needs no round
// trip, so the handler doesn't hold up Playwright's events.
func listenContentLangs(langs *sync.Map, ctx playwright.BrowserContext) {
	ctx.OnResponse(func(r playwright.Response) {
		if r.Request().ResourceType() != "document" {
			return
		}
		if v := firstLanguage(r.Headers()["content-language"]); v != "" {
			langs.Store(r.URL(), v)
		} else {
			langs.Delete(r.URL())
		}
	})
}

// contentLangsOf looks up a document's Content-Language header (its first
// language) by URL in a's record of responses, "" for none or without a.
func contentLangsOf(a *announcer) func(url string) string {
	return func(url string) string {
		if a == nil || a.contentLangs == nil {
			return ""
		}
		if v, ok := a.contentLangs.Load(url); ok {
			return v.(string)
		}
		return ""
	}
}

// docLanguage is a document's language for text no lang covers: its last
// <meta http-equiv=content-language>'s first language (meta), else its
// Content-Language header's (header), else the browser's accept language.
func docLanguage(meta, header, accept string) string {
	for _, v := range []string{meta, header, accept} {
		if v != "" {
			return normalizeLang(v)
		}
	}
	return ""
}
