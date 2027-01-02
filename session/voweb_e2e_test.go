package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's Navigate Images: Never walks past every image; With
// Descriptions (the default) and Always land on all of these, as Chrome
// hands an <img> without alt text its URL tail as its description
// (voImageURLName: from the src's last '/' on, the query kept, nothing
// decoded; a data: URL's too), said through VoiceOver's punctuation
// setting ("/" is "slash" at Some) then "image".
func TestE2EVoiceOverNavigateImages(t *testing.T) {
	e2e(t)
	const dot = `data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='10'/%3E`
	srv := pageServer(t, `<!doctype html><title>Images</title>
<h1>Shop</h1>
<img src="`+dot+`" width="10" height="10">
<img src="/img/red%20apple.png?v=2" width="10" height="10">
<img src="`+dot+`" width="10" height="10" alt="Logo">
<p>End</p>`)
	all := [][]string{{"Shop", "heading level 1", onPage("heading level 1")}, {"slash percent 3E", "image", onPage("image")}, {"slash red percent 20apple.png?v equals 2", "image", onPage("image")}, {"Logo", "image", onPage("image")}, {"End"}}
	for _, c := range []struct {
		images preset.VoiceOverNavigateImages
		want   [][]string
	}{
		{"", all},
		{preset.VoiceOverImagesNever, [][]string{{"Shop", "heading level 1", onPage("heading level 1")}, {"End"}}},
		{preset.VoiceOverImagesAlways, all},
	} {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverNavigateImages(b, c.images)
		for i, want := range c.want {
			_, vo, results := browseStep(t, b, press("VO+ArrowRight"))
			if !reflect.DeepEqual(vo, want) {
				t.Errorf("%q, step %d: VoiceOver %q, want %q (%q)", c.images, i+1, vo, want, results)
			}
		}
	}
}

// An inline <svg> is an image to VoiceOver: Blink exposes one with no
// accessible children as an image (role "image" from CDP), and one with
// them (a <text>, an <a>) keeps Chromium's SvgRoot, which
// ax_platform_node_cocoa.mm gives NSAccessibilityImageRole, with the role word
// IDS_AX_ROLE_GRAPHIC, "graphic"; a labelled one is said
// "<name>", "graphic", and is found by the rotor's
// Images list, VO+Command+G and Quick Nav's G and i, and described by
// VO+Shift+L; an unlabelled one is skipped by the VoiceOver cursor under
// Navigate Images' default, With Descriptions, and said "graphic" under Always
// (the rotor and find commands list it, as an <img> without alt); an
// aria-hidden one stays silent; a link in one stays an item. NVDA's speech
// is as before.
func TestE2EVoiceOverSvgImage(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Svgs</title>
<h1>Shop</h1>
<svg aria-label="Logo" width="10" height="10"><path d="M0 0h10v10z"/></svg>
<svg width="10" height="10"><title>Chart</title><path d="M0 0h10v10z"/></svg>
<svg width="10" height="10"><path d="M0 0h10v10z"/></svg>
<svg aria-label="Map" width="100" height="20"><text x="0" y="15">Hi</text></svg>
<svg width="100" height="20"><text x="0" y="15">Plot</text></svg>
<svg aria-hidden="true" width="10" height="10"><title>Hidden</title><path d="M0 0h10v10z"/></svg>
<svg width="100" height="20"><a href="#go"><text x="0" y="15">Go</text></a></svg>
<p>End</p>`)
	logo, chart, mapImg := []string{"Logo", "image", onPage("image")}, []string{"Chart", "image", onPage("image")}, []string{"Map", "graphic", onPage("graphic")}
	heading, link, end := []string{"Shop", "heading level 1", onPage("heading level 1")}, []string{"Go", "link", onPage("link"), linkHint}, []string{"End"}
	for _, c := range []struct {
		images preset.VoiceOverNavigateImages
		want   [][]string
	}{
		{"", [][]string{heading, logo, chart, mapImg, link, end}},
		{preset.VoiceOverImagesNever, [][]string{heading, link, end}},
		{preset.VoiceOverImagesAlways, [][]string{heading, logo, chart, {"image", onPage("image")}, mapImg, {"graphic", onPage("graphic")}, {"graphic", onPage("graphic"), "To enter this graphic, press Control-Option-Shift-Down Arrow."}, link, end}},
	} {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverNavigateImages(b, c.images)
		for i, want := range c.want {
			_, vo, results := browseStep(t, b, press("VO+ArrowRight"))
			if !reflect.DeepEqual(vo, want) {
				t.Errorf("%q, step %d: VoiceOver %q, want %q (%q)", c.images, i+1, vo, want, results)
			}
		}
	}

	// The rotor's Images list.
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorImages})
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+U", []string{"Images menu", "Logo image"}},
		{"ArrowDown", []string{"Chart image"}},
		{"ArrowDown", []string{"image"}},
		{"ArrowDown", []string{"Map graphic"}},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("Images list, %s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
	}
	browseStep(t, b, press("Escape"))
	// VO+Command+G and VO+Shift+L.
	b = openAnnouncing(t, srv, "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+G", logo},
		{"VO+Command+G", chart},
		{"VO+Shift+L", []string{"Chart"}},
		{"VO+Command+G", []string{"image", onPage("image")}},
		{"VO+Command+G", mapImg},
		{"VO+Shift+L", []string{"Map"}},
		{"VO+Command+Shift+G", []string{"image", onPage("image")}},
		{"VO+Command+Shift+G", chart},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
	}
	// Single-key Quick Nav's G and i.
	b = openAnnouncing(t, srv, "/")
	browseStep(t, b, press("VO+q"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"g", logo},
		{"i", chart},
		{"g", []string{"image", onPage("image")}},
		{"i", mapImg},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("Quick Nav %s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
	}

	// NVDA's feed for the page in browse mode, as before.
	b = openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	var nvda [][]string
	for _, key := range []string{"Control+Home", "ArrowDown", "ArrowDown", "ArrowDown", "ArrowDown", "ArrowDown", "Control+Home", "g", "g", "g", "g"} {
		got, _, _ := browseStep(t, b, press(key))
		nvda = append(nvda, got)
	}
	want := [][]string{
		{"heading", "level 1", "Shop"}, {"graphic", "Logo", "graphic", "Chart", "graphic"}, {"Hi"}, {"Plot"}, {"same page", "link", "Go"}, {"End"},
		{"heading", "level 1", "Shop"}, {"Logo", "graphic"}, {"Chart", "graphic"}, {"graphic"}, {"graphic"},
	}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA: %q, want %q", nvda, want)
	}
}

// The WAI-ARIA Graphics roles: Chromium hands VoiceOver a graphics-document
// as an AXGroup with "graphics document" as its role description, and a
// graphics-symbol as an AXImage described "graphics symbol"
// (ax_platform_node_cocoa.mm, IDS_AX_ROLE_GRAPHICS_*). The document is an
// item of the VoiceOver cursor and the Item Chooser; the symbol is an image
// to VO+Command+G, Quick Nav I, the rotor's Images list and Navigate Images
// (an unnamed one is skipped "With Descriptions").
func TestE2EVoiceOverGraphicsRoles(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Graphics</title>
<h1>Sales</h1>
<svg role="graphics-document" aria-label="Sales chart" width="10" height="10"><path d="M0 0h10v10z"/></svg>
<p>Legend</p>
<svg role="graphics-symbol" aria-label="Star" width="10" height="10"><path d="M0 0h10v10z"/></svg>
<svg role="graphics-symbol" width="10" height="10"><path d="M0 0h10v10z"/></svg>
<svg role="graphics-document" aria-label="Bars" width="10" height="10"><g role="graphics-object" aria-label="Bar 1"><path d="M0 0h10v10z"/></g><g role="graphics-object" aria-label="Bar 2"><path d="M0 0h10v10z"/></g></svg>
<p>End</p>`)
	heading := []string{"Sales", "heading level 1", onPage("heading level 1")}
	chart := []string{"Sales chart", "graphics document", onPage("graphics document")}
	star := []string{"Star", "graphics symbol", onPage("graphics symbol")}
	legend, end := []string{"Legend"}, []string{"End"}
	bars := []string{"Bars", "graphics document", onPage("graphics document"), "To enter this graphics document, press Control-Option-Shift-Down Arrow."}
	bar1 := []string{"Bar 1", "graphics object", "You are currently on a graphics object, inside of a graphics document."}
	bar2 := []string{"Bar 2", "graphics object", "You are currently on a graphics object, inside of a graphics document."}
	for _, c := range []struct {
		images preset.VoiceOverNavigateImages
		want   [][]string
	}{
		{"", [][]string{heading, chart, legend, star, bars, bar1, bar2, end}},
		{preset.VoiceOverImagesNever, [][]string{heading, chart, legend, bars, bar1, bar2, end}},
		{preset.VoiceOverImagesAlways, [][]string{heading, chart, legend, star, {"graphics symbol", onPage("graphics symbol")}, bars, bar1, bar2, end}},
	} {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverNavigateImages(b, c.images)
		for i, want := range c.want {
			_, vo, results := browseStep(t, b, press("VO+ArrowRight"))
			if !reflect.DeepEqual(vo, want) {
				t.Errorf("%q, step %d: VoiceOver %q, want %q (%q)", c.images, i+1, vo, want, results)
			}
		}
	}

	// The Item Chooser.
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, press("VO+I"))
	a := b.announcer
	a.mu.Lock()
	var items []string
	for _, it := range a.vo.menu.lists[0].items {
		items = append(items, it.text)
	}
	a.mu.Unlock()
	if want := []string{"Sales heading level 1", "Sales chart graphics document", "Legend", "Star graphics symbol", "graphics symbol", "Bar 1 graphics object", "Bar 2 graphics object", "End"}; !reflect.DeepEqual(items, want) {
		t.Errorf("Item Chooser: %q, want %q", items, want)
	}
	browseStep(t, b, press("Escape"))

	// The rotor's Images list: the symbol, not the document.
	b = openAnnouncing(t, srv, "/")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorImages})
	if _, vo, results := browseStep(t, b, press("VO+U")); !reflect.DeepEqual(vo, []string{"Images menu", "Star graphics symbol"}) {
		t.Errorf("Images list: VoiceOver %q (%q)", vo, results)
	}
	browseStep(t, b, press("Escape"))

	// VO+Command+G and single-key Quick Nav's I find the symbol alone.
	for _, keys := range [][]string{{"VO+Command+G"}, {"VO+q", "i"}} {
		b = openAnnouncing(t, srv, "/")
		var vo []string
		var results []string
		for _, k := range keys {
			_, vo, results = browseStep(t, b, press(k))
		}
		if !reflect.DeepEqual(vo, star) {
			t.Errorf("%q: VoiceOver %q, want %q (%q)", keys, vo, star, results)
		}
	}
}

