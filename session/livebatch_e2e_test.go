package session

import (
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/engine"
)

// The page records each delivery that touches a live region, inserts or
// reveals an alert, or ends an aria-busy, as a batch Go decodes: the
// records, the region's whole subtree as it is, what was removed (detached),
// the ancestors, and the focused element. Other deliveries aren't recorded.
func TestE2ELiveBatch(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b, _ := open(t, engine.Chromium)
	if err := Navigate(b, srv.URL+"/blank"); err != nil {
		t.Fatal(err)
	}
	// The page side alone: nothing drains the queue, so it is read here.
	if _, err := b.active.Evaluate(announcerJS); err != nil {
		t.Fatal(err)
	}
	batches := func(t *testing.T, setup, change string) []liveBatch {
		t.Helper()
		got, err := b.active.Evaluate(`async ([setup, change]) => {
  const tick = () => new Promise((r) => setTimeout(r, 0));
  document.activeElement && document.activeElement.blur && document.activeElement.blur();
  document.body.innerHTML = setup;
  await tick(); await tick();
  const q = window.__aclioAnnouncer.q;
  q.length = 0;
  await (new Function('tick', 'return (async () => {' + change + '})()'))(tick);
  await tick(); await tick();
  return q.filter((e) => e.kind === 'batch').map((e) => e.json);
}`, []string{setup, withIDs(setup, change)})
		if err != nil {
			t.Fatal(err)
		}
		var out []liveBatch
		for _, s := range got.([]any) {
			lb, err := decodeLiveBatch(s.(string))
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, lb)
		}
		return out
	}
	one := func(t *testing.T, bs []liveBatch) liveBatch {
		t.Helper()
		if len(bs) != 1 {
			t.Fatalf("%d batches, want 1", len(bs))
		}
		return bs[0]
	}
	// find is the id of the node match picks, failing when there isn't one.
	find := func(t *testing.T, lb liveBatch, what string, match func(liveNode) bool) int {
		t.Helper()
		for id, n := range lb.Nodes {
			if match(n) {
				return id
			}
		}
		t.Fatalf("no %s in %+v", what, lb.Nodes)
		return 0
	}
	tag := func(name string) func(liveNode) bool { return func(n liveNode) bool { return n.Tag == name } }
	text := func(data string) func(liveNode) bool {
		return func(n liveNode) bool { return n.Type == 3 && n.Data == data }
	}

	t.Run("a change in a region", func(t *testing.T) {
		lb := one(t, batches(t, `<div role="status" id="x">Page <span>2</span> of 5</div>`, `x.querySelector('span').textContent = '3'`))
		div, span := find(t, lb, "div", tag("DIV")), find(t, lb, "span", tag("SPAN"))
		was, now := find(t, lb, `"2"`, text("2")), find(t, lb, `"3"`, text("3"))
		if len(lb.Records) != 1 {
			t.Fatalf("records %+v, want one", lb.Records)
		}
		r := lb.Records[0]
		if r.Type != "childList" || r.Target != span || !slices.Equal(r.Removed, []int{was}) || !slices.Equal(r.Added, []int{now}) {
			t.Errorf("record %+v, want %q replaced by %q in the span", r, "2", "3")
		}
		d := lb.Nodes[div]
		if d.Partial || len(d.Children) != 3 || d.Children[1] != span || d.Attrs["role"] != "status" || !d.Visible || d.Display != "block" {
			t.Errorf("region %+v, want it whole, with its role and styles", d)
		}
		if n := lb.Nodes[was]; n.Connected || n.Parent != 0 {
			t.Errorf("removed text %+v, want detached", n)
		}
		if n := lb.Nodes[now]; !n.Connected || n.Parent != span {
			t.Errorf("added text %+v, want in the span", n)
		}
		body := find(t, lb, "body", tag("BODY"))
		if n := lb.Nodes[body]; !n.Partial || d.Parent != body {
			t.Errorf("body %+v, want recorded as the region's ancestor alone", n)
		}
		if lb.Focus != 0 || lb.Truncated {
			t.Errorf("focus %d, truncated %v, want neither", lb.Focus, lb.Truncated)
		}
	})

	t.Run("not a region", func(t *testing.T) {
		if bs := batches(t, `<div id="x"></div>`, `x.textContent = 'quiet'`); len(bs) != 0 {
			t.Errorf("batches %+v, want none", bs)
		}
	})

	t.Run("an alert inserted", func(t *testing.T) {
		lb := one(t, batches(t, `<div id="x"></div>`, `x.innerHTML = '<section><p role="alert">Failed</p></section>'`))
		p, section := find(t, lb, "alert", tag("P")), find(t, lb, "section", tag("SECTION"))
		if n := lb.Nodes[p]; n.Partial || n.Attrs["role"] != "alert" || len(n.Children) != 1 || lb.Nodes[n.Children[0]].Data != "Failed" {
			t.Errorf("alert %+v, want it whole", n)
		}
		if len(lb.Records) != 1 || !slices.Equal(lb.Records[0].Added, []int{section}) {
			t.Errorf("records %+v, want the section added", lb.Records)
		}
	})

	t.Run("busy ends above a region", func(t *testing.T) {
		lb := one(t, batches(t, `<section aria-busy="true" id="x"><div role="status">a</div></section>`, `x.removeAttribute('aria-busy')`))
		div := find(t, lb, "region", tag("DIV"))
		if n := lb.Nodes[div]; n.Partial {
			t.Errorf("region %+v, want it whole", n)
		}
		r := lb.Records[0]
		if r.Type != "attributes" || r.Attr != "aria-busy" || r.Old == nil || *r.Old != "true" {
			t.Errorf("record %+v, want aria-busy, was true", r)
		}
	})

	t.Run("focus and hidden content", func(t *testing.T) {
		lb := one(t, batches(t, `<input id="y"><div aria-live="polite"><p style="display:none" id="x"></p></div>`,
			`y.focus(); x.textContent = 'unseen'`))
		input, p := find(t, lb, "input", tag("INPUT")), find(t, lb, "p", tag("P"))
		if lb.Focus != input || !lb.Nodes[input].Focusable {
			t.Errorf("focus %d (%+v), want the input, focusable", lb.Focus, lb.Nodes[input])
		}
		if n := lb.Nodes[p]; n.Visible || n.Display != "none" {
			t.Errorf("hidden p %+v, want display none, not rendered", n)
		}
	})

	t.Run("ids last", func(t *testing.T) {
		bs := batches(t, `<div role="status" id="x"></div>`, `x.textContent = 'a'; await tick(); x.textContent = 'b'`)
		if len(bs) != 2 {
			t.Fatalf("%d batches, want 2", len(bs))
		}
		if a, b := find(t, bs[0], "region", tag("DIV")), find(t, bs[1], "region", tag("DIV")); a != b {
			t.Errorf("the region is %d, then %d, want the same id", a, b)
		}
	})
}
