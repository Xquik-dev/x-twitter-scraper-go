// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apijson"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/requestconfig"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/param"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"
	"github.com/Xquik-dev/x-twitter-scraper-go/shared"
)

// Webhook endpoint management and delivery
//
// WebhookService contains methods and other services that help with interacting
// with the x-twitter-scraper API.
//
// You should not instantiate this service directly, and instead use the
// [NewWebhookService] method instead.
type WebhookService struct {
	options []option.RequestOption
}

// NewWebhookService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewWebhookService(opts ...option.RequestOption) (r WebhookService) {
	r = WebhookService{}
	r.options = opts
	return
}

// Registers an endpoint for signed event deliveries.
func (r *WebhookService) New(ctx context.Context, body WebhookNewParams, opts ...option.RequestOption) (res *WebhookNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "webhooks"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Updates an endpoint, event selection, or delivery settings.
func (r *WebhookService) Update(ctx context.Context, id string, body WebhookUpdateParams, opts ...option.RequestOption) (res *Webhook, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Returns configured webhook endpoints and delivery states.
func (r *WebhookService) List(ctx context.Context, opts ...option.RequestOption) (res *WebhookListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "webhooks"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Stops future deliveries to the selected webhook.
func (r *WebhookService) Deactivate(ctx context.Context, id string, opts ...option.RequestOption) (res *WebhookDeactivateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Returns recent delivery attempts and response outcomes.
func (r *WebhookService) ListDeliveries(ctx context.Context, id string, opts ...option.RequestOption) (res *WebhookListDeliveriesResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s/deliveries", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a t.me link to @XquikBot that connects a Telegram chat to the account's
// monitor events. Opening it & pressing Start connects the chat, which then gets
// each alert as a message. Alerts that wait together come as 1 digest. A busy chat
// gets 5 quick messages, then 1 every 30 s. Only 1 message a minute rings. The
// link works once, within 15 minutes. The chat appears in the webhook list with
// the URL `telegram:<chat ID>`, with deliveries, retries & resume as any webhook.
// In the chat, /stop pauses its alerts. It costs no credits.
func (r *WebhookService) NewTelegramLink(ctx context.Context, body WebhookNewTelegramLinkParams, opts ...option.RequestOption) (res *WebhookNewTelegramLinkResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "webhooks/telegram"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Replay events for an active signed HTTPS webhook. Choose a window within the last
// 30 days. Xquik matches the original `occurredAt` time, including `from` and
// excluding `to`. Choose `exhausted` for deliveries that ended without success.
// Choose `delivered` for accepted deliveries or `all` for both. Omit `eventTypes`
// to include every type. Pending deliveries and scheduled retries stay unchanged.
// Replays use the same delivery ID and restart its attempt count. Xquik sends them
// oldest first at the usual rate. The signed body includes `replay: true` and the
// original `occurredAt`, even on retries. Check this marker before repeating an
// action. Replay does not extend the event's 30 days.
func (r *WebhookService) Replay(ctx context.Context, id string, body WebhookReplayParams, opts ...option.RequestOption) (res *WebhookReplayResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s/replay", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Tests the endpoint before resuming a manually paused webhook.
func (r *WebhookService) Resume(ctx context.Context, id string, opts ...option.RequestOption) (res *WebhookResumeResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s/resume", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Sends a signed test event to the configured endpoint.
func (r *WebhookService) Test(ctx context.Context, id string, opts ...option.RequestOption) (res *WebhookTestResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("webhooks/%s/test", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Webhook delivery attempt record with status and retry count.
type Delivery struct {
	ID            string    `json:"id" api:"required"`
	Attempts      int64     `json:"attempts" api:"required"`
	CreatedAt     time.Time `json:"createdAt" api:"required" format:"date-time"`
	Status        string    `json:"status" api:"required"`
	StreamEventID string    `json:"streamEventId" api:"required"`
	DeliveredAt   time.Time `json:"deliveredAt" format:"date-time"`
	// UTC time when webhook delivery ended undelivered after the 30-day window,
	// whether after failed attempts or before any attempt.
	ExhaustedAt time.Time `json:"exhaustedAt" format:"date-time"`
	// UTC time of the first delivery attempt.
	FirstAttemptedAt time.Time `json:"firstAttemptedAt" format:"date-time"`
	LastError        string    `json:"lastError"`
	LastStatusCode   int64     `json:"lastStatusCode"`
	// UTC time of the next scheduled retry. Omitted while an attempt is in progress or
	// after delivery ends.
	NextRetryAt time.Time `json:"nextRetryAt" format:"date-time"`
	// True when this delivery came from a manual webhook replay.
	Replay bool `json:"replay"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Attempts         respjson.Field
		CreatedAt        respjson.Field
		Status           respjson.Field
		StreamEventID    respjson.Field
		DeliveredAt      respjson.Field
		ExhaustedAt      respjson.Field
		FirstAttemptedAt respjson.Field
		LastError        respjson.Field
		LastStatusCode   respjson.Field
		NextRetryAt      respjson.Field
		Replay           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Delivery) RawJSON() string { return r.JSON.raw }
func (r *Delivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Webhook endpoint registered to receive event deliveries.
type Webhook struct {
	ID string `json:"id" api:"required"`
	// Consecutive failed delivery attempts since the last success.
	ConsecutiveFailures int64     `json:"consecutiveFailures" api:"required"`
	CreatedAt           time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Endpoint delivery state. paused means the user paused delivery. needs_attention
	// marks repeated failures. Delivery attempts continue.
	//
	// Any of "active", "paused", "needs_attention".
	DeliveryStatus WebhookDeliveryStatus `json:"deliveryStatus" api:"required"`
	// Array of event types to subscribe to.
	EventTypes []shared.EventType `json:"eventTypes" api:"required"`
	// Maximum reported failures before needs_attention. It does not pause delivery.
	FailureHardCap int64  `json:"failureHardCap" api:"required"`
	IsActive       bool   `json:"isActive" api:"required"`
	URL            string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		ConsecutiveFailures respjson.Field
		CreatedAt           respjson.Field
		DeliveryStatus      respjson.Field
		EventTypes          respjson.Field
		FailureHardCap      respjson.Field
		IsActive            respjson.Field
		URL                 respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Webhook) RawJSON() string { return r.JSON.raw }
func (r *Webhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Endpoint delivery state. paused means the user paused delivery. needs_attention
// marks repeated failures. Delivery attempts continue.
type WebhookDeliveryStatus string

const (
	WebhookDeliveryStatusActive         WebhookDeliveryStatus = "active"
	WebhookDeliveryStatusPaused         WebhookDeliveryStatus = "paused"
	WebhookDeliveryStatusNeedsAttention WebhookDeliveryStatus = "needs_attention"
)

type WebhookNewResponse struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Array of event types to subscribe to.
	EventTypes []shared.EventType `json:"eventTypes" api:"required"`
	// Plaintext HMAC signing secret returned only at creation.
	Secret string `json:"secret" api:"required"`
	URL    string `json:"url" api:"required" format:"uri"`
	// Fields the request sent that this route does not read, in the order sent. They
	// changed nothing. The answer leaves this out when the route read every field.
	IgnoredFields []string `json:"ignoredFields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		EventTypes    respjson.Field
		Secret        respjson.Field
		URL           respjson.Field
		IgnoredFields respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookNewResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookListResponse struct {
	HasMore    bool      `json:"hasMore" api:"required"`
	Webhooks   []Webhook `json:"webhooks" api:"required"`
	NextCursor string    `json:"nextCursor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		HasMore     respjson.Field
		Webhooks    respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookListResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookDeactivateResponse struct {
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookDeactivateResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookDeactivateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookListDeliveriesResponse struct {
	Deliveries []Delivery `json:"deliveries" api:"required"`
	HasMore    bool       `json:"hasMore" api:"required"`
	NextCursor string     `json:"nextCursor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Deliveries  respjson.Field
		HasMore     respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookListDeliveriesResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookListDeliveriesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookReplayResponse struct {
	Queued int64 `json:"queued" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Queued      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookReplayResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookReplayResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookResumeResponse struct {
	StatusCode int64 `json:"statusCode" api:"required"`
	Success    bool  `json:"success" api:"required"`
	// Webhook endpoint registered to receive event deliveries.
	Webhook Webhook `json:"webhook" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		StatusCode  respjson.Field
		Success     respjson.Field
		Webhook     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookResumeResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookResumeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookTestResponse struct {
	StatusCode int64  `json:"statusCode" api:"required"`
	Success    bool   `json:"success" api:"required"`
	Error      string `json:"error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		StatusCode  respjson.Field
		Success     respjson.Field
		Error       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookTestResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookTestResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookNewTelegramLinkResponse struct {
	// When the link stops working, 15 minutes after creation.
	ExpiresAt time.Time `json:"expiresAt" api:"required" format:"date-time"`
	// Opens @XquikBot with the link's code.
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpiresAt   respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookNewTelegramLinkResponse) RawJSON() string { return r.JSON.raw }
func (r *WebhookNewTelegramLinkResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookNewParams struct {
	// Array of event types to subscribe to.
	EventTypes []shared.EventType `json:"eventTypes,omitzero" api:"required"`
	// HTTPS URL
	URL string `json:"url" api:"required" format:"uri"`
	paramObj
}

func (r WebhookNewParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookUpdateParams struct {
	IsActive param.Opt[bool]   `json:"isActive,omitzero"`
	URL      param.Opt[string] `json:"url,omitzero" format:"uri"`
	// Array of event types to subscribe to.
	EventTypes []shared.EventType `json:"eventTypes,omitzero"`
	paramObj
}

func (r WebhookUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookNewTelegramLinkParams struct {
	// Array of event types to subscribe to.
	EventTypes []shared.EventType `json:"eventTypes,omitzero"`
	paramObj
}

func (r WebhookNewTelegramLinkParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookNewTelegramLinkParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookNewTelegramLinkParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookReplayParams struct {
	From time.Time `json:"from,omitzero" api:"required" format:"date-time"`
	To   time.Time `json:"to,omitzero" api:"required" format:"date-time"`
	// Any of "exhausted", "delivered", "all".
	Status WebhookReplayParamsStatus `json:"status,omitzero" api:"required"`
	// Array of event types to subscribe to.
	EventTypes []shared.EventType `json:"eventTypes,omitzero"`
	paramObj
}

func (r WebhookReplayParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookReplayParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookReplayParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookReplayParamsStatus string

const (
	WebhookReplayParamsStatusExhausted WebhookReplayParamsStatus = "exhausted"
	WebhookReplayParamsStatusDelivered WebhookReplayParamsStatus = "delivered"
	WebhookReplayParamsStatusAll       WebhookReplayParamsStatus = "all"
)
