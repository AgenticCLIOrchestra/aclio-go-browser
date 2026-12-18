package session

import (
	"net/url"
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's image annotation, as VoiceOver hears it. With a screen reader
// running, Chromium's renderer always runs AXImageAnnotator
// (content/renderer/accessibility/annotations/ax_annotators_manager.cc,
// ax_image_annotator.cc), Google's image descriptions off (the default)
// or not. An image qualifies (voImageEligible) when it isn't ignored, its
// name is blank or trivial (voImageNameTrivial) but not alt="", it isn't
// the only content of a link or document that has a name, its box is at
// least 16x16 CSS px (kMinImageAnnotationWidth/Height), its document's
// scheme is http, https, file or data, and its src and document URL aren't
// empty. The first qualifying image in a frame (RenderAccessibility's
// first_unlabeled_image_id_, fixed once set) is
// preset.VoiceOverImageEligible, every later one
// preset.VoiceOverImageSilentlyEligible. CDP's tree (Blink's computed name)
// doesn't carry the browser side's augmentation, so the session adds it to
// VoiceOver's view of the page alone: its tree (buildVoTree), its buffers
// (voBuf, voFindBuf) and the elements it reads (voLabelled, voElementWith).
// NVDA's buffer and speech are left as they are.

// voImageMinSize is Chrome's kMinImageAnnotationWidth and Height, in CSS px.
const voImageMinSize = 16

// voImageSchemes are the document schemes Chrome annotates images in.
var voImageSchemes = map[string]bool{"http": true, "https": true, "file": true, "data": true}

// voImageStopwords are words Chrome's AXImageStopwords
// (ui/accessibility/ax_image_stopwords.cc) drops from an image's name
// before counting what is left: English function words, words for an
// image and image file extensions. A conservative reconstruction of that
// list, not a copy (medium-low confidence beyond "the" and the file
// extensions): a word wrongly taken for a stopword would add Chrome's
// prompt to a labelled image ("Logo" stays a name), so words the list may
// or may not hold (logo, icon, months, days) are left out.
var voImageStopwords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
		a about above after again against all am an and any are as at be
		because been before being below between both but by can could did
		do does doing down during each few for from further had has have
		having he her here hers him his how i if in into is it its just me
		more most my no nor not now of off on once only or other our out
		over own same she should so some such than that the their them then
		there these they this those through to too under until up very was
		we were what when where which while who whom why will with would you
		your
		image images img graphic graphics photo photos picture pictures pic
		pics jpg jpeg png gif svg webp bmp tif tiff ico avif heic`) {
		m[w] = true
	}
	return m
}()

// voImageNameTrivial reports whether an image named name counts as
// unlabeled to Chrome (AXImageAnnotator's ImageNameHasMostlyStopwords):
// split into words on whitespace and punctuation, with the stopwords
// (voImageStopwords) and words with no letter (a number, a date: low
// confidence) dropped, fewer than 3 codepoints are left. A blank name is
// trivial: alt="the" and "IMG_2041.jpg" are, "Red apple" isn't.
func voImageNameTrivial(name string) bool {
	left := 0
	for _, w := range strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) }) {
		if voImageStopwords[strings.ToLower(w)] || !strings.ContainsFunc(w, unicode.IsLetter) {
			continue
		}
		left += len([]rune(w))
	}
	return left < 3
}

// voImageFacts is what Chrome's eligibility needs of an image element that
// the accessibility tree doesn't give: its src, its box, whether its alt is
// explicitly empty, its document's URL.
type voImageFacts struct {
	Src      string  `json:"src"`
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
	EmptyAlt bool    `json:"emptyAlt"`
	DocURL   string  `json:"docURL"`
}

// voImageFactsJS reads voImageFacts of an element.
const voImageFactsJS = `function () {
  if (this.nodeType !== 1) return null;
  const r = this.getBoundingClientRect();
  const src = this.currentSrc || (this.getAttribute('src') ? this.src : '') || '';
  return {src: src, width: r.width, height: r.height,
    emptyAlt: this.getAttribute('alt') === '', docURL: this.ownerDocument ? this.ownerDocument.URL : ''};
}`

// voImageFactsOf reads voImageFacts of the element with backendDOMNodeId
// id; false when it can't be read.
func voImageFactsOf(a *announcer, id int) (voImageFacts, bool) {
	var f *voImageFacts
	if a == nil || a.cdp == nil || id == 0 || voCallBackendInto(a, id, voImageFactsJS, &f) != nil || f == nil {
		return voImageFacts{}, false
	}
	return *f, true
}

// voImageFactsOK reports whether facts meet Chrome's rules beyond the
// accessibility tree: not alt="", at least 16x16, a src and a document URL
// of a scheme Chrome annotates in.
func voImageFactsOK(f voImageFacts) bool {
	if f.EmptyAlt || f.Width < voImageMinSize || f.Height < voImageMinSize || strings.TrimSpace(f.Src) == "" {
		return false
	}
	u, err := url.Parse(strings.TrimSpace(f.DocURL))
	return err == nil && f.DocURL != "" && voImageSchemes[strings.ToLower(u.Scheme)]
}

// voImageCandidate reports whether node i of t passes the tree's share of
// Chrome's rules: an image, not ignored, its name blank or trivial, and, as
// the only content of a link or of its document, that container unnamed.
func voImageCandidate(t *voTree, i int) bool {
	n := t.nodes[i]
	if !voIsImage(n.role) || n.ignored || n.backend == 0 || !voImageNameTrivial(n.name) {
		return false
	}
	if c := voImageContainer(t, i); c >= 0 && voSoleContent(t, c, i) && strings.TrimSpace(t.nodes[c].name) != "" {
		return false
	}
	return true
}

// voImageContainer is the link or document node image i is in, the nearest;
// -1 for none.
func voImageContainer(t *voTree, i int) int {
	for p := t.nodes[i].parent; p >= 0; p = t.nodes[p].parent {
		if r := t.nodes[p].role; !t.nodes[p].ignored && (r == "link" || r == "RootWebArea") {
			return p
		}
	}
	return -1
}

// voSoleContent reports whether node i is the only content of container c:
// no other text, image, control or item is in it.
func voSoleContent(t *voTree, c, i int) bool {
	other := false
	var walk func(int)
	walk = func(j int) {
		for _, k := range t.nodes[j].children {
			if other {
				return
			}
			nd := t.nodes[k]
			if k == i {
				continue
			}
			if !nd.ignored && (nd.role == "StaticText" && strings.TrimSpace(nd.name) != "" ||
				nd.role != "StaticText" && (voLeafRoles[nd.role] || voGroupRoles[nd.role] || nd.focusable)) {
				other = true
				return
			}
			walk(k)
		}
	}
	walk(c)
	return !other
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

// voImageAnnotationsOf is Chrome's image annotation status of t's nodes, by
// node index, facts reading an image's voImageFacts by backendDOMNodeId
// (false when it can't): each frame's first eligible image in document
// order is preset.VoiceOverImageEligible, the later ones
// preset.VoiceOverImageSilentlyEligible. A link whose only content is such
// an image has its status too, so VoiceOver reads it with the image's name
// (Chrome's prompt) as it reads any image-only link with alt text.
func voImageAnnotationsOf(t *voTree, facts func(backend int) (voImageFacts, bool)) map[int]preset.VoiceOverImageAnnotation {
	var out map[int]preset.VoiceOverImageAnnotation
	first := map[int]bool{} // frame roots with their eligible image
	var walk func(int)
	walk = func(i int) {
		if voImageCandidate(t, i) {
			if f, ok := facts(t.nodes[i].backend); ok && voImageFactsOK(f) {
				st := preset.VoiceOverImageSilentlyEligible
				if root := voFrameRoot(t, i); !first[root] {
					first[root], st = true, preset.VoiceOverImageEligible
				}
				if out == nil {
					out = map[int]preset.VoiceOverImageAnnotation{}
				}
				out[i] = st
				if c := voImageContainer(t, i); c >= 0 && t.nodes[c].role == "link" && voSoleContent(t, c, i) {
					out[c] = st
				}
			}
		}
		for _, c := range t.nodes[i].children {
			walk(c)
		}
	}
	if t.root >= 0 {
		walk(t.root)
	}
	return out
}

// voAnnotateTree gives t's nodes Chrome's image annotation status, and an
// eligible one Chrome's prompt in its name (preset.VoiceOverImageName).
func voAnnotateTree(a *announcer, t *voTree) {
	if a == nil || a.cdp == nil || t == nil {
		return
	}
	for i, st := range voImageAnnotationsOf(t, func(id int) (voImageFacts, bool) { return voImageFactsOf(a, id) }) {
		t.nodes[i].image = st
		t.nodes[i].name = preset.VoiceOverImageName(t.nodes[i].name, st)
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
	for i, st := range voImageAnnotationsOf(t, func(id int) (voImageFacts, bool) { return voImageFactsOf(a, id) }) {
		f := &buf.nodes[i].field
		f.VoiceOverImageAnnotation = st
		f.Name = preset.VoiceOverImageName(f.Name, st)
	}
}

// voImageOf is fe, the element of node n of t, as Chrome gives it to
// VoiceOver: a copy with n's image annotation status and, eligible, its
// name with Chrome's prompt; fe itself when n has none.
func voImageOf(t *voTree, n int, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || n < 0 || t.nodes[n].image == preset.VoiceOverImageNone || fe.VoiceOverImageAnnotation != preset.VoiceOverImageNone {
		return fe
	}
	c := *fe
	st := t.nodes[n].image
	c.VoiceOverImageAnnotation = st
	name := preset.VoiceOverImageName(derefString(fe.Name), st)
	c.Name = &name
	return &c
}

// voImageMaybe reports whether fe may have an image annotation status: an
// image whose name is blank or trivial, or an unnamed link (holding one).
func voImageMaybe(fe *preset.FocusedElement) bool {
	if fe == nil || fe.Ignored || fe.NodeID == 0 || fe.VoiceOverImageAnnotation != preset.VoiceOverImageNone {
		return false
	}
	role := derefString(fe.Role)
	switch {
	case voIsImage(role) || fe.ChromeRole == voSvgRole:
		return voImageNameTrivial(derefString(fe.Name))
	case role == "link":
		return strings.TrimSpace(derefString(fe.Name)) == ""
	}
	return false
}

// voImageFocused is focused element fe as Chrome gives it to VoiceOver
// (voImageOf), found in the page's tree when it may have an image
// annotation status (voImageMaybe); fe itself otherwise. fe is never
// changed, as NVDA reads the same element. The answer is kept for fe, which
// focus speech and its hint both read.
func voImageFocused(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if a == nil || a.cdp == nil || !voImageMaybe(fe) {
		return fe
	}
	if a.vo != nil {
		if got, ok := a.vo.imageOf[fe]; ok {
			return got
		}
	}
	out := fe
	if t, err := buildVoTree(a); err == nil {
		if n, ok := t.byBackend[fe.NodeID]; ok {
			out = voImageOf(t, n, fe)
		}
	}
	if a.vo != nil {
		if len(a.vo.imageOf) >= 8 || a.vo.imageOf == nil {
			a.vo.imageOf = map[*preset.FocusedElement]*preset.FocusedElement{}
		}
		a.vo.imageOf[fe] = out
	}
	return out
}
