// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apijson"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apiquery"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/requestconfig"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/param"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"
	"github.com/Xquik-dev/x-twitter-scraper-go/shared/constant"
)

// Connected X account management
//
// XAccountService contains methods and other services that help with interacting
// with the x-twitter-scraper API.
//
// You should not instantiate this service directly, and instead use the
// [NewXAccountService] method instead.
type XAccountService struct {
	options []option.RequestOption
}

// NewXAccountService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewXAccountService(opts ...option.RequestOption) (r XAccountService) {
	r = XAccountService{}
	r.options = opts
	return
}

// Starts a secure X account connection flow.
func (r *XAccountService) New(ctx context.Context, body XAccountNewParams, opts ...option.RequestOption) (res *XAccountNewResponseUnion, err error) {
	opts = slices.Concat(r.options, opts)
	path := "x/accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns one connected X account and its current status.
func (r *XAccountService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *XAccountDetail, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("x/accounts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns connected accounts in creation order. Omit pagination for up to 10,000
// accounts. Send limit or cursor for legacy pagination.
func (r *XAccountService) List(ctx context.Context, query XAccountListParams, opts ...option.RequestOption) (res *XAccountListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "x/accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Disconnects one X account and removes stored session access.
func (r *XAccountService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *XAccountDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("x/accounts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Clears loginFailedAt and loginFailureReason for accounts with transient or
// automated failure reasons. Set AccountIDs to retry only those accounts.
func (r *XAccountService) BulkRetry(ctx context.Context, body XAccountBulkRetryParams, opts ...option.RequestOption) (res *XAccountBulkRetryResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "x/accounts/bulk-retry"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Starts re-authentication for an existing X account connection. With an API key,
// a sign-in still running after 75 seconds answers with a pending attempt to read.
func (r *XAccountService) Reauth(ctx context.Context, id string, body XAccountReauthParams, opts ...option.RequestOption) (res *XAccountReauthResponseUnion, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("x/accounts/%s/reauth", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Linked X account summary with connection status, health, and timestamp metadata.
type XAccount struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Derived health. `healthy` is ready. `needsReauth` needs credentials. `locked`
	// must be unlocked on X. `suspended` is banned. `recovering` can reconnect. Wait
	// before using `temporaryIssue`.
	//
	// Any of "healthy", "locked", "needsReauth", "recovering", "suspended",
	// "temporaryIssue".
	Health    XAccountHealth `json:"health" api:"required"`
	Status    string         `json:"status" api:"required"`
	UpdatedAt time.Time      `json:"updatedAt" api:"required" format:"date-time"`
	XUserID   string         `json:"xUserId" api:"required"`
	XUsername string         `json:"xUsername" api:"required"`
	// When the account last connected or reconnected.
	ConnectedAt time.Time `json:"connectedAt" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Health      respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		XUserID     respjson.Field
		XUsername   respjson.Field
		ConnectedAt respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccount) RawJSON() string { return r.JSON.raw }
func (r *XAccount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Derived health. `healthy` is ready. `needsReauth` needs credentials. `locked`
// must be unlocked on X. `suspended` is banned. `recovering` can reconnect. Wait
// before using `temporaryIssue`.
type XAccountHealth string

const (
	XAccountHealthHealthy        XAccountHealth = "healthy"
	XAccountHealthLocked         XAccountHealth = "locked"
	XAccountHealthNeedsReauth    XAccountHealth = "needsReauth"
	XAccountHealthRecovering     XAccountHealth = "recovering"
	XAccountHealthSuspended      XAccountHealth = "suspended"
	XAccountHealthTemporaryIssue XAccountHealth = "temporaryIssue"
)

// Connected X account details with health and timestamp metadata.
type XAccountDetail struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "healthy", "locked", "needsReauth", "recovering", "suspended",
	// "temporaryIssue".
	Health    XAccountDetailHealth `json:"health" api:"required"`
	Status    string               `json:"status" api:"required"`
	XUserID   string               `json:"xUserId" api:"required"`
	XUsername string               `json:"xUsername" api:"required"`
	// Last connection or reconnection time of this account. Omitted before its first
	// login.
	ConnectedAt time.Time `json:"connectedAt" format:"date-time"`
	UpdatedAt   time.Time `json:"updatedAt" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Health      respjson.Field
		Status      respjson.Field
		XUserID     respjson.Field
		XUsername   respjson.Field
		ConnectedAt respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountDetail) RawJSON() string { return r.JSON.raw }
func (r *XAccountDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XAccountDetailHealth string

const (
	XAccountDetailHealthHealthy        XAccountDetailHealth = "healthy"
	XAccountDetailHealthLocked         XAccountDetailHealth = "locked"
	XAccountDetailHealthNeedsReauth    XAccountDetailHealth = "needsReauth"
	XAccountDetailHealthRecovering     XAccountDetailHealth = "recovering"
	XAccountDetailHealthSuspended      XAccountDetailHealth = "suspended"
	XAccountDetailHealthTemporaryIssue XAccountDetailHealth = "temporaryIssue"
)

// XAccountNewResponseUnion contains all possible properties and values from
// [XAccountNewResponseSanitizedXAccount],
// [XAccountNewResponseXAccountConnectionAttemptPending],
// [XAccountNewResponseXAccountConnectionChallenge].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type XAccountNewResponseUnion struct {
	ID string `json:"id"`
	// This field is from variant [XAccountNewResponseSanitizedXAccount].
	CreatedAt time.Time `json:"createdAt"`
	// This field is from variant [XAccountNewResponseSanitizedXAccount].
	Health string `json:"health"`
	Status string `json:"status"`
	// This field is from variant [XAccountNewResponseSanitizedXAccount].
	XUserID string `json:"xUserId"`
	// This field is from variant [XAccountNewResponseSanitizedXAccount].
	XUsername string `json:"xUsername"`
	Object    string `json:"object"`
	// This field is from variant
	// [XAccountNewResponseXAccountConnectionAttemptPending].
	PollAfterMs int64 `json:"pollAfterMs"`
	// This field is from variant [XAccountNewResponseXAccountConnectionChallenge].
	ChallengeID string `json:"challengeId"`
	// This field is from variant [XAccountNewResponseXAccountConnectionChallenge].
	ExpiresAt time.Time `json:"expiresAt"`
	// This field is from variant [XAccountNewResponseXAccountConnectionChallenge].
	Message string `json:"message"`
	// This field is from variant [XAccountNewResponseXAccountConnectionChallenge].
	Username string `json:"username"`
	JSON     struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Health      respjson.Field
		Status      respjson.Field
		XUserID     respjson.Field
		XUsername   respjson.Field
		Object      respjson.Field
		PollAfterMs respjson.Field
		ChallengeID respjson.Field
		ExpiresAt   respjson.Field
		Message     respjson.Field
		Username    respjson.Field
		raw         string
	} `json:"-"`
}

func (u XAccountNewResponseUnion) AsXAccountNewResponseSanitizedXAccount() (v XAccountNewResponseSanitizedXAccount) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u XAccountNewResponseUnion) AsXAccountNewResponseXAccountConnectionAttemptPending() (v XAccountNewResponseXAccountConnectionAttemptPending) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u XAccountNewResponseUnion) AsXAccountNewResponseXAccountConnectionChallenge() (v XAccountNewResponseXAccountConnectionChallenge) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u XAccountNewResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *XAccountNewResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sanitized X account summary returned by connect and reauth.
type XAccountNewResponseSanitizedXAccount struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "healthy", "locked", "needsReauth", "recovering", "suspended",
	// "temporaryIssue".
	Health    string          `json:"health" api:"required"`
	Status    constant.Active `json:"status" default:"active"`
	XUserID   string          `json:"xUserId" api:"required"`
	XUsername string          `json:"xUsername" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Health      respjson.Field
		Status      respjson.Field
		XUserID     respjson.Field
		XUsername   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountNewResponseSanitizedXAccount) RawJSON() string { return r.JSON.raw }
func (r *XAccountNewResponseSanitizedXAccount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The connection is still in progress.
type XAccountNewResponseXAccountConnectionAttemptPending struct {
	ID          string                             `json:"id" api:"required"`
	Object      constant.XAccountConnectionAttempt `json:"object" default:"x_account_connection_attempt"`
	PollAfterMs int64                              `json:"pollAfterMs" api:"required"`
	Status      constant.Pending                   `json:"status" default:"pending"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Object      respjson.Field
		PollAfterMs respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountNewResponseXAccountConnectionAttemptPending) RawJSON() string { return r.JSON.raw }
func (r *XAccountNewResponseXAccountConnectionAttemptPending) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Resumable account connection challenge. Submit the email code to finish the same
// connection attempt.
type XAccountNewResponseXAccountConnectionChallenge struct {
	ID          string                               `json:"id" api:"required"`
	ChallengeID string                               `json:"challengeId" api:"required"`
	ExpiresAt   time.Time                            `json:"expiresAt" api:"required" format:"date-time"`
	Message     string                               `json:"message" api:"required"`
	Object      constant.XAccountConnectionChallenge `json:"object" default:"x_account_connection_challenge"`
	Status      constant.RequiresEmailCode           `json:"status" default:"requires_email_code"`
	Username    string                               `json:"username" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ChallengeID respjson.Field
		ExpiresAt   respjson.Field
		Message     respjson.Field
		Object      respjson.Field
		Status      respjson.Field
		Username    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountNewResponseXAccountConnectionChallenge) RawJSON() string { return r.JSON.raw }
func (r *XAccountNewResponseXAccountConnectionChallenge) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XAccountListResponse struct {
	Accounts []XAccount `json:"accounts" api:"required"`
	// Present on cursor-paginated responses.
	HasMore bool `json:"hasMore"`
	// Pass unchanged as cursor when hasMore is true.
	NextCursor string `json:"nextCursor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Accounts    respjson.Field
		HasMore     respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountListResponse) RawJSON() string { return r.JSON.raw }
func (r *XAccountListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XAccountDeleteResponse struct {
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *XAccountDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XAccountBulkRetryResponse struct {
	// Number of accounts cleared
	Cleared int64 `json:"cleared" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cleared     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountBulkRetryResponse) RawJSON() string { return r.JSON.raw }
func (r *XAccountBulkRetryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// XAccountReauthResponseUnion contains all possible properties and values from
// [XAccountReauthResponseSanitizedXAccount],
// [XAccountReauthResponseXAccountConnectionAttemptPending],
// [XAccountReauthResponseXAccountConnectionChallenge].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type XAccountReauthResponseUnion struct {
	ID string `json:"id"`
	// This field is from variant [XAccountReauthResponseSanitizedXAccount].
	CreatedAt time.Time `json:"createdAt"`
	// This field is from variant [XAccountReauthResponseSanitizedXAccount].
	Health string `json:"health"`
	Status string `json:"status"`
	// This field is from variant [XAccountReauthResponseSanitizedXAccount].
	XUserID string `json:"xUserId"`
	// This field is from variant [XAccountReauthResponseSanitizedXAccount].
	XUsername string `json:"xUsername"`
	Object    string `json:"object"`
	// This field is from variant
	// [XAccountReauthResponseXAccountConnectionAttemptPending].
	PollAfterMs int64 `json:"pollAfterMs"`
	// This field is from variant [XAccountReauthResponseXAccountConnectionChallenge].
	ChallengeID string `json:"challengeId"`
	// This field is from variant [XAccountReauthResponseXAccountConnectionChallenge].
	ExpiresAt time.Time `json:"expiresAt"`
	// This field is from variant [XAccountReauthResponseXAccountConnectionChallenge].
	Message string `json:"message"`
	// This field is from variant [XAccountReauthResponseXAccountConnectionChallenge].
	Username string `json:"username"`
	JSON     struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Health      respjson.Field
		Status      respjson.Field
		XUserID     respjson.Field
		XUsername   respjson.Field
		Object      respjson.Field
		PollAfterMs respjson.Field
		ChallengeID respjson.Field
		ExpiresAt   respjson.Field
		Message     respjson.Field
		Username    respjson.Field
		raw         string
	} `json:"-"`
}

func (u XAccountReauthResponseUnion) AsXAccountReauthResponseSanitizedXAccount() (v XAccountReauthResponseSanitizedXAccount) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u XAccountReauthResponseUnion) AsXAccountReauthResponseXAccountConnectionAttemptPending() (v XAccountReauthResponseXAccountConnectionAttemptPending) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u XAccountReauthResponseUnion) AsXAccountReauthResponseXAccountConnectionChallenge() (v XAccountReauthResponseXAccountConnectionChallenge) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u XAccountReauthResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *XAccountReauthResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sanitized X account summary returned by connect and reauth.
type XAccountReauthResponseSanitizedXAccount struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "healthy", "locked", "needsReauth", "recovering", "suspended",
	// "temporaryIssue".
	Health    string          `json:"health" api:"required"`
	Status    constant.Active `json:"status" default:"active"`
	XUserID   string          `json:"xUserId" api:"required"`
	XUsername string          `json:"xUsername" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Health      respjson.Field
		Status      respjson.Field
		XUserID     respjson.Field
		XUsername   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountReauthResponseSanitizedXAccount) RawJSON() string { return r.JSON.raw }
func (r *XAccountReauthResponseSanitizedXAccount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The connection is still in progress.
type XAccountReauthResponseXAccountConnectionAttemptPending struct {
	ID          string                             `json:"id" api:"required"`
	Object      constant.XAccountConnectionAttempt `json:"object" default:"x_account_connection_attempt"`
	PollAfterMs int64                              `json:"pollAfterMs" api:"required"`
	Status      constant.Pending                   `json:"status" default:"pending"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Object      respjson.Field
		PollAfterMs respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountReauthResponseXAccountConnectionAttemptPending) RawJSON() string { return r.JSON.raw }
func (r *XAccountReauthResponseXAccountConnectionAttemptPending) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Resumable account connection challenge. Submit the email code to finish the same
// connection attempt.
type XAccountReauthResponseXAccountConnectionChallenge struct {
	ID          string                               `json:"id" api:"required"`
	ChallengeID string                               `json:"challengeId" api:"required"`
	ExpiresAt   time.Time                            `json:"expiresAt" api:"required" format:"date-time"`
	Message     string                               `json:"message" api:"required"`
	Object      constant.XAccountConnectionChallenge `json:"object" default:"x_account_connection_challenge"`
	Status      constant.RequiresEmailCode           `json:"status" default:"requires_email_code"`
	Username    string                               `json:"username" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ChallengeID respjson.Field
		ExpiresAt   respjson.Field
		Message     respjson.Field
		Object      respjson.Field
		Status      respjson.Field
		Username    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XAccountReauthResponseXAccountConnectionChallenge) RawJSON() string { return r.JSON.raw }
func (r *XAccountReauthResponseXAccountConnectionChallenge) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XAccountNewParams struct {
	// Account email
	Email string `json:"email" api:"required"`
	// Account password
	Password string `json:"password" api:"required"`
	// Authenticator App TOTP secret required for durable login
	TotpSecret string `json:"totp_secret" api:"required"`
	// X username
	Username string `json:"username" api:"required"`
	// An ID you generate to read this attempt's status, even if the response never
	// reaches you. Leave it out to get one in a pending response.
	ConnectionAttemptID param.Opt[string] `json:"connection_attempt_id,omitzero"`
	paramObj
}

func (r XAccountNewParams) MarshalJSON() (data []byte, err error) {
	type shadow XAccountNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *XAccountNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XAccountListParams struct {
	// Previous nextCursor. Offset pagination is not supported.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum items per page: 1 to 100, default 50. Credits can reduce paid results.
	// The endpoint returns 402 insufficient_credits when none are affordable.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [XAccountListParams]'s query parameters as `url.Values`.
func (r XAccountListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type XAccountBulkRetryParams struct {
	// IDs of the X accounts to retry. Accounts that failed for another reason, or
	// belong to someone else, stay as they are.
	AccountIDs []string `json:"accountIds,omitzero"`
	paramObj
}

func (r XAccountBulkRetryParams) MarshalJSON() (data []byte, err error) {
	type shadow XAccountBulkRetryParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *XAccountBulkRetryParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XAccountReauthParams struct {
	// Updated account password
	Password string `json:"password" api:"required"`
	// Email for the X account (updates stored email)
	Email param.Opt[string] `json:"email,omitzero"`
	// Replacement Authenticator App TOTP secret. Omit it to reuse the saved secret.
	TotpSecret param.Opt[string] `json:"totp_secret,omitzero"`
	// An ID you generate to read this reconnect's status, even if the response never
	// reaches you. Leave it out to get one in a pending response.
	ConnectionAttemptID param.Opt[string] `json:"connection_attempt_id,omitzero"`
	// Set to true on API-key calls after settling a 429 with reason locked or
	// challenge on x.com. Xquik does not store this flag, so send true on every retry,
	// including after waiting. Send true first, and wait only if that call returns 429
	// with retryAfterMs. These cooldowns last at least 1 hour, or longer after repeated
	// failures. The default is false, and this field has no effect on suspended
	// accounts.
	ManualUnlockConfirmed param.Opt[bool] `json:"manual_unlock_confirmed,omitzero"`
	paramObj
}

func (r XAccountReauthParams) MarshalJSON() (data []byte, err error) {
	type shadow XAccountReauthParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *XAccountReauthParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