// A <header> or <footer> scoped to an <article> is no landmark: the
// session's Chrome reports role sectionheader / sectionfooter (Chromium's
// kSectionHeader / kSectionFooter), which Chromium hands VoiceOver as an
// AXGroup with the AXSectionHeader / AXSectionFooter subrole and "section
// header" / "section footer" as its role description
// (ax_platform_node_cocoa.mm, IDS_AX_ROLE_SECTIONHEADER / _SECTIONFOOTER).
// Each is a group to the VoiceOver cursor: VO+ArrowRight stops on it, then
// goes into it; VO+Shift+ArrowDown interacts with it; focus entering it says
// it. A page-level <header> stays a banner. NVDA's feed is as before.
func TestE2EVoiceOverSectionHeaderFooter(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Card</title>
<h1>News</h1>
<article><header>Card title</header><p>Body</p><footer>Posted today <a href="#x">Share</a></footer></article>
<p>End</p>`)
	header := []string{"section header", onIn("section header", "article"), "To enter this section header, press Control-Option-Shift-Down Arrow."}
	footer := []string{"section footer", onIn("section footer", "article"), "To enter this section footer, press Control-Option-Shift-Down Arrow."}
	b := openAnnouncing(t, srv, "/")
	for i, want := range [][]string{
		{"News", "heading level 1", onPage("heading level 1")},
		{"article", onPage("article"), "To enter this article, press Control-Option-Shift-Down Arrow."},
		header, {"Card title"}, {"Body"}, footer, {"Posted today"},
	} {
		_, vo, results := browseStep(t, b, press("VO+ArrowRight"))
		if !reflect.DeepEqual(vo, want) {
			t.Errorf("VO+ArrowRight step %d: VoiceOver %q, want %q (%q)", i+1, vo, want, results)
		}
	}

	// VO+Shift+ArrowDown interacts with the article, then with its section
	// header; VO+Shift+ArrowRight steps over the body to the footer.
	b = openAnnouncing(t, srv, "/")
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Shift+ArrowDown", append([]string{voSoundInteract}, header...)},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Card title"}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of section header"}},
		{"VO+Shift+ArrowRight", []string{"Body"}},
		{"VO+Shift+ArrowRight", footer},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
	}

	// Focus entering the footer says the article and the section footer
	// before the link; NVDA says the article and the link, as before.
	b = openAnnouncing(t, srv, "/")
	nvda, vo, _ := browseStep(t, b, press("Tab"))
	if want := []string{"article", "section footer", "link", "Share", onIn("link", "section footer"), "To click this link, press Control-Option-Space."}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Tab: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"article", "Share", "link"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab: NVDA %q, want %q", nvda, want)
	}

	// A <header> and <footer> inside <main> are section groups too.
	mainSrv := pageServer(t, `<!doctype html><title>Main</title>
<main><header>MH</header><p>Body</p><footer>MF</footer></main>`)
	b = openAnnouncing(t, mainSrv, "/")
	for i, want := range [][]string{
		{"main", "You are currently in a main."},
		{"section header", onIn("section header", "main"), "To enter this section header, press Control-Option-Shift-Down Arrow."},
		{"MH"}, {"Body"},
		{"section footer", onIn("section footer", "main"), "To enter this section footer, press Control-Option-Shift-Down Arrow."},
	} {
		_, vo, results := browseStep(t, b, press("VO+ArrowRight"))
		if !reflect.DeepEqual(vo, want) {
			t.Errorf("main VO+ArrowRight step %d: VoiceOver %q, want %q (%q)", i+1, vo, want, results)
		}
	}

	// NVDA's feed for the page in browse mode, as before.
	b = openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	var got [][]string
	for _, key := range []string{"Control+Home", "ArrowDown", "ArrowDown", "ArrowDown", "ArrowDown", "Control+Home", "k"} {
		n, _, _ := browseStep(t, b, press(key))
		got = append(got, n)
	}
	if want := [][]string{
		{"heading", "level 1", "News"}, {"Card title"}, {"Body"}, {"Posted today", "same page", "link", "Share"}, {"End"},
		{"heading", "level 1", "News"}, {"Share", "same page", "link"},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA: %q, want %q", got, want)
	}
}

// With VoiceOver's "Enable Web Announcements" off, VoiceOver says nothing
// for live regions and ariaNotify, and VO-N doesn't list them; NVDA's feed
// is as with it on, and focus speech is VoiceOver's as ever.
func TestE2EVoiceOverWebAnnouncementsOff(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/chat")
	SetVoiceOverWebAnnouncements(b, false)
	SetVoiceOverHints(b, false) // the button's hint would follow its speech after the pause
	do(t, b,
		js(`rerender()`),
		press("Tab"),
		js(`rerender()`),
		js(`document.getElementById('log').insertAdjacentHTML('beforeend', '<p>New</p>')`),
		js(`rerender()`),
	)
	vo, nvda := heardBoth(t, b, "Q A New", 3*time.Second)
	if want := []string{"Ask", "button"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VoiceOver said %q, want %q", vo, want)
	}
	// TestE2ELiveRegionNVDA's NVDA feed, unchanged.
	if want := []string{"Q A", "Ask", "button", "Q A", "New", "Q A New"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA said %q, want %q", nvda, want)
	}

	if v, err := b.active.Evaluate(`() => typeof document.ariaNotify`); err != nil || v != "function" {
		t.Skipf("this Chromium has no ariaNotify (%v)", v)
	}
	do(t, b, js(`document.ariaNotify('First'); document.ariaNotify('Saved 3 items', { priority: 'high' })`))
	got := TakeAnnouncements(b)
	if want := []string{"First", "Saved 3 items"}; !reflect.DeepEqual(preset.NVDASaid(got), want) || len(preset.VoiceOverSaid(got)) != 0 {
		t.Errorf("ariaNotify: %+v, want NVDA alone saying %q", got, want)
	}
	b.announcer.mu.Lock()
	var notes []string
	if b.announcer.vo != nil {
		notes = b.announcer.vo.notifications
	}
	b.announcer.mu.Unlock()
	if len(notes) != 0 {
		t.Errorf("VO-N lists %q, want nothing", notes)
	}
}

// With VoiceOver's "Speak column and row numbers" off, a table cell, focused
// or reached by the VoiceOver cursor, is said without "row R of N, column C
// of M"; VO+Shift+T still says them. NVDA's cell speech is as with it on.
func TestE2EVoiceOverRowColumnNumbersOff(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetVoiceOverRowColumnNumbers(b, false)
	do(t, b, js(`document.body.innerHTML = '<div role="grid" aria-label="People" aria-rowcount="10" id="g">'
		+ '<div role="row" aria-rowindex="1"><span role="columnheader">Name</span><span role="columnheader">Age</span><span role="columnheader">City</span></div>'
		+ '<div role="row" aria-rowindex="2"><span role="rowheader">Ann</span><span role="gridcell" tabindex="0">30</span><span role="gridcell" tabindex="-1">Oslo</span></div>'
		+ '<div role="row" aria-rowindex="3"><span role="rowheader">Bob</span><span role="gridcell" tabindex="-1">41</span><span role="gridcell" tabindex="-1">Rome</span></div>'
		+ '</div>';`))
	TakeAnnouncements(b)
	for _, c := range []struct {
		key      string
		vo, nvda []string
	}{
		{"Tab", []string{"30", "row Ann30Oslo", "People", "table", "3 columns, 10 rows"},
			[]string{"People", "table", "30", "Ann", "row 2", "Age", "column 2"}},
		{"VO+ArrowDown", []string{"Bob", "41"}, []string{"41", "Bob", "row 3"}},
		{"VO+Shift+T", []string{"row 3 of 10, column 2 of 3"}, nil},
	} {
		do(t, b, press(c.key))
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) && !(len(nvda) == 0 && len(c.nvda) == 0) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
	}

	// "Speak header when navigating across a table row" off too: the cell
	// across the row is its content alone; VO+C still says its column's
	// header, and NVDA's speech is as before.
	SetVoiceOverTableRowHeader(b, false)
	for _, c := range []struct {
		key      string
		vo, nvda []string
	}{
		{"VO+ArrowRight", []string{"Rome"}, []string{"Rome", "City", "column 3"}},
		{"VO+C", []string{"City"}, nil},
	} {
		do(t, b, press(c.key))
		vo, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("header off, %s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		if !reflect.DeepEqual(nvda, c.nvda) && !(len(nvda) == 0 && len(c.nvda) == 0) {
			t.Errorf("header off, %s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
	}
}

// VoiceOver's Web Rotor: by default the rotor shows Headings, Links, Window
// Spots, Form Controls, Tables, Landmarks, Frames, Web Spots and Articles, each even
// when the page has none of its items (Tables here), not
// Images or Visited Links though the page has them. Set to Images,
// Visited Links and Headings, it shows those, in that order, and VO+Shift+I
// counts only the headings; VO+Command+F still finds the frame.
func TestE2EVoiceOverWebRotor(t *testing.T) {
	e2e(t)
	const dot = `data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='10'/%3E`
	srv := pageServer(t, `<!doctype html><title>Rotor lists</title>
<h1>Shop</h1>
<img src="`+dot+`" width="10" height="10" alt="Logo">
<p><a href="/">Again</a></p>
<article><p>News</p></article>
<iframe title="Ad" srcdoc="<p>Buy</p>"></iframe>
<dl><dt>Term</dt><dd>Meaning</dd></dl>`)
	// name is the list VoiceOver names on opening or changing to it:
	// "<Name> menu", or "No items in", "<Name> menu" for an empty list.
	name := func(vo []string) string {
		if len(vo) > 1 && vo[0] == "No items in" {
			vo = vo[1:]
		}
		if len(vo) == 0 {
			return ""
		}
		return strings.TrimSuffix(vo[0], " menu")
	}
	lists := func(b *Browser) []string {
		t.Helper()
		_, vo, _ := browseStep(t, b, press("VO+U"))
		var names []string
		for n := name(vo); n != "" && !slices.Contains(names, n); n = name(vo) {
			names = append(names, n)
			_, vo, _ = browseStep(t, b, press("ArrowRight"))
		}
		browseStep(t, b, press("Escape"))
		return names
	}
	b := openAnnouncing(t, srv, "/")
	if got, want := lists(b), []string{"Headings", "Links", "Window Spots", "Form Controls", "Tables", "Landmarks", "Frames", "Web Spots", "Articles"}; !reflect.DeepEqual(got, want) {
		t.Errorf("default rotor lists %q, want %q", got, want)
	}
	// The summary counts the default rotor's lists, Frames among them.
	if _, vo, _ := browseStep(t, b, press("VO+Shift+I")); !strings.Contains(strings.Join(vo, " "), "1 frame") {
		t.Errorf("VO+Shift+I with the default rotor: VoiceOver %q, want it to count \"1 frame\"", vo)
	}
	// A new session: VO+U opens on the list used last, the first list before any.
	b = openAnnouncing(t, srv, "/")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorImages, preset.VoiceOverRotorVisitedLinks, preset.VoiceOverRotorHeadings})
	if got, want := lists(b), []string{"Images", "Visited Links", "Headings"}; !reflect.DeepEqual(got, want) {
		t.Errorf("rotor lists set %q, want %q", got, want)
	}
	if _, vo, _ := browseStep(t, b, press("VO+U")); !reflect.DeepEqual(vo, []string{"Images menu", "Logo image"}) {
		t.Errorf("VO+U on Images: VoiceOver %q", vo)
	}
	browseStep(t, b, press("Escape"))
	if _, vo, _ := browseStep(t, b, press("VO+Shift+I")); !reflect.DeepEqual(vo, []string{"The Rotor lists page has 1 image 1 visited link 1 header"}) {
		t.Errorf("VO+Shift+I: VoiceOver %q, want the rotor's lists in its order", vo)
	}
	// The frame is a group: its hint is a frame's.
	frame := []string{"Ad frame", onPage("frame"), "To enter this frame, press Control-Option-Shift-Down Arrow."}
	if _, vo, _ := browseStep(t, b, press("VO+Command+F")); !reflect.DeepEqual(vo, frame) {
		t.Errorf("VO+Command+F without the Frames list: VoiceOver %q, want the frame %q", vo, frame)
	}
	// Lists includes a <dl>, which has no ARIA role.
	b = openAnnouncing(t, srv, "/")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorLists})
	if _, vo, _ := browseStep(t, b, press("VO+U")); len(vo) < 2 || vo[0] != "Lists menu" || !strings.Contains(strings.Join(vo, " "), "list") {
		t.Errorf("VO+U on Lists: VoiceOver %q", vo)
	}
	browseStep(t, b, press("Escape"))
	// A list the rotor includes stays in it with no item on the page:
	// "No items in, Images menu", as VoiceOver says "No items in, Articles
	// menu.". VO+Command+ArrowRight turns to it, the only list; going down
	// it finds nothing, saying nothing, as on any list with no next item.
	srv2 := pageServer(t, `<!doctype html><title>Plain</title><h1>Hi</h1><p>text</p>`)
	b = openAnnouncing(t, srv2, "/")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorImages})
	if _, vo, results := browseStep(t, b, press("VO+U")); !reflect.DeepEqual(vo, []string{"No items in", "Images menu"}) || len(results) == 0 || !strings.Contains(results[len(results)-1], "Images list (0 items") {
		t.Errorf("VO+U with an empty list: VoiceOver %q, results %q", vo, results)
	}
	browseStep(t, b, press("Escape"))
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowRight")); !reflect.DeepEqual(vo, []string{"Images"}) {
		t.Errorf("VO+Command+ArrowRight with one empty list: VoiceOver %q", vo)
	}
	if _, vo, results := browseStep(t, b, press("VO+Command+ArrowDown")); len(vo) != 0 || len(results) == 0 || !strings.Contains(results[0], "found no next item") {
		t.Errorf("VO+Command+ArrowDown on an empty list: VoiceOver %q, results %q", vo, results)
	}
	// Non-Visited Links, Auto Web Spots and Lines (off by default): the links
	// not visited, the auto web spots alone (no web spot the user created),
	// and each drawn line of the text, one text node wrapped onto two lines
	// giving two items.
	srv3 := pageServer(t, `<!doctype html><title>More</title>
<h1>Shop</h1>
<p><a href="/">Again</a> <a href="/never">Elsewhere</a></p>
<p style="width: 12ch; font: 16px monospace">First line Second line</p>`)
	b = openAnnouncing(t, srv3, "/")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorNonVisitedLinks, preset.VoiceOverRotorAutoWebSpots, preset.VoiceOverRotorLines})
	if got, want := lists(b), []string{"Non-Visited Links", "Auto Web Spots", "Lines"}; !reflect.DeepEqual(got, want) {
		t.Errorf("rotor lists set %q, want %q", got, want)
	}
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+U", []string{"Non-Visited Links menu", "Elsewhere link"}, "1 item"},
		{"ArrowRight", []string{"Auto Web Spots menu", "Shop heading level 1"}, "1 item"},
		{"ArrowRight", []string{"Lines menu", "First line"}, "2 items"},
		{"ArrowDown", []string{"Second line"}, "item 2 of 2"},
		{"ArrowUp", []string{"First line"}, "item 1 of 2"},
		{"ArrowRight", []string{"Non-Visited Links menu", "Elsewhere link"}, "1 item"},
		{"ArrowLeft", []string{"Lines menu", "First line"}, "2 items"},
		{"s", nil, "2 items"}, // both lines hold an "s": the selection stays, unsaid
		{"e", []string{"Second line"}, "1 item"},
		{"Escape", nil, "closed without moving"},
	} {
		_, vo, results := browseStep(t, b, press(c.key))
		if !sameSpeech(vo, c.want) || len(results) == 0 || !strings.Contains(results[len(results)-1], c.result) {
			t.Errorf("%s on the new lists: VoiceOver %q, results %q; want %q, %q", c.key, vo, results, c.want, c.result)
		}
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowRight")); !reflect.DeepEqual(vo, []string{"Non-Visited Links"}) {
		t.Errorf("VO+Command+ArrowRight from Lines: VoiceOver %q, want Non-Visited Links", vo)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowLeft")); !reflect.DeepEqual(vo, []string{"Lines"}) {
		t.Errorf("VO+Command+ArrowLeft from Non-Visited Links: VoiceOver %q, want Lines", vo)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Shift+I")); !reflect.DeepEqual(vo, []string{"The More page has 1 non-visited link 1 auto web spot 2 lines"}) {
		t.Errorf("VO+Shift+I: VoiceOver %q, want the new lists counted", vo)
	}
	// Landmarks, Form Controls and Links hold what Chromium's landmark,
	// control and link search predicates find (an article, an unnamed form,
	// a role="application"; a <summary>, a focusable <div>, a tab, a colour
	// input; a doc-noteref), and the summary counts them; the unnamed
	// <section> isn't a landmark, nor are the article and the form web spots.
	b = openAnnouncing(t, pageServer(t, chromiumRotorPage), "/")
	if _, vo, _ := browseStep(t, b, press("VO+Shift+I")); !reflect.DeepEqual(vo, []string{"The Search keys page has 1 header 1 link 1 window spot 4 form controls 3 landmarks 1 web spot 1 article"}) {
		t.Errorf("VO+Shift+I on Chromium's lists: VoiceOver %q", vo)
	}
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorLandmarks, preset.VoiceOverRotorFormControls, preset.VoiceOverRotorLinks})
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+U", []string{"Landmarks menu", "Story text article"}, "3 items"},
		{"ArrowDown", []string{"Signup text form"}, "item 2 of 3"},
		{"ArrowDown", []string{"Editor application"}, "item 3 of 3"},
		{"ArrowRight", []string{"Form Controls menu", "More summary"}, "4 items"},
		{"ArrowDown", []string{"Card"}, "item 2 of 4"},
		{"ArrowDown", []string{"First tab tab"}, "item 3 of 4"},
		{"ArrowDown", []string{"Colour color well"}, "item 4 of 4"},
		{"ArrowRight", []string{"Links menu", "1 note reference"}, "1 item"},
		{"Escape", nil, "closed without moving"},
		{"VO+Shift+I", []string{"The Search keys page has 3 landmarks 4 form controls 1 link"}, "statistics"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !sameSpeech(vo, c.want) || len(nvda) != 0 || len(results) == 0 || !strings.Contains(results[len(results)-1], c.result) {
			t.Errorf("%s on Chromium's lists: VoiceOver %q (NVDA %q), results %q; want %q, %q", c.key, vo, nvda, results, c.want, c.result)
		}
	}
}

// VoiceOver's Navigate webpages by Grouping items: VO+ArrowRight reads each
// paragraph whole, its link with "link" before its text, in one step;
// VO+ArrowUp / ArrowDown go to the group above or below on the screen;
// VO+Shift+ArrowDown into a paragraph reaches its link on its own, and
// VO+ArrowRight from there goes on to the next paragraph. A list of more
// than one item is one stop, "list", "3 items", VO+ArrowRight stepping over
// it: VO+Shift+ArrowDown enters it, VO+ArrowRight then keeps to its items
// and on its last says "end of list", the cursor staying (Apple, vo2711). A
// single-item list is walked into. DOM order (the default) still walks the
// paragraph's text and link one by one, and into the list. "Toggle Web
// Navigation DOM or Group" (the Commands menu, Return) switches between them.
func TestE2EVoiceOverNavigateGroupingItems(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>News</title>
<h1>News</h1>
<p>Read the <a href="#r">report</a> now.</p>
<p>See <a href="#m">more</a> here.</p>
<p>End</p>
<ul><li>One</li><li>Two</li><li>Three</li></ul>
<ul><li>Solo</li></ul>
<p>Last</p>`)
	type step struct {
		key string
		vo  []string
	}
	steps := func(t *testing.T, b *Browser, steps []step) {
		t.Helper()
		for i, s := range steps {
			_, vo, results := browseStep(t, b, press(s.key))
			if !reflect.DeepEqual(vo, s.vo) {
				t.Errorf("step %d, %s: VoiceOver %q, want %q (%q)", i+1, s.key, vo, s.vo, results)
			}
		}
	}
	run := func(name string, by preset.VoiceOverNavigateBy, s []step) {
		t.Run(name, func(t *testing.T) {
			b := openAnnouncing(t, srv, "/")
			SetVoiceOverHints(b, false)
			SetVoiceOverNavigateBy(b, by)
			steps(t, b, s)
		})
	}
	run("grouping items", preset.VoiceOverNavigateGrouping, []step{
		{"VO+ArrowRight", []string{"News", "heading level 1"}},
		{"VO+ArrowRight", []string{"Read the link report now."}},
		{"VO+ArrowRight", []string{"See link more here."}},
		{"VO+ArrowRight", []string{"End"}},
		{"VO+ArrowUp", []string{"See link more here."}},
		{"VO+ArrowUp", []string{"Read the link report now."}},
		{"VO+ArrowDown", []string{"See link more here."}},
		{"VO+ArrowLeft", []string{"Read the link report now."}},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Read the"}},
		{"VO+Shift+ArrowRight", []string{"report", "link"}},
		{"VO+ArrowRight", []string{"See link more here."}},
		{"VO+ArrowRight", []string{"End"}},
		// The list of three: one stop, stepped over.
		{"VO+ArrowRight", []string{"list", "3 items"}},
		{"VO+ArrowRight", []string{"list", "1 item"}},
		{"VO+ArrowRight", []string{"bullet", "Solo", "1 of 1"}},
		{"VO+ArrowRight", []string{"Last"}},
		{"VO+ArrowRight", []string{voSoundBoundary}},
		{"VO+ArrowLeft", []string{"bullet", "Solo", "1 of 1"}},
		{"VO+ArrowLeft", []string{"list", "1 item"}},
		{"VO+ArrowLeft", []string{"list", "3 items"}},
		// Interacting with it: its items, then its end.
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "bullet", "One", "1 of 3"}},
		{"VO+ArrowRight", []string{"bullet", "Two", "2 of 3"}},
		{"VO+ArrowRight", []string{"bullet", "Three", "3 of 3"}},
		{"VO+ArrowRight", []string{"end of list"}},
		{"VO+ArrowLeft", []string{"bullet", "Two", "2 of 3"}},
	})
	run("DOM order", "", []step{
		{"VO+ArrowRight", []string{"News", "heading level 1"}},
		{"VO+ArrowRight", []string{"Read the"}},
		{"VO+ArrowRight", []string{"report", "link"}},
		{"VO+ArrowRight", []string{"now."}},
	})
	t.Run("toggle", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		// toggle runs the command from the Commands menu (VO+H+H, the Web
		// category, "dom" typed, Return).
		toggle := func(say string) {
			t.Helper()
			browseStep(t, b, press("VO+H+H"))
			browseStep(t, b, press("ArrowLeft"))
			if _, vo, _ := browseStep(t, b, typeKeys("dom")); !reflect.DeepEqual(vo, []string{"Toggle Web Navigation DOM or Group"}) {
				t.Errorf("typing dom: VoiceOver %q", vo)
			}
			if nvda, vo, results := browseStep(t, b, press("Enter")); !reflect.DeepEqual(vo, []string{say}) || len(nvda) != 0 {
				t.Errorf("the command: VoiceOver %q, NVDA %q, want VoiceOver %q (%q)", vo, nvda, say, results)
			}
		}
		toggle("Groups, web navigation")
		steps(t, b, []step{
			{"VO+ArrowRight", []string{"News", "heading level 1"}},
			{"VO+ArrowRight", []string{"Read the link report now."}},
		})
		toggle("DOM, web navigation")
		// From the paragraph, a group of information, on from its first
		// item, its text.
		steps(t, b, []step{
			{"VO+ArrowRight", []string{"report", "link"}},
			{"VO+ArrowRight", []string{"now."}},
		})
	})
}

