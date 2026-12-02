package session

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// nameForURL is the name NVDA's buffer gives a link or graphic with no name
// and no text of its own, from its URL (vbufBase's getNameForURL): for a
// URL that isn't path based (javascript:, mailto:), the URL after its
// colon, except a data:image/ URL, which gives nothing; otherwise the last
// path component (without its extension, unless it is a directory or the
// host), then the query and the anchor, each after a space; cut to 30
// characters and "…".
func nameForURL(url string) string {
	if url == "" {
		return ""
	}
	colon := strings.IndexByte(url, ':')
	if colon >= 0 && !strings.HasPrefix(url[colon:], "://") {
		if strings.HasPrefix(strings.ToLower(url), "data:image/") {
			return ""
		}
		return truncateURLName(url[colon+1:])
	}
	query := strings.LastIndexByte(url, '?')
	anchor := strings.LastIndexByte(url, '#')
	queryEnd := len(url) // the query runs to the anchor
	if anchor > query {
		queryEnd = anchor
	}
	// The path's last character (-1: none).
	pathEnd := len(url) - 1
	switch {
	case query >= 0:
		pathEnd = query - 1
	case anchor >= 0:
		pathEnd = anchor - 1
	}
	stripExt := true
	if pathEnd >= 0 && url[pathEnd] == '/' {
		pathEnd-- // a directory: its name, not a file's
		stripExt = false
	}
	var name string
	if pathEnd >= 0 {
		pathStart := strings.LastIndexByte(url[:pathEnd+1], '/') + 1
		if pathStart > 0 && colon >= 0 && pathStart == colon+3 {
			stripExt = false // the host is the last component
		}
		if stripExt {
			if dot := strings.LastIndexByte(url[:pathEnd+1], '.'); dot > pathStart {
				pathEnd = dot - 1
			}
		}
		if pathStart <= pathEnd {
			name = url[pathStart : pathEnd+1]
		}
	}
	if query >= 0 {
		name += " " + url[query+1:queryEnd]
	}
	if anchor >= 0 {
		name += " " + url[anchor+1:]
	}
	return truncateURLName(name)
}

// truncateURLName cuts name to 30 characters and "…", as getNameForURL
// does.
func truncateURLName(name string) string {
	if utf8.RuneCountInString(name) > 30 {
		return string([]rune(name)[:30]) + "…"
	}
	return name
}

// usefulContent reports whether text is content NVDA's buffer counts
// (nodeHasUsefulContent): more than 3 characters, or one that isn't white
// space or a private use character.
func usefulContent(text string) bool {
	if utf8.RuneCountInString(text) > 3 {
		return true
	}
	for _, r := range text {
		if !unicode.IsSpace(r) && !unicode.Is(unicode.Co, r) {
			return true
		}
	}
	return false
}
