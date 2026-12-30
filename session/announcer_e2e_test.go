package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// liveServer serves the live region test pages: /blank (for the page-side
// rules), /form (a focus-only form), /search (a combobox shaped like a
// design system's search: a status region after the input, updated from a
// debounced search), /select (react-select's markup: an aria-live log with
// its own spans), /frame (a region in an iframe), /alert (an alert shown
// on a button press) and /math (a <math> and a role="math" without MathML).
func liveServer(t *testing.T) *httptest.Server {
	t.Helper()
	pages := map[string]string{
		"/redirect":  `<!doctype html><title>Redirect</title><button onfocus="document.getElementById('o').focus()">Alpha</button><button id="o">Other</button>`,
		"/blank":     `<!doctype html><title>Blank</title><body></body>`,
		"/autofocus": `<!doctype html><title>Autofocus</title><p>Top</p><input aria-label="Search"><script>document.querySelector('input').focus()</script>`,
		// A top document Chromium makes editable: designMode on (its root web
		// area editable), the caret put in the first paragraph; and a
		// <body contenteditable> alone, whose root web area stays read-only.
		"/designmode":   `<!doctype html><title>Design</title><body contenteditable><p>Hello world</p><p>Second line</p><script>document.designMode = "on"; getSelection().collapse(document.querySelector("p").firstChild, 0)</script></body>`,
		"/bodyeditable": `<!doctype html><title>Notes</title><body contenteditable><p>Hello world</p></body>`,
		"/form": `<!doctype html><title>Form</title><main><form aria-label="Prefs">
<label for="a">First</label><input id="a">
<label for="b">Second</label><input id="b">
<button type="button">Save</button></form></main>`,
		"/search": `<!doctype html><title>Search</title>
<label for="r">Recipients</label><input id="r" role="combobox" aria-expanded="false" aria-autocomplete="list">
<div role="status" id="results"></div>
<script>
const users = ['Ada', 'Alan', 'Grace'];
let timer;
document.getElementById('r').addEventListener('input', (e) => {
  clearTimeout(timer);
  timer = setTimeout(() => {
    const n = users.filter((u) => u.toLowerCase().startsWith(e.target.value.toLowerCase())).length;
    document.getElementById('results').textContent = n ? n + ' results available' : 'No matching users or groups.';
  }, 100);
});
</script>`,
		"/select": `<!doctype html><title>Select</title>
<span id="aria-live-region" aria-live="polite" aria-atomic="false" aria-relevant="additions text" role="log"></span>
<label for="s">Colour</label><input id="s" role="combobox" aria-expanded="false">
<script>
document.getElementById('s').addEventListener('input', (e) => {
  const log = document.getElementById('aria-live-region');
  log.replaceChildren();
  const sel = document.createElement('span'); sel.id = 'aria-selection';
  const res = document.createElement('span'); res.id = 'aria-results';
  res.textContent = e.target.value === 'r' ? '1 result available.' : '3 results available.';
  const guide = document.createElement('span'); guide.id = 'aria-guidance';
  guide.textContent = 'Use Up and Down to choose options.';
  log.append(sel, res, guide);
});
</script>`,
		"/chat": `<!doctype html><title>Chat</title><button id="ask">Ask</button>
<div role="log" aria-relevant="additions" id="log"><p>Q</p><p>A</p></div>
<script>
// Remounts every message, as a React re-render that keys them afresh does.
window.rerender = () => { const log = document.getElementById('log'); log.innerHTML = Array.from(log.children, (p) => '<p>' + p.textContent + '</p>').join(''); };
</script>`,
		"/multi": `<!doctype html><title>Multi</title>
<div role="listbox" id="lb" tabindex="0" aria-label="Fruit" aria-multiselectable="true" aria-activedescendant="o1">
<div role="option" id="o1" aria-selected="true">Apple</div>
<div role="option" id="o2" aria-selected="false">Banana</div>
<div role="option" id="o3">Cherry</div>
</div>
<script>
const lb = document.getElementById('lb');
const opts = Array.from(lb.children);
lb.addEventListener('keydown', (e) => {
  const i = opts.findIndex((o) => o.id === lb.getAttribute('aria-activedescendant'));
  if (e.key === 'ArrowDown' && i < opts.length - 1) lb.setAttribute('aria-activedescendant', opts[i + 1].id);
  else if (e.key === 'ArrowUp' && i > 0) lb.setAttribute('aria-activedescendant', opts[i - 1].id);
  else if (e.key === ' ') { const o = opts[i]; o.setAttribute('aria-selected', o.getAttribute('aria-selected') === 'true' ? 'false' : 'true'); }
  else return;
  e.preventDefault();
});
</script>`,
		"/doc": `<!doctype html><title>Doc</title>
<main>
<h1>Welcome</h1>
<p>Read the <a href="#terms">terms</a> first.</p>
<ul><li>Apples</li><li>Pears</li></ul>
<h2>Search</h2>
<label for="q">Query</label> <input id="q">
<button id="go" onclick="document.getElementById('out').textContent = 'Searched ' + document.getElementById('q').value">Go</button>
<p id="out"></p>
</main>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`,
		"/spaces": `<!doctype html><title>Spaces</title>
<p>
    Hello     big
    world
</p>
<p>Alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau upsilon phi chi psi omega.</p>
<p>End.</p>`,
		"/paras": `<!doctype html><title>Paras</title>
<p>One</p><p>Two</p>
<table><tr><th>A</th></tr><tr><td></td></tr><tr><td>B</td></tr></table>
<p>Three</p>`,
		"/lists": `<!doctype html><title>Lists</title>
<p>Start</p>
<select size="3" aria-label="Fruit"><option>Apple</option><option selected>Banana</option><option>Cherry</option></select>
<select size="3" aria-label="Veg"><option>Leek</option><option>Kale</option></select>
<ul role="tree" aria-label="Files"><li role="treeitem" aria-selected="false">src</li><li role="treeitem" aria-selected="true">lib</li></ul>
<div role="listbox" aria-readonly="true" aria-label="Fixed"><div role="option">One</div><div role="option">Two</div></div>
<p>End</p>`,
		"/app": `<!doctype html><title>App</title>
<p>Before</p>
<div role="application" aria-label="Editor"><button id="b">Bold</button></div>
<div role="dialog" aria-label="Settings"><button id="d">OK</button></div>
<p>After</p>`,
		"/appkeys": `<!doctype html><title>App keys</title>
<p>Start</p><button>Go</button>
<div role="application" aria-label="Editor" tabindex="0" id="app"><p>Inside app</p></div><p>End</p>
<script>window.keys = []; app.addEventListener('keydown', (e) => window.keys.push(e.key))</script>`,
		"/modal": `<!doctype html><title>Dashboards</title>
<p>Before</p>
<p><button id="open" onclick="openD('d')">Delete dashboard&hellip;</button></p>
<p><button id="opena" onclick="openD('a')">Discard draft</button></p>
<div role="dialog" aria-modal="true" id="d" aria-labelledby="dh" aria-describedby="dd" hidden><h2 id="dh">Delete dashboard</h2><p id="dd">This can't be undone.</p><button class="c">Cancel</button> <button>Delete</button> <button id="more" onclick="openD('n')">More</button>
<div role="dialog" aria-modal="true" id="n" aria-label="Sure" hidden><button class="c">Yes</button> <button id="go" onclick="goT()">Go</button> <button id="sw" onclick="swapN()">Next</button></div>
<div role="dialog" aria-modal="true" id="n2" aria-label="Also" hidden><button class="c">Back</button></div></div>
<div role="dialog" aria-modal="true" id="t" aria-label="Toast" hidden><button id="done">Done</button></div>
<div role="alertdialog" aria-modal="true" id="a" aria-labelledby="ah" aria-describedby="ad" hidden><h2 id="ah">Discard draft</h2><p id="ad">Your changes will be lost.</p><button class="c">Keep</button></div>
<p>After</p>
<script>
const openers = [];
function openD(id) { openers.push(document.activeElement); const d = document.getElementById(id); d.hidden = false; d.querySelector('.c').focus(); }
function swapN() { document.getElementById("n").hidden = true; const d = document.getElementById("n2"); d.hidden = false; d.querySelector(".c").focus(); }
function goT() { document.getElementById("n").hidden = true; document.getElementById("d").hidden = true; openers.length = 0; document.getElementById("t").hidden = false; document.getElementById("done").focus(); }
document.addEventListener('keydown', (e) => {
	const d = [...document.querySelectorAll("[aria-modal]:not([hidden])")].pop();
	if (e.key === 'Escape' && d) { d.hidden = true; openers.pop().focus(); }
});
</script>`,
		"/appdoc3": `<!doctype html><title>Mail</title>
<p><a href="#p" id="pl">Page link</a></p>
<div role="application"><button id="tool">Tool</button><div role="document" aria-label="Message"><p>Hi</p><a href="#x" id="l">Link</a></div></div>
<p>After</p>`,
		"/appdoc2": `<!doctype html><title>Mail</title>
<p><a href="#p" id="pl">Page link</a></p>
<div role="application"><div role="document" aria-label="Message"><p>Hi</p><a href="#x" id="l">Link</a></div></div>
<p>After</p>`,
		"/appdoc": `<!doctype html><title>Mail</title>
<p><input id="s" aria-label="Search"></p>
<div role="application"><div role="document" tabindex="0" aria-label="Message" id="m"><p>Hi</p></div></div>
<p>After</p>`,
		"/appland": `<!doctype html><title>Toolbar</title>
<p>Before</p>
<nav aria-label="Tools"><div role="group" aria-label="Format"><div role="application" aria-label="Editor"><button id="b">Bold</button></div></div></nav>
<p><input id="s" aria-label="Search"></p>
<nav aria-label="Edit"><button id="t">Tool</button><div role="application" aria-label="Pad"><button id="p">Paste</button></div></nav>
<p>After</p>`,
		"/appdialog": `<!doctype html><title>Panel</title>
<p>Before</p>
<div role="application"><div role="dialog" aria-label="D"><button id="ok">OK</button></div></div>
<p>After</p>`,
		"/sorted": `<!doctype html><title>Sorted</title>
<table><tr><th aria-sort="ascending">Name</th><th aria-sort="descending">Score</th><th aria-sort="other">Team</th><th aria-sort="none">Notes</th></tr>
<tr><td>Ann</td><td>1</td><td>Red</td><td>-</td></tr></table>
<div role="grid"><div role="row"><span role="columnheader" tabindex="0" aria-sort="ascending">Date</span></div></div>`,
		"/icons": `<!doctype html><title>Icons</title>
<p><button aria-label="Close"><span>&#xe5cd;</span></button></p>
<p><a href="/home" aria-label="Home"><span>&#xe88a;</span></a></p>
<p><a href="/x" aria-label="Close dialog">X</a></p>`,
		"/unlabelled": `<!doctype html><title>Unlabelled</title>
<p><a href="/files/annual-report.pdf"></a></p>
<p><a href="/docs/"><img src="/img/arrow.png"></a></p>
<p><img src="/img/team-photo.jpg" tabindex="0"></p>
<p><a href="mailto:ann@example.com"> </a></p>
<p><a href="/files/x.pdf">Read</a></p>`,
		"/graphiclink": `<!doctype html><title>Graphic link</title>
<p>Before</p>
<p><a href="#q"><img alt="Quarterly report" src="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' width='8' height='8'/>"> Quarterly report</a></p>
<p><a href="#q"><img alt="Annual report" src="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' width='8' height='8'/>"></a></p>
<p><a href="#q"><img alt="Chart" src="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' width='8' height='8'/>">Sa<b>ve</b> file</a></p>
<div role="combobox" tabindex="0" aria-expanded="false"><img alt="UK flag" src="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' width='8' height='8'/>"> United Kingdom</div>
<p id="q">After</p>`,
		"/layout": `<!doctype html><title>Layout</title>
<table><tr><td>Left</td><td>Right</td></tr></table>
<table><tr><th>Name</th><th>Score</th></tr><tr><td>Ann</td><td>1</td></tr></table>
<p>End</p>`,
		"/clickable": `<!doctype html><title>Clickable</title>
<div onclick="1">Open settings</div>
<div onclick="1"><span onclick="1">Nested</span> card</div>
<p>Plain <span onmousedown="1">tap</span> text</p>
<h2 onclick="1">Heading</h2>
<button onclick="1">Button</button>
<ul><li onclick="1">Item</li></ul>`,
		"/labels": `<!doctype html><title>Labels</title>
<p><label for="a">Query</label> <input id="a"></p>
<p><input aria-label="Search"></p>
<p><span id="l">Hidden by CSS</span><input aria-labelledby="h"><span id="h" hidden>Secret</span></p>
<p><input type="checkbox" id="c"> <label for="c">Agree</label></p>
<p><input type="checkbox" aria-label="Subscribe"></p>
<p><button aria-label="Close"></button></p>
<fieldset><legend>Ship</legend><p>Inside</p></fieldset>
<div role="group" aria-label="Pay"><p>Card</p></div>
<table aria-label="Prices"><tr><th>Item</th></tr><tr><td>Tea</td></tr></table>`,
		"/tabpanels": `<!doctype html><title>Tab panels</title>
<div role="tablist"><button role="tab" id="t1" aria-selected="true" aria-controls="p1">Details</button></div>
<div role="tabpanel" id="p1" aria-labelledby="t1" tabindex="0"><p>Details content.</p></div>
<div role="tabpanel" tabindex="0"><p>Plain content.</p></div>
<p>End</p>`,
		// A roving tabindex tab list (#21166): ArrowRight / ArrowLeft move
		// focus and aria-selected together and show the matching panel.
		"/tabsarrow": `<!doctype html><title>Tabs</title>
<p>Before</p>
<div role="tablist" aria-label="Sections">
<button role="tab" id="ta" aria-selected="true" aria-controls="pa" tabindex="0">Overview</button>
<button role="tab" id="tb" aria-selected="false" aria-controls="pb" tabindex="-1">Specs</button>
<button role="tab" id="tc" aria-selected="false" aria-controls="pc" tabindex="-1">Reviews</button>
</div>
<div role="tabpanel" id="pa" aria-labelledby="ta"><p>Overview text.</p></div>
<div role="tabpanel" id="pb" aria-labelledby="tb" hidden><p>Specs text.</p></div>
<div role="tabpanel" id="pc" aria-labelledby="tc" hidden><p>Reviews text.</p></div>
<script>
const tabs = [...document.querySelectorAll('[role=tab]')];
document.querySelector('[role=tablist]').addEventListener('keydown', (e) => {
	const step = {ArrowRight: 1, ArrowLeft: -1}[e.key];
	if (!step) return;
	e.preventDefault();
	const next = tabs[(tabs.indexOf(document.activeElement) + step + tabs.length) % tabs.length];
	for (const t of tabs) {
		const on = t === next;
		t.setAttribute('aria-selected', on);
		t.tabIndex = on ? 0 : -1;
		document.getElementById(t.getAttribute('aria-controls')).hidden = !on;
	}
	next.focus();
});
</script>`,
		// NVDA's test_focus_mode_on_focusable_read_only_lists (#13221): a
		// focusable list's item; and a list item in a plain list.
		"/focusablelist": `<!doctype html><title>Focusable list</title>
<a href="#">before Target</a>
<div role="list" aria-label="Messages" tabindex="-1">
	<div role="listitem" tabindex="0" aria-label="Todd Kloots Hello all. At 1:30 PM">
		<div role="document" aria-roledescription="message">
			<a href="/kloots" class="sender">Todd Kloots</a> <a href="/time" class="time">1:30 PM</a>
			<p>Hello all.</p>
		</div>
	</div>
</div>`,
		"/plainlistitem": `<!doctype html><title>Plain list item</title>
<a href="#">before</a>
<ul><li id="li" tabindex="0" onclick="window.clicks = (window.clicks || 0) + 1">Inbox</li></ul>`,
		"/nested": `<!doctype html><title>Nested</title>
<ul><li tabindex="0">Fruit<ul><li tabindex="0">Apples</li><li tabindex="0">Pears</li></ul></li><li tabindex="0">Veg</li></ul>`,
		"/long": `<!doctype html><title>Long</title>` +
			strings.Repeat(`<p>This paragraph is fifty characters long, roughly.</p>`, 11),
		"/prose": `<!doctype html><title>Prose</title>
<h1>Story</h1>
<p>It was late. The <a href="/doc">station</a> was empty. Nobody came.</p>
<p>She waited, e.g. for a train. Then she left!</p>
<p>The end</p>`,
		"/frame": `<!doctype html><title>Frame</title><button id="go">Go</button>
<iframe srcdoc="<div role=status id=s></div>"></iframe>`,
		"/math": `<!doctype html><title>Math</title>
<p>Before</p>
<p>Area <math><msup><mi>x</mi><mn>2</mn></msup></math> here</p>
<p>Plain text</p>
<div role="math" aria-label="y plus 1">y+1</div>
<script>window.keys = []; addEventListener('keydown', (e) => window.keys.push(e.key), true)</script>`,
		"/alert": `<!doctype html><title>Alert</title><button id="go" onclick="
const a = document.createElement('div'); a.setAttribute('role', 'alert'); a.textContent = 'Error: name is required';
document.body.append(a)">Submit</button>`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestE2ELiveRegionRules checks the live region rules by what each screen
// reader says: every case runs with announcing on, and its setup's speech is
// taken before its change runs. want is VoiceOver's feed, one item per line
// spoken; NVDA's is the same, except for the cases in nvdaDiffers.
func TestE2ELiveRegionRules(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	said := func(items ...string) []string { return items }
	cases := []struct {
		name, setup, change string
		want                []string
	}{
		{"polite inherited", `<div aria-live="polite"><p id="x"></p></div>`,
			`x.textContent = 'Saved'`, said("Saved")},
		{"assertive", `<div aria-live="assertive" id="x"></div>`,
			`const p = document.createElement('p'); p.textContent = 'Error: name is required'; x.append(p)`,
			said(voSoundAlert, "Error: name is required")},
		{"alert", `<div role="alert" id="x"></div>`, `x.textContent = 'Oops'`, said(voSoundAlert, "Oops")},
		{"status", `<div role="status" id="x"></div>`, `x.textContent = '3 results available'`,
			said("3 results available")},
		{"log", `<ul role="log" id="x"><li>one</li></ul>`,
			`const li = document.createElement('li'); li.textContent = 'two'; x.append(li)`, said("two")},
		{"indented log", "<div role=\"log\" aria-label=\"Chat messages\" aria-relevant=\"additions\" id=\"x\">\n  <p>Here is revenue.</p>\n</div>",
			`x.insertAdjacentHTML('beforeend', '<p>And by product?</p><p>Laptops lead.</p>')`, said("And by product? Laptops lead.")},
		{"spaces between inline elements", `<div aria-live="polite"><p id="x"></p></div>`,
			`x.innerHTML = '<b>Saved</b> <i>draft</i>'`, said("Saved draft")},
		{"polite beats the alert role", `<div role="alert" aria-live="polite" id="x"></div>`, `x.textContent = 'Quiet'`, said("Quiet")},
		{"explicit aria-live beats the role", `<div role="status" aria-live="assertive" id="x"></div>`,
			`x.textContent = 'Now'`, said(voSoundAlert, "Now")},
		{"off", `<div aria-live="off" id="x"></div>`, `x.textContent = 'quiet'`, nil},
		{"off beats the role", `<div role="status" aria-live="off" id="x"></div>`, `x.textContent = 'quiet'`, nil},
		{"not a region", `<div id="x"></div>`, `x.textContent = 'quiet'`, nil},
		{"timer is off", `<div role="timer" id="x"></div>`, `x.textContent = '0:01'`, nil},
		{"output is a status", `<label for="x">Total</label><output id="x">0</output>`, `x.textContent = '42'`, said("42")},
		{"output's aria-live off wins", `<output aria-live="off" id="x">0</output>`, `x.textContent = '42'`, nil},
		{"output is atomic", `<output>Total: <span id="x">0</span> items</output>`, `x.textContent = '42'`, said("Total: 42 items")},

		{"atomic speaks the whole region", `<div role="status">Page <span id="x">2</span> of 5</div>`,
			`x.textContent = '3'`, said("Page 3 of 5")},
		{"atomic text node", `<div aria-live="polite" aria-atomic="true" id="x">Page 2 of 5</div>`,
			`x.firstChild.data = 'Page 3 of 5'`, said("Page 3 of 5")},
		{"non-atomic speaks the change", `<div aria-live="polite">Page <span id="x">2</span> of 5</div>`,
			`x.textContent = '3'`, said("3")},
		{"aria-atomic=false on a status", `<div role="status" aria-atomic="false">Page <span id="x">2</span> of 5</div>`,
			`x.textContent = '3'`, said("3")},
		{"removals not relevant by default", `<div aria-live="polite" id="x"><p>gone</p></div>`,
			`x.firstChild.remove()`, nil},
		{"removals when relevant", `<div aria-live="polite" aria-relevant="removals" id="x"><p>gone</p></div>`,
			`x.firstChild.remove()`, said("gone")},
		{"additions only skips text changes", `<div aria-live="polite" aria-relevant="additions" id="x">a</div>`,
			`x.firstChild.data = 'b'`, nil},
		{"text only skips additions", `<div aria-live="polite" aria-relevant="text" id="x"></div>`,
			`x.append(document.createElement('p')); x.lastChild.textContent = 'new'`, nil},
		{"all", `<div aria-live="polite" aria-relevant="all" id="x"><p>old</p></div>`,
			`x.firstChild.remove()`, said("old")},

		{"aria-hidden", `<div aria-live="polite"><div aria-hidden="true" id="x"></div></div>`, `x.textContent = 'hidden'`, nil},
		{"display none", `<div aria-live="polite"><div style="display:none" id="x"></div></div>`, `x.textContent = 'hidden'`, nil},
		{"hidden attribute", `<div aria-live="polite"><div hidden id="x"></div></div>`, `x.textContent = 'hidden'`, nil},
		{"hidden region", `<div role="status" hidden id="x"></div>`, `x.textContent = 'hidden'`, nil},
		{"hidden parts left out", `<div aria-live="polite" id="x"></div>`,
			`x.innerHTML = '<p>seen <span aria-hidden="true">unseen</span><span style="display:none">gone</span></p>'`,
			said("seen")},

		{"busy is silent", `<div role="status" aria-busy="true" id="x"></div>`, `x.textContent = 'loading'`, nil},
		{"busy ancestor is silent", `<section aria-busy="true"><div role="status" id="x"></div></section>`,
			`x.textContent = 'loading'`, nil},
		{"busy ends: spoken once", `<div aria-live="polite" aria-busy="true" id="x"></div>`,
			`x.textContent = 'step 1'; await tick(); x.append(' and 2'); await tick(); x.setAttribute('aria-busy', 'false')`,
			said("step 1 and 2")},
		{"busy ends with a change", `<div role="status" aria-busy="true" id="x"></div>`,
			`x.textContent = 'a'; await tick(); x.textContent = 'done'; x.removeAttribute('aria-busy')`,
			said("done")},
		{"busy ends on an ancestor, later", `<section aria-busy="true" id="x"><div role="status" id="y"></div></section><div aria-busy="true" id="z"></div>`,
			`y.textContent = 'loaded'; await tick(); document.getElementById('z').removeAttribute('aria-busy'); await tick(); x.removeAttribute('aria-busy')`,
			said("loaded")},

		{"status inserted filled is silent", `<div id="x"></div>`,
			`x.innerHTML = '<div role="status">Already here</div>'`, nil},
		{"alert inserted filled is spoken", `<div id="x"></div>`,
			`x.innerHTML = '<div role="alert">Error: required</div>'`, said(voSoundAlert, "Error: required")},
		{"alert inside an inserted wrapper", `<div id="x"></div>`,
			`x.innerHTML = '<section><p role="alert">Failed</p></section>'`, said(voSoundAlert, "Failed")},
		{"hidden alert inserted", `<div id="x"></div>`, `x.innerHTML = '<div role="alert" hidden>no</div>'`, nil},
		{"alert revealed", `<div role="alert" hidden id="x">Shown</div>`, `x.hidden = false`,
			said(voSoundAlert, "Shown")},
		{"content revealed in a region", `<div aria-live="polite"><p hidden id="x">Revealed</p></div>`, `x.hidden = false`,
			said("Revealed")},
		{"role becomes alert", `<div id="x">Now an alert</div>`, `x.setAttribute('role', 'alert')`,
			said(voSoundAlert, "Now an alert")},

		{"blank", `<div aria-live="polite" id="x"></div>`, `x.textContent = '   '`, nil},
		{"identical text node replaced", `<div role="status" id="x">Saved</div>`, `x.textContent = 'Saved'`, nil},
		{"log message remounted", `<div role="log" aria-relevant="additions" id="x"><p>Hello</p></div>`,
			`x.firstChild.remove(); const p = document.createElement('p'); p.textContent = 'Hello'; x.append(p)`, nil},
		{"log message remounted in 3 tasks", `<div role="log" aria-relevant="additions" id="x"><p>Hello</p></div>`,
			`for (let i = 0; i < 3; i++) { x.innerHTML = '<p>Hello</p>'; await tick(); }`, nil},
		{"two messages remounted in one commit", `<div role="log" aria-relevant="additions" id="x"><p>Q</p><p>A</p></div>`,
			`x.innerHTML = '<p>Q</p><p>A</p>'`, nil},
		{"indented messages remounted, twice", "<div role=\"log\" aria-relevant=\"additions\" id=\"x\">\n  <p>Q</p>\n  <p>A</p>\n</div>",
			`const remount = () => x.replaceChildren(...['Q', 'A'].map(s => Object.assign(document.createElement('p'), {textContent: s})));
			remount(); await tick(); remount()`, nil},
		{"indented messages remounted with an NBSP", "<div role=\"log\" aria-relevant=\"additions\" id=\"x\">\n  <p>Q</p>\n  <p>A</p>\n</div>",
			`x.replaceChildren(...['Q', 'A\u00a0'].map(s => Object.assign(document.createElement('p'), {textContent: s})))`,
			said("Q A")},
		{"remounted inside an atomic element", `<div aria-live="polite"><div aria-atomic="true" id="x">Page <span>2</span> of 5</div></div>`,
			`x.querySelector('span').replaceWith(Object.assign(document.createElement('span'), {textContent: '2'}))`, nil},
		{"remount and a real change", `<div role="log" aria-relevant="additions" id="x"><p>Q</p></div>`,
			`x.innerHTML = '<p>Q</p>'; await tick(); x.insertAdjacentHTML('beforeend', '<p>A</p>')`,
			said("A")},
		{"identical data", `<div aria-live="polite" id="x">Saved</div>`, `x.firstChild.data = 'Saved'`, nil},
		{"NBSP forces a repeat", `<div role="status" id="x">Saved</div>`, `x.textContent = 'Saved\u00a0'`,
			said("Saved")},
		{"thin space forces a repeat", `<div aria-live="polite" id="x"><span>Copied</span></div>`,
			`x.replaceChildren(document.createElement('span')); x.firstChild.textContent = 'Copied\u2009'`,
			said("Copied")},
		{"NBSP alone is blank", `<div aria-live="polite" id="x"></div>`, `x.textContent = '\u00a0'`, nil},
		{"alert in a fallback role list", `<div id="x"></div>`,
			`x.innerHTML = '<div><p role="alert status">Failed</p><p role="status alert">Not an alert</p></div>'`,
			said(voSoundAlert, "Failed")},
		{"identical re-render with CSS-hidden text", `<style>.sr-skip{display:none}</style><div role="status" id="x"><p>Saved<span class="sr-skip"> (hidden)</span></p></div>`,
			`x.innerHTML = '<p>Saved<span class="sr-skip"> (hidden)</span></p>'`, nil},
		{"CSS-hidden addition is silent", `<style>.sr-skip{display:none}</style><div aria-live="polite" id="x"></div>`,
			`x.innerHTML = '<p class="sr-skip">hidden</p>'`, nil},
		{"CSS-hidden addition to an atomic region", `<style>.sr-skip{display:none}</style><div role="status" id="x">Saved</div>`,
			`x.insertAdjacentHTML('beforeend', '<span class="sr-skip">x</span>')`, nil},
		{"CSS-hidden removal from an atomic region", `<style>.sr-skip{display:none}</style><div role="status" id="x">Saved<span class="sr-skip">x</span></div>`,
			`x.lastChild.remove()`, nil},
		{"attribute-hidden removal when removals are relevant", `<div aria-live="polite" aria-relevant="all" id="x">Saved<span hidden>x</span></div>`,
			`x.lastChild.remove()`, nil},
		// A known limit: a removed node is detached, so its CSS can't be read,
		// and stylesheet-hidden text removed from a region that lists
		// removals is spoken. Erring towards an extra announcement beats
		// remembering rendered text that goes stale and silences a real one.
		{"known limit: CSS-hidden removal when removals are relevant",
			`<style>.sr-skip{display:none}</style><div aria-live="polite" aria-relevant="all" id="x">Saved<span class="sr-skip">x</span></div>`,
			`x.lastChild.remove()`, said("x")},
		{"removal from an atomic region isn't relevant by default", `<div role="status" id="x">Page 3 <span>of 5</span></div>`,
			`x.lastChild.remove()`, nil},
		{"removal from an atomic region when relevant", `<div role="status" aria-relevant="additions removals" id="x">Page 3 <span>of 5</span></div>`,
			`x.lastChild.remove()`, said("Page 3")},
		{"clear then set the text it was inserted with", `<div role="status" id="x">Saved</div>`,
			`x.textContent = ''; await tick(); x.textContent = 'Saved'`, nil},
		{"coalesced re-render", `<div aria-live="polite" id="x"><span>1</span> <span>result</span></div>`,
			`x.replaceChildren(); for (const w of ['3', 'results', 'available']) { const s = document.createElement('span'); s.textContent = w; x.append(s, ' ') }`,
			said("3 results available")},
		{"one entry per region", `<div role="status" id="x"></div><div role="alert" id="y"></div>`,
			`x.textContent = 'a'; y.textContent = 'b'; x.textContent = 'c'`,
			said("c", voSoundAlert, "b")},
		{"focus and live in order", `<input id="x"><div role="status" id="y"></div>`,
			`x.focus(); y.textContent = 'hint'`, said("edit text", "blank", "hint")},
		{"capped", `<div aria-live="polite" id="x"></div>`, `x.textContent = 'a'.repeat(5000)`,
			said(strings.Repeat("a", 1024) + "…")},

		// VoiceOver's memory of an atomic region's last text.
		{"same text in another region", `<div role="status" id="x"></div><div role="status" id="y"></div>`,
			`x.textContent = 'Saved'; await tick(); y.textContent = 'Saved'`, said("Saved", "Saved")},
		{"different text in between", `<div role="status" id="x"></div>`,
			`for (const s of ['Golf', 'Hotel', 'Golf']) { x.textContent = ''; await tick(); x.textContent = s; await tick() }`,
			said("Golf", "Hotel", "Golf")},
		{"exact comparison", `<div role="status" id="x"></div>`,
			`for (const s of ['Mike', 'Mike.', 'november', 'November', 'Oscar', 'Oscar\u00a0']) { x.textContent = ''; await tick(); x.textContent = s; await tick() }`,
			said("Mike", "Mike.", "november", "November", "Oscar", "Oscar")},
		{"remount starts with no memory", `<div id="x"><div role="status">Sierra</div></div>`,
			`x.innerHTML = '<div role="status"></div>'; await tick(); x.firstChild.textContent = 'Sierra'`, said("Sierra")},
		{"non-atomic region repeats", `<div aria-live="polite" id="x"></div>`,
			`x.textContent = 'Saved'; await tick(); x.textContent = ''; await tick(); x.textContent = 'Saved'`, said("Saved", "Saved")},

		// Where NVDA's rules differ (see nvdaDiffers).
		{"clear then set the same text, twice", `<button id="x" onclick="const s = document.getElementById('y'); s.textContent = ''; setTimeout(() => { s.textContent = 'Saved' })">Save</button><div role="status" id="y"></div>`,
			`for (let i = 0; i < 2; i++) { x.click(); await tick(); await tick() }`, said("Saved")},
		{"another region's message in between", `<div role="status" id="x"></div><div role="status" id="y"></div>`,
			`x.textContent = 'India'; await tick(); y.textContent = 'Juliet'; await tick(); x.textContent = ''; await tick(); x.textContent = 'India'`,
			said("India", "Juliet")},
		{"inserted filled remembers its text", `<div id="x"></div>`,
			`x.innerHTML = '<div role="status">Sierra</div>'; await tick(); x.firstChild.textContent = ''; await tick(); x.firstChild.textContent = 'Sierra'`, nil},
		{"aria-atomic=false inside an atomic region", `<div role="status">Page <span aria-atomic="false" id="x">2</span> of 5</div>`,
			`x.textContent = '3'`, said("3")},
		{"atomic element inside a region", `<div aria-live="polite"><div aria-atomic="true">Page <b id="x">2</b> of 5</div></div>`,
			`x.textContent = '3'`, said("Page 3 of 5")},
		{"text appended to text", `<div aria-live="polite" id="x">Hello</div>`, `x.append(' world')`,
			said("world")},
		{"additions only, text added", `<div aria-live="polite" aria-relevant="additions" id="x"></div>`,
			`x.textContent = 'New'`, said("New")},
		{"aria-label changed", `<div aria-live="polite"><button id="x" aria-label="Play">▶</button></div>`,
			`x.setAttribute('aria-label', 'Pause')`, nil},
		{"aria-label and text changed", `<div aria-live="polite"><button id="x" aria-label="Play">Play</button></div>`,
			`x.setAttribute('aria-label', 'Pause'); x.textContent = 'Pause'`, said("Pause")},
		{"label equal to the old name from contents", `<div aria-live="polite"><button id="x">Play</button></div>`,
			`x.setAttribute('aria-label', 'Play'); x.textContent = 'Pause'`, said("Pause")},
		{"aria-label and inline child text changed", `<div aria-live="polite"><button id="x" aria-label="Play"><b>Play</b></button></div>`,
			`x.setAttribute('aria-label', 'Pause'); x.firstChild.textContent = 'Pause'`, said("Pause")},
		{"button text changed", `<div aria-live="polite"><button id="x">Play</button></div>`,
			`x.textContent = 'Pause'`, said("Pause")},
		{"alt changed", `<div aria-live="polite"><img id="x" alt="Loading" width="16" height="16" src="data:image/gif;base64,R0lGODlhAQABAAAAACwAAAAAAQABAAA="></div>`,
			`x.alt = 'Done'`, nil},
		{"title changed: the description", `<div aria-live="polite"><button id="x" title="Old">x</button></div>`,
			`x.title = 'New title'`, nil},
		{"aria-describedby set", `<div aria-live="polite"><button id="x">Save</button><span id="dd">old hint</span></div>`,
			`x.setAttribute('aria-describedby', 'dd')`, nil},
		{"aria-labelledby target changed outside the region", `<span id="y">Start</span><div aria-live="polite"><button aria-labelledby="y">■</button></div>`,
			`y.textContent = 'Stop'`, nil},
		{"aria-label removed: name from contents", `<div aria-live="polite"><button id="x" aria-label="Play">Pause</button></div>`,
			`x.removeAttribute('aria-label')`, nil},
		{"aria-labelledby target replaced outside the region", `<span id="w"><span id="y">Start</span></span><div aria-live="polite"><button aria-labelledby="y">X</button></div>`,
			`w.innerHTML = '<span id="y">Stop</span>'`, nil},
		{"id moved to another element", `<span id="y">Start</span><span id="z">Stop</span><div aria-live="polite"><button aria-labelledby="y">X</button></div>`,
			`y.removeAttribute('id'); z.id = 'y'`, nil},
		{"title on an input button", `<div aria-live="polite"><input type="button" id="x" value="Go"></div>`,
			`x.title = 'Opens'`, nil},
		{"name changed, text events dropped, additions only", `<div aria-live="polite" aria-relevant="additions"><div role="group" id="g" aria-label="A">one</div></div>`,
			`g.setAttribute('aria-label', 'B'); g.appendChild(Object.assign(document.createElement('img'), {alt: 'pic'}))`, said("pic")},
		{"name emptied, text appended", `<div aria-live="polite"><div role="group" id="g" aria-label="A">one</div></div>`,
			`g.setAttribute('aria-label', ''); g.append(' two')`, said("two")},
		{"editable region", `<div aria-live="polite" contenteditable id="x"></div>`, `x.textContent = 'typed'`,
			said("typed")},
		{"alert with a button", `<div id="x"></div>`,
			`x.innerHTML = '<div role="alert"><p>Saved</p><button>Undo</button></div>'`, said(voSoundAlert, "Saved Undo")},
	}
	run := func(code string, arg string) {
		t.Helper()
		if _, err := b.active.Evaluate(code, arg); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			run(`async (setup) => {
  const tick = () => new Promise((r) => setTimeout(r, 0));
  document.activeElement && document.activeElement.blur && document.activeElement.blur();
  document.body.innerHTML = setup;
  await tick(); await tick();
}`, c.setup)
			TakeAnnouncements(b)
			run(`async (change) => {
  const tick = () => new Promise((r) => setTimeout(r, 0));
  await (new Function('tick', 'return (async () => {' + change + '})()'))(tick);
  await tick(); await tick();
}`, withIDs(c.setup, c.change))
			got := TakeAnnouncements(b)
			if vo := preset.VoiceOverSaid(got); !reflect.DeepEqual(vo, c.want) && !(len(vo) == 0 && len(c.want) == 0) {
				t.Errorf("VoiceOver said %q, want %q", vo, c.want)
			}
			want, ok := nvdaDiffers[c.name]
			if !ok {
				// VoiceOver's alert earcon is its own.
				want = slices.DeleteFunc(slices.Clone(c.want), func(s string) bool { return s == voSoundAlert })
			}
			if nvda := preset.NVDASaid(got); !reflect.DeepEqual(nvda, want) && !(len(nvda) == 0 && len(want) == 0) {
				t.Errorf("NVDA said %q, want %q", nvda, want)
			}
		})
	}
}

