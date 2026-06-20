package github

import (
	"net/http"
	"net/url"
)

type RedirectTransport struct {
	Base string
}

func (t *RedirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	target, _ := url.Parse(t.Base)
	req2.URL.Scheme = target.Scheme
	req2.URL.Host = target.Host
	return http.DefaultTransport.RoundTrip(req2)
}
