// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apijson"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/requestconfig"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/param"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"
	"github.com/Xquik-dev/x-twitter-scraper-go/shared/constant"
)

// AI tweet composition, drafts, writing styles, and radar
//
// ComposeService contains methods and other services that help with interacting
// with the x-twitter-scraper API.
//
// You should not instantiate this service directly, and instead use the
// [NewComposeService] method instead.
type ComposeService struct {
	options []option.RequestOption
}

// NewComposeService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewComposeService(opts ...option.RequestOption) (r ComposeService) {
	r = ComposeService{}
	r.options = opts
	return
}

// New plans, checks or generates drafts. A complete generation costs one credit.
// Planning, scoring and failed generations cost nothing.
func (r *ComposeService) New(ctx context.Context, body ComposeNewParams, opts ...option.RequestOption) (res *ComposeNewResponseUnion, err error) {
	opts = slices.Concat(r.options, opts)
	path := "compose"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// ComposeNewResponseUnion contains all possible properties and values from
// [ComposeNewResponseComposePrepareResult],
// [ComposeNewResponseComposeRefineResult], [ComposeNewResponseComposeScoreResult],
// [ComposeNewResponseComposeWritingResult] and [ComposeNewResponseComposeGenerationResult].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ComposeNewResponseUnion struct {
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	ContentRules []ComposeNewResponseComposePrepareResultContentRule `json:"contentRules"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	EngagementMultipliers []ComposeNewResponseComposePrepareResultEngagementMultiplier `json:"engagementMultipliers"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	EngagementVelocity string `json:"engagementVelocity"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	FollowUpQuestions []string `json:"followUpQuestions"`
	IntentURL         string   `json:"intentUrl"`
	NextStep          string   `json:"nextStep"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	RadarRecommendations []ComposeNewResponseComposePrepareResultRadarRecommendation `json:"radarRecommendations"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	ScorerWeights []ComposeNewResponseComposePrepareResultScorerWeight `json:"scorerWeights"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	Source string `json:"source"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	TopPenalties []string `json:"topPenalties"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	SavedStyles []ComposeNewResponseComposePrepareResultSavedStyle `json:"savedStyles"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	StyleNote string `json:"styleNote"`
	// This field is from variant [ComposeNewResponseComposePrepareResult].
	StyleTweets []string `json:"styleTweets"`
	// This field is from variant [ComposeNewResponseComposeRefineResult].
	CompositionGuidance []string `json:"compositionGuidance"`
	// This field is from variant [ComposeNewResponseComposeRefineResult].
	ExamplePatterns []ComposeNewResponseComposeRefineResultExamplePattern `json:"examplePatterns"`
	// This field is from variant [ComposeNewResponseComposeScoreResult].
	Checklist []ComposeNewResponseComposeScoreResultChecklist `json:"checklist"`
	// This field is from variant [ComposeNewResponseComposeScoreResult].
	Passed bool `json:"passed"`
	// This field is from variant [ComposeNewResponseComposeScoreResult].
	PassedCount int64 `json:"passedCount"`
	// This field is from variant [ComposeNewResponseComposeScoreResult].
	TopSuggestion string `json:"topSuggestion"`
	// This field is from variant [ComposeNewResponseComposeScoreResult].
	TotalChecks    int64                  `json:"totalChecks"`
	Step           ComposeWritingStep     `json:"step"`
	Generated      bool                   `json:"generated"`
	CreditsCharged int64                  `json:"creditsCharged"`
	Before         ComposeOriginalScores  `json:"before"`
	Drafts         []ComposeVerifiedDraft `json:"drafts"`
	FallbackReason ComposeFallbackReason  `json:"fallbackReason"`
	JSON           struct {
		Step                  respjson.Field
		Generated             respjson.Field
		CreditsCharged        respjson.Field
		Before                respjson.Field
		Drafts                respjson.Field
		FallbackReason        respjson.Field
		ContentRules          respjson.Field
		EngagementMultipliers respjson.Field
		EngagementVelocity    respjson.Field
		FollowUpQuestions     respjson.Field
		IntentURL             respjson.Field
		NextStep              respjson.Field
		RadarRecommendations  respjson.Field
		ScorerWeights         respjson.Field
		Source                respjson.Field
		TopPenalties          respjson.Field
		SavedStyles           respjson.Field
		StyleNote             respjson.Field
		StyleTweets           respjson.Field
		CompositionGuidance   respjson.Field
		ExamplePatterns       respjson.Field
		Checklist             respjson.Field
		Passed                respjson.Field
		PassedCount           respjson.Field
		TopSuggestion         respjson.Field
		TotalChecks           respjson.Field
		raw                   string
	} `json:"-"`
}

func (u ComposeNewResponseUnion) AsComposeNewResponseComposePrepareResult() (v ComposeNewResponseComposePrepareResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ComposeNewResponseUnion) AsComposeNewResponseComposeRefineResult() (v ComposeNewResponseComposeRefineResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ComposeNewResponseUnion) AsComposeNewResponseComposeScoreResult() (v ComposeNewResponseComposeScoreResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ComposeNewResponseUnion) AsComposeNewResponseComposeWritingResult() (v ComposeNewResponseComposeWritingResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ComposeNewResponseUnion) AsComposeNewResponseComposeGenerationResult() (v ComposeNewResponseComposeGenerationResult) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ComposeNewResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *ComposeNewResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Rules, questions, and research guidance for drafting a post.
type ComposeNewResponseComposePrepareResult struct {
	// Facts derived only from xai-org/x-algorithm.
	ContentRules []ComposeNewResponseComposePrepareResultContentRule `json:"contentRules" api:"required"`
	// Source ranking signals. Repository defaults may vary in production.
	EngagementMultipliers []ComposeNewResponseComposePrepareResultEngagementMultiplier `json:"engagementMultipliers" api:"required"`
	// Publication limit for timing and decay claims.
	EngagementVelocity string   `json:"engagementVelocity" api:"required"`
	FollowUpQuestions  []string `json:"followUpQuestions" api:"required"`
	// X post intent seeded with the topic.
	IntentURL string `json:"intentUrl" api:"required" format:"uri"`
	NextStep  string `json:"nextStep" api:"required"`
	// Deprecated compatibility field. Always empty.
	//
	// Deprecated: deprecated
	RadarRecommendations []ComposeNewResponseComposePrepareResultRadarRecommendation `json:"radarRecommendations" api:"required"`
	// Source signals with production values withheld as null.
	ScorerWeights []ComposeNewResponseComposePrepareResultScorerWeight `json:"scorerWeights" api:"required"`
	// Signal source and evidence limits.
	Source string `json:"source" api:"required"`
	// Negative engagement predictions in the public model.
	TopPenalties []string `json:"topPenalties" api:"required"`
	// Style analyses saved to the account.
	SavedStyles []ComposeNewResponseComposePrepareResultSavedStyle `json:"savedStyles"`
	// Next action when no cached style is available.
	StyleNote string `json:"styleNote"`
	// Cached examples for the requested style username.
	StyleTweets []string `json:"styleTweets"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentRules          respjson.Field
		EngagementMultipliers respjson.Field
		EngagementVelocity    respjson.Field
		FollowUpQuestions     respjson.Field
		IntentURL             respjson.Field
		NextStep              respjson.Field
		RadarRecommendations  respjson.Field
		ScorerWeights         respjson.Field
		Source                respjson.Field
		TopPenalties          respjson.Field
		SavedStyles           respjson.Field
		StyleNote             respjson.Field
		StyleTweets           respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposePrepareResult) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposePrepareResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One source-backed ranking fact returned during preparation.