// nvdaDiffers is the NVDA feed for the rules cases where it differs from
// VoiceOver's, by NVDA's live region support over Chromium's IA2 text events
// (see announcerJS):
//   - an element replaced by one with identical text is new to NVDA (text
//     set to what it was isn't);
//   - removals are never spoken, but text left in a run something was
//     removed from is, as Chromium reports the whole run inserted, and text
//     added to a run speaks the whole run;
//   - only the region root's aria-busy silences it, and busy ending says
//     nothing;
//   - the aria-atomic element is the changed object or, when the root is
//     atomic, its nearest atomic ancestor, whatever aria-atomic="false" is
//     in between;
//   - "additions" alone speaks the elements added, not text, and a
//     name or description change in a region is spoken;
//   - an editable object's changes aren't;
//   - an alert inserted is reported as an object ("alert", its text, then
//     its focusable parts), not read as a live region;
//   - NVDA keeps no memory of a region's text, so text written again after
//     the region was cleared is spoken again (VoiceOver's isn't).
//
// Focus is in NVDA's words too.
var nvdaDiffers = map[string][]string{
	"log message remounted":                                      {"Hello"},
	"log message remounted in 3 tasks":                           {"Hello", "Hello", "Hello"},
	"two messages remounted in one commit":                       {"Q A"},
	"indented messages remounted, twice":                         {"Q A", "Q A"},
	"remounted inside an atomic element":                         {"Page 2 of 5"},
	"remount and a real change":                                  {"Q", "A"},
	"identical re-render with CSS-hidden text":                   {"Saved"},
	"removals when relevant":                                     nil,
	"all":                                                        nil,
	"known limit: CSS-hidden removal when removals are relevant": nil,
	"removal from an atomic region isn't relevant by default":    {"Page 3"},
	"busy ancestor is silent":                                    {"loading"},
	"busy ends: spoken once":                                     nil,
	"busy ends on an ancestor, later":                            {"loaded"},
	"aria-atomic=false inside an atomic region":                  {"Page 3 of 5"},
	"atomic element inside a region":                             {"3"},
	"text appended to text":                                      {"Hello world"},
	"additions only, text added":                                 nil,
	"aria-label changed":                                         {"Pause"},
	"alt changed":                                                {"Done"},
	"title changed: the description":                             {"New title"},
	"aria-describedby set":                                       {"old hint"},
	"aria-labelledby target changed outside the region":          {"Stop"},
	"aria-labelledby target replaced outside the region":         {"Stop"},
	"id moved to another element":                                {"Stop"},
	"title on an input button":                                   {"Opens"},
	"name changed, text events dropped, additions only":          nil,
	"name emptied, text appended":                                nil,
	"editable region":                                            nil,
	"alert inserted filled is spoken":                            {"alert", "Error: required"},
	"alert inside an inserted wrapper":                           {"alert", "Failed"},
	"alert revealed":                                             {"alert", "Shown"},
	"role becomes alert":                                         {"alert", "Now an alert"},
	"alert in a fallback role list":                              {"alert", "Failed"},
	"alert with a button":                                        {"alert", "Saved", "Undo", "button"},
	"clear then set the text it was inserted with":               {"Saved"},
	"clear then set the same text, twice":                        {"Saved", "Saved"},
	"another region's message in between":                        {"India", "Juliet", "India"},
	"inserted filled remembers its text":                         {"Sierra"},
	"focus and live in order":                                    {"edit", "blank", "hint"},
	"capped":                                                     {strings.Repeat("a", 1024) + "..."}, // NVDA's Unicode normalization: "…" is "..."
}

