package urlutil_test

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"testing"

	"github.com/effective-security/x/urlutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testHost = "example.com"

func TestGetPublicEndpointURL_Proto(t *testing.T) {
	t.Parallel()
	tcases := []struct {
		proto  string
		scheme string
		exp    string
	}{
		{proto: "http", scheme: "https", exp: "http"},
		{proto: "https", scheme: "http", exp: "https"},
		{proto: "HTTP", exp: "http"},
		// a chain of proxies
		{proto: "http, https", exp: "http"},
		{proto: "https,http", exp: "https"},
		// ignored
		{proto: "", exp: "https"},
		{proto: "javascript", exp: "https"},
		{proto: "javascript", scheme: "http", exp: "http"},
		{proto: "ftp", exp: "https"},
		{proto: "http://evil.com/", exp: "https"},
		{proto: ",http", exp: "https"},
		{scheme: "ftp", exp: "https"},
	}
	for _, tc := range tcases {
		r := &http.Request{
			Host:   testHost,
			URL:    &url.URL{Scheme: tc.scheme},
			Header: http.Header{},
		}
		if tc.proto != "" {
			r.Header.Set(urlutil.XForwardedProtoHeader, tc.proto)
		}
		u := urlutil.GetPublicEndpointURL(r, "/v1")
		assert.Equal(t, tc.exp+"://example.com/v1", u.String(), "%+v", tc)
	}
}

func TestPublicEndpoint_BaseURL(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "http://evil.com/path", nil)
	r.Header.Set(urlutil.XForwardedProtoHeader, "http")

	tcases := []struct {
		base     string
		endpoint string
		exp      string
	}{
		{"https://example.com", "/v1", "https://example.com/v1"},
		{"https://example.com/", "/v1", "https://example.com/v1"},
		{"https://example.com:8443/app", "/v1", "https://example.com:8443/app/v1"},
		{"https://example.com/app/", "/v1", "https://example.com/app/v1"},
		{"https://example.com/app/", "v1/", "https://example.com/app/v1/"},
		{"https://example.com/app", "", "https://example.com/app"},
		{"https://example.com", "", "https://example.com"},
		// escaped
		{"https://example.com/tenant%2Fname", "/v1", "https://example.com/tenant%2Fname/v1"},
		{"https://example.com/tenant%2Fname/", "/a b", "https://example.com/tenant%2Fname/a%20b"},
		{"https://example.com/tenant%2F", "/v1", "https://example.com/tenant%2F/v1"},
		{"https://example.com/a%20b", "/v1", "https://example.com/a%20b/v1"},
		{"https://example.com/app", "/100%?", "https://example.com/app/100%25%3F"},
		// only the host and the path are used
		{"https://user:pwd@example.com/app?q=1#f", "/v1", "https://example.com/app/v1"},
	}
	for _, tc := range tcases {
		base, err := url.Parse(tc.base)
		require.NoError(t, err)
		p := urlutil.PublicEndpoint{
			BaseURL: base,
		}
		assert.Equal(t, tc.exp, p.URL(r, tc.endpoint).String())
		// not changed
		assert.Equal(t, tc.base, base.String())
	}
}

func TestPublicEndpoint_TrustProxy(t *testing.T) {
	t.Parallel()
	p := urlutil.PublicEndpoint{
		TrustProxy: urlutil.TrustedProxies(
			netip.MustParsePrefix("10.0.0.0/8"),
			netip.MustParsePrefix("fd00::/8"),
		),
	}

	tcases := []struct {
		remote string
		exp    string
	}{
		{"10.1.2.3:1234", "http"},
		{"[fd00::1]:1234", "http"},
		// IPv4 in IPv6
		{"[::ffff:10.1.2.3]:1234", "http"},
		// not trusted
		{"192.168.1.1:1234", "https"},
		{"[::1]:1234", "https"},
		{"10.1.2.3", "https"},
		{"", "https"},
	}
	for _, tc := range tcases {
		r := &http.Request{
			Host:       testHost,
			URL:        &url.URL{},
			RemoteAddr: tc.remote,
			Header:     http.Header{},
		}
		r.Header.Set(urlutil.XForwardedProtoHeader, "http")
		assert.Equal(t, tc.exp+"://example.com/v1", p.URL(r, "/v1").String(), tc.remote)
	}

	// no networks
	assert.False(t, urlutil.TrustedProxies()(&http.Request{RemoteAddr: "10.1.2.3:1234"}))
}