type ComposeNewResponseComposePrepareResultContentRule struct {
	Rule string `json:"rule" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Rule        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposePrepareResultContentRule) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposePrepareResultContentRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One ranking signal and its source-value limit.
type ComposeNewResponseComposePrepareResultEngagementMultiplier struct {
	// Human-readable published signal name.
	Action     string                                       `json:"action" api:"required"`
	Multiplier constant.SourceDefaultProductionValueCanVary `json:"multiplier" default:"Source default; production value can vary"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Multiplier  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposePrepareResultEngagementMultiplier) RawJSON() string {
	return r.JSON.raw
}
func (r *ComposeNewResponseComposePrepareResultEngagementMultiplier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Deprecated compatibility schema. The response array is empty.
//
// Deprecated: deprecated
type ComposeNewResponseComposePrepareResultRadarRecommendation struct {
	// Radar endpoint for this source.
	Endpoint string `json:"endpoint" api:"required"`
	// Source-specific drafting guidance.
	Guidance string `json:"guidance" api:"required"`
	// Any of "reddit", "github", "trustmrr", "hacker_news", "google_trends",
	// "wikipedia", "polymarket".
	Source string `json:"source" api:"required"`
	// Current-topic research this source supports.
	UseFor string `json:"useFor" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Endpoint    respjson.Field
		Guidance    respjson.Field
		Source      respjson.Field
		UseFor      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposePrepareResultRadarRecommendation) RawJSON() string {
	return r.JSON.raw
}
func (r *ComposeNewResponseComposePrepareResultRadarRecommendation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One source ranking signal without a production claim.
type ComposeNewResponseComposePrepareResultScorerWeight struct {
	// Signal direction and production limit.
	Context string `json:"context" api:"required"`
	// Signal name from X's public ranking repository.
	Signal string `json:"signal" api:"required"`
	// Null prevents source defaults becoming production claims.
	Weight any `json:"weight" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Context     respjson.Field
		Signal      respjson.Field
		Weight      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposePrepareResultScorerWeight) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposePrepareResultScorerWeight) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A saved username style and analyzed post count.