// withIDs binds the setup's x and y ids as variables for change, since
// Function bodies don't see the window's named elements reliably.
func withIDs(setup, change string) string {
	var pre string
	for _, id := range []string{"x", "y"} {
		if strings.Contains(setup, `id="`+id+`"`) {
			pre += fmt.Sprintf("const %s = document.getElementById('%s'); ", id, id)
		}
	}
	return pre + change
}

// openAnnouncing opens Chromium on path, announcing, with what the start
// said taken.
func openAnnouncing(t *testing.T, srv *httptest.Server, path string) *Browser {
	t.Helper()
	b, _ := open(t, engine.Chromium)
	if err := Navigate(b, srv.URL+path); err != nil {
		t.Fatal(err)
	}
	if err := StartAnnouncing(b, ""); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	return b
}

// do runs actions on b and fails the test if one fails.
func do(t *testing.T, b *Browser, actions ...action.Action) {
	t.Helper()
	for _, d := range Perform(b, actions) {
		if !d.Succeeded {
			t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
		}
	}
}

// heard collects what VoiceOver says for a while: until it has said last, or
// for wait when last is "" (to show something stays silent).
func heard(t *testing.T, b *Browser, last string, wait time.Duration) []string {
	t.Helper()
	vo, _ := heardBoth(t, b, last, wait)
	return vo
}

