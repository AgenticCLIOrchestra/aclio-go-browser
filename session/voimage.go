package session

import (
	"net/url"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

// Chrome's image annotation, as VoiceOver hears it. With a screen reader
// running, Chromium's renderer always runs AXImageAnnotator
// (content/renderer/accessibility/annotations/ax_annotators_manager.cc,
// ax_image_annotator.cc), Google's image descriptions off (the default)
// or not. An image qualifies when it isn't ignored, its name is blank or
// trivial (voImageNameTrivial) but not alt="", its box is at least 16x16 CSS
// px (kMinImageAnnotationWidth/Height), its document's origin has the scheme
// http, https, file or data (SecurityOrigin::Protocol(): an opaque origin,
// as a data: document or a sandboxed frame has, has none), and it has a src.
// It is eligible or silently eligible whatever links or documents hold it.
// A link (unless named by aria-label) or document that holds exactly one
// image (voInnerImage, FindExactlyOneInnerImageInMaxDepthThree) that
// qualifies has the image's status too, as Chrome sets it on the container
// (AddImageAnnotationsForNode's dst). The first image to qualify in a frame
// (RenderAccessibility's first_unlabeled_image_id_) is
// preset.VoiceOverImageEligible and keeps the slot for good, even when it
// later gets alt text or goes (voImageSlots); every other one is
// preset.VoiceOverImageSilentlyEligible. CDP's tree (Blink's computed name)
// doesn't carry the browser side's augmentation, so the session adds it to
// each reader's view of the page. VoiceOver's: its tree (buildVoTree), its
// buffers (voBuf, voFindBuf) and the elements it reads (voLabelled,
// voElementWith). NVDA's, as Chrome on Windows gives it: its buffer
// (nvdaImages, for every buildVbuf) and the focused element it reads
// (nvdaImageFocused). Both have the same status and name (Chrome's prompt
// for an eligible node, AXPlatformNodeBase::GetName, which looks at the
// status alone, so a link with it too); NVDA's role text is the IA2
// roledescription attribute Chrome gives a kImage node alone
// (GetRoleDescriptionFromImageAnnotationStatusOrFromAttribute), so a link
// stays a link (preset.NVDAUnlabeledImageRoleIn).

// voImageMinSize is Chrome's kMinImageAnnotationWidth and Height, in CSS px.
const voImageMinSize = 16

// voImageSchemes are the origin schemes Chrome annotates images in.
var voImageSchemes = map[string]bool{"http": true, "https": true, "file": true, "data": true}

// voImageStopwords are Chromium's image stopwords (voImageStopwordList).
var voImageStopwords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(voImageStopwordList) {
		m[w] = true
	}
	return m
}()

// voImageStopword is Chromium's AXImageStopwords::IsImageStopword: a word of
// 2 or fewer codepoints, all in Basic Latin, Latin-1 Supplement, Latin
// Extended-A or Devanagari, or a word of the list, case folded.
func voImageStopword(word string) bool {
	if word == "" {
		return true
	}
	w := strings.ToLower(word)
	n, supported := 0, true
	for _, r := range w {
		n++
		if !(r <= 0x17F || r >= 0x900 && r <= 0x97F) {
			supported = false
		}
	}
	if supported && n <= 2 {
		return true
	}
	return voImageStopwords[w]
}

// voImageSeparators are the characters Chromium splits an image name on
// (GetLengthAfterRemovingStopwords): ASCII digits, the listed punctuation
// and the space.
const voImageSeparators = "0123456789`~!@#$%^&*()[]{}\\|;:'\",.<>?/-_=+ "

// voImageNameTrivial reports whether an image named name counts as
// unlabeled to Chrome (AXImageAnnotator's ImageNameHasMostlyStopwords):
// split into words on voImageSeparators, with the stopwords dropped, fewer
// than 3 codepoints are left. A blank name is trivial: "the", "Logo" and
// "a1b" are; "IMG_2041.jpg" ("img" is no stopword), "Graphic", "Which" and
// "Red apple" aren't.
func voImageNameTrivial(name string) bool {
	left := 0
	for _, w := range strings.FieldsFunc(name, func(r rune) bool { return r < 0x80 && strings.ContainsRune(voImageSeparators, r) }) {
		w = strings.Trim(w, " \t\n\r\f\v")
		if voImageStopword(w) {
			continue
		}
		left += len([]rune(w))
	}
	return left < 3
}

