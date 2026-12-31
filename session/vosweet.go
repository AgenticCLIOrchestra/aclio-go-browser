package session

import (
	"encoding/json"
	"slices"
	"strings"
)

// VoiceOver's sweet spot on page load, from Apple's VoiceOver guides:
//
//   - 10.7, Appendix B, Web › Page Loading
//     (https://help.apple.com/voiceover/info/guide/10.7/English.lproj/_1126.html):
//     the page-loading option will "position the VoiceOver cursor on the
//     first item or the sweet spot (if one exists) in the webpage when the
//     webpage opens", and with "Automatically speak the webpage" "If you set
//     a sweet spot on the page, VoiceOver starts reading from the sweet
//     spot"; Chapter 6 (_1134.html) says the same.
//   - 10.11, web spots (https://help.apple.com/voiceover/info/guide/10.11/en.lproj/vo27959.html):
//     "have the VoiceOver cursor focused on the sweet spot when a webpage
//     opens", and when VoiceOver "can't locate a web spot that previously
//     existed on the page, it creates a new one that closely matches the
//     original one".
//
// The current Web › General page
// (https://support.apple.com/guide/voiceover/general-tab-cpvouwebpageloading/mac)
// no longer mentions the sweet spot: medium confidence. Apple doesn't say
// what VoiceOver says as its cursor lands there; it is said as the cursor
// says the item (low confidence). The cursor goes there whatever the
// Initial position setting, without moving focus (NVDA hears nothing of
// it).
//
// A reload, or another page and Back, makes a new document whose nodes
// have new backendDOMNodeIds, so the sweet spot is also kept by its place
// in the DOM (voSpotKeyJS: the nearest element with an id, then the tag
// and nth-of-type of each element below it, as announcerJS's regionKey
// names a live region, and the text node's place among its parent's), by
// which voSweetSpot finds it again. A node in a frame or a shadow root has
// no such key: the sweet spot there lasts only as long as its document.

// voSpotKeyJS is the place of the node it is called on in its document
// (JSON, a voSpotKey), "" for a node in a frame or a shadow root.
const voSpotKeyJS = `function () {
  if (window !== window.top || !this.isConnected || this.getRootNode() !== document) return '';
  const key = { id: '', path: [], text: -1 };
  let el = this;
  if (this.nodeType === 3) {
    el = this.parentElement;
    if (!el) return '';
    let k = 0;
    for (let c = el.firstChild; c && c !== this; c = c.nextSibling) if (c.nodeType === 3) k++;
    key.text = k;
  } else if (this.nodeType !== 1) {
    return '';
  }
  for (let x = el; x; x = x.parentElement) {
    if (x.id && document.getElementById(x.id) === x) { key.id = x.id; break; }
    let i = 1;
    for (let s = x.previousElementSibling; s; s = s.previousElementSibling) if (s.tagName === x.tagName) i++;
    key.path.unshift([x.tagName, i]);
  }
  return JSON.stringify(key);
}`

// voSpotFindJS finds the node a voSpotKey (its argument) names in the
// document, null when there is none.
const voSpotFindJS = `(key => {
  let x = key.id ? document.getElementById(key.id) : null;
  if (key.id && !x) return null;
  let i = 0;
  if (!x) {
    x = document.documentElement;
    if (!x || !key.path.length || key.path[0][0] !== x.tagName) return null;
    i = 1;
  }
  for (; x && i < key.path.length; i++) {
    const [tag, nth] = key.path[i];
    let k = 0, found = null;
    for (let c = x.firstElementChild; c; c = c.nextElementSibling) if (c.tagName === tag && ++k === nth) { found = c; break; }
    x = found;
  }
  if (!x || key.text < 0) return x;
  let k = 0;
  for (let c = x.firstChild; c; c = c.nextSibling) if (c.nodeType === 3 && k++ === key.text) return c;
  return null;
})`