// heardBoth collects what each screen reader says, until either has said
// last, or for wait when last is "".
func heardBoth(t *testing.T, b *Browser, last string, wait time.Duration) (vo, nvda []string) {
	t.Helper()
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		said := TakeAnnouncements(b)
		vo, nvda = append(vo, preset.VoiceOverSaid(said)...), append(nvda, preset.NVDASaid(said)...)
		ends := func(said []string) bool { return len(said) > 0 && said[len(said)-1] == last }
		if last != "" && (ends(vo) || ends(nvda)) {
			return vo, nvda
		}
		time.Sleep(50 * time.Millisecond)
	}
	return vo, nvda
}

func js(code string) action.Action {
	return action.Action{Type: action.TypeJavascript, Data: action.Javascript{Code: code}}
}

func press(key string) action.Action {
	return action.Action{Type: action.TypePress, Data: action.Press{Key: key}}
}

func click(sel string) action.Action {
	return action.Action{Type: action.TypeClick, Data: action.Click{Target: action.Target{Selector: &sel}}}
}

func typeText(sel, text string) action.Action {
	return action.Action{Type: action.TypeType, Data: action.Typing{Target: &action.Target{Selector: &sel}, Text: text}}
}

// A status region updated from a debounced search is heard after the input's
// own announcements, and a search with no results is too. VoiceOver echoes
// the character typed ("z"), not the field's value ("az").
func TestE2ELiveRegionSearch(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/search")
	do(t, b, click("#r"))
	if said := preset.VoiceOverSaid(TakeAnnouncements(b)); len(said) == 0 || said[0] != "Recipients" {
		t.Fatalf("focus said %q", said)
	}
	do(t, b, typeText("#r", "a"))
	said := heard(t, b, "2 results available", 3*time.Second)
	if len(said) < 2 || said[0] != "a" || said[len(said)-1] != "2 results available" || strings.Count(strings.Join(said, "|"), "results") != 1 {
		t.Errorf("said %q, want the typed character, then one 2 results available", said)
	}
	do(t, b, typeText("#r", "z"))
	if said := heard(t, b, "No matching users or groups.", 3*time.Second); len(said) < 2 || said[0] != "z" || said[len(said)-1] != "No matching users or groups." {
		t.Errorf("said %q", said)
	}
}