// voImageFacts is what Chrome's eligibility needs of an image element that
// the accessibility tree doesn't give: its src, its box, whether its alt is
// explicitly empty, its document's origin (the window's origin, which a
// srcdoc or about:blank frame inherits from its parent: "null" for an opaque
// one).
type voImageFacts struct {
	Src      string  `json:"src"`
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
	EmptyAlt bool    `json:"emptyAlt"`
	Origin   string  `json:"origin"`
}

// voImageFactJS is a JavaScript function expression reading voImageFacts of
// an element (null when it isn't one).
const voImageFactJS = `el => {
  if (!el || el.nodeType !== 1) return null;
  const r = el.getBoundingClientRect();
  const src = el.currentSrc || (el.getAttribute('src') ? el.src : '') || '';
  let origin = '';
  try { origin = el.ownerDocument && el.ownerDocument.defaultView ? el.ownerDocument.defaultView.origin : ''; } catch (e) {}
  return {src: src, width: r.width, height: r.height, emptyAlt: el.getAttribute('alt') === '', origin: origin};
}`

// voImageFactsMany reads voImageFacts of the elements with backendDOMNodeIds
// ids, by id; an element that can't be read is left out. They come from one
// DOMSnapshot.captureSnapshot (src, alt and layout bounds of every frame's
// nodes) and one Page.getFrameTree (each frame's origin); what the snapshot
// lacks is read by voImageFactsEach.
func voImageFactsMany(a *announcer, ids []int) map[int]voImageFacts {
	out := map[int]voImageFacts{}
	if a == nil || a.cdp == nil || len(ids) == 0 {
		return out
	}
	rest := ids
	if snap := voImageSnapshot(a); snap != nil {
		rest = nil
		for _, id := range ids {
			if f, ok := snap[id]; ok {
				out[id] = f
			} else {
				rest = append(rest, id)
			}
		}
	}
	for id, f := range voImageFactsEach(a, rest) {
		out[id] = f
	}
	return out
}

// voSnapshotReply is the part of DOMSnapshot.captureSnapshot's reply that
// voImageSnapshotFacts reads. Each documents[].frameId is an index into
// Strings, a number on the wire, as documentURL and title are.
type voSnapshotReply struct {
	Documents []struct {
		FrameID int `json:"frameId"`
		Nodes   struct {
			NodeName         []int   `json:"nodeName"`
			BackendNodeID    []int   `json:"backendNodeId"`
			Attributes       [][]int `json:"attributes"`
			CurrentSourceURL struct {
				Index []int `json:"index"`
				Value []int `json:"value"`
			} `json:"currentSourceURL"`
		} `json:"nodes"`
		Layout struct {
			NodeIndex []int       `json:"nodeIndex"`
			Bounds    [][]float64 `json:"bounds"`
		} `json:"layout"`
	} `json:"documents"`
	Strings []string `json:"strings"`
}

// voFrameTree is Page.getFrameTree's frame tree.
type voFrameTree struct {
	Frame struct {
		ID             string `json:"id"`
		URL            string `json:"url"`
		SecurityOrigin string `json:"securityOrigin"`
	} `json:"frame"`
	ChildFrames []voFrameTree `json:"childFrames"`
}

// voFrameOrigins is the security origin of every frame of t that reports one,
// by frame id. An about:blank or about:srcdoc frame reports none (an empty
// host, "://"), sandboxed or not, and the frame tree can't tell the two apart
// (a sandboxed one's origin is opaque, an unsandboxed one's is its parent's),
// so such a frame is left out and its images are read from the page itself.
func voFrameOrigins(t voFrameTree) map[string]string {
	origins := map[string]string{}
	var walk func(voFrameTree)
	walk = func(t voFrameTree) {
		if o := t.Frame.SecurityOrigin; o != "" && o != "://" {
			origins[t.Frame.ID] = o
		}
		for _, c := range t.ChildFrames {
			walk(c)
		}
	}
	walk(t)
	return origins
}