// voSpotKeyOf is the place in its document of buf's node n (voSpotKeyJS),
// "" when it has none.
func voSpotKeyOf(a *announcer, buf *vbuf, n int) string {
	var key string
	if callOnNode(a, buf, n, voSpotKeyJS, &key) != nil {
		return ""
	}
	return key
}

// voSpotByKey is the backendDOMNodeId of the node key (voSpotKeyJS) names
// in a's document, 0 for none.
func voSpotByKey(a *announcer, key string) int {
	if key == "" || !json.Valid([]byte(key)) {
		return 0
	}
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression": voSpotFindJS + "(" + key + ")", "objectGroup": reportGroup,
	}, &res) != nil || res.Result.ObjectID == "" {
		return 0
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": res.Result.ObjectID}, &desc) != nil {
		return 0
	}
	return desc.Node.BackendNodeID
}

// voSetSweetKey keeps key as the place of the sweet spot of a's tab and
// url ("" forgets it).
func voSetSweetKey(a *announcer, url, key string) {
	if key == "" {
		if a.vo.sweetKeys != nil {
			delete(a.vo.sweetKeys[a.page], url)
		}
		return
	}
	if a.vo.sweetKeys == nil {
		a.vo.sweetKeys = map[any]map[string]string{}
	}
	if a.vo.sweetKeys[a.page] == nil {
		a.vo.sweetKeys[a.page] = map[string]string{}
	}
	a.vo.sweetKeys[a.page][url] = key
}

// voSweetSpot is t's node of the sweet spot set for a's tab and URL, -1
// for none or one VoiceOver can't find. One kept from an earlier document
// of the URL is found again by its place (voSpotByKey), and the sweet spot
// and its web spot become the node found there.
func voSweetSpot(a *announcer, t *voTree) int {
	_, sweet := voUserSpots(a)
	if sweet == 0 {
		return -1
	}
	if n, ok := t.byBackend[sweet]; ok {
		return n
	}
	url, _, _ := strings.Cut(a.page.URL(), "#")
	id := voSpotByKey(a, a.vo.sweetKeys[a.page][url])
	n, ok := t.byBackend[id]
	if id == 0 || !ok {
		return -1
	}
	a.vo.sweet[a.page][url] = id
	if a.vo.spots != nil && a.vo.spots[a.page] != nil {
		spots := a.vo.spots[a.page][url]
		if i := slices.Index(spots, sweet); i >= 0 {
			spots[i] = id
		} else if !slices.Contains(spots, id) {
			a.vo.spots[a.page][url] = append(spots, id)
		}
	}
	return n
}

// voPageLoadSweet puts cur on node n (the sweet spot, found in t by
// voSweetSpot) of a's new document, after its title and "web content"
// (voPageLoad), and says it; with autoSpeak, VoiceOver reads from there to
// the end, its cursor ending on the last item. It reports false, doing
// nothing, when n is not among t's items.
func voPageLoadSweet(a *announcer, cur *voCursor, t *voTree, n int) bool {
	if t == nil || n < 0 {
		return false
	}
	all := voFlat(t, t.root, nil)
	i := slices.Index(all, n)
	if i < 0 {
		return false
	}
	scroll := voScrollReader(a, t)
	if !a.voLoad.autoSpeak {
		voSetItem(cur, t, n)
		cur.cell = voCellPlace(a, t, n)
		voGroupCrossing(a, t, -1, n, false)
		voSayItem(a, t, n, voSpeak(a, t, n))
		scroll(n)
		return true
	}
	start := len(a.said)
	for _, it := range all[i:] {
		voSayItem(a, t, it, voSpeak(a, t, it))
		scroll(it) // the cursor moves onto each item as it reads it
	}
	voNoteReading(a, t, all[i:], start) // fast forward and rewind go on from it (vosection.go)
	voSetItem(cur, t, all[len(all)-1])
	voReadingMoved(a, cur, t) // cut off in the batch, it goes back (vosection.go)
	return true
}
