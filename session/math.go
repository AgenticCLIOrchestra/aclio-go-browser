package session

// NVDA+Alt+M, NVDA's math interaction command (globalCommands'
// script_interactWithMath), in every mode: it takes the MathML at the
// review position (mathPres.getMathMlFromTextInfo: a math control field
// around the review cursor's character), else the navigator object's when
// its role is math. With neither, NVDA says "Not math". With math, it would
// start MathCAT's interaction (mathPres.interactWithMathMl), which the
// simulation doesn't run (MathCAT, the Rust rule engine NVDA bundles, isn't
// part of it).
//
// Math is what NVDA gets as Role.MATH from Chromium (ROLE_SYSTEM_EQUATION,
// ax_platform_node_win.cc): a <math> element (Chromium's MathMLMath role,
// as the DevTools protocol names it) or an element with role="math". Its
// MathML (ia2Web.Math's mathMl) is always there for a <math>; for a
// role="math" element only from a data-mathml attribute or a single <math>
// child, else NVDA finds no MathML (LookupError) and says "Not math".

// isMathNode reports whether buf's node n is math: a <math> element or
// role="math".
func isMathNode(buf *vbuf, n int) bool {
	if n < 0 || n >= len(buf.nodes) {
		return false
	}
	ax := buf.nodes[n].ax
	if ax.Ignored || ax.Role == nil {
		return false
	}
	return ax.Role.Type == "internalRole" && ax.Role.Value == "MathMLMath" || ax.Role.Type == "role" && ax.Role.Value == "math"
}

// hasMathMLJS reports whether an element NVDA sees as math has MathML
// (ia2Web.Math._get_mathMl): a native <math> always; else a data-mathml
// attribute, or exactly one native <math> child.
const hasMathMLJS = `function () {
  if (this.nodeType !== 1) return false;
  if (this.localName === 'math') return true;
  if (this.getAttribute('data-mathml')) return true;
  return Array.from(this.children).filter((c) => c.localName === 'math').length === 1;
}`

// mathAt is the math NVDA+Alt+M takes, or -1: the math around the review
// cursor's position, else the navigator object when it is math, each only
// if it has MathML.
func mathAt(a *announcer, st *nvdaState, buf *vbuf) (int, error) {
	if st.reviewStale {
		// Focus moved since: the review cursor goes to it (followFocus).
		st.reviewStale = false
		reviewAt(a, st, buf, navNode(a, st, buf))
	}
	hasMathML := func(n int) (bool, error) {
		var ok bool
		err := callOnNode(a, buf, n, hasMathMLJS, &ok)
		return ok, err
	}
	for n := reviewNodeAt(a, st, buf); n >= 0; n = buf.nodes[n].parent {
		if !isMathNode(buf, n) {
			continue
		}
		if ok, err := hasMathML(n); err != nil || ok {
			return n, err
		}
	}
	if n := navNode(a, st, buf); isMathNode(buf, n) {
		if ok, err := hasMathML(n); err != nil || ok {
			return n, err
		}
	}
	return -1, nil
}

// interactWithMath is NVDA+Alt+M.
func interactWithMath(a *announcer, st *nvdaState) (string, error) {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n, err := mathAt(a, st, buf)
	if err != nil {
		return "", err
	}
	if n < 0 {
		sayNVDA(a, tr(a, "Not math"))
		return "NVDA found no math at its review cursor or navigator object, and said so; the key didn't reach the page.", nil
	}
	return "NVDA command not simulated: NVDA would start MathCAT's interaction with the math at its review cursor or navigator object, but the simulation doesn't run MathCAT. Nothing happened, and the key didn't reach the page.", nil
}
