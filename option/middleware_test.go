// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package option

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/requestconfig"
)

func TestDebugLoggingRedactsSensitiveHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "https://example.com/tweets", strings.NewReader("body"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Proxy-Authorization", "Basic synthetic-proxy-secret")
	req.Header.Add("Cookie", "one")
	req.Header.Add("Cookie", "two")
	req.Header.Set("X-Public", "visible")

	requestDump, err := dumpRedactedRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(requestDump, []byte("secret")) || bytes.Contains(requestDump, []byte("Cookie: one")) {
		t.Fatalf("request dump exposed a sensitive value: %s", requestDump)
	}
	if !bytes.Contains(requestDump, []byte("Authorization: ***")) {
		t.Fatalf("request dump did not redact authorization: %s", requestDump)
	}
	if req.Header.Get("Authorization") != "Bearer secret" ||
		req.Header.Get("Proxy-Authorization") != "Basic synthetic-proxy-secret" {
		t.Fatal("request headers were modified")
	}

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{
			"Set-Cookie": {"session=secret"},
			"X-Public":   {"visible"},
		},
		Body: io.NopCloser(strings.NewReader("response")),
	}
	responseDump, err := dumpRedactedResponse(resp)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(responseDump, []byte("session=secret")) {
		t.Fatalf("response dump exposed a cookie: %s", responseDump)
	}
	if resp.Header.Get("Set-Cookie") != "session=secret" {
		t.Fatal("response headers were modified")
	}

	public := http.Header{"X-Request-Id": {"visible"}}
	if got := redactDebugHeaders(public); got.Get("X-Request-Id") != "visible" {
		t.Fatalf("public headers changed: %v", got)
	}
}

func TestWithDebugLog(t *testing.T) {
	var output bytes.Buffer
	logger := log.New(&output, "", 0)
	req, err := http.NewRequest(http.MethodGet, "https://example.com/tweets", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret")
	req.Header.Set("Proxy-Authorization", "Basic synthetic-proxy-secret")
	cfg := &requestconfig.RequestConfig{Request: req}
	if err := WithDebugLog(logger).Apply(cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Middlewares) != 1 {
		t.Fatalf("Middlewares = %d", len(cfg.Middlewares))
	}

	resp, err := cfg.Middlewares[0](req, func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader("{}")),
		}, nil
	})
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("middleware response = %v, %v", resp, err)
	}
	if strings.Contains(output.String(), "secret") {
		t.Fatalf("debug log exposed a credential: %s", output.String())
	}
	if !strings.Contains(output.String(), "Request Content:") ||
		!strings.Contains(output.String(), "Response Content:") {
		t.Fatalf("debug log is incomplete: %s", output.String())
	}

	wantErr := errors.New("transport failed")
	_, err = cfg.Middlewares[0](req, func(*http.Request) (*http.Response, error) {
		return nil, wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("middleware error = %v", err)
	}
}

func TestDebugLogHoldsNamedFields(t *testing.T) {
	const requestBody = `{"password":"synthetic-marker-password","totp_secret":"synthetic-marker-totp"}`
	const responseBody = `{"api_key":"synthetic-marker-issued-key"}`
	var output bytes.Buffer
	cfg := &requestconfig.RequestConfig{}
	if err := WithDebugLog(log.New(&output, "", 0)).Apply(cfg); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(
		http.MethodPost,
		"https://user:synthetic-marker-userinfo@example.com/x/accounts?token=synthetic-marker-query&limit=5",
		strings.NewReader(requestBody),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Idempotency-Key", "synthetic-marker-idempotency")
	req.Header.Set("X-Gateway-Token", "synthetic-marker-gateway")
	req.Header.Set("Content-Type", "application/json")

	resp, err := cfg.Middlewares[0](req, func(sent *http.Request) (*http.Response, error) {
		if body, err := io.ReadAll(sent.Body); err != nil || string(body) != requestBody {
			t.Fatalf("sent body = %q, %v", body, err)
		}
		if sent.URL.Query().Get("token") != "synthetic-marker-query" || sent.Header.Get("X-Gateway-Token") != "synthetic-marker-gateway" {
			t.Fatal("the debug log changed the live request")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: http.Header{
				"Location":        {"https://pay.example.com/synthetic-marker-location"},
				"X-Request-Id":    {"req_example"},
				"X-Session-Token": {"synthetic-marker-session"},
			},
			ContentLength: int64(len(responseBody)),
			Body:          io.NopCloser(strings.NewReader(responseBody)),
		}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if body, err := io.ReadAll(resp.Body); err != nil || string(body) != responseBody {
		t.Fatalf("response body = %q, %v", body, err)
	}
	if strings.Contains(output.String(), "synthetic-marker") {
		t.Fatalf("debug log holds an unnamed value: %s", output.String())
	}
	for _, want := range []string{
		"POST /x/accounts?limit=***&token=*** HTTP/1.1",
		"Host: example.com",
		"Content-Type: application/json",
		"Idempotency-Key: ***",
		"X-Request-Id: req_example",
		"Location: ***",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("debug log lacks %q: %s", want, output.String())
		}
	}
}

type unreadBody struct{ t *testing.T }

func (b unreadBody) Read([]byte) (int, error) {
	b.t.Error("the debug log read the stream")
	return 0, io.EOF
}

func (unreadBody) Close() error { return nil }

func TestDebugLogLeavesAStreamUnread(t *testing.T) {
	resp := &http.Response{
		StatusCode:    http.StatusOK,
		Header:        http.Header{"Content-Type": {"text/event-stream"}},
		ContentLength: -1,
		Body:          unreadBody{t},
	}
	dump, err := dumpRedactedResponse(resp)
	if err != nil || !bytes.Contains(dump, []byte("Content-Type: text/event-stream")) {
		t.Fatalf("response dump = %q, %v", dump, err)
	}
}

func TestDebugLogUsesTheDefaultLogger(t *testing.T) {
	var output bytes.Buffer
	original := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(original) })
	cfg := &requestconfig.RequestConfig{}
	if err := WithDebugLog(nil).Apply(cfg); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodGet, "https://example.com/account", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Middlewares[0](req, func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "GET /account HTTP/1.1") {
		t.Fatalf("default logger output = %q", output.String())
	}
}
