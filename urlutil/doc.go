// Package urlutil provides URL and querystring helpers, and a public endpoint builder.
//
//	p := urlutil.PublicEndpoint{
//		BaseURL: cfg.PublicURL,
//	}
//	callback := p.URL(r, "/v1/auth/callback")
package urlutil