// voImageSnapshot is voImageFacts of every img element of every frame, by
// backendDOMNodeId, from one DOMSnapshot.captureSnapshot and one
// Page.getFrameTree; nil when the snapshot can't be taken.
func voImageSnapshot(a *announcer) map[int]voImageFacts {
	var snap voSnapshotReply
	if err := cdpSend(a.cdp, "DOMSnapshot.captureSnapshot", map[string]any{"computedStyles": []string{}, "includeDOMRects": true}, &snap); err != nil || len(snap.Documents) == 0 {
		return nil
	}
	var tree struct {
		FrameTree voFrameTree `json:"frameTree"`
	}
	origins := map[string]string{}
	if cdpSend(a.cdp, "Page.getFrameTree", map[string]any{}, &tree) == nil {
		origins = voFrameOrigins(tree.FrameTree)
	}
	return voImageSnapshotFacts(snap, origins)
}

// voImageSnapshotFacts is voImageFacts of every img of snap, by
// backendDOMNodeId, with each document's origin from origins (by frame id).
func voImageSnapshotFacts(snap voSnapshotReply, origins map[string]string) map[int]voImageFacts {
	str := func(i int) string {
		if i >= 0 && i < len(snap.Strings) {
			return snap.Strings[i]
		}
		return ""
	}
	out := map[int]voImageFacts{}
	for _, d := range snap.Documents {
		layoutOf := map[int]int{}
		for li, ni := range d.Layout.NodeIndex {
			layoutOf[ni] = li
		}
		current := map[int]string{}
		for k, ni := range d.Nodes.CurrentSourceURL.Index {
			if k < len(d.Nodes.CurrentSourceURL.Value) {
				current[ni] = str(d.Nodes.CurrentSourceURL.Value[k])
			}
		}
		origin, known := origins[str(d.FrameID)]
		if !known {
			continue // no origin from the frame tree: read from the page
		}
		for ni, nn := range d.Nodes.NodeName {
			if !strings.EqualFold(str(nn), "img") || ni >= len(d.Nodes.BackendNodeID) {
				continue
			}
			f := voImageFacts{Src: current[ni], Origin: origin}
			if ni < len(d.Nodes.Attributes) {
				attrs := d.Nodes.Attributes[ni]
				for k := 0; k+1 < len(attrs); k += 2 {
					switch str(attrs[k]) {
					case "src":
						if f.Src == "" {
							f.Src = str(attrs[k+1])
						}
					case "alt":
						f.EmptyAlt = str(attrs[k+1]) == ""
					}
				}
			}
			if li, ok := layoutOf[ni]; ok && li < len(d.Layout.Bounds) && len(d.Layout.Bounds[li]) == 4 {
				f.Width, f.Height = d.Layout.Bounds[li][2], d.Layout.Bounds[li][3]
			}
			out[d.Nodes.BackendNodeID[ni]] = f
		}
	}
	return out
}

// voImageFactsEach reads voImageFacts of the elements with backendDOMNodeIds
// ids from the page itself: they are resolved, then read together by one
// function given them all; when that fails (elements of different frames
// can't be passed together), they are read one by one.
func voImageFactsEach(a *announcer, ids []int) map[int]voImageFacts {
	out := map[int]voImageFacts{}
	if len(ids) == 0 {
		return out
	}
	var objs []string
	var objIDs []int
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if o, err := resolveBackend(a.cdp, id, voGroupName); err == nil && o != "" {
			objs, objIDs = append(objs, o), append(objIDs, id)
		}
	}
	if len(objs) == 0 {
		return out
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var args []map[string]any
	for _, o := range objs[1:] {
		args = append(args, map[string]any{"objectId": o})
	}
	var res struct {
		Result struct {
			Value []*voImageFacts `json:"value"`
		} `json:"result"`
	}
	err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            objs[0],
		"functionDeclaration": "function () { const f = " + voImageFactJS + "; return [this, ...arguments].map(f); }",
		"arguments":           args,
		"returnByValue":       true,
	}, &res)
	if err == nil && len(res.Result.Value) == len(objIDs) {
		for i, f := range res.Result.Value {
			if f != nil {
				out[objIDs[i]] = *f
			}
		}
		return out
	}
	for i, o := range objs {
		var f *voImageFacts
		params := map[string]any{"objectId": o, "returnByValue": true, "functionDeclaration": "function () { return (" + voImageFactJS + ")(this); }"}
		var one struct {
			Result struct {
				Value *voImageFacts `json:"value"`
			} `json:"result"`
		}
		if cdpSend(a.cdp, "Runtime.callFunctionOn", params, &one) == nil {
			f = one.Result.Value
		}
		if f != nil {
			out[objIDs[i]] = *f
		}
	}
	return out
}

