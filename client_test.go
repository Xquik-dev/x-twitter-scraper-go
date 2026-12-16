// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)

type closureTransport struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (t *closureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return t.fn(req)
}

func TestUserAgentHeader(t *testing.T) {
	var userAgent string
	client := xtwitterscraper.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					userAgent = req.Header.Get("User-Agent")
					return &http.Response{
						StatusCode: http.StatusOK,
					}, nil
				},
			},
		}),
	)
	_, _ = client.Account.Get(context.Background())
	if userAgent != fmt.Sprintf("XTwitterScraper/Go %s", internal.PackageVersion) {
		t.Errorf("Expected User-Agent to be correct, but got: %#v", userAgent)
	}
}

func TestRetryAfter(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := xtwitterscraper.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
	)
	_, err := client.Account.Get(context.Background())
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	attempts := len(retryCountHeaders)
	if attempts != 3 {
		t.Errorf("Expected %d attempts, got %d", 3, attempts)
	}

	expectedRetryCountHeaders := []string{"0", "1", "2"}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestDeleteRetryCountHeader(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := xtwitterscraper.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
		option.WithHeaderDel("X-Stainless-Retry-Count"),
	)
	_, err := client.Account.Get(context.Background())
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	expectedRetryCountHeaders := []string{"", "", ""}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestOverwriteRetryCountHeader(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := xtwitterscraper.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
		option.WithHeader("X-Stainless-Retry-Count", "42"),
	)
	_, err := client.Account.Get(context.Background())
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	expectedRetryCountHeaders := []string{"42", "42", "42"}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestRetryAfterMs(t *testing.T) {
	attempts := 0
	client := xtwitterscraper.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After-Ms"): []string{"100"},
						},
					}, nil
				},
			},
		}),
	)
	_, err := client.Account.Get(context.Background())
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}
	if want := 3; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestContextCancel(t *testing.T) {
	client := xtwitterscraper.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Account.Get(cancelCtx)
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}
}

func TestContextCancelDelay(t *testing.T) {
	client := xtwitterscraper.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	cancelCtx, cancel := context.WithTimeout(context.Background(), 2*time.Millisecond)
	defer cancel()
	_, err := client.Account.Get(cancelCtx)
	if err == nil {
		t.Error("expected there to be a cancel error")
	}
}

func TestContextDeadline(t *testing.T) {
	testTimeout := time.After(3 * time.Second)
	testDone := make(chan struct{})

	deadline := time.Now().Add(100 * time.Millisecond)
	deadlineCtx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	go func() {
		client := xtwitterscraper.NewClient(
			option.WithAPIKey("My API Key"),
			option.WithBearerToken("My Bearer Token"),
			option.WithHTTPClient(&http.Client{
				Transport: &closureTransport{
					fn: func(req *http.Request) (*http.Response, error) {
						<-req.Context().Done()
						return nil, req.Context().Err()
					},
				},
			}),
		)
		_, err := client.Account.Get(deadlineCtx)
		if err == nil {
			t.Error("expected there to be a deadline error")
		}
		close(testDone)
	}()

	select {
	case <-testTimeout:
		t.Fatal("client didn't finish in time")
	case <-testDone:
		if diff := time.Since(deadline); diff < -30*time.Millisecond || 30*time.Millisecond < diff {
			t.Fatalf("client did not return within 30ms of context deadline, got %s", diff)
		}
	}
}
func TestSDKHeaders(t *testing.T) {
	client, request := fixtureClient(t, "getAccount.json")
	if _, err := client.Account.Get(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"X-Xquik-SDK":                 "go",
		"X-Stainless-Lang":            "go",
		"X-Stainless-Runtime":         "go",
		"X-Stainless-Package-Version": internal.PackageVersion,
		"X-Stainless-Runtime-Version": runtime.Version(),
	}
	for name, value := range want {
		if got := request.header.Get(name); got != value {
			t.Errorf("Expected %s to be %q, but got: %q", name, value, got)
		}
	}
	for _, name := range []string{"X-Stainless-OS", "X-Stainless-Arch"} {
		if request.header.Get(name) == "" {
			t.Errorf("Expected the %s header", name)
		}
	}
}

func TestAPIErrorGuidance(t *testing.T) {
	failure := func(body string) *xtwitterscraper.Error {
		t.Helper()
		transport := &closureTransport{fn: func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusBadRequest,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}}
		client := xtwitterscraper.NewClient(option.WithAPIKey("example"), option.WithHTTPClient(&http.Client{Transport: transport}))
		_, err := client.X.Tweets.ListTop(context.Background(), xtwitterscraper.XTweetListTopParams{})
		var apiErr *xtwitterscraper.Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest || apiErr.RawJSON() != body {
			t.Fatalf("expected the original API error, got %v", err)
		}
		return apiErr
	}

	legacy := failure(`{"error":"unsupported_cursor_parameter","parameter":"max_id","required":["cursor"],"next_step":"Use cursor."}`)
	if legacy.Code() != "unsupported_cursor_parameter" || legacy.Parameter != "max_id" ||
		!reflect.DeepEqual(legacy.Required, []string{"cursor"}) || legacy.NextStep != "Use cursor." {
		t.Fatalf("missing query guidance in %+v", *legacy)
	}

	batch := failure(`{"error":"invalid_tweet_id","skipped":[{"entry":"x.com/nasa","reason":"Profile URL"}]}`)
	if batch.Code() != "invalid_tweet_id" || len(batch.Skipped) != 1 || batch.Skipped[0].Entry != "x.com/nasa" || batch.Skipped[0].Reason != "Profile URL" {
		t.Fatalf("missing rejected inputs in %s", batch.RawJSON())
	}

	structured := failure(`{"error":{"code":"unknown_field","type":"invalid_request_error","message":"Unknown field","reason":"invalid_field","next_step":"Use author.username."},"allowedFields":["author.username"],"fieldErrors":[{"code":"unknown_field","field":"author.usrname","message":"Unknown field","path":"query.fields","suggestion":"author.username"}]}`)
	if structured.Code() != "unknown_field" || structured.Detail.Type != "invalid_request_error" ||
		structured.Detail.Reason != "invalid_field" || structured.Detail.NextStep != "Use author.username." ||
		!reflect.DeepEqual(structured.AllowedFields, []string{"author.username"}) || len(structured.FieldErrors) != 1 ||
		structured.FieldErrors[0].Path != "query.fields" || structured.FieldErrors[0].Suggestion != "author.username" {
		t.Fatalf("missing field guidance in %+v", *structured)
	}
}