// react-select's log speaks its added spans as one announcement.
func TestE2ELiveRegionReactSelect(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/select")
	do(t, b, click("#s"))
	TakeAnnouncements(b)
	do(t, b, typeText("#s", "r"))
	want := "1 result available. Use Up and Down to choose options."
	if said := heard(t, b, want, 3*time.Second); len(said) == 0 || said[len(said)-1] != want {
		t.Errorf("said %q, want last %q", said, want)
	}
}

// An alert the page inserts filled is heard, after VoiceOver's alert
// earcon; so are focus moves and live announcements in one batch, in the
// order they happened.
func TestE2ELiveRegionAlertAndOrder(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/alert")
	do(t, b, click("#go"))
	if said := heard(t, b, "Error: name is required", 3*time.Second); len(said) < 2 || said[len(said)-2] != voSoundAlert || said[len(said)-1] != "Error: name is required" {
		t.Errorf("alert said %q", said)
	}

	b = openAnnouncing(t, srv, "/form")
	do(t, b,
		click("#a"),
		js(`(() => { const s = document.createElement('div'); s.setAttribute('role', 'status'); document.body.append(s); setTimeout(() => s.textContent = 'Draft saved', 0); })()`),
	)
	heard(t, b, "Draft saved", 3*time.Second)
	do(t, b,
		js(`document.querySelector('[role=status]').textContent = 'Saving'`),
		press("Tab"),
		js(`document.querySelector('[role=status]').textContent = 'Saved'`),
	)
	said := heard(t, b, "Saved", 3*time.Second)
	want := []string{"Saving", "Second", "edit text", voSoundInteract, "Saved"} // Tab interacts with the field (vo2753)
	if !reflect.DeepEqual(said, want) {
		t.Errorf("said %q, want %q", said, want)
	}
}