type ComposeNewResponseComposePrepareResultSavedStyle struct {
	TweetCount int64  `json:"tweetCount" api:"required"`
	Username   string `json:"username" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TweetCount  respjson.Field
		Username    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposePrepareResultSavedStyle) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposePrepareResultSavedStyle) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Source-backed guidance for refining a post.
type ComposeNewResponseComposeRefineResult struct {
	// Request context and xai-org/x-algorithm guidance.
	CompositionGuidance []string `json:"compositionGuidance" api:"required"`
	// Deprecated: deprecated
	ExamplePatterns []ComposeNewResponseComposeRefineResultExamplePattern `json:"examplePatterns" api:"required"`
	// X post intent generated for the refined topic.
	IntentURL string `json:"intentUrl" api:"required" format:"uri"`
	NextStep  string `json:"nextStep" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CompositionGuidance respjson.Field
		ExamplePatterns     respjson.Field
		IntentURL           respjson.Field
		NextStep            respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposeRefineResult) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposeRefineResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Deprecated example-pattern schema. The response array is empty.
//
// Deprecated: deprecated
type ComposeNewResponseComposeRefineResultExamplePattern struct {
	Description string `json:"description" api:"required"`
	Pattern     string `json:"pattern" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Pattern     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposeRefineResultExamplePattern) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposeRefineResultExamplePattern) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Posting validation without a fabricated ranking score.
type ComposeNewResponseComposeScoreResult struct {
	// Deterministic input validation. Not a reach prediction.
	Checklist     []ComposeNewResponseComposeScoreResultChecklist `json:"checklist" api:"required"`
	NextStep      string                                          `json:"nextStep" api:"required"`
	Passed        bool                                            `json:"passed" api:"required"`
	PassedCount   int64                                           `json:"passedCount" api:"required"`
	TopSuggestion string                                          `json:"topSuggestion" api:"required"`
	TotalChecks   int64                                           `json:"totalChecks" api:"required"`
	// Present only when every check passes.
	IntentURL string `json:"intentUrl" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Checklist     respjson.Field
		NextStep      respjson.Field
		Passed        respjson.Field
		PassedCount   respjson.Field
		TopSuggestion respjson.Field
		TotalChecks   respjson.Field
		IntentURL     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposeScoreResult) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposeScoreResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One deterministic draft check.
