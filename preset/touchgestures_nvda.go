package preset

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's touch screen gesture ids (source "ts", TouchInputGesture), which
// NVDASettings.Gestures binds to NVDABoundScripts: "ts:" and the gesture,
// or "ts(text):", "ts(object):" or "ts(browse):" for one touch mode
// (touchHandler.TouchMode), then the gesture's id as
// TouchInputGesture.identifiers builds it, [hold+][Nfinger_][double_]
// [edge_]action ("ts:2finger_flickRight", "ts:flickRightThenLeft",
// "ts:left_flickRight", "ts:hold+tap"), in any case and, after the source,
// its "+" parts in any order (inputCore.normalizeGestureIdentifier).

// nvdaTouchModes are touchHandler.TouchMode's values, which a "ts(mode):"
// id names.
var nvdaTouchModes = []string{"text", "object", "browse"}

// touchGestureSource is a touch gesture id's source: "ts:" or "ts(mode):".
var touchGestureSource = regexp.MustCompile(`^ts(?:\(([^)]*)\))?:`)

// IsNVDATouchGestureID reports whether Gestures key id is a touch screen
// gesture's ("ts:", "ts(object):"), known or not.
func IsNVDATouchGestureID(id string) bool {
	return touchGestureSource.MatchString(strings.ToLower(strings.TrimSpace(id)))
}

// nvdaTouchGestureIDs are the gestures the nvdaTouch action makes by
// their normalized ids (action.NVDATouchIDs, every edge's and none), with
// the edge each starts from.
var nvdaTouchGestureIDs = sync.OnceValue(func() map[string]NVDATouchGestureOf {
	m := map[string]NVDATouchGestureOf{}
	for _, g := range action.NVDATouchGestures() {
		for _, e := range append([]action.NVDATouchEdge{""}, action.NVDATouchEdges()...) {
			for _, id := range action.NVDATouchIDs(g, e) {
				m[id] = NVDATouchGestureOf{Gesture: g, Edge: e}
			}
		}
	}
	return m
})

// NVDATouchGestureOf is the gesture a touch gesture id names, and the edge
// it starts from ("" for none).
type NVDATouchGestureOf struct {
	Gesture action.NVDATouchGestureName
	Edge    action.NVDATouchEdge
}

// NVDATouchGestureID reads touch gesture id id ("ts(object):flickRight",
// "TS:hold+tap"): its touch mode ("" for every mode), its normalized id
// without the source (lower case, its "+" parts sorted: "1finger_hold+tap")
// and the gesture it names. ok is false for an id that isn't a touch
// gesture's, names a touch mode NVDA hasn't, or names a gesture the nvdaTouch
// action can't make.
func NVDATouchGestureID(id string) (mode, main string, g NVDATouchGestureOf, ok bool) {
	lower := strings.ToLower(strings.TrimSpace(id))
	m := touchGestureSource.FindStringSubmatch(lower)
	if m == nil {
		return "", "", NVDATouchGestureOf{}, false
	}
	mode = m[1]
	if strings.Contains(m[0], "(") && !slices.Contains(nvdaTouchModes, mode) {
		return "", "", NVDATouchGestureOf{}, false
	}
	parts := strings.Split(lower[len(m[0]):], "+")
	slices.Sort(parts)
	main = strings.Join(parts, "+")
	g, ok = nvdaTouchGestureIDs()[main]
	return mode, main, g, ok
}

// NormalizedNVDATouchGestureID is touch gesture id id as NVDA normalizes it:
// "ts:" or "ts(mode):" and its normalized id ("ts(object):2finger_pinchin");
// id itself, lower case, when it isn't a known one.
func NormalizedNVDATouchGestureID(id string) string {
	mode, main, _, ok := NVDATouchGestureID(id)
	if !ok {
		return strings.ToLower(strings.TrimSpace(id))
	}
	if mode != "" {
		return "ts(" + mode + "):" + main
	}
	return "ts:" + main
}

// validateNVDATouchBinding is what is wrong with touch gesture id bound to
// script, nil when nothing is; seen holds the normalized ids met so far.
func validateNVDATouchBinding(id, script string, seen map[string]string) []error {
	if _, _, _, ok := NVDATouchGestureID(id); !ok {
		var names []string
		for _, g := range action.NVDATouchGestures() {
			names = append(names, action.NVDATouchIDs(g, "")...)
		}
		return []error{fmt.Errorf("NVDASettings.Gestures: %q isn't a touch gesture the nvdaTouch action makes: \"ts:\" (or \"ts(text):\", \"ts(object):\", \"ts(browse):\") then one of %s, an edge (left, right, top, bottom) and \"_\" before its action for one from an edge (\"ts:left_flickRight\")",
			id, strings.Join(names, ", "))}
	}
	norm := NormalizedNVDATouchGestureID(id)
	if other, ok := seen[norm]; ok {
		return []error{fmt.Errorf("NVDASettings.Gestures: %q and %q are the same touch gesture", other, id)}
	}
	seen[norm] = id
	if _, ok := NVDABoundScriptOf(script); !ok {
		return []error{fmt.Errorf("NVDASettings.Gestures: %q: a touch gesture can be bound to one of NVDA's default-bound commands only (NVDABoundScripts: %s), not %q",
			id, strings.Join(nvdaBoundScriptNames(), ", "), script)}
	}
	return nil
}