// A button that sets aria-expanded and fills a live region in the same task:
// NVDA speaks the live text first, then the button's state, as its live
// text reaches its event queue at once and the state change waits for the
// next core pump (liveBeforeChange); VoiceOver is heard saying only the
// live text, its "expanded" cut off (liveCutsChangeVO), whether the region
// holds the button (a log) or not. A state change alone (a collapse with no
// live text too) and a live region alone read as before.
func TestE2ELiveRegionBeforeStateChange(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Chat</title>
<div role="log" aria-relevant="additions" aria-label="Chat messages"><p>Here is the summary.</p><button id="r" aria-expanded="false">Reasoning</button></div>
<button id="s" aria-expanded="false">Show</button>
<div id="live" aria-live="polite"></div>
<button id="t" aria-expanded="false">Toggle</button>
<button id="late" aria-expanded="false">Late</button>
<button id="soon" aria-expanded="false">Soon</button>
<script>
const r = document.getElementById('r'), s = document.getElementById('s'), t = document.getElementById('t'), live = document.getElementById('live');
r.onclick = () => {
  if (r.getAttribute('aria-expanded') === 'true') { r.setAttribute('aria-expanded', 'false'); r.nextElementSibling.remove(); return; }
  r.setAttribute('aria-expanded', 'true'); const p = document.createElement('p'); p.textContent = 'Checked travel, payroll and software spend by quarter.'; r.after(p);
};
s.onclick = () => { s.setAttribute('aria-expanded', 'true'); live.textContent = 'Shown now'; };
t.onclick = () => t.setAttribute('aria-expanded', t.getAttribute('aria-expanded') !== 'true');
const late = document.getElementById('late'), soon = document.getElementById('soon');
late.onclick = () => { late.setAttribute('aria-expanded', 'true'); setTimeout(() => live.textContent = 'forty later', 40); };
soon.onclick = () => { soon.setAttribute('aria-expanded', 'true'); setTimeout(() => live.textContent = 'five later', 5); };
</script>`)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Tab"))
	for _, c := range []struct {
		name          string
		do            []action.Action
		nvda, vo, cut []string // vo is what VoiceOver is heard saying, cut what it cut off
	}{
		{"disclosure in a log", []action.Action{press("Enter")},
			[]string{"Checked travel, payroll and software spend by quarter.", "expanded"},
			[]string{"Checked travel, payroll and software spend by quarter."}, []string{"Reasoning", "expanded", "button"}},
		{"disclosure collapsed, no live text", []action.Action{press("Enter")},
			[]string{"collapsed"}, []string{"Reasoning", "collapsed", "button"}, []string{}},
		{"next button", []action.Action{press("Tab")}, nil, nil, nil},
		{"button and separate live region", []action.Action{press("Enter")},
			[]string{"Shown now", "expanded"}, []string{"Shown now"}, []string{"Show", "expanded", "button"}},
		{"live region alone", []action.Action{js(`document.getElementById('live').textContent = 'Saved'`)},
			[]string{"Saved"}, []string{"Saved"}, []string{}},
		{"last button", []action.Action{press("Tab")}, nil, nil, nil},
		{"state change alone", []action.Action{press("Enter")}, []string{"expanded"}, []string{"Toggle", "expanded", "button"}, []string{}},
		{"next button again", []action.Action{press("Tab")}, nil, nil, nil},
		// Live text 40 ms after the state change is past NVDA's pump delay
		// and VoiceOver's 20 ms: it stays after the control, which is heard;
		// 5 ms after, it jumps ahead for NVDA and cuts VoiceOver's off.
		{"live text 40 ms later", []action.Action{press("Enter"), js(`new Promise(r => setTimeout(r, 100))`)},
			[]string{"expanded", "forty later"}, []string{"Late", "expanded", "button", "forty later"}, []string{}},
		{"last button again", []action.Action{press("Tab")}, nil, nil, nil},
		{"live text 5 ms later", []action.Action{press("Enter"), js(`new Promise(r => setTimeout(r, 100))`)},
			[]string{"five later", "expanded"}, []string{"five later"}, []string{"Soon", "expanded", "button"}},
	} {
		for _, d := range Perform(b, c.do) {
			if !d.Succeeded {
				t.Fatalf("%s: %v failed: %s", c.name, d.Action.Type, *d.Reason)
			}
		}
		time.Sleep(200 * time.Millisecond)
		said := TakeAnnouncements(b)
		if c.nvda == nil {
			continue
		}
		vo, cut := []string{}, []string{}
		for _, it := range said {
			switch {
			case it.VoiceOver && it.VoiceOverCutOff:
				cut = append(cut, it.Text)
			case it.VoiceOver:
				vo = append(vo, it.Text)
			}
		}
		if nvda := preset.NVDASaid(said); !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) || !reflect.DeepEqual(cut, c.cut) {
			t.Errorf("%s: NVDA %q, want %q; VoiceOver heard %q, want %q; cut off %q, want %q", c.name, nvda, c.nvda, vo, c.vo, cut, c.cut)
		}
	}
}

// A combobox's ArrowDown sets aria-activedescendant and fills a status: for
// NVDA that is a focus event, pumped at once, so the live text stays after
// the option's speech, as before.
func TestE2ELiveRegionAfterActiveDescendant(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Combo</title>
<input id="c" role="combobox" aria-expanded="true" aria-controls="l" aria-label="City">
<ul id="l" role="listbox"><li id="o1" role="option">Paris</li><li id="o2" role="option">Rome</li></ul>
<div id="st" role="status"></div>
<script>
const c = document.getElementById('c');
c.onkeydown = e => { if (e.key === 'ArrowDown') { c.setAttribute('aria-activedescendant', 'o1'); document.getElementById('st').textContent = 'Option 1 of 2'; } };
</script>`)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	nvda, vo, _ := browseStep(t, b, press("ArrowDown"))
	// The list outside the combo box is announced with its first option.
	if p, o := slices.Index(nvda, "Paris"), slices.Index(nvda, "Option 1 of 2"); p < 0 || o < p {
		t.Errorf("NVDA %q, want Paris before Option 1 of 2; VoiceOver %q", nvda, vo)
	}
}

