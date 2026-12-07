package session

import "testing"

// Chrome titles a JavaScript dialog with the page's host ("<site> says"),
// its default port left out, and "This page says" when there is none.
func TestJSDialogTitle(t *testing.T) {
	for _, c := range []struct{ url, want string }{
		{"https://example.com/a?b", "example.com says"},
		{"https://example.com:443/", "example.com says"},
		{"http://example.com:80/", "example.com says"},
		{"http://127.0.0.1:8080/x", "127.0.0.1:8080 says"},
		{"about:blank", "This page says"},
		{"data:text/html,<p>x", "This page says"},
		{"file:///tmp/a.html", "This page says"},
	} {
		if got := jsDialogTitleFor(c.url); got != c.want {
			t.Errorf("%s: %q, want %q", c.url, got, c.want)
		}
	}
}
