// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package apierror

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"strings"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apijson"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/httpdebug"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"
	"github.com/Xquik-dev/x-twitter-scraper-go/shared"
)

// ErrorDetail holds a legacy error code in OfString or the structured error fields.
type ErrorDetail struct {
	OfString string `json:",inline"`
	Message  string `json:"message"`
	Type     string `json:"type"`
	Code     string `json:"code"`
	Reason   string `json:"reason"`
	NextStep string `json:"next_step"`
	JSON     struct {
		OfString    respjson.Field
		Message     respjson.Field
		Type        respjson.Field
		Code        respjson.Field
		Reason      respjson.Field
		NextStep    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// FieldError identifies an invalid selection in fields or omit.
type FieldError struct {
	Code       string `json:"code"`
	Field      string `json:"field"`
	Message    string `json:"message"`
	Path       string `json:"path"`
	Suggestion string `json:"suggestion"`
	JSON       struct {
		Code        respjson.Field
		Field       respjson.Field
		Message     respjson.Field
		Path        respjson.Field
		Suggestion  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type Error struct {
	Detail             ErrorDetail                `json:"error"`
	Message            string                     `json:"message"`
	NextStep           string                     `json:"next_step"`
	Parameter          string                     `json:"parameter"`
	Required           []string                   `json:"required"`
	RequiredPermission string                     `json:"requiredPermission"`
	Reason             string                     `json:"reason"`
	RequiredScope      string                     `json:"requiredScope"`
	RetryAfter         int64                      `json:"retryAfter"`
	RetryAfterMs       int64                      `json:"retryAfterMs"`
	AllowedFields      []string                   `json:"allowedFields"`
	FieldErrors        []FieldError               `json:"fieldErrors"`
	Skipped            []shared.SkippedTweetEntry `json:"skipped"`
	JSON               struct {
		Detail             respjson.Field
		Message            respjson.Field
		NextStep           respjson.Field
		Parameter          respjson.Field
		Required           respjson.Field
		RequiredPermission respjson.Field
		Reason             respjson.Field
		RequiredScope      respjson.Field
		RetryAfter         respjson.Field
		RetryAfterMs       respjson.Field
		AllowedFields      respjson.Field
		FieldErrors        respjson.Field
		Skipped            respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
	StatusCode int
	Request    *http.Request
	Response   *http.Response
}

// Code returns the error code for either response format.
func (r *Error) Code() string {
	if r.Detail.JSON.OfString.Valid() {
		return r.Detail.OfString
	}
	return r.Detail.Code
}

func (r Error) RawJSON() string { return r.JSON.raw }
func (r *Error) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *Error) Error() string {
	return fmt.Sprintf("%s %q: %d %s %s", r.Request.Method, r.Request.URL.Redacted(), r.Response.StatusCode, http.StatusText(r.Response.StatusCode), r.JSON.raw)
}

func (r *Error) DumpRequest(body bool) []byte {
	requestCopy := *r.Request
	requestCopy.Header = httpdebug.RedactHeaders(r.Request.Header).Clone()
	if body && r.Request.GetBody != nil {
		if bodyCopy, err := r.Request.GetBody(); err == nil {
			requestCopy.Body = bodyCopy
		} else {
			body = false
		}
	} else if body {
		body = false
	}
	out, _ := httputil.DumpRequestOut(&requestCopy, body)
	return out
}

func (r *Error) DumpResponse(body bool) []byte {
	responseCopy := *r.Response
	responseCopy.Header = httpdebug.RedactHeaders(r.Response.Header).Clone()
	if body && r.JSON.raw != "" {
		responseCopy.Body = io.NopCloser(strings.NewReader(r.JSON.raw))
		responseCopy.ContentLength = int64(len(r.JSON.raw))
	} else if body {
		body = false
	}
	out, _ := httputil.DumpResponse(&responseCopy, body)
	return out
}