// VoiceOver's "Toggle announcements for web region" (Commands menu, Web; no
// key): with the VoiceOver cursor in one of two polite live regions it
// silences that region alone for VoiceOver, remembered for the site across a
// reload; run again it speaks it again. With the cursor elsewhere (a
// heading) it silences the whole page, ariaNotify included. The rotor's Live
// Regions list lists the regions and jumps to them. NVDA hears everything
// all along.
func TestE2EVoiceOverWebRegionAnnouncements(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Regions</title>
<h1>Desk</h1>
<div aria-live="polite" id="chat"><p>Welcome</p></div>
<div aria-live="polite" class="ticker"><span>Start</span></div>
<script>
let n = 0;
function update() {
  n++;
  document.getElementById('chat').insertAdjacentHTML('beforeend', '<p>Hi ' + n + '</p>');
  setTimeout(() => { document.querySelector('.ticker span').textContent = 'Up ' + n; }, 50);
}
</script>`)
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverHints(b, false)
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorLiveRegions, preset.VoiceOverRotorHeadings})
	// update runs the page's update(), n-th time, and checks what each
	// reader said: NVDA both regions' updates always, VoiceOver those in vo.
	update := func(what string, vo ...string) {
		t.Helper()
		nvda, said, _ := browseStep(t, b, js(`update()`))
		v, nv := heardBoth(t, b, "", 1500*time.Millisecond)
		said, nvda = append(said, v...), append(nvda, nv...)
		var n string
		if len(nvda) > 0 {
			n = strings.TrimPrefix(nvda[len(nvda)-1], "Up ")
		}
		if want := []string{"Hi " + n, "Up " + n}; !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA said %q, want %q", what, nvda, want)
		}
		var want []string
		for _, x := range vo {
			want = append(want, x+" "+n)
		}
		if !reflect.DeepEqual(said, want) && !(len(said) == 0 && len(want) == 0) {
			t.Errorf("%s: VoiceOver said %q, want %q", what, said, want)
		}
	}
	// toggle runs the command from the Commands menu (VO+H+H, the Web
	// category, Return) and gives its result.
	toggle := func(say string) string {
		t.Helper()
		browseStep(t, b, press("VO+H+H"))
		if _, vo, _ := browseStep(t, b, press("ArrowLeft")); len(vo) == 0 || vo[0] != "Web" {
			t.Fatalf("the Commands menu's last category: VoiceOver %q, want Web", vo)
		}
		if _, vo, _ := browseStep(t, b, typeKeys("toggle announcements")); !reflect.DeepEqual(vo, []string{"Toggle announcements for web region"}) {
			t.Errorf("filtered to the command: VoiceOver %q", vo)
		}
		_, vo, results := browseStep(t, b, press("Enter"))
		if !reflect.DeepEqual(vo, []string{say}) {
			t.Errorf("the command: VoiceOver said %q, want %q", vo, say)
		}
		return strings.Join(results, " ")
	}
	// toChat moves the VoiceOver cursor to the chat region with the rotor's
	// Live Regions list.
	toChat := func() {
		t.Helper()
		if _, vo, _ := browseStep(t, b, press("VO+U")); len(vo) != 2 || vo[0] != "Live Regions menu" || !strings.HasPrefix(vo[1], "Welcome") {
			t.Errorf("VO+U: VoiceOver %q, want the Live Regions list on the chat", vo)
		}
		browseStep(t, b, press("Enter"))
	}

	update("both on", "Hi", "Up")
	// The Live Regions list has both regions, by their text; Return jumps.
	if _, vo, _ := browseStep(t, b, press("VO+U")); len(vo) != 2 || vo[0] != "Live Regions menu" || vo[1] != "Welcome Hi 1" {
		t.Errorf("VO+U: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(vo, []string{"Up 1"}) {
		t.Errorf("the Live Regions list's second item: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(vo, []string{"Up 1"}) {
		t.Errorf("jumping to the ticker: VoiceOver %q", vo)
	}
	toChat()
	if res := toggle("Announcements off for region"); !strings.Contains(res, "turned announcements off for the live region") || !strings.Contains(res, "#chat") {
		t.Errorf("the command's result %q, want the chat region silenced", res)
	}
	update("chat off", "Up")
	b.announcer.mu.Lock()
	notes := slices.Clone(b.announcer.vo.notifications)
	b.announcer.mu.Unlock()
	if slices.Contains(notes, "Hi 2") || !slices.Contains(notes, "Up 2") {
		t.Errorf("VO-N lists %q, want the ticker's and not the silenced chat's", notes)
	}

	// Remembered for the site: the reloaded page's chat is still silent.
	browseStep(t, b, goTo(srv.URL+"/"), nvdaMode(action.NVDAModeFocus))
	TakeAnnouncements(b)
	update("chat off, reloaded", "Up")

	// Run again in the chat: it speaks again.
	toChat()
	if res := toggle("Announcements on for region"); !strings.Contains(res, "turned announcements back on for the live region") {
		t.Errorf("the command again: %q", res)
	}
	update("chat on again", "Hi", "Up")

	// On the heading, outside any region: the whole page, ariaNotify too.
	browseStep(t, b, press("VO+Command+Shift+H"))
	if res := toggle("Announcements off for page"); !strings.Contains(res, "turned announcements off for the whole page") {
		t.Errorf("the command on the heading: %q", res)
	}
	update("page off")
	if v, err := b.active.Evaluate(`() => typeof document.ariaNotify`); err == nil && v == "function" {
		nvda, vo, _ := browseStep(t, b, js(`document.ariaNotify('Saved')`))
		v, n := heardBoth(t, b, "", time.Second)
		vo, nvda = append(vo, v...), append(nvda, n...)
		if len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"Saved"}) {
			t.Errorf("ariaNotify with the page off: VoiceOver %q, NVDA %q, want NVDA's alone", vo, nvda)
		}
	}
	if res := toggle("Announcements on for page"); !strings.Contains(res, "turned announcements back on for the whole page") {
		t.Errorf("the command on the heading again: %q", res)
	}
	update("page on", "Hi", "Up")
}

// TestE2EVoiceOverWebRegionCursorTextReplaced: with the VoiceOver cursor on a
// status's text, replaced since (textContent), the command silences the
// status, not the page, and the status under the cursor is then spoken by
// the cursor itself, as with the global switch off.
func TestE2EVoiceOverWebRegionCursorTextReplaced(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Status</title>
<h1>Desk</h1>
<div role="status" id="s">Ready</div>`)
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverHints(b, false)
	browseStep(t, b, press("VO+Command+Shift+H"))
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(vo) == 0 || vo[0] != "Ready" {
		t.Fatalf("the cursor on the status: VoiceOver %q", vo)
	}
	browseStep(t, b, js(`document.getElementById('s').textContent = 'Saved 1'`))
	heardBoth(t, b, "", 500*time.Millisecond)
	browseStep(t, b, press("VO+H+H"))
	browseStep(t, b, press("ArrowLeft"))
	browseStep(t, b, typeKeys("toggle announcements"))
	_, vo, results := browseStep(t, b, press("Enter"))
	if !reflect.DeepEqual(vo, []string{"Announcements off for region"}) || !strings.Contains(strings.Join(results, " "), "#s") {
		t.Errorf("the command: VoiceOver %q, result %q, want the status silenced", vo, results)
	}
	if b.announcer.voQuiet == nil || len(b.announcer.voQuiet) == 0 {
		t.Fatal("nothing silenced")
	}
	for _, s := range b.announcer.voQuiet {
		if s.page || !s.regions["#s"] {
			t.Errorf("silenced %+v, want the status alone", s)
		}
	}
	_, said, _ := browseStep(t, b, js(`document.getElementById('s').textContent = 'Saved 2'`))
	v, _ := heardBoth(t, b, "", time.Second)
	if said = append(said, v...); !slices.Contains(said, "Saved 2") {
		t.Errorf("the silenced status under the cursor: VoiceOver %q, want Saved 2 from the cursor", said)
	}
}

