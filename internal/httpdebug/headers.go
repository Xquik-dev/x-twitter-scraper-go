// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package httpdebug

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

var headersLoggedByValue = map[string]bool{
	"Accept":                      true,
	"Content-Length":              true,
	"Content-Type":                true,
	"Date":                        true,
	"Retry-After":                 true,
	"Retry-After-Ms":              true,
	"User-Agent":                  true,
	"X-Request-Id":                true,
	"X-Should-Retry":              true,
	"X-Stainless-Arch":            true,
	"X-Stainless-Lang":            true,
	"X-Stainless-Os":              true,
	"X-Stainless-Package-Version": true,
	"X-Stainless-Retry-Count":     true,
	"X-Stainless-Runtime":         true,
	"X-Stainless-Runtime-Version": true,
	"X-Stainless-Timeout":         true,
	"X-Xquik-Sdk":                 true,
}

func RedactHeaders(headers http.Header) http.Header {
	redacted := headers.Clone()
	for name, values := range redacted {
		if headersLoggedByValue[http.CanonicalHeaderKey(name)] {
			continue
		}
		for index := range values {
			values[index] = "***"
		}
	}
	return redacted
}

func RedactURL(value *url.URL) *url.URL {
	names := slices.Sorted(maps.Keys(value.Query()))
	for index, name := range names {
		names[index] = url.QueryEscape(name) + "=***"
	}
	return &url.URL{
		Scheme:   value.Scheme,
		Host:     value.Host,
		Path:     value.Path,
		RawPath:  value.RawPath,
		RawQuery: strings.Join(names, "&"),
	}
}