// voImageFactsOK reports whether facts meet Chrome's rules beyond the
// accessibility tree: not alt="", at least 16x16, a src, and a document
// origin whose scheme Chrome annotates in ("null", an opaque origin, has
// none).
func voImageFactsOK(f voImageFacts) bool {
	if f.EmptyAlt || f.Width < voImageMinSize || f.Height < voImageMinSize || strings.TrimSpace(f.Src) == "" {
		return false
	}
	u, err := url.Parse(strings.TrimSpace(f.Origin))
	return err == nil && f.Origin != "" && f.Origin != "null" && voImageSchemes[strings.ToLower(u.Scheme)]
}

// voImageCandidate reports whether node i of t passes the tree's share of
// Chrome's rules: an image, not ignored, its name blank or trivial.
func voImageCandidate(t *voTree, i int) bool {
	n := t.nodes[i]
	return voIsImage(n.role) && !n.ignored && n.backend != 0 && voImageNameTrivial(n.name)
}

// voInnerImage is the image that is the only one in the subtree of node c
// (a link or a document), at most 3 levels deep with ignored nodes not
// counting, and no other node of it has a name: Chrome's
// FindExactlyOneInnerImageInMaxDepthThree. A nested document isn't entered.
// -1 for none.
func voInnerImage(t *voTree, c int) int {
	found := -1
	var search func(i, depth int) bool
	search = func(i, depth int) bool {
		n := t.nodes[i]
		if voIsImage(n.role) {
			if found >= 0 {
				return false
			}
			found = i
		} else if n.role != "link" && n.role != "RootWebArea" && strings.Trim(n.name, " \t\n\r\f") != "" {
			return false
		}
		if depth == 0 && len(n.children) > 0 {
			return false
		}
		next := depth - 1
		if n.ignored {
			next = depth
		}
		for _, ch := range n.children {
			if t.nodes[ch].role == "RootWebArea" {
				continue
			}
			if !search(ch, next) {
				return false
			}
		}
		return found >= 0
	}
	if !search(c, 3) {
		return -1
	}
	return found
}

// voFrameRoot is the document node (RootWebArea) node i is in; -1 for none.
func voFrameRoot(t *voTree, i int) int {
	for p := t.nodes[i].parent; p >= 0; p = t.nodes[p].parent {
		if t.nodes[p].role == "RootWebArea" {
			return p
		}
	}
	return -1
}

// voImageSlots are the images that took their frame's slot as the eligible
// one (first_unlabeled_image_id_), by tab (playwright.Page), then the
// backendDOMNodeId of the frame's document: the image's backendDOMNodeId.
// Chrome never gives the slot to another image. They are Chrome's, so
// VoiceOver and NVDA share them. Without a session, a throwaway map.
func voImageSlots(a *announcer) map[int]int {
	if a == nil || a.page == nil {
		return map[int]int{}
	}
	if a.imageSlots == nil {
		a.imageSlots = map[any]map[int]int{}
	}
	if a.imageSlots[a.page] == nil {
		a.imageSlots[a.page] = map[int]int{}
	}
	return a.imageSlots[a.page]
}

