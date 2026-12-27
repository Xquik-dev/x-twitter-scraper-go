// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"net/http"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)

func TestClientRejectsForeignRequestURLs(t *testing.T) {
	for _, target := range []string{
		"https://other.test/account?key=private",
		"https://api.example.test.other.test/account",
		"https://api.example.test@other.test/account",
		"http://api.example.test:443/account",
		"https://api.example.test:8443/account",
		"//other.test/account",
		"//api.example.test:8443/account",
		"/https://other.test/account",
	} {
		t.Run(target, func(t *testing.T) {
			requests := 0
			transport := &closureTransport{fn: func(*http.Request) (*http.Response, error) {
				requests++
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			}}
			opts := redirectOptions("https://api.example.test/v1/")
			client := xtwitterscraper.NewClient(append(opts, option.WithHTTPClient(&http.Client{Transport: transport}))...)
			err := client.Execute(t.Context(), http.MethodPost, target, []byte("body"), nil)
			if err == nil || err.Error() != "request URL must match the configured base URL origin" || requests != 0 {
				t.Fatalf("error = %v, requests = %d", err, requests)
			}
		})
	}
}

func TestClientResolvesSameOriginURLs(t *testing.T) {
	for _, test := range []struct {
		base   string
		target string
		want   string
	}{
		{"https://api.example.test/v1", "account", "https://api.example.test/v1/account"},
		{"https://api.example.test/v1/", "/account?next=https://other.test/", "https://api.example.test/v1/account?next=https://other.test/"},
		{"https://api.example.test/v1/", "https://API.example.test:443/account", "https://API.example.test:443/account"},
		{"http://api.example.test:80/v1/", "http://api.example.test/account", "http://api.example.test/account"},
		{"https://api.example.test:8443/v1/", "//api.example.test:8443/account", "https://api.example.test:8443/account"},
	} {
		t.Run(test.target, func(t *testing.T) {
			requests := 0
			doer := testHTTPDoer(func(req *http.Request) (*http.Response, error) {
				requests++
				if got := req.URL.String(); got != test.want {
					t.Errorf("URL = %q, want %q", got, test.want)
				}
				for name, want := range originHeaders {
					if req.Header.Get(name) != want {
						t.Errorf("missing or changed %s", name)
					}
				}
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			})
			client := xtwitterscraper.NewClient(redirectOptions("https://default.test/")...)
			err := client.Get(t.Context(), test.target, nil, nil, option.WithBaseURL(test.base), option.WithHTTPClient(doer))
			if err != nil || requests != 1 {
				t.Fatalf("error = %v, requests = %d", err, requests)
			}
		})
	}
}
