package session

import (
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+Control+Space (globalCommands' moveToParentTreeInterceptor) moves
// focus out of an embedded object or application into the document around
// it: from the focus, NVDA climbs to the first ancestor in another browse
// mode document and focuses that document's root. In Chrome the page is
// one browse mode document, frames included, but an application, a dialog
// (role application, dialog or alertdialog) or an embedded object is
// outside it (browseMode's APPLICATION_ROLES, gecko_ia2's embedded apps):
// with focus in one, NVDA focuses the page's document and speaks it as focus
// coming back ("<title> document" and the cursor's line in browse mode).
// Anywhere else there is no document around the page's, so nothing happens.

// embeddedAppRoles are the roles whose element is outside the page's browse
// mode document.
var embeddedAppRoles = []string{"application", "dialog", "alertdialog"}

// inEmbeddedApp reports whether focused element fe is in (or is) an
// application, dialog or embedded object.
func inEmbeddedApp(fe *preset.FocusedElement) bool {
	if fe == nil || fe.Ignored {
		return false
	}
	if fe.Role != nil && slices.Contains(embeddedAppRoles, *fe.Role) {
		return true
	}
	if fe.ChromeRole == "EmbeddedObject" || fe.ChromeRole == "PluginObject" { // <embed>, <object>
		return true
	}
	for _, c := range fe.Context {
		if slices.Contains(embeddedAppRoles, c.Role) {
			return true
		}
	}
	return false
}

// blurJS takes focus off the focused element, as focusing the document does.
const blurJS = `() => { const el = document.activeElement; if (el && el !== document.body) el.blur(); }`

// exitEmbedded moves focus from an embedded application to the page's
// document (NVDA+Control+Space), and returns what to report back.
func exitEmbedded(a *announcer) (string, error) {
	if a.cdp == nil || !inEmbeddedApp(a.last) {
		return "NVDA found no document around this one to move to: nothing happened, and the key didn't reach the page.", nil
	}
	if _, err := a.page.Evaluate(blurJS); err != nil {
		return "", err
	}
	a.last = nil // the document has focus now
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	returnToDocument(a, buf)
	return "NVDA moved focus out of the application or dialog to the page's document.", nil
}