// Chrome's image annotation (voimage.go): with a screen reader running,
// Chrome gives the first image of at least 16x16 without usable alt text in
// a frame its prompt as its name, and every such image the role word
// "Unlabeled graphic". The second, silently eligible, has no name, so Chrome
// hands VoiceOver its URL tail ("/b.png", voImageURLName) as its
// description, said with "Unlabeled graphic"; the 10x10 one its URL tail
// with "image". Under Navigate Images' default, With Descriptions, the
// VoiceOver cursor lands on all three, as under Always; the alt="" one is
// as before. The rotor's Images list, VO+Command+G and Quick Nav's G say
// them so too. A link holding only such an image is read with the prompt
// and, as accessibilityRoleDescription gives a node with the status
// whatever its role, "Unlabeled graphic" in place of "link", by the cursor
// and on focus. NVDA's speech has neither the prompt, the role word nor the
// URL tail.
func TestE2EVoiceOverUnlabeledImage(t *testing.T) {
	e2e(t)
	const prompt = "To get missing image descriptions, open the context menu."
	const unlabeled = "Unlabeled graphic"
	const onImage = "You are currently on an Unlabeled graphic."
	srv := pageServer(t, `<!doctype html><title>Images</title>
<h1>Shop</h1>
<img src="/a.png" width="20" height="20">
<img src="/b.png" width="20" height="20">
<img src="/c.png" width="10" height="10">
<img src="/d.png" width="20" height="20" alt="">
<p>End</p>`)
	for _, c := range []struct {
		images preset.VoiceOverNavigateImages
		want   [][]string
	}{
		{"", [][]string{{"Shop", "heading level 1", onPage("heading level 1")}, {prompt, unlabeled, onImage}, {"slash b.png", unlabeled, onImage}, {"slash c.png", "image", onPage("image")}, {"End"}}},
		{preset.VoiceOverImagesAlways, [][]string{{"Shop", "heading level 1", onPage("heading level 1")}, {prompt, unlabeled, onImage}, {"slash b.png", unlabeled, onImage}, {"slash c.png", "image", onPage("image")}, {"End"}}},
	} {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverNavigateImages(b, c.images)
		for i, want := range c.want {
			_, vo, results := browseStep(t, b, press("VO+ArrowRight"))
			if !reflect.DeepEqual(vo, want) {
				t.Errorf("%q, step %d: VoiceOver %q, want %q (%q)", c.images, i+1, vo, want, results)
			}
		}
	}

	// The rotor's Images list, VO+Command+G and Quick Nav's G.
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorImages})
	first := []string{prompt, unlabeled, onImage}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+U", []string{"Images menu", prompt + " " + unlabeled}},
		{"ArrowDown", []string{"slash b.png " + unlabeled}},
		{"ArrowDown", []string{"slash c.png image"}},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("Images list, %s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
	}
	browseStep(t, b, press("Escape"))
	b = openAnnouncing(t, srv, "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+G", first},
		{"VO+Command+G", []string{"slash b.png", unlabeled, onImage}},
		{"VO+Command+G", []string{"slash c.png", "image", onPage("image")}},
		{"VO+Command+Shift+G", []string{"slash b.png", unlabeled, onImage}},
		{"VO+Command+Shift+G", first},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q (%q)", c.key, vo, c.want, results)
		}
	}
	b = openAnnouncing(t, srv, "/")
	browseStep(t, b, press("VO+q"))
	if _, vo, results := browseStep(t, b, press("g")); !reflect.DeepEqual(vo, first) {
		t.Errorf("Quick Nav g: VoiceOver %q, want %q (%q)", vo, first, results)
	}
	second := []string{"slash b.png", unlabeled, onImage}
	if _, vo, results := browseStep(t, b, press("g")); !reflect.DeepEqual(vo, second) {
		t.Errorf("Quick Nav g again: VoiceOver %q, want %q (%q)", vo, second, results)
	}

	// A link holding only such an image is read with its prompt, as an
	// image-only link with alt text is with its alt, by the cursor and on
	// focus. NVDA hears the prompt in the link's name too (Chrome's GetName
	// looks at the status alone), but the link stays a link: on Windows
	// "Unlabeled graphic" is the role description of the image inside it
	// alone, which NVDA's buffer renders as a graphic of its own.
	srv = pageServer(t, `<!doctype html><title>Link</title>
<h1>Shop</h1>
<a href="#home"><img src="/a.png" width="20" height="20"></a>
<p>End</p>`)
	b = openAnnouncing(t, srv, "/")
	browseStep(t, b, press("VO+ArrowRight"))
	if _, vo, results := browseStep(t, b, press("VO+ArrowRight")); len(vo) == 0 || !slices.Contains(vo, prompt) || !slices.Contains(vo, unlabeled) || slices.Contains(vo, "link") {
		t.Errorf("cursor on the link: VoiceOver %q, want its prompt and Unlabeled graphic, not link (%q)", vo, results)
	}
	b = openAnnouncing(t, srv, "/")
	nvda, vo, results := browseStep(t, b, press("Tab"))
	if !slices.Contains(vo, prompt) || !slices.Contains(vo, unlabeled) || slices.Contains(vo, "link") {
		t.Errorf("Tab to the link: VoiceOver %q, want its prompt and Unlabeled graphic, not link (%q)", vo, results)
	}
	if want := []string{prompt, "link"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab to the link: NVDA %q, want %q", nvda, want)
	}
	b = openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"heading", "level 1", "Shop"}},
		{"ArrowDown", []string{"same page", "link", unlabeled, prompt}},
		{"ArrowDown", []string{"End"}},
		{"Shift+k", []string{prompt, unlabeled, "same page", "link"}},
	} {
		if got, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("NVDA browse %s: %q, want %q", c.key, got, c.want)
		}
	}
}

