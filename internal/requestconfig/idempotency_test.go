// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package requestconfig

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
)

var uuidV4Pattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func writeTestResponse(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	if _, err := io.WriteString(w, body); err != nil {
		t.Errorf("write response: %v", err)
	}
}

func mustParseBaseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse base URL %q: %v", raw, err)
	}
	return parsed
}

func mustNewRequest(t *testing.T, method, target string, body io.Reader) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, target, body)
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, target, err)
	}
	return req
}

func TestIdempotencyKeyGeneratedForWritesAndOmittedForSafeMethods(t *testing.T) {
	var mu sync.Mutex
	seen := make([]string, 0, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("Idempotency-Key"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		writeTestResponse(t, w, `{}`)
	}))
	defer server.Close()

	baseURL := mustParseBaseURL(t, server.URL+"/v1/")

	methods := []string{
		http.MethodGet,
		http.MethodHead,
		http.MethodOptions,
		http.MethodTrace,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
	}
	for _, method := range methods {
		req := mustNewRequest(t, method, "draws", nil)
		cfg := RequestConfig{
			Context:    context.Background(),
			Request:    req,
			BaseURL:    baseURL,
			HTTPClient: server.Client(),
			MaxRetries: 0,
		}
		if execErr := cfg.Execute(); execErr != nil {
			t.Fatalf("execute %s: %v", method, execErr)
		}
	}

	for i := 0; i < 4; i++ {
		if seen[i] != "" {
			t.Fatalf("expected empty Idempotency-Key for %s, got %q", methods[i], seen[i])
		}
	}
	unique := make(map[string]struct{}, 4)
	for i := 4; i < 8; i++ {
		if !uuidV4Pattern.MatchString(seen[i]) {
			t.Fatalf("expected UUID v4 for %s, got %q", methods[i], seen[i])
		}
		unique[seen[i]] = struct{}{}
	}
	if len(unique) != 4 {
		t.Fatalf("expected 4 distinct keys, got %d", len(unique))
	}
}

func TestIdempotencyKeyReusedAcrossRetries(t *testing.T) {
	var mu sync.Mutex
	var keys []string
	committed := map[string]string{}
	attempts := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		attempts++
		key := r.Header.Get("Idempotency-Key")
		keys = append(keys, key)
		w.Header().Set("Content-Type", "application/json")
		if attempts == 1 {
			committed[key] = "draw_1"
			w.Header().Set("Retry-After-Ms", "1")
			w.WriteHeader(http.StatusServiceUnavailable)
			writeTestResponse(t, w, `{"error":"service_unavailable"}`)
			return
		}
		if _, ok := committed[key]; !ok {
			committed[key] = "draw_2"
		}
		writeTestResponse(t, w, `{"id":"`+committed[key]+`"}`)
	}))
	defer server.Close()

	baseURL := mustParseBaseURL(t, server.URL+"/v1/")
	req := mustNewRequest(t, http.MethodPost, "draws", strings.NewReader(`{"tweetUrl":"https://x.com/a/status/1"}`))
	var res map[string]string
	cfg := RequestConfig{
		Context:          context.Background(),
		Request:          req,
		BaseURL:          baseURL,
		HTTPClient:       server.Client(),
		MaxRetries:       2,
		ResponseBodyInto: &res,
	}
	if err := cfg.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}

	if res["id"] != "draw_1" {
		t.Fatalf("expected draw_1, got %q", res["id"])
	}
	if len(keys) != 2 || keys[0] != keys[1] || !uuidV4Pattern.MatchString(keys[0]) {
		t.Fatalf("expected 2 attempts with matching UUID v4 key, got %v", keys)
	}
	if len(committed) != 1 {
		t.Fatalf("expected 1 committed write, got %d", len(committed))
	}
}

func TestIdempotencyKeyPreservesCallerHeaderAndStopsOnConflict(t *testing.T) {
	var seenKey string
	conflictAttempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/conflict") {
			conflictAttempts++
			w.Header().Set("x-should-retry", "false")
			w.WriteHeader(http.StatusConflict)
			writeTestResponse(t, w, `{"error":"idempotency_conflict"}`)
			return
		}
		seenKey = r.Header.Get("Idempotency-Key")
		writeTestResponse(t, w, `{}`)
	}))
	defer server.Close()

	baseURL := mustParseBaseURL(t, server.URL+"/v1/")

	req := mustNewRequest(t, http.MethodPost, "draws", nil)
	req.Header.Set("idempotency-key", "caller-key-1")
	cfg := RequestConfig{
		Context:    context.Background(),
		Request:    req,
		BaseURL:    baseURL,
		HTTPClient: server.Client(),
		MaxRetries: 2,
	}
	if err := cfg.Execute(); err != nil {
		t.Fatalf("execute explicit key: %v", err)
	}
	if seenKey != "caller-key-1" {
		t.Fatalf("expected caller-key-1, got %q", seenKey)
	}

	conflictReq := mustNewRequest(t, http.MethodPost, "conflict", nil)
	conflictCfg := RequestConfig{
		Context:    context.Background(),
		Request:    conflictReq,
		BaseURL:    baseURL,
		HTTPClient: server.Client(),
		MaxRetries: 2,
	}
	if err := conflictCfg.Execute(); err == nil {
		t.Fatalf("expected conflict error")
	}
	if conflictAttempts != 1 {
		t.Fatalf("expected 1 attempt on x-should-retry: false, got %d", conflictAttempts)
	}
}

func TestIdempotencyKeyGenerationError(t *testing.T) {
	orig := randRead
	randRead = func([]byte) (int, error) {
		return 0, errors.New("entropy unavailable")
	}
	defer func() { randRead = orig }()

	baseURL := mustParseBaseURL(t, "https://api.example.test/v1/")
	req := mustNewRequest(t, http.MethodPost, "draws", nil)
	cfg := RequestConfig{
		Context:    context.Background(),
		Request:    req,
		BaseURL:    baseURL,
		HTTPClient: http.DefaultClient,
		MaxRetries: 0,
	}
	err := cfg.Execute()
	if err == nil || !strings.Contains(err.Error(), "entropy unavailable") {
		t.Fatalf("expected entropy error, got %v", err)
	}
}