// voImageAnnotationsOf is Chrome's image annotation status of t's nodes, by
// node index, facts reading the voImageFacts of images by backendDOMNodeId
// (one that can't be read is left out). In each frame the image that took
// the slot (slots, by the frame's document backendDOMNodeId; the first
// qualifying image in document order takes it when none has) is
// preset.VoiceOverImageEligible, every other qualifying one
// preset.VoiceOverImageSilentlyEligible. A link or document holding exactly
// one such image (voInnerImage) has the image's status too, so VoiceOver
// reads it with the image's name (Chrome's prompt) as it reads any
// image-only link with alt text.
func voImageAnnotationsOf(t *voTree, facts func(backends []int) map[int]voImageFacts, slots map[int]int) map[int]preset.VoiceOverImageAnnotation {
	var cands []int
	var ids []int
	var walk func(int)
	walk = func(i int) {
		if voImageCandidate(t, i) {
			cands, ids = append(cands, i), append(ids, t.nodes[i].backend)
		}
		for _, c := range t.nodes[i].children {
			walk(c)
		}
	}
	if t.root >= 0 {
		walk(t.root)
	}
	if len(cands) == 0 {
		return nil
	}
	got := facts(ids)
	out := map[int]preset.VoiceOverImageAnnotation{}
	for _, i := range cands {
		f, ok := got[t.nodes[i].backend]
		if !ok || !voImageFactsOK(f) {
			continue
		}
		key := 0
		if root := voFrameRoot(t, i); root >= 0 {
			key = t.nodes[root].backend
		}
		if slots[key] == 0 {
			slots[key] = t.nodes[i].backend
		}
		st := preset.VoiceOverImageSilentlyEligible
		if slots[key] == t.nodes[i].backend {
			st = preset.VoiceOverImageEligible
		}
		out[i] = st
	}
	inner := map[int]int{} // a link's or document's image, searched once
	extra := map[int]preset.VoiceOverImageAnnotation{}
	for i, st := range out {
		for p := t.nodes[i].parent; p >= 0; p = t.nodes[p].parent {
			nd := t.nodes[p]
			doc := nd.role == "RootWebArea"
			if (doc || nd.role == "link" && !nd.ignored) && nd.nameFrom != "aria-label" {
				c, ok := inner[p]
				if !ok {
					c = voInnerImage(t, p)
					inner[p] = c
				}
				if c == i {
					extra[p] = st
				}
			}
			if doc {
				break
			}
		}
	}
	for p, st := range extra {
		out[p] = st
	}
	return out
}

// voAnnotateTree gives t's nodes Chrome's image annotation status, and an
// eligible one Chrome's prompt in its name (preset.VoiceOverImageName).
func voAnnotateTree(a *announcer, t *voTree) {
	if a == nil || a.cdp == nil || t == nil {
		return
	}
	for i, st := range voImageAnnotationsOf(t, func(ids []int) map[int]voImageFacts { return voImageFactsMany(a, ids) }, voImageSlots(a)) {
		t.nodes[i].image = st
		t.nodes[i].name = preset.VoiceOverImageNameIn(voLocaleOf(a), t.nodes[i].name, st)
	}
}

// voAnnotateBuf does as voAnnotateTree for VoiceOver's buffer buf
// (voBuf, voFindBuf), never NVDA's.
func voAnnotateBuf(a *announcer, buf *vbuf) {
	if a == nil || a.cdp == nil || buf == nil || len(buf.nodes) == 0 {
		return
	}
	nodes := make([]cdpAXNode, len(buf.nodes))
	for i := range buf.nodes {
		nodes[i] = buf.nodes[i].ax
	}
	t := voTreeOf(nodes)
	for i, st := range voImageAnnotationsOf(t, func(ids []int) map[int]voImageFacts { return voImageFactsMany(a, ids) }, voImageSlots(a)) {
		f := &buf.nodes[i].field
		f.VoiceOverImageAnnotation = st
		f.Name = preset.VoiceOverImageNameIn(voLocaleOf(a), f.Name, st)
	}
}

// voImageOf is fe, the element of node n of t, as Chrome gives it to
// VoiceOver: a copy with n's image annotation status and, eligible, its
// name with Chrome's prompt; fe itself when n has none.
func voImageOf(t *voTree, n int, fe *preset.FocusedElement) *preset.FocusedElement {
	return voImageOfIn(nil, t, n, fe)
}