// A link with a title holding such an image is marked too, as Chrome marks
// it whatever its own name is, and an about:srcdoc frame inherits its
// parent's origin, so its image is annotated.
func TestE2EVoiceOverUnlabeledImageNamedLinkAndSrcdoc(t *testing.T) {
	e2e(t)
	const prompt = "To get missing image descriptions, open the context menu."
	const unlabeled = "Unlabeled graphic"
	srv := pageServer(t, `<!doctype html><title>Link</title>
<h1>Shop</h1>
<a href="#home" title="Home"><img src="/a.png" width="20" height="20"></a>
<p>End</p>`)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, press("VO+ArrowRight"))
	if _, vo, results := browseStep(t, b, press("VO+ArrowRight")); !slices.Contains(vo, "Home. "+prompt) || !slices.Contains(vo, unlabeled) || slices.Contains(vo, "link") {
		t.Errorf("cursor on the titled link: VoiceOver %q, want Home. and the prompt, Unlabeled graphic, not link (%q)", vo, results)
	}
	srv = pageServer(t, `<!doctype html><title>Frame</title>
<iframe srcdoc="<img src='/a.png' width=20 height=20>" width="100" height="100"></iframe>`)
	b = openAnnouncing(t, srv, "/")
	_, vo, results := browseStep(t, b, press("VO+Command+G"))
	if !slices.Contains(vo, prompt) || !slices.Contains(vo, unlabeled) {
		t.Errorf("image in a srcdoc frame: VoiceOver %q, want its prompt and Unlabeled graphic (%q)", vo, results)
	}
	// A sandboxed srcdoc frame's origin is opaque: Chrome doesn't annotate.
	srv = pageServer(t, `<!doctype html><title>Sandbox</title>
<iframe sandbox srcdoc="<img src='/a.png' width=20 height=20>" width="100" height="100"></iframe>`)
	b = openAnnouncing(t, srv, "/")
	_, vo, results = browseStep(t, b, press("VO+Command+G"))
	if slices.Contains(vo, prompt) || slices.Contains(vo, unlabeled) {
		t.Errorf("image in a sandboxed srcdoc frame: VoiceOver %q, want no prompt or Unlabeled graphic (%q)", vo, results)
	}
}
