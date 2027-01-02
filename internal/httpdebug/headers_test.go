// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package httpdebug

import (
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

func TestRedactHeadersPreservesInput(t *testing.T) {
	headers := http.Header{
		"Authorization": {"Bearer secret"},
		"Cookie":        {"one", "two"},
		"X-Request-Id":  {"visible"},
	}
	original := headers.Clone()

	redacted := RedactHeaders(headers)
	if !reflect.DeepEqual(headers, original) {
		t.Fatalf("input headers changed: %v", headers)
	}
	if got := redacted.Values("Cookie"); !reflect.DeepEqual(got, []string{"***", "***"}) {
		t.Fatalf("redacted cookies = %v", got)
	}
	if redacted.Get("Authorization") != "***" || redacted.Get("X-Request-Id") != "visible" {
		t.Fatalf("redacted headers = %v", redacted)
	}
}

func TestRedactHeadersReturnsPublicHeaders(t *testing.T) {
	for _, headers := range []http.Header{nil, {"X-Request-Id": {"visible"}, "Authorization": nil, "Cookie": {}}} {
		if got := RedactHeaders(headers); !reflect.DeepEqual(got, headers) {
			t.Fatalf("public or empty headers changed: %v", got)
		}
	}
}

func TestRedactHeadersMatchesEveryKeyCase(t *testing.T) {
	for _, name := range []string{"authorization", "AUTHORIZATION", "proxy-authorization", "PROXY-AUTHORIZATION", "api-key", "API-KEY", "x-api-key", "X-API-KEY", "cookie", "COOKIE", "set-cookie", "SET-COOKIE", "idempotency-key", "location", "x-gateway-token"} {
		t.Run(name, func(t *testing.T) {
			headers := http.Header{name: {"synthetic-one", "synthetic-two"}, "X-Request-Id": {"visible"}}
			original := headers.Clone()
			redacted := RedactHeaders(headers)
			if !reflect.DeepEqual(redacted[name], []string{"***", "***"}) {
				t.Fatalf("sensitive header %s was not fully redacted", name)
			}
			if !reflect.DeepEqual(headers, original) || redacted.Get("X-Request-Id") != "visible" {
				t.Fatal("redaction changed input or public metadata")
			}
		})
	}
}

func TestRedactURLKeepsParameterNames(t *testing.T) {
	for value, want := range map[string]string{
		"https://example.com/a%2Fb?query=synthetic&limit=1&limit=2#synthetic": "https://example.com/a%2Fb?limit=***&query=***",
		"https://example.com/account":                                         "https://example.com/account",
		"https://example.com/account?a%20b=c;d=e":                             "https://example.com/account",
	} {
		parsed, err := url.Parse(value)
		if err != nil {
			t.Fatal(err)
		}
		parsed.User = url.UserPassword("user", "synthetic")
		original := parsed.String()
		if got := RedactURL(parsed).String(); got != want {
			t.Errorf("RedactURL(%q) = %q, want %q", original, got, want)
		}
		if parsed.String() != original {
			t.Errorf("RedactURL changed its input to %q", parsed)
		}
	}
}
