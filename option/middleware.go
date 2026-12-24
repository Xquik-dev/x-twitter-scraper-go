// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package option

import (
	"log"
	"net/http"
	"net/http/httputil"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/httpdebug"
)

// WithDebugLog logs HTTP request and response metadata without reading bodies.
// If the logger parameter is nil, it uses the default logger.
//
// WithDebugLog is for debugging and development purposes only.
// It should not be used in production code. The behavior and interface
// of WithDebugLog is not guaranteed to be stable.
func WithDebugLog(logger *log.Logger) RequestOption {
	return WithMiddleware(func(req *http.Request, nxt MiddlewareNext) (*http.Response, error) {
		if logger == nil {
			logger = log.Default()
		}

		if reqBytes, err := dumpRedactedRequest(req); err == nil {
			logger.Printf("Request Content:\n%s\n", reqBytes)
		}

		resp, err := nxt(req)
		if err != nil {
			return resp, err
		}

		if respBytes, err := dumpRedactedResponse(resp); err == nil {
			logger.Printf("Response Content:\n%s\n", respBytes)
		}

		return resp, err
	})
}

func dumpRedactedRequest(req *http.Request) ([]byte, error) {
	redacted := *req
	redacted.RequestURI = ""
	redacted.URL = httpdebug.RedactURL(req.URL)
	redacted.Header = redactDebugHeaders(req.Header)
	return httputil.DumpRequest(&redacted, false)
}

func dumpRedactedResponse(resp *http.Response) ([]byte, error) {
	redacted := *resp
	redacted.Header = redactDebugHeaders(resp.Header)
	return httputil.DumpResponse(&redacted, false)
}

func redactDebugHeaders(headers http.Header) http.Header {
	return httpdebug.RedactHeaders(headers)
}