// A select popup closing gives the focus back to the select, a focus event
// NVDA pumps at once: the value is not reordered before "Showing".
func TestE2ESelectPopupCloseNotMarked(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Sel</title>
<select id="s" aria-label="Fruit"><option>Apple</option><option>Banana</option><option>Date</option></select>
<p aria-live="polite" id="log"></p>
<script>
const s = document.getElementById('s');
s.onchange = () => { document.getElementById('log').textContent = 'Showing ' + s.value; };
</script>`)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	browseStep(t, b, press("Alt+ArrowDown"))
	browseStep(t, b, press("ArrowDown"))
	nvda, vo, _ := browseStep(t, b, press("Escape"))
	if want := []string{"Banana", "collapsed", "Showing Banana"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA %q after closing the popup, want %q; VoiceOver %q", nvda, want, vo)
	}
}

// Live regions speak in the active tab only, iframes' included: not in a
// background tab; after a switch, the new tab's do.
func TestE2ELiveRegionTabsAndFrames(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	status := `(() => { let s = document.getElementById('s'); if (!s) { s = document.createElement('div'); s.id = 's'; s.setAttribute('role', 'status'); document.body.append(s); } setTimeout(() => s.textContent = %q, 50); })()`
	do(t, b, js(fmt.Sprintf(status, "")))
	do(t, b,
		action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}},
		action.Action{Type: action.TypeGoTo, Data: action.GoTo{URL: srv.URL + "/blank"}},
		nvdaMode(action.NVDAModeFocus), // the page loading put NVDA in browse mode
		js(fmt.Sprintf(status, "")),
	)
	TakeAnnouncements(b)
	// The background tab (the first) updates: silent.
	if _, err := b.context.Pages()[0].Evaluate(fmt.Sprintf(status, "background")); err != nil {
		t.Fatal(err)
	}
	do(t, b, js(fmt.Sprintf(status, "foreground")))
	if said := heard(t, b, "", time.Second); !reflect.DeepEqual(said, []string{"foreground"}) {
		t.Errorf("said %q, want only foreground", said)
	}
	do(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	TakeAnnouncements(b)
	do(t, b, js(fmt.Sprintf(status, "back")))
	if said := heard(t, b, "back", 3*time.Second); len(said) == 0 || said[len(said)-1] != "back" {
		t.Errorf("after the switch said %q", said)
	}

	b = openAnnouncing(t, srv, "/frame")
	do(t, b, js(`document.querySelector('iframe').contentDocument.getElementById('s').textContent = 'in a frame'`))
	if vo, nvda := heardBoth(t, b, "in a frame", 3*time.Second); !reflect.DeepEqual(vo, []string{"in a frame"}) || !reflect.DeepEqual(nvda, []string{"in a frame"}) {
		t.Errorf("iframe: VoiceOver %q, NVDA %q, want both to say in a frame", vo, nvda)
	}
	// An alert in a frame, which NVDA reads from the frame's document.
	do(t, b, js(`document.querySelector('iframe').contentDocument.body.insertAdjacentHTML('beforeend', '<div role="alert"><p>Frame error</p><button>Retry</button></div>')`))
	if vo, nvda := heardBoth(t, b, "button", 3*time.Second); !reflect.DeepEqual(vo, []string{voSoundAlert, "Frame error Retry"}) ||
		!reflect.DeepEqual(nvda, []string{"alert", "Frame error", "Retry", "button"}) {
		t.Errorf("alert in an iframe: VoiceOver %q, NVDA %q", vo, nvda)
	}
	// VO+Command+F / Shift+F move VoiceOver's cursor to the next / previous
	// frame; voSoundNotFound past the last.
	TakeAnnouncements(b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+Shift+F", []string{voSoundNotFound}},
		{"VO+Command+F", []string{"in a frame Frame error Retry frame", // an unnamed frame named by its text, as the rotor words it
			"You are currently on a frame.",
			"To enter this frame, press Control-Option-Shift-Down Arrow."}},
		{"VO+Command+F", []string{voSoundNotFound}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
}

// Focus announcements are unchanged and carry no stray live entries, and a
// browser that isn't announcing installs nothing.
func TestE2EAnnouncerFocusRegression(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/form")
	do(t, b, press("Tab"), press("Tab"), typeText("#b", "x"))
	said, nvda := heardBoth(t, b, "", 500*time.Millisecond)
	want := []string{"First", "edit text", "Prefs", "form", voSoundInteract, "Second", "edit text", voSoundInteract, "x"} // Tab interacts with each field (vo2753)
	if !reflect.DeepEqual(said, want) {
		t.Errorf("said %q, want %q", said, want)
	}
	// The same steps in NVDA's wording and order.
	if want := []string{"main landmark", "Prefs", "form landmark", "First", "edit", "blank", "Second", "edit", "blank", "x"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA said %q, want %q", nvda, want)
	}

	quiet, _ := open(t, engine.Chromium)
	if err := Navigate(quiet, srv.URL+"/search"); err != nil {
		t.Fatal(err)
	}
	if got, err := quiet.active.Evaluate(`() => typeof window.__aclioAnnouncer`); err != nil || got != "undefined" {
		t.Errorf("not announcing: __aclioAnnouncer is %v, %v", got, err)
	}
	if _, err := Snapshot(quiet, preset.Perception{Tabs: true}, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

// NVDA hears a live region's messages remounted with identical text, every
// time; VoiceOver doesn't. Focus moves and genuinely new messages are the
// same in both, in the same order.
func TestE2ELiveRegionNVDA(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/chat")
	do(t, b,
		js(`rerender()`),
		press("Tab"),
		js(`rerender()`),
		js(`document.getElementById('log').insertAdjacentHTML('beforeend', '<p>New</p>')`),
		js(`rerender()`),
	)
	vo, nvda := heardBoth(t, b, "Q A New", 3*time.Second)
	if want := []string{"Ask", "button", "New"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VoiceOver said %q, want %q", vo, want)
	}
	if want := []string{"Q A", "Ask", "button", "Q A", "New", "Q A New"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA said %q, want %q", nvda, want)
	}
}

// NVDA's live region rules, as heard: an inserted alert reported as an object
// (its text as its description, then its focusable parts), and a region's
// changes as NVDA's support for Chromium's text events reads them.
func TestE2ELiveRegionNVDARules(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	expect := func(label, code string, wantVO, wantNVDA []string) {
		t.Helper()
		do(t, b, js(code))
		vo, nvda := heardBoth(t, b, "", 700*time.Millisecond)
		if !reflect.DeepEqual(vo, wantVO) && !(len(vo) == 0 && len(wantVO) == 0) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		if !reflect.DeepEqual(nvda, wantNVDA) && !(len(nvda) == 0 && len(wantNVDA) == 0) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
	}
	expect("alert", `document.body.insertAdjacentHTML('beforeend', '<div role="alert">Error: name is required</div>')`,
		[]string{voSoundAlert, "Error: name is required"}, []string{"alert", "Error: name is required"})
	expect("named alert with a button", `document.body.insertAdjacentHTML('beforeend', '<div role="alert" aria-label="Upload"><p>Saved</p><button>Undo</button></div>')`,
		[]string{voSoundAlert, "Saved Undo"}, []string{"Upload", "alert", "Saved", "Undo", "button"})
	expect("alert with a heading alone", `document.body.insertAdjacentHTML('beforeend', '<div role="alert"><h2>Failed</h2></div>')`,
		[]string{voSoundAlert, "Failed"}, []string{"alert", "Failed", "heading", "level 2"})
	// Focus moved into the alert as it was inserted: NVDA reports the focus
	// (entering the alert), not its alert event. In focus mode (the
	// session's default) focus entering the alert speaks it as an object,
	// with its Dialog overlay's description, its message text; VoiceOver
	// hears no more.
	expect("alert with focus in it", `document.body.insertAdjacentHTML('beforeend', '<div role="alert" id="fa"><p>Unsaved</p><button>Save</button></div>'); document.querySelector('#fa button').focus()`,
		[]string{"alert", "Save", "button", voSoundAlert, "Unsaved Save"}, []string{"alert", "Unsaved", "Save", "button"})
	// In browse mode the focus is read from the buffer (speakTextInfo),
	// whose alert field has no Dialog description: no message text.
	do(t, b, js(`document.activeElement.blur()`), action.Action{Type: action.TypeNVDAChangeMode, Data: action.NVDAChangeMode{Mode: action.NVDAModeBrowse}})
	heardBoth(t, b, "", 700*time.Millisecond)
	expect("alert with focus in it, browse mode", `document.body.insertAdjacentHTML('beforeend', '<div role="alert" id="fb"><p>Unsent</p><button>Send</button></div>'); document.querySelector('#fb button').focus()`,
		[]string{"alert", "Send", "button", voSoundAlert, "Unsent Send"}, []string{"Send", "button"})
	do(t, b, action.Action{Type: action.TypeNVDAChangeMode, Data: action.NVDAChangeMode{Mode: action.NVDAModeFocus}})
	TakeAnnouncements(b)
	// The focus itself an alert, in focus mode: its message text after
	// "alert", as its description. VoiceOver says what it did before.
	expect("alert set up", `document.body.insertAdjacentHTML('beforeend', '<button id="fd">Go</button><div role="alert" tabindex="-1" id="fc"><p>Timed out</p></div>'); document.getElementById('fd').focus()`,
		[]string{"Go", "button", voSoundAlert, "Timed out"}, []string{"Go", "button", "alert", "Timed out"})
	expect("focused alert", `document.getElementById('fc').focus()`, []string{"alert", "You are currently on an alert."}, []string{"alert", "Timed out"})
	expect("region set up", `document.body.insertAdjacentHTML('beforeend', '<div aria-live="polite" id="r">Hello</div>')`, nil, nil)
	expect("text appended", `document.getElementById('r').append(' world')`, []string{"world"}, []string{"Hello world"})
	// One text node for two with the same text: no change to NVDA, nor to
	// what VoiceOver hears rendered.
	expect("same text, one node", `document.getElementById('r').textContent = 'Hello world'`, nil, nil)
	expect("same text again", `document.getElementById('r').textContent = 'Hello world'`, nil, nil)
	expect("removed", `document.getElementById('r').replaceChildren()`, nil, nil)

	// Revealed with no hidden, aria-hidden or role change: by a class, a
	// style, a popover or a <details>. To Chromium the node goes from
	// ignored to shown as with a hidden removal (OnIgnoredChanged), so NVDA
	// hears its alert event or the region's inserted text, and VoiceOver an
	// alert's sound and text or the region's added text, as for a hidden
	// removal.
	expect("CSS-hidden set up", `document.body.insertAdjacentHTML('beforeend', '<style>.d-none{display:none}.is-hidden{visibility:hidden}</style>'
		+ '<div role="alert" class="d-none" id="ca">Card declined</div>'
		+ '<div role="alert" class="d-none is-hidden" id="cb">Still hidden</div>'
		+ '<div aria-live="polite"><div id="toast" style="display:none">Saved to drafts</div></div>'
		+ '<div popover="manual" role="alert" id="pa">Link copied</div>'
		+ '<style>.tip{display:none}.open .tip{display:block}</style><div id="wr"><div aria-live="polite"><span class="tip">Copied</span></div></div>'
		+ '<div role="log"><details id="dt"><summary>Show more</summary><p>Retried twice</p></details></div>')`, nil, nil)
	expect("alert revealed by a class", `document.getElementById('ca').classList.remove('d-none')`,
		[]string{voSoundAlert, "Card declined"}, []string{"alert", "Card declined"})
	expect("alert still hidden by another class", `document.getElementById('cb').classList.remove('d-none')`, nil, nil)
	expect("region content revealed by a style", `document.getElementById('toast').style.display = 'block'`,
		[]string{"Saved to drafts"}, []string{"Saved to drafts"})
	expect("popover alert shown", `document.getElementById('pa').showPopover()`, []string{voSoundAlert, "Link copied"}, []string{"alert", "Link copied"})
	expect("details opened in a log", `document.getElementById('dt').open = true`, []string{"Retried twice"}, []string{"Retried twice"})
	expect("revealed again by the same class change", `document.getElementById('ca').classList.remove('d-none')`, nil, nil)
	expect("region content revealed by an ancestor class", `document.getElementById('wr').classList.add('open')`, []string{"Copied"}, []string{"Copied"})
}

// In a real multi-select listbox, NVDA says "not selected" for an unselected
// option, on arrival and when Space deselects it; VoiceOver doesn't. NVDA
// doesn't say "selected" on arriving at a selected option (VoiceOver does),
// and words the rest its own way ("list" for the listbox). An option with no
// aria-selected at all is reported as Chromium exposes it.
func TestE2ENotSelected(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/multi")
	do(t, b, press("Tab"))
	vo, nvda := heardBoth(t, b, "", time.Second)
	// VoiceOver's focus is the active descendant, the list box unsaid
	// (preset.voDescendantFocus).
	if want := []string{"Apple", "selected", "1 of 3"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("enter: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"Fruit", "list", "Apple", "1 of 3"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("enter: NVDA %q, want %q", nvda, want)
	}
	do(t, b, press("ArrowDown"))
	vo, nvda = heardBoth(t, b, "", time.Second)
	if want := []string{"Banana", "2 of 3"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("arrive on Banana: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"Banana", "not selected", "2 of 3"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("arrive on Banana: NVDA %q, want %q", nvda, want)
	}
	do(t, b, press("ArrowUp"), press("Space"))
	vo, nvda = heardBoth(t, b, "", time.Second)
	// Deselected in place in a multi-selectable list box: VoiceOver says
	// Apple again in full (Chromium's ReplaceNativeObject on the focus).
	if want := []string{"Apple", "selected", "1 of 3", "Apple", "1 of 3"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("deselect Apple: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"Apple", "1 of 3", "not selected"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("deselect Apple: NVDA %q, want %q", nvda, want)
	}
	do(t, b, press("ArrowDown"), press("ArrowDown"))
	vo, nvda = heardBoth(t, b, "", time.Second)
	if want := []string{"Banana", "2 of 3", "Cherry", "3 of 3"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("on to Cherry: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"Banana", "not selected", "2 of 3", "Cherry", "not selected", "3 of 3"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("on to Cherry (no aria-selected): NVDA %q, want %q", nvda, want)
	}
	// A focused row unselected says "not selected" (a change on the focus,
	// State.FOCUSED); with focus on a button inside it, the row is a focus
	// ancestor, not FOCUSED: unselected, nothing, selected again,
	// "selected" (_processNegativeStates). VoiceOver says nothing of the
	// changes.
	do(t, b, js(`document.body.innerHTML = '<div role="grid" aria-label="Inbox"><div role="row" id="r" tabindex="-1" aria-selected="true">'
		+ '<div role="gridcell"><button id="star">Star</button></div></div></div>';
		document.getElementById('r').focus()`))
	heardBoth(t, b, "", time.Second)
	same := func(got, want []string) bool { return reflect.DeepEqual(got, want) || len(got) == 0 && len(want) == 0 }
	for _, c := range []struct {
		label, js string
		nvda, vo  []string
	}{
		{"focused row unselected", `document.getElementById('r').setAttribute('aria-selected', 'false')`, []string{"not selected"}, nil},
		{"focused row selected", `document.getElementById('r').setAttribute('aria-selected', 'true')`, []string{"selected"}, nil},
		{"star focused", `document.getElementById('star').focus()`, []string{"Star", "row 1", "column 1", "Star", "button"}, []string{"Star", "button", onIn("button", "table"), buttonHint}},
		{"row around the focus unselected", `document.getElementById('r').setAttribute('aria-selected', 'false')`, nil, nil},
		{"row around the focus selected", `document.getElementById('r').setAttribute('aria-selected', 'true')`, []string{"selected"}, nil},
	} {
		do(t, b, js(c.js))
		vo, nvda := heardBoth(t, b, "", time.Second)
		if !same(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.label, nvda, c.nvda)
		}
		if !same(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.label, vo, c.vo)
		}
	}
}

// Arrowing between ARIA tabs with a roving tabindex, focus and
// aria-selected moving together: NVDA says the new tab once per press, as
// NVDA 2027.2 does (#21166). Its event_selection on the focused tab only
// runs event_stateChange (NVDAObjects/__init__.py), which repeats no state
// already spoken with the focus, and a tab is never inside the panel it
// controls (ia2Web.Ia2Web.isDescendantOf), so it isn't reported as focus a
// second time. The same in focus mode reached by Tab from browse mode
// (a tab is in browseMode's SWITCH_TO_PASS_THROUGH_ON_FOCUS_ROLES) and
// after NVDA+Space, and with one script focusing the tab and setting
// aria-selected (a later aria-selected says "selected" alone, as NVDA's
// event_stateChange on the focus does). VoiceOver's feed is pinned as it is.
func TestE2EAriaTabsArrowKeys(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/tabsarrow")
	tabHint := []string{onIn("tab", "tab group"), "To select this tab, press Control-Option-Space."}
	same := func(got, want []string) bool { return reflect.DeepEqual(got, want) || len(got) == 0 && len(want) == 0 }
	step := func(label string, a action.Action, wantNVDA, wantVO []string) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, a)
		if !same(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
		if !same(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
	}
	// The tab as each says it on arriving by an arrow.
	tab := func(name, pos string) (nvda, vo []string) {
		return []string{name, "tab", "selected", pos}, append([]string{name, "selected", "tab", pos}, tabHint...)
	}
	arrow := func(label, key, name, pos string) {
		t.Helper()
		nvda, vo := tab(name, pos)
		step(label, press(key), nvda, vo)
	}
	// Tab into the tab list: its name and role, then the first tab.
	enter := func(label string, nvdaAfter ...string) {
		t.Helper()
		nvda, vo := tab("Overview", "1 of 3")
		step(label, press("Tab"),
			append(append([]string{"Sections", "tab control"}, nvda...), nvdaAfter...),
			append(vo[:4:4], append([]string{"Sections", "tab group"}, tabHint...)...))
	}

	// Focus mode, NVDA's mode here until browse mode is asked for.
	enter("Tab in focus mode")
	arrow("focus mode, first ArrowRight", "ArrowRight", "Specs", "2 of 3")
	arrow("focus mode, second ArrowRight", "ArrowRight", "Reviews", "3 of 3")

	// Focus mode after NVDA+Space from browse mode.
	step("NVDA+Space to browse mode", press("NVDA+Space"), []string{"(sound: browse mode)"}, nil)
	step("NVDA+Space to focus mode", press("NVDA+Space"), []string{"(sound: focus mode)"}, nil)
	arrow("NVDA+Space's focus mode, first ArrowRight", "ArrowRight", "Overview", "1 of 3")
	arrow("NVDA+Space's focus mode, second ArrowRight", "ArrowRight", "Specs", "2 of 3")

	// One script focusing the next tab and then setting aria-selected:
	// Chromium sends both events after the task, so once too.
	nvda, vo := tab("Reviews", "3 of 3")
	step("focus and aria-selected in one script", js(`const [a, s] = ['tb', 'tc'].map((id) => document.getElementById(id));
s.tabIndex = 0; a.tabIndex = -1; s.focus(); a.setAttribute('aria-selected', 'false'); s.setAttribute('aria-selected', 'true')`), nvda, vo)

	// Focus mode reached by Tab from browse mode, on a fresh page.
	b = openAnnouncing(t, srv, "/tabsarrow")
	step("browse mode", nvdaMode(action.NVDAModeBrowse), []string{"(sound: browse mode)"}, nil)
	enter("Tab from browse mode", "(sound: focus mode)")
	arrow("Tab's focus mode, first ArrowRight", "ArrowRight", "Specs", "2 of 3")
	arrow("Tab's focus mode, second ArrowRight", "ArrowRight", "Reviews", "3 of 3")
}

// VoiceOver is a separate program: switching NVDA to another mode doesn't
// turn it off. NVDA speaks as it always did, and VoiceOver goes on
// speaking in every mode.
func TestE2ENVDAModeKeepsVoiceOverOn(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/form")
	mode := func(m action.NVDAMode) action.Action {
		return action.Action{Type: action.TypeNVDAChangeMode, Data: action.NVDAChangeMode{Mode: m}}
	}
	// Review from focus mode: Tab still moves focus as in focus mode, and
	// both readers speak it (Browse and Native selection switch to focus
	// mode by themselves in a text field, see TestE2EBrowseModeSwitching;
	// Sleep silences NVDA alone, see TestE2ESleepMode).
	do(t, b, press("Tab"), mode(action.NVDAModeReview), press("Tab"))
	vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
	if want := []string{"First", "edit text", "Prefs", "form", voSoundInteract, "Second", "edit text", voSoundInteract, onIn("edit text", "form"), fieldHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VoiceOver said %q, want %q (on in Review too)", vo, want)
	}
	if want := []string{"main landmark", "Prefs", "form landmark", "First", "edit", "blank", "Document review", "Second", "edit", "blank"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA said %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeReview {
		t.Errorf("mode = %q", got)
	}
	do(t, b, mode(action.NVDAModeFocus), press("Tab"))
	vo, nvda = heardBoth(t, b, "", 500*time.Millisecond)
	// VoiceOver gives the button its hint too (hints.go).
	if want := []string{"Save", "button"}; !reflect.DeepEqual(vo, append(want, onIn("button", "form"), buttonHint)) || !reflect.DeepEqual(nvda, want) {
		t.Errorf("back in Focus: VoiceOver %q, NVDA %q, want both %q (VoiceOver with its hint)", vo, nvda, want)
	}
}