// voImageOfIn is voImageOf with Chrome's prompt in loc.
func voImageOfIn(loc *voiceoverlocale.Locale, t *voTree, n int, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || n < 0 || t.nodes[n].image == preset.VoiceOverImageNone || fe.VoiceOverImageAnnotation != preset.VoiceOverImageNone {
		return fe
	}
	c := *fe
	st := t.nodes[n].image
	c.VoiceOverImageAnnotation = st
	name := preset.VoiceOverImageNameIn(loc, derefString(fe.Name), st)
	c.Name = &name
	return &c
}

// voImageMaybe reports whether fe may have an image annotation status: an
// image whose name is blank or trivial, or a link (which may hold one).
func voImageMaybe(fe *preset.FocusedElement) bool {
	if fe == nil || fe.Ignored || fe.NodeID == 0 || fe.VoiceOverImageAnnotation != preset.VoiceOverImageNone {
		return false
	}
	role := derefString(fe.Role)
	switch {
	case voIsImage(role) || fe.ChromeRole == voSvgRole:
		return voImageNameTrivial(derefString(fe.Name))
	case role == "link":
		return true // Chrome marks a link whatever its own name is
	}
	return false
}

// voImageFocused is focused element fe as Chrome gives it to VoiceOver
// (voImageOf), found in the page's tree when it may have an image
// annotation status (voImageMaybe); fe itself otherwise. fe is never
// changed, as NVDA reads the same element (its own copy, nvdaImageFocused).
// The answer is kept for fe, which focus speech, its hint and NVDA all read.
func voImageFocused(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if a == nil || a.cdp == nil || !voImageMaybe(fe) {
		return fe
	}
	if got, ok := a.imageOf[fe]; ok {
		return got
	}
	out := fe
	// A link only matters when it may hold an image: ask the page first,
	// as building the whole tree costs more on a large page. That answer is
	// kept too, as NVDA asks again for the same element.
	var has bool
	if derefString(fe.Role) != "link" || voCallBackendInto(a, fe.NodeID, "function () { return !!this.querySelector('img, svg, [role=img], [role=graphics-document], [role=graphics-symbol]'); }", &has) != nil || has {
		if t, err := buildVoTree(a); err == nil {
			if n, ok := t.byBackend[fe.NodeID]; ok {
				out = voImageOfIn(voLocaleOf(a), t, n, fe)
			}
		}
	}
	if len(a.imageOf) >= 8 || a.imageOf == nil {
		a.imageOf = map[*preset.FocusedElement]*preset.FocusedElement{}
	}
	a.imageOf[fe] = out
	return out
}

// voImageURLFocused is focused element fe as VoiceOver reads it when it is an
// image with no name: a copy named by the URL tail Chromium's
// accessibilityLabel gives VoiceOver (voImageURLName, from the node's own
// accessibility node: its url property and children), so Tab to <img
// src="/img/team-photo.jpg" tabindex=0> says "/team-photo.jpg", "image"
// (a silently eligible one with its role word "Unlabeled graphic"); fe
// itself otherwise, a named one (an eligible image has Chrome's prompt,
// voImageFocused, a labelled one its custom label) included. fe is never
// changed: NVDA reads the same element, and names an image from a URL by
// its own rules (nameForURL) in its buffer alone.
func voImageURLFocused(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if a == nil || a.cdp == nil || fe == nil || fe.Ignored || fe.NodeID == 0 || strings.TrimSpace(derefString(fe.Name)) != "" {
		return fe
	}
	if role := derefString(fe.Role); !voIsImage(role) && fe.ChromeRole != voSvgRole {
		return fe
	}
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(a.cdp, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": fe.NodeID, "fetchRelatives": false}, &tree) != nil || len(tree.Nodes) == 0 {
		return fe
	}
	t := voTreeOf(tree.Nodes[:1])
	nd := t.nodes[0]
	nd.children = make([]int, len(tree.Nodes[0].ChildIDs)) // its children, not fetched, counted
	s := voImageURLName(nd)
	if s == "" {
		return fe
	}
	c := *fe
	c.Name = &s
	return &c
}

