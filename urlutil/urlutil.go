package urlutil

import (
	"cmp"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
)

const (
	schemeHTTP  = "http"
	schemeHTTPS = "https"
)

// XForwardedProtoHeader contains the protocol
const XForwardedProtoHeader = "X-Forwarded-Proto"

// GetQueryString returns Query parameter
func GetQueryString(u *url.URL, name string) string {
	vals, ok := u.Query()[name]
	if !ok || len(vals) == 0 {
		return ""
	}
	return vals[0]
}

// GetValue returns a Query parameter
func GetValue(vals url.Values, name string) string {
	v, ok := vals[name]
	if !ok || len(v) == 0 {
		return ""
	}
	return v[0]
}

// GetPublicEndpointURL returns complete server URL for given relative end-point.
//
// The host is from the request, and the scheme is from X-Forwarded-Proto header,
// if it's http or https. A client can set both of them, unless they are
// overwritten by a proxy. If the URL is used for a redirect or is sent to other
// users, then use PublicEndpoint.
func GetPublicEndpointURL(r *http.Request, relativeEndpoint string) *url.URL {
	var p PublicEndpoint
	return p.URL(r, relativeEndpoint)
}

// PublicEndpoint returns URLs of the server, with a policy which values from
// the request are trusted. The zero value trusts all, as GetPublicEndpointURL.
type PublicEndpoint struct {
	// BaseURL is the public URL of the server, for example https://example.com/app
	// If it's specified, then nothing from the request is used.
	BaseURL *url.URL
	// TrustProxy returns true if the headers of the request are from a trusted
	// proxy, see TrustedProxies. If it's nil, then all requests are trusted.
	TrustProxy func(r *http.Request) bool
}

// URL returns complete server URL for given relative end-point
func (p *PublicEndpoint) URL(r *http.Request, relativeEndpoint string) *url.URL {
	if p.BaseURL != nil {
		return p.baseEndpoint(relativeEndpoint)
	}

	proto := httpScheme(r.URL.Scheme)

	// Allow upstream proxies to specify the forwarded protocol. Allow this value
	// to override our own guess.
	if p.TrustProxy == nil || p.TrustProxy(r) {
		// the first one is from the client, if there are several proxies
		forwarded, _, _ := strings.Cut(r.Header.Get(XForwardedProtoHeader), ",")
		proto = cmp.Or(httpScheme(forwarded), proto)
	}

	return &url.URL{
		Scheme: cmp.Or(proto, schemeHTTPS),
		Host:   cmp.Or(r.URL.Host, r.Host),
		Path:   relativeEndpoint,
	}
}

// baseEndpoint returns BaseURL with the path of the end-point added
func (p *PublicEndpoint) baseEndpoint(relativeEndpoint string) *url.URL {
	u := &url.URL{
		Scheme: p.BaseURL.Scheme,
		Host:   p.BaseURL.Host,
		Path:   relativeEndpoint,
	}

	// the escaped path has %2F, which is a part of a name and not a separator
	escaped := p.BaseURL.EscapedPath()
	base := strings.TrimRight(escaped, "/")
	if base == "" {
		return u
	}
	slashes := len(escaped) - len(base)
	u.Path = p.BaseURL.Path[:len(p.BaseURL.Path)-slashes]
	if relativeEndpoint != "" {
		endpoint := url.URL{
			Path: "/" + strings.TrimLeft(relativeEndpoint, "/"),
		}
		u.Path += endpoint.Path
		base += endpoint.EscapedPath()
	}
	u.RawPath = base
	return u
}

// httpScheme returns http or https, or an empty string for any other scheme
func httpScheme(scheme string) string {
	scheme = strings.ToLower(strings.TrimSpace(scheme))
	if scheme == schemeHTTP || scheme == schemeHTTPS {
		return scheme
	}
	return ""
}

// TrustedProxies returns a function for PublicEndpoint.TrustProxy,
// that returns true if the request is from one of the networks.
func TrustedProxies(networks ...netip.Prefix) func(r *http.Request) bool {
	return func(r *http.Request) bool {
		remote, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil {
			return false
		}
		addr := remote.Addr().Unmap()
		return slices.ContainsFunc(networks, func(network netip.Prefix) bool {
			return network.Contains(addr)
		})
	}
}
