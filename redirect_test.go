// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)

var originHeaders = map[string]string{
	"Authorization":       "Bearer test-token",
	"Cookie":              "session=test",
	"Idempotency-Key":     "test-idempotency-key",
	"Proxy-Authorization": "Basic dGVzdA==",
	"X-Api-Key":           "test-key",
}

type redirectHop struct {
	path   string
	header http.Header
}

func redirectServer(t *testing.T, hops *[]redirectHop, status int, redirects map[string]string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		*hops = append(*hops, redirectHop{path: req.URL.Path, header: req.Header.Clone()})
		if location, ok := redirects[req.URL.Path]; ok {
			w.Header().Set("Location", location)
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := io.WriteString(w, "{}"); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func redirectOptions(baseURL string) []option.RequestOption {
	return []option.RequestOption{
		option.WithBaseURL(baseURL),
		option.WithMaxRetries(0),
		option.WithAPIKey("test-key"),
		option.WithBearerToken("test-token"),
		option.WithHeader("Cookie", originHeaders["Cookie"]),
		option.WithHeader("Idempotency-Key", originHeaders["Idempotency-Key"]),
		option.WithHeader("Proxy-Authorization", originHeaders["Proxy-Authorization"]),
	}
}

func checkRedirectHops(t *testing.T, hops []redirectHop, paths []string, sameOrigin int) {
	t.Helper()
	var got []string
	for _, hop := range hops {
		got = append(got, hop.path)
	}
	if !slices.Equal(got, paths) {
		t.Fatalf("paths = %v, want %v", got, paths)
	}
	for i, hop := range hops {
		if hop.header.Get("X-Xquik-SDK") != "go" {
			t.Errorf("%s lost X-Xquik-SDK", hop.path)
		}
		for name, value := range originHeaders {
			want := ""
			if i < sameOrigin {
				want = value
			}
			if got := hop.header.Get(name); got != want {
				t.Errorf("%s sent %s = %q, want %q", hop.path, name, got, want)
			}
		}
	}
}

func TestRedirectsKeepOriginHeadersOnTheOriginalOrigin(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var hops []redirectHop
			back := map[string]string{"/content": "/away"}
			target := redirectServer(t, &hops, status, back)
			origin := redirectServer(t, &hops, status, map[string]string{
				"/start": "/next",
				"/next":  target.URL + "/content",
			})
			back["/away"] = origin.URL + "/back"

			client := xtwitterscraper.NewClient(redirectOptions(origin.URL)...)
			if err := client.Get(context.Background(), "/start", nil, nil); err != nil {
				t.Fatal(err)
			}
			checkRedirectHops(t, hops, []string{"/start", "/next", "/content", "/away", "/back"}, 2)
		})
	}
}

func TestRedirectsKeepTheBodyOnTheOrigin(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var hops []redirectHop
			target := redirectServer(t, &hops, status, nil)
			origin := redirectServer(t, &hops, status, map[string]string{
				"/start": "/next",
				"/next":  target.URL + "/content",
			})

			client := xtwitterscraper.NewClient(redirectOptions(origin.URL)...)
			if err := client.Post(context.Background(), "/start", map[string]any{"text": "hello"}, nil); err == nil {
				t.Fatal("the redirect to another origin raised no error")
			}
			checkRedirectHops(t, hops, []string{"/start", "/next"}, 2)
		})
	}
}

func TestRedirectPolicyCanReturnTheRedirectOfARequestWithABody(t *testing.T) {
	var hops []redirectHop
	target := redirectServer(t, &hops, http.StatusTemporaryRedirect, nil)
	origin := redirectServer(t, &hops, http.StatusTemporaryRedirect, map[string]string{
		"/start": target.URL + "/content",
	})
	client := xtwitterscraper.NewClient(append(redirectOptions(origin.URL), option.WithHTTPClient(&http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}))...)

	var response *http.Response
	err := client.Post(context.Background(), "/start", map[string]any{"text": "hello"}, nil, option.WithResponseInto(&response))
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d", response.StatusCode)
	}
	checkRedirectHops(t, hops, []string{"/start"}, 1)
}

func TestRedirectsKeepOriginHeadersForEveryHTTPClient(t *testing.T) {
	policyCalls := 0
	clients := map[string][]option.RequestOption{
		"service default": nil,
		"custom": {option.WithHTTPClient(&http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error {
				policyCalls++
				return nil
			},
		})},
	}
	for name, opts := range clients {
		t.Run(name, func(t *testing.T) {
			var hops []redirectHop
			target := redirectServer(t, &hops, http.StatusTemporaryRedirect, nil)
			origin := redirectServer(t, &hops, http.StatusTemporaryRedirect, map[string]string{
				"/account": target.URL + "/content",
			})

			account := xtwitterscraper.NewAccountService(append(redirectOptions(origin.URL), opts...)...)
			if _, err := account.Get(context.Background()); err != nil {
				t.Fatal(err)
			}
			checkRedirectHops(t, hops, []string{"/account", "/content"}, 1)
		})
	}
	if policyCalls != 1 {
		t.Fatalf("custom redirect policy calls = %d", policyCalls)
	}
}