// nvdaImageRole reports whether a node of role role (CDP's role, internal
// when internal is set) is Chromium's kImage, the one role Chrome on Windows
// gives an unlabeled image's role description to: an <img> or role="img",
// not an <svg> (SvgRoot), a <canvas> or a graphics-symbol.
func nvdaImageRole(role string, internal bool) bool {
	return !internal && (role == "image" || role == "img")
}

// nvdaImageFocused is focused element fe as Chrome on Windows gives it to
// NVDA: a copy of fe with Chrome's image annotation status and name
// (voImageFocused's: Chrome's prompt after an eligible node's name, a link's
// included), and for an image (nvdaImageRole) the role description
// "Unlabeled graphic" in Chrome's language (preset.NVDAUnlabeledImageRoleIn),
// the IA2 roledescription attribute NVDA speaks as its role text
// (Ia2Web._get_roleText), over an aria-roledescription. fe itself when it
// has no status. fe is never changed, as VoiceOver reads it too.
func nvdaImageFocused(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil {
		return nil
	}
	got := voImageFocused(a, fe)
	if got == nil || got.VoiceOverImageAnnotation == preset.VoiceOverImageNone {
		return fe
	}
	c := *fe
	c.VoiceOverImageAnnotation, c.Name = got.VoiceOverImageAnnotation, got.Name
	if nvdaImageRole(derefString(c.Role), c.ChromeRole != "") {
		role := preset.NVDAUnlabeledImageRoleIn(voLocaleOf(a))
		c.RoleDescription = &role
	}
	return &c
}

// nvdaImages gives the accessibility nodes NVDA's buffer is built from
// (buildVbufFor) Chrome's image annotation as Chrome on Windows gives it to
// NVDA (nvdaAnnotateNodes); nil without a page.
func nvdaImages(a *announcer) func([]cdpAXNode) {
	if a == nil || a.cdp == nil {
		return nil
	}
	return func(nodes []cdpAXNode) { nvdaAnnotateNodes(a, nodes) }
}

// nvdaAnnotateNodes gives nodes, the page's tree with its frames grafted in,
// Chrome's image annotation status (voImageAnnotationsOf), an eligible one
// Chrome's prompt in its name, and an image (nvdaImageRole) the role
// description "Unlabeled graphic" (cdpAXNode.imageRole). So NVDA's buffer
// renders an eligible image by its name, where it would skip it or name it
// from a URL (nameForURL, which a silently eligible one, with no name,
// still takes), and speaks its role text.
func nvdaAnnotateNodes(a *announcer, nodes []cdpAXNode) {
	// NVDA builds its buffer on every key press, so only the candidate images
	// are read, by one call on their elements, not a snapshot of the page.
	nvdaAnnotateNodesWith(voLocaleOf(a), nodes, func(ids []int) map[int]voImageFacts {
		if a == nil || a.cdp == nil {
			return map[int]voImageFacts{}
		}
		return voImageFactsEach(a, ids)
	}, voImageSlots(a))
}

// nvdaAnnotateNodesWith is nvdaAnnotateNodes in Chrome's language, loc's,
// facts and slots as voImageAnnotationsOf takes them.
func nvdaAnnotateNodesWith(loc *voiceoverlocale.Locale, nodes []cdpAXNode, facts func(backends []int) map[int]voImageFacts, slots map[int]int) {
	if len(nodes) == 0 {
		return
	}
	t := voTreeOf(nodes)
	for i, st := range voImageAnnotationsOf(t, facts, slots) {
		n := &nodes[i]
		n.image = st
		if st == preset.VoiceOverImageEligible {
			name := cdpName{}
			if n.Name != nil {
				name = *n.Name
			}
			name.Value = preset.VoiceOverImageNameIn(loc, name.Value, st)
			n.Name = &name
		}
		if n.Role != nil && nvdaImageRole(n.Role.Value, n.Role.Type == "internalRole") {
			n.imageRole = preset.NVDAUnlabeledImageRoleIn(loc)
		}
	}
}