type ComposeNewResponseComposeScoreResultChecklist struct {
	Factor string `json:"factor" api:"required"`
	Passed bool   `json:"passed" api:"required"`
	// Present only when the check fails.
	Suggestion string `json:"suggestion"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Factor      respjson.Field
		Passed      respjson.Field
		Suggestion  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComposeNewResponseComposeScoreResultChecklist) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposeScoreResultChecklist) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Set one request variant per call.
type ComposeNewParams struct {
	OfComposePrepareRequest    *ComposeNewParamsBodyComposePrepareRequest    `json:",inline"`
	OfComposeRefineRequest     *ComposeNewParamsBodyComposeRefineRequest     `json:",inline"`
	OfComposeScoreRequest      *ComposeNewParamsBodyComposeScoreRequest      `json:",inline"`
	OfComposeTargetTextRequest *ComposeNewParamsBodyComposeTargetTextRequest `json:",inline"`
	OfComposeTargetIDRequest   *ComposeNewParamsBodyComposeTargetIDRequest   `json:",inline"`
	OfComposeHumanizeRequest   *ComposeNewParamsBodyComposeHumanizeRequest   `json:",inline"`
	OfComposeThreadRequest     *ComposeNewParamsBodyComposeThreadRequest     `json:",inline"`
	OfComposeHooksRequest      *ComposeNewParamsBodyComposeHooksRequest      `json:",inline"`

	paramObj
}

func (u ComposeNewParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfComposePrepareRequest, u.OfComposeRefineRequest, u.OfComposeScoreRequest,
		u.OfComposeTargetTextRequest, u.OfComposeTargetIDRequest, u.OfComposeHumanizeRequest,
		u.OfComposeThreadRequest, u.OfComposeHooksRequest)
}

func (r *ComposeNewParams) UnmarshalJSON(data []byte) error {
	var key *struct {
		Step       string  `json:"step"`
		TargetText *string `json:"targetText"`
		TweetID    *string `json:"tweetId"`
	}
	if err := json.Unmarshal(data, &key); err != nil {
		return err
	}
	if key == nil {
		*r = ComposeNewParams{}
		return nil
	}
	var params ComposeNewParams
	var err error
	switch key.Step {
	case "compose", "generate":
		err = json.Unmarshal(data, &params.OfComposePrepareRequest)
	case "refine":
		err = json.Unmarshal(data, &params.OfComposeRefineRequest)
	case "score":
		err = json.Unmarshal(data, &params.OfComposeScoreRequest)
	case "reply", "quote":
		if (key.TargetText == nil) == (key.TweetID == nil) {
			return errors.New("expected exactly one of targetText or tweetId")
		}
		if key.TargetText != nil {
			err = json.Unmarshal(data, &params.OfComposeTargetTextRequest)
		} else {
			err = json.Unmarshal(data, &params.OfComposeTargetIDRequest)
		}
	case "humanize":
		err = json.Unmarshal(data, &params.OfComposeHumanizeRequest)
	case "thread":
		err = json.Unmarshal(data, &params.OfComposeThreadRequest)
	case "hooks":
		err = json.Unmarshal(data, &params.OfComposeHooksRequest)
	default:
		return errors.New("unknown compose step")
	}
	if err != nil {
		return err
	}
	*r = params
	return nil
}

// Inputs for preparing source-backed post guidance.
//
// The properties Step, Topic are required.
type ComposeNewParamsBodyComposePrepareRequest struct {
	// Request drafts instead of guidance.
	Generate param.Opt[bool] `json:"generate,omitzero"`
	// Try 1 to 8 drafts. The default is 4.
	CandidateCount param.Opt[int64] `json:"candidateCount,omitzero"`
	// Subject for the post.
	Topic string `json:"topic" api:"required"`
	// Username from a style analysis saved to this account.
	StyleUsername param.Opt[string] `json:"styleUsername,omitzero"`
	// User goal used for one follow-up question.
	//
	// Any of "engagement", "followers", "authority", "conversation".
	Goal string `json:"goal,omitzero"`
	// The default is "compose". Use ComposeStepGenerate to always request drafts.
	Step        constant.Compose `json:"step" default:"compose"`
	ExtraFields map[string]any   `json:"-"`
	paramObj
}

func (r ComposeNewParamsBodyComposePrepareRequest) MarshalJSON() (data []byte, err error) {
	type shadow ComposeNewParamsBodyComposePrepareRequest
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *ComposeNewParamsBodyComposePrepareRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ComposeNewParamsBodyComposePrepareRequest](
		"goal", "engagement", "followers", "authority", "conversation",
	)
}

// Inputs for refining a post plan.
//
// The properties Goal, Step, Tone, Topic are required.
type ComposeNewParamsBodyComposeRefineRequest struct {
	// Request drafts instead of guidance.
	Generate param.Opt[bool] `json:"generate,omitzero"`
	// Try 1 to 8 drafts. The default is 4.
	CandidateCount param.Opt[int64] `json:"candidateCount,omitzero"`
	// User goal interpreted against published ranking signals.
	//
	// Any of "engagement", "followers", "authority", "conversation".
	Goal string `json:"goal,omitzero" api:"required"`
	// Requested writing tone.
	Tone string `json:"tone" api:"required"`
	// Subject to refine into a post.
	Topic string `json:"topic" api:"required"`
	// Audience, constraints, sources, or other writing context.
	AdditionalContext param.Opt[string] `json:"additionalContext,omitzero"`
	// Specific action the draft should request.
	CallToAction param.Opt[string] `json:"callToAction,omitzero"`
	// Planned media type.
	//
	// Any of "photo", "video", "none".
	MediaType string `json:"mediaType,omitzero"`
	// This field can be elided, and will marshal its zero value as "refine".
	Step        constant.Refine `json:"step" default:"refine"`
	ExtraFields map[string]any  `json:"-"`
	paramObj
}

func (r ComposeNewParamsBodyComposeRefineRequest) MarshalJSON() (data []byte, err error) {
	type shadow ComposeNewParamsBodyComposeRefineRequest
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *ComposeNewParamsBodyComposeRefineRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ComposeNewParamsBodyComposeRefineRequest](
		"goal", "engagement", "followers", "authority", "conversation",
	)
	apijson.RegisterFieldValidator[ComposeNewParamsBodyComposeRefineRequest](
		"mediaType", "photo", "video", "none",
	)
}

// Inputs for checking a post draft.
//
// The properties Draft, Step are required.
type ComposeNewParamsBodyComposeScoreRequest struct {
	// Full post text. The endpoint never assigns a ranking score.
	Draft string `json:"draft" api:"required"`
	// Accepted for backward compatibility. No guidance uses it.
	//
	// Deprecated: Ignored. Remove this field.
	HasLink param.Opt[bool] `json:"hasLink,omitzero"`
	// Accepted for backward compatibility. Text checks ignore this field.
	//
	// Deprecated: Ignored. Remove this field.
	HasMedia param.Opt[bool] `json:"hasMedia,omitzero"`
	// This field can be elided, and will marshal its zero value as "score".
	Step        constant.Score `json:"step" default:"score"`
	ExtraFields map[string]any `json:"-"`
	paramObj
}

func (r ComposeNewParamsBodyComposeScoreRequest) MarshalJSON() (data []byte, err error) {
	type shadow ComposeNewParamsBodyComposeScoreRequest
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *ComposeNewParamsBodyComposeScoreRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

const (
	ComposeStepCompose  = constant.ComposePlan
	ComposeStepGenerate = constant.ComposeGenerate
)

type ComposeTargetStep string

const (
	ComposeTargetStepReply ComposeTargetStep = "reply"
	ComposeTargetStepQuote ComposeTargetStep = "quote"
)

type ComposeNewParamsBodyComposeTargetTextRequest struct {
	Step              ComposeTargetStep `json:"step" api:"required"`
	TargetText        string            `json:"targetText" api:"required"`
	AdditionalContext param.Opt[string] `json:"additionalContext,omitzero"`
	StyleUsername     param.Opt[string] `json:"styleUsername,omitzero"`
	Tone              param.Opt[string] `json:"tone,omitzero"`
	paramObj
}

func (r ComposeNewParamsBodyComposeTargetTextRequest) MarshalJSON() ([]byte, error) {
	type shadow ComposeNewParamsBodyComposeTargetTextRequest
	return param.MarshalObject(r, (*shadow)(&r))
}

func (r *ComposeNewParamsBodyComposeTargetTextRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeNewParamsBodyComposeTargetIDRequest struct {
	Step              ComposeTargetStep `json:"step" api:"required"`
	TweetID           string            `json:"tweetId" api:"required"`
	AdditionalContext param.Opt[string] `json:"additionalContext,omitzero"`
	StyleUsername     param.Opt[string] `json:"styleUsername,omitzero"`
	Tone              param.Opt[string] `json:"tone,omitzero"`
	paramObj
}

func (r ComposeNewParamsBodyComposeTargetIDRequest) MarshalJSON() ([]byte, error) {
	type shadow ComposeNewParamsBodyComposeTargetIDRequest
	return param.MarshalObject(r, (*shadow)(&r))
}

func (r *ComposeNewParamsBodyComposeTargetIDRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeNewParamsBodyComposeHumanizeRequest struct {
	Step              constant.Humanize `json:"step" default:"humanize"`
	Draft             string            `json:"draft" api:"required"`
	AdditionalContext param.Opt[string] `json:"additionalContext,omitzero"`
	StyleUsername     param.Opt[string] `json:"styleUsername,omitzero"`
	Tone              param.Opt[string] `json:"tone,omitzero"`
	paramObj
}

func (r ComposeNewParamsBodyComposeHumanizeRequest) MarshalJSON() ([]byte, error) {
	type shadow ComposeNewParamsBodyComposeHumanizeRequest
	return param.MarshalObject(r, (*shadow)(&r))
}

func (r *ComposeNewParamsBodyComposeHumanizeRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeNewParamsBodyComposeThreadRequest struct {
	Step  constant.Thread `json:"step" default:"thread"`
	Topic string          `json:"topic" api:"required"`
	// Request 2 to 7 posts. The default is 3.
	Count             param.Opt[int64]  `json:"count,omitzero"`
	AdditionalContext param.Opt[string] `json:"additionalContext,omitzero"`
	StyleUsername     param.Opt[string] `json:"styleUsername,omitzero"`
	Tone              param.Opt[string] `json:"tone,omitzero"`
	paramObj
}

func (r ComposeNewParamsBodyComposeThreadRequest) MarshalJSON() ([]byte, error) {
	type shadow ComposeNewParamsBodyComposeThreadRequest
	return param.MarshalObject(r, (*shadow)(&r))
}

func (r *ComposeNewParamsBodyComposeThreadRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeNewParamsBodyComposeHooksRequest struct {
	Step  constant.Hooks `json:"step" default:"hooks"`
	Topic string         `json:"topic" api:"required"`
	// Request 3 to 5 openings. The default is 3.
	Count             param.Opt[int64]  `json:"count,omitzero"`
	AdditionalContext param.Opt[string] `json:"additionalContext,omitzero"`
	StyleUsername     param.Opt[string] `json:"styleUsername,omitzero"`
	Tone              param.Opt[string] `json:"tone,omitzero"`
	paramObj
}

func (r ComposeNewParamsBodyComposeHooksRequest) MarshalJSON() ([]byte, error) {
	type shadow ComposeNewParamsBodyComposeHooksRequest
	return param.MarshalObject(r, (*shadow)(&r))
}

func (r *ComposeNewParamsBodyComposeHooksRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeWritingStep string

const (
	ComposeWritingStepReply    ComposeWritingStep = "reply"
	ComposeWritingStepQuote    ComposeWritingStep = "quote"
	ComposeWritingStepHumanize ComposeWritingStep = "humanize"
	ComposeWritingStepThread   ComposeWritingStep = "thread"
	ComposeWritingStepHooks    ComposeWritingStep = "hooks"
)

type ComposeFallbackReason string

const (
	ComposeFallbackUnconfigured          ComposeFallbackReason = "unconfigured"
	ComposeFallbackInferenceUnavailable  ComposeFallbackReason = "inference_unavailable"
	ComposeFallbackDetectorUnavailable   ComposeFallbackReason = "detector_unavailable"
	ComposeFallbackVoiceGateUnavailable  ComposeFallbackReason = "voice_gate_unavailable"
	ComposeFallbackAllCandidatesRejected ComposeFallbackReason = "all_candidates_rejected"
)

type ComposeNewResponseComposeWritingResult struct {
	Step           ComposeWritingStep     `json:"step" api:"required"`
	Generated      bool                   `json:"generated" api:"required"`
	CreditsCharged int64                  `json:"creditsCharged" api:"required"`
	Drafts         []ComposeVerifiedDraft `json:"drafts" api:"required"`
	Before         ComposeOriginalScores  `json:"before"`
	FallbackReason ComposeFallbackReason  `json:"fallbackReason"`
	JSON           struct {
		Step           respjson.Field
		Generated      respjson.Field
		CreditsCharged respjson.Field
		Drafts         respjson.Field
		Before         respjson.Field
		FallbackReason respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

func (r ComposeNewResponseComposeWritingResult) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposeWritingResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeNewResponseComposeGenerationResult struct {
	Generated      bool                   `json:"generated" api:"required"`
	CreditsCharged int64                  `json:"creditsCharged" api:"required"`
	Drafts         []ComposeVerifiedDraft `json:"drafts" api:"required"`
	NextStep       string                 `json:"nextStep" api:"required"`
	FallbackReason string                 `json:"fallbackReason"`
	JSON           struct {
		Generated      respjson.Field
		CreditsCharged respjson.Field
		Drafts         respjson.Field
		NextStep       respjson.Field
		FallbackReason respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

func (r ComposeNewResponseComposeGenerationResult) RawJSON() string { return r.JSON.raw }
func (r *ComposeNewResponseComposeGenerationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeVerifiedDraft struct {
	Text           string                `json:"text" api:"required"`
	HumanScore     float64               `json:"humanScore" api:"required"`
	DetectorScores ComposeDetectorScores `json:"detectorScores" api:"required"`
	VoiceGate      ComposeVoiceGate      `json:"voiceGate" api:"required"`
	JSON           struct {
		Text           respjson.Field
		HumanScore     respjson.Field
		DetectorScores respjson.Field
		VoiceGate      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

func (r ComposeVerifiedDraft) RawJSON() string { return r.JSON.raw }
func (r *ComposeVerifiedDraft) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeVoiceGate struct {
	Passed bool    `json:"passed" api:"required"`
	Score  float64 `json:"score" api:"required"`
	JSON   struct {
		Passed      respjson.Field
		Score       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func (r ComposeVoiceGate) RawJSON() string { return r.JSON.raw }
func (r *ComposeVoiceGate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeOriginalScores struct {
	HumanScore     float64               `json:"humanScore" api:"required"`
	DetectorScores ComposeDetectorScores `json:"detectorScores" api:"required"`
	JSON           struct {
		HumanScore     respjson.Field
		DetectorScores respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

func (r ComposeOriginalScores) RawJSON() string { return r.JSON.raw }
func (r *ComposeOriginalScores) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComposeDetectorScores struct {
	Deberta    float64 `json:"deberta" api:"required"`
	Modernbert float64 `json:"modernbert" api:"required"`
	Roberta    float64 `json:"roberta" api:"required"`
	JSON       struct {
		Deberta     respjson.Field
		Modernbert  respjson.Field
		Roberta     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func (r ComposeDetectorScores) RawJSON() string { return r.JSON.raw }
func (r *ComposeDetectorScores) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
