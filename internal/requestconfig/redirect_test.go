// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package requestconfig

import (
	"errors"
	"net/http"
	"slices"
	"testing"
)

type redirectTransport func(*http.Request) (*http.Response, error)

func (transport redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func redirectResponse(req *http.Request, location string) *http.Response {
	res := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: http.NoBody, Request: req}
	if location != "" {
		res.StatusCode = http.StatusFound
		res.Header.Set("Location", location)
	}
	return res
}

func TestScopedRedirectsCompareSchemeHostAndPort(t *testing.T) {
	tests := []struct {
		origin   string
		location string
		keep     bool
	}{
		{"https://api.example.test", "/end", true},
		{"https://api.example.test", "https://API.example.test:443/end", true},
		{"http://api.example.test:80", "http://api.example.test/end", true},
		{"https://api.example.test", "https://api.example.test:8443/end", false},
		{"https://api.example.test", "http://api.example.test/end", false},
		{"http://api.example.test", "https://api.example.test/end", false},
		{"https://example.test", "https://api.example.test/end", false},
	}
	for _, test := range tests {
		t.Run(test.origin+" to "+test.location, func(t *testing.T) {
			var last http.Header
			client := withScopedRedirects(&http.Client{
				Transport: redirectTransport(func(req *http.Request) (*http.Response, error) {
					last = req.Header
					if req.URL.Path == "/start" {
						return redirectResponse(req, test.location), nil
					}
					return redirectResponse(req, ""), nil
				}),
			})
			req, err := http.NewRequest(http.MethodGet, test.origin+"/start", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Accept", "application/json")
			for _, name := range originHeaders {
				req.Header.Set(name, "test")
			}
			if _, err := client.Do(req); err != nil {
				t.Fatal(err)
			}
			if last.Get("Accept") != "application/json" {
				t.Error("the redirect lost Accept")
			}
			for _, name := range originHeaders {
				if got := last.Get(name) != ""; got != test.keep {
					t.Errorf("sent %s = %t, want %t", name, got, test.keep)
				}
			}
		})
	}
}

func TestScopedRedirectsKeepTheClientPolicy(t *testing.T) {
	refused := errors.New("redirect refused")
	tests := []struct {
		name     string
		policy   func(*http.Request, []*http.Request) error
		requests int
		want     string
	}{
		{"default", nil, 10, `Get "/start": stopped after 10 redirects`},
		{"custom", func(*http.Request, []*http.Request) error { return refused }, 1, `Get "/start": redirect refused`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var paths []string
			original := &http.Client{
				CheckRedirect: test.policy,
				Transport: redirectTransport(func(req *http.Request) (*http.Response, error) {
					paths = append(paths, req.URL.Path)
					return redirectResponse(req, "/start"), nil
				}),
			}
			_, err := withScopedRedirects(original).Get("https://api.example.test/start")
			if err == nil || err.Error() != test.want {
				t.Fatalf("error = %v, want %s", err, test.want)
			}
			if len(paths) != test.requests || slices.ContainsFunc(paths, func(path string) bool { return path != "/start" }) {
				t.Fatalf("requests = %v", paths)
			}
			if (original.CheckRedirect == nil) != (test.policy == nil) {
				t.Fatal("the caller's client changed")
			}
		})
	}
}
