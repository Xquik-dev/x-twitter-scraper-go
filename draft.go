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
)

// AI tweet composition, drafts, writing styles, and radar
//
// DraftService contains methods and other services that help with interacting with
// the x-twitter-scraper API.
//
// You should not instantiate this service directly, and instead use the
// [NewDraftService] method instead.
type DraftService struct {
	options []option.RequestOption
}

// NewDraftService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewDraftService(opts ...option.RequestOption) (r DraftService) {
	r = DraftService{}
	r.options = opts
	return
}

// Saves editable post text as an account draft.
func (r *DraftService) New(ctx context.Context, body DraftNewParams, opts ...option.RequestOption) (res *DraftDetail, err error) {
	opts = slices.Concat(r.options, opts)
	path := "drafts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns one saved draft owned by the authenticated account.
func (r *DraftService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *DraftDetail, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("drafts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns saved drafts owned by the authenticated account.
func (r *DraftService) List(ctx context.Context, query DraftListParams, opts ...option.RequestOption) (res *DraftListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "drafts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Permanently removes one saved draft.
func (r *DraftService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("drafts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Saved tweet draft with optional topic and goal.
type Draft struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	Text      string    `json:"text" api:"required"`
	Goal      string    `json:"goal"`
	Topic     string    `json:"topic"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Text        respjson.Field
		Goal        respjson.Field
		Topic       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Draft) RawJSON() string { return r.JSON.raw }
func (r *Draft) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DraftComposer struct {
	Mode          DraftComposerMode     `json:"mode" api:"required"`
	Target        string                `json:"target" api:"required"`
	MediaURLs     []string              `json:"mediaUrls" api:"required"`
	AccountID     string                `json:"accountId,omitempty"`
	Audience      DraftComposerAudience `json:"audience,omitempty"`
	Image         *DraftComposerImage   `json:"image,omitempty"`
	Length        DraftComposerLength   `json:"length,omitempty"`
	Opening       string                `json:"opening,omitempty"`
	StyleUsername string                `json:"styleUsername,omitempty"`
	Tone          DraftComposerTone     `json:"tone,omitempty"`
	JSON          struct {
		Mode          respjson.Field
		Target        respjson.Field
		MediaURLs     respjson.Field
		AccountID     respjson.Field
		Audience      respjson.Field
		Image         respjson.Field
		Length        respjson.Field
		Opening       respjson.Field
		StyleUsername respjson.Field
		Tone          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

func (r DraftComposer) RawJSON() string { return r.JSON.raw }
func (r *DraftComposer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r DraftComposer) MarshalJSON() ([]byte, error) {
	type shadow DraftComposer
	if r.MediaURLs == nil {
		r.MediaURLs = []string{}
	}
	return json.Marshal(shadow(r))
}

type DraftComposerImage struct {
	Alt     string `json:"alt" api:"required"`
	DataURL string `json:"dataUrl" api:"required"`
	Name    string `json:"name" api:"required"`
	JSON    struct {
		Alt         respjson.Field
		DataURL     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func (r DraftComposerImage) RawJSON() string { return r.JSON.raw }
func (r *DraftComposerImage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DraftComposerMode string

const (
	DraftComposerModeTweet DraftComposerMode = "Tweet"
	DraftComposerModeReply DraftComposerMode = "Reply"
	DraftComposerModeQuote DraftComposerMode = "Quote"
)

type DraftComposerAudience string

const (
	DraftComposerAudienceGeneral    DraftComposerAudience = "general"
	DraftComposerAudienceDevelopers DraftComposerAudience = "developers"
	DraftComposerAudienceFounders   DraftComposerAudience = "founders"
)

type DraftComposerLength string

const (
	DraftComposerLengthStandard DraftComposerLength = "standard"
	DraftComposerLengthShort    DraftComposerLength = "short"
)

type DraftComposerTone string

const (
	DraftComposerToneDefault DraftComposerTone = "default"
	DraftComposerToneDirect  DraftComposerTone = "direct"
	DraftComposerToneCurious DraftComposerTone = "curious"
)

// Full tweet draft including update timestamp.
type DraftDetail struct {
	UpdatedAt   time.Time      `json:"updatedAt" api:"required" format:"date-time"`
	Composer    *DraftComposer `json:"composer,omitempty"`
	HasComposer bool           `json:"hasComposer"`
	// Fields the request sent that this route does not read, in the order sent. They
	// changed nothing. The answer leaves this out when the route read every field.
	IgnoredFields []string `json:"ignoredFields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		UpdatedAt     respjson.Field
		Composer      respjson.Field
		HasComposer   respjson.Field
		IgnoredFields respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
	Draft
}

// Returns the unmodified JSON received from the API
func (r DraftDetail) RawJSON() string { return r.JSON.raw }
func (r *DraftDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DraftListResponse struct {
	Drafts     []DraftDetail `json:"drafts" api:"required"`
	HasMore    bool          `json:"hasMore" api:"required"`
	NextCursor string        `json:"nextCursor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Drafts      respjson.Field
		HasMore     respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DraftListResponse) RawJSON() string { return r.JSON.raw }
func (r *DraftListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DraftNewParams struct {
	Text     string            `json:"text" api:"required"`
	Composer *DraftComposer    `json:"composer,omitzero"`
	Topic    param.Opt[string] `json:"topic,omitzero"`
	// Any of "engagement", "followers", "authority", "conversation".
	Goal DraftNewParamsGoal `json:"goal,omitzero"`
	paramObj
}

func (r DraftNewParams) MarshalJSON() (data []byte, err error) {
	type shadow DraftNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DraftNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DraftNewParamsGoal string

const (
	DraftNewParamsGoalEngagement   DraftNewParamsGoal = "engagement"
	DraftNewParamsGoalFollowers    DraftNewParamsGoal = "followers"
	DraftNewParamsGoalAuthority    DraftNewParamsGoal = "authority"
	DraftNewParamsGoalConversation DraftNewParamsGoal = "conversation"
)

type DraftListParams struct {
	// Cursor for pagination
	AfterCursor param.Opt[string] `query:"afterCursor,omitzero" json:"-"`
	// Maximum items per page: 1 to 100, default 50. Credits can reduce paid results.
	// The endpoint returns 402 insufficient_credits when none are affordable.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DraftListParams]'s query parameters as `url.Values`.
func (r DraftListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
