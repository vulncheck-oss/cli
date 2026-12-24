package sdk

import (
	"fmt"
	"net"
	"net/http"
	stdurl "net/url"
	"time"
)

// EnforceHTTPS refuses to follow a URL supplied by the upstream API
// unless it is https://. Guards against a compromised / MITM'd API
// tricking the CLI into downloading from an attacker-controlled host
// over cleartext, or being redirected to file:// / gopher:// / ftp://
// schemes that Go's default transport would happily fetch.
//
// This is the minimum viable defence: hostname pinning to a specific
// vulncheck-owned domain is intentionally NOT enforced here so backend
// operators can move backup storage between providers without a CLI
// release. If that policy tightens in the future, tighten this
// function; do not sprinkle host checks across call sites.
func EnforceHTTPS(rawURL string) error {
	u, err := stdurl.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid download URL: %w", err)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("refusing to follow non-https download URL (scheme=%q); the VulnCheck API should only ever return https:// backup URLs — treat this as a MITM signal", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("download URL is missing a host: %q", rawURL)
	}
	return nil
}

// maxDownloadRedirects matches net/http's own default limit.
const maxDownloadRedirects = 10

// downloadClient is shared so connections are reused across downloads.
var downloadClient = newDownloadClient()

// DownloadClient returns the HTTP client for fetching large files from URLs
// the API hands out. It has no overall deadline, since a backup can
// legitimately take a long time to arrive, but it does bound every phase a
// stalled peer could otherwise hang forever: connecting, the TLS handshake and
// waiting for response headers. Cancellation of the body read is the caller's
// context. It also refuses a redirect that leaves https, which EnforceHTTPS
// alone cannot see because it only inspects the first URL.
func DownloadClient() *http.Client {
	return downloadClient
}

func newDownloadClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 30 * time.Second
	transport.ResponseHeaderTimeout = 2 * time.Minute
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxDownloadRedirects {
				return fmt.Errorf("stopped after %d redirects", maxDownloadRedirects)
			}
			if req.URL.Scheme != "https" {
				return fmt.Errorf("refusing redirect to a non-https download URL (scheme=%q)", req.URL.Scheme)
			}
			return nil
		},
	}
}

// RedactURL returns rawURL without its query string, fragment or userinfo, for
// use in error messages and logs. Backup URLs are pre-signed: the query string
// is the credential, so printing it whole leaks a working download link.
func RedactURL(rawURL string) string {
	u, err := stdurl.Parse(rawURL)
	if err != nil {
		return "<unparseable URL>"
	}
	u.RawQuery = ""
	u.Fragment = ""
	u.User = nil
	return u.String()
}

// PathSegment escapes value for use as a single URL path segment and rejects
// the values that would address a different route instead: an empty segment
// and the dot segments, which servers and proxies resolve before routing.
func PathSegment(what, value string) (string, error) {
	switch value {
	case "", ".", "..":
		return "", fmt.Errorf("%q is not a valid %s", value, what)
	}
	return stdurl.PathEscape(value), nil
}

// checkPathSegment rejects the same values as PathSegment for callers that
// keep their existing escaping.
func checkPathSegment(what, value string) error {
	_, err := PathSegment(what, value)
	return err
}
