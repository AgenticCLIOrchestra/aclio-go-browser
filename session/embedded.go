package session

import (
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
// coming back ("<title> document" and the cursor's line in browse mode, the
// document's text in focus mode: doctext.go).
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

// innermostApp is the innermost embedded application, dialog or object fe
// is in (or is): its role ("application", "dialog", …), or "" for none.
func innermostApp(fe *preset.FocusedElement) (string, preset.ContextItem) {
	if fe == nil || fe.Ignored {
		return "", preset.ContextItem{}
	}
	if fe.Role != nil && slices.Contains(embeddedAppRoles, *fe.Role) {
		name := ""
		if fe.Name != nil {
			name = *fe.Name
		}
		return *fe.Role, preset.ContextItem{Role: *fe.Role, Name: name}
	}
	for i := len(fe.Context) - 1; i >= 0; i-- {
		if slices.Contains(embeddedAppRoles, fe.Context[i].Role) {
			return fe.Context[i].Role, fe.Context[i]
		}
	}
	return "", preset.ContextItem{}
}

// appFocus updates NVDA's state as focus moves to fe, for an application:
// focus in one (innermost; a dialog in it is a document again) has no
// browse mode document unless NVDA+Space made it one (appBrowse), so NVDA
// passes every key to the page, as in focus mode, with no mode sound
// (nothing reports pass-through for an object outside a tree interceptor).
// Leaving it, NVDA is back in the mode it was in, silently. It reports
// whether fe is in such an application.
func appFocus(st *nvdaState, fe *preset.FocusedElement) bool {
	role, _ := innermostApp(fe)
	in := role == "application"
	switch {
	case in && !st.inApp:
		st.inApp, st.appBrowse = true, false
		st.appModeBefore, st.appAutoBefore = modeOf(st), st.auto
		st.mode, st.auto = action.NVDAModeFocus, true
	case !in && st.inApp:
		leaveApp(st)
	}
	return in && !st.appBrowse
}

// leaveApp puts NVDA back in the mode it was in before focus went into an
// application, silently.
func leaveApp(st *nvdaState) {
	if !st.inApp {
		return
	}
	st.inApp, st.appBrowse = false, false
	if m := st.appModeBefore; m == action.NVDAModeBrowse || m == action.NVDAModeFocus {
		st.mode, st.auto = m, st.appAutoBefore
	}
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
	leaveApp(a.nvda)
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	returnToDocument(a, buf)
	return "NVDA moved focus out of the application or dialog to the page's document.", nil
}
