package client

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

type record func(*http.Request) (*http.Response, error)

func (f record) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestEndpointHosts(t *testing.T) {
	for endpoint, want := range map[string]bool{
		"https://www.vulnes.is/api/site/v1":   true,
		"https://vulnetix.com.example.org/v1": true,
		"https://notvulnetix.com/v1":          true,
		"https://10.0.0.5:8443/api":           true,
		"https://[fd00::1]:8443/api":          true,
		"https://vulnetix.app/v1":             false,
		"https://api.vulnetix.app./v1":        false,
		"https://API.Vulnetix.App.:443/v1":    false,
		"https://a_b.vulnetix.com/v1":         false,
		"https://a_b.vulnetix.com.:443/v1":    false,
		"https://www.vulnetix\u3002com/v1":    false,
		"https://a_b.vulnetix\u3002com/v1":    false,
		"https://vdb_1.example.org/v1":        true,
		"https://m\u00fcnchen.example/v1":     true,
		"https://www.vulnetix\u200d.com/v1":   false,
	} {
		sent := false
		c := New(Options{Endpoint: endpoint, Token: "dummy", HTTP: &http.Client{Transport: record(func(*http.Request) (*http.Response, error) {
			sent = true
			return nil, errors.New("not sent")
		})}})
		_, err := c.GetObject(context.Background(), "QualityGate", "x")
		if err == nil || sent != want {
			t.Errorf("%s: sent %v, want %v (%v)", endpoint, sent, want, err)
		}
	}
}
