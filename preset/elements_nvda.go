package preset

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDAElementsListLabel is how NVDA's Elements List (NVDA+F7) labels f, an
// element of kind ("link", "heading", "formField", "button" or "landmark"),
// whose text in the virtual buffer is content, in locale loc
// (TextInfoQuickNavItem._getLabelForProperties) under settings s (nil for
// NVDA's defaults), its parts joined by "; ":
//   - heading: its text;
//   - landmark: its name and landmark word ("Primary; navigation"); a
//     DPUB landmark (doc-chapter, …) or a named region, which have no
//     landmark word (aria.landmarkRoles has no region), its name alone
//     ("One", "Sales");
//   - link and button: its text, else its name, else "Unlabeled", and its
//     states ("terms; visited");
//   - formField: a button's text (else name, else "Unlabeled"), role and
//     states ("Go; button"); any other field's name (else "Unlabeled"),
//     role, states and text ("Query; edit; cats").
func NVDAElementsListLabel(loc *nvdalocale.Locale, s *NVDASettings, kind string, f BrowseField, content string) string {
	content = strings.TrimSpace(content)
	if kind == "heading" {
		return content
	}
	e := browseElement(f)
	r := roleOfNVDA(e)
	var parts []string
	switch kind {
	case "landmark":
		word := strings.TrimSuffix(r.label, " landmark")
		switch {
		case r == nvdaBareLandmark:
			// A DPUB landmark (doc-chapter, …) has no landmark attribute,
			// so aria.landmarkRoles.get(None) adds nothing: its name alone.
			word = ""
		case r.kind == "LANDMARK":
			word = nvdalocale.T(loc, "aria", word)
		case f.Role == "form": // named or not
			word = nvdalocale.T(loc, "aria", "form")
		default:
			// A named region: aria.landmarkRoles has no region, so NVDA
			// sets no landmark attribute and lists its name alone.
			word = ""
		}
		parts = []string{f.Name, word}
	default:
		unlabeled := nvdalocale.T(loc, "", "Unlabeled")
		states := strings.Join(stateWordsNVDA(loc, settingsOrDefaults(s), e, r, nvdaFocus), " ")
		first := func(s ...string) string {
			for _, x := range s {
				if x != "" {
					return x
				}
			}
			return ""
		}
		role := roleLabelNVDA(loc, r)
		switch {
		case kind == "formField" && slices.Contains([]string{"BUTTON", "TOGGLEBUTTON", "MENUBUTTON"}, behaviourKindNVDA(e, r)):
			// A button-like control, its name its content (behaviourKindNVDA).
			parts = []string{first(content, f.Name, unlabeled), role, states}
		case kind == "formField":
			parts = []string{first(f.Name, unlabeled), role, states, content}
		default: // link, button
			parts = []string{first(content, f.Name, unlabeled), states}
		}
	}
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return content
	}
	return strings.Join(kept, "; ")
}
