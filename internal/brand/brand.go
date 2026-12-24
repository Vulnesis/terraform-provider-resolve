// Package brand knows the project's hosts, which are on vulnes.is. It is adapted
// from the CLI's pkg/brand. An endpoint from before the domain changed can still
// be in a configuration or an environment variable; URL (or Host for a bare
// hostname) maps it to its present host:
//
//	vulnetix.com          -> vulnes.is
//	www.vulnetix.com      -> www.vulnes.is
//	api.vdb.vulnetix.com  -> api-vdb.vulnes.is
//
// No other host changes, and nothing but the host changes.
package brand

import (
	"strings"

	"golang.org/x/net/idna"
)

const (
	vulnetixDomain = "vulnetix.com"
	vulnesisDomain = "vulnes.is"
)

// formerDomains are the domains of earlier addresses, which are not in use.
var formerDomains = []string{vulnetixDomain, "vulnetix.app"}

// IsFormer is whether a hostname, without a port, is an earlier domain or below one.
func IsFormer(hostname string) bool {
	ascii, err := idna.Lookup.ToASCII(hostname)
	if err != nil && strings.ContainsFunc(hostname, func(r rune) bool { return r > 127 }) {
		return true // no name that can be looked up
	}
	for _, h := range []string{hostname, ascii} {
		h = strings.ToLower(strings.TrimRight(h, "."))
		for _, d := range formerDomains {
			if h == d || strings.HasSuffix(h, "."+d) {
				return true
			}
		}
	}
	return false
}

// Host maps a hostname, optionally with a port. Any host that is not
// vulnetix.com or below it is returned unchanged.
func Host(h string) string {
	if h == "" {
		return h
	}
	if strings.ContainsAny(h, "[]") || strings.Count(h, ":") > 1 {
		return h // an IPv6 literal, never ours
	}
	name, port := h, ""
	if i := strings.LastIndexByte(h, ':'); i >= 0 {
		name, port = h[:i], h[i:]
	}
	dot := ""
	if strings.HasSuffix(name, ".") {
		name, dot = name[:len(name)-1], "."
	}
	lower := strings.ToLower(name)
	switch {
	case lower == vulnetixDomain:
		return vulnesisDomain + dot + port
	case strings.HasSuffix(lower, "."+vulnetixDomain):
		sub := strings.TrimSuffix(lower, "."+vulnetixDomain)
		if sub == "" || strings.HasPrefix(sub, ".") || strings.HasSuffix(sub, ".") || strings.Contains(sub, "..") {
			return h
		}
		return strings.ReplaceAll(sub, ".", "-") + "." + vulnesisDomain + dot + port
	}
	return h
}

// URL maps the host of an absolute (or scheme-relative) URL. Scheme,
// userinfo, port, path, query and fragment are kept byte for byte; only the
// host changes, and only when it is vulnetix.com or below it. Anything that is
// not such a URL is returned unchanged.
func URL(raw string) string {
	start := authorityStart(raw)
	if start < 0 {
		return raw
	}
	end := len(raw)
	if i := strings.IndexAny(raw[start:], "/?#"); i >= 0 {
		end = start + i
	}
	authority := raw[start:end]
	hostStart := start
	if i := strings.LastIndexByte(authority, '@'); i >= 0 {
		hostStart = start + i + 1
	}
	hostport := raw[hostStart:end]
	if !validHostPort(hostport) {
		return raw
	}
	mapped := Host(hostport)
	if mapped == hostport {
		return raw
	}
	return raw[:hostStart] + mapped + raw[end:]
}

// authorityStart is the index just past "scheme://" (or a leading "//"), or -1.
func authorityStart(raw string) int {
	if strings.HasPrefix(raw, "//") {
		return 2
	}
	i := strings.Index(raw, "://")
	if i <= 0 {
		return -1
	}
	for j, c := range raw[:i] {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case j > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return -1
		}
	}
	return i + 3
}

// validHostPort accepts a DNS name with an optional numeric port: the only
// shape a vulnetix.com host can take. Anything else is left alone.
func validHostPort(hp string) bool {
	if hp == "" {
		return false
	}
	name := hp
	if i := strings.LastIndexByte(hp, ':'); i >= 0 {
		name = hp[:i]
		for _, c := range hp[i+1:] {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	if name == "" {
		return false
	}
	for _, c := range name {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '.':
		default:
			return false
		}
	}
	return true
}
