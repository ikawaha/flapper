package service

import (
	"net/url"
	"strings"
)

// MaxURLLength is the longest url a notification may have.
const MaxURLLength = 2048

// WebURL tells whether u is a URL of a page that a click on a notification
// may open in the browser: http or https, with a host, and nothing that a
// command line or a page could take for something else (no spaces, no
// control characters). The app checks it again just before it opens one.
func WebURL(u string) bool {
	if u == "" || len(u) > MaxURLLength || strings.ContainsFunc(u, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return false
	}
	p, err := url.Parse(u)
	if err != nil || p.Host == "" || p.User != nil {
		return false
	}
	return p.Scheme == "http" || p.Scheme == "https"
}
