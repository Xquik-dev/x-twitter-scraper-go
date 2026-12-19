// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	sdk "github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestComposeRequestRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		params sdk.ComposeNewParams
		body   string
	}{
		{"plan", sdk.ComposeNewParams{OfComposePrepareRequest: &sdk.ComposeNewParamsBodyComposePrepareRequest{
			Topic: "Plans",
		}}, `{"step":"compose","topic":"Plans"}`},
		{"explicit false", sdk.ComposeNewParams{OfComposePrepareRequest: &sdk.ComposeNewParamsBodyComposePrepareRequest{
			Topic: "Plans", Generate: sdk.Bool(false),
		}}, `{"step":"compose","topic":"Plans","generate":false}`},
		{"compose with drafts", sdk.ComposeNewParams{OfComposePrepareRequest: &sdk.ComposeNewParamsBodyComposePrepareRequest{
			Topic: "Plans", Generate: sdk.Bool(true), CandidateCount: sdk.Int(8),
		}}, `{"step":"compose","topic":"Plans","generate":true,"candidateCount":8}`},
		{"generate", sdk.ComposeNewParams{OfComposePrepareRequest: &sdk.ComposeNewParamsBodyComposePrepareRequest{
			Step: sdk.ComposeStepGenerate, Topic: "Plans", CandidateCount: sdk.Int(1),
		}}, `{"step":"generate","topic":"Plans","candidateCount":1}`},
		{"refine", sdk.ComposeNewParams{OfComposeRefineRequest: &sdk.ComposeNewParamsBodyComposeRefineRequest{
			Topic: "Plans", Goal: "conversation", Tone: "plain", Generate: sdk.Bool(true), CandidateCount: sdk.Int(4),
		}}, `{"step":"refine","topic":"Plans","goal":"conversation","tone":"plain","generate":true,"candidateCount":4}`},
		{"score", sdk.ComposeNewParams{OfComposeScoreRequest: &sdk.ComposeNewParamsBodyComposeScoreRequest{
			Draft: "It spent two seconds on the sort.",
		}}, `{"step":"score","draft":"It spent two seconds on the sort."}`},
		{"reply to text", sdk.ComposeNewParams{OfComposeTargetTextRequest: &sdk.ComposeNewParamsBodyComposeTargetTextRequest{
			Step: sdk.ComposeTargetStepReply, TargetText: "What took so long?", AdditionalContext: sdk.String("The sort"), StyleUsername: sdk.String("writer"), Tone: sdk.String("plain"),
		}}, `{"step":"reply","targetText":"What took so long?","additionalContext":"The sort","styleUsername":"writer","tone":"plain"}`},
		{"quote text", sdk.ComposeNewParams{OfComposeTargetTextRequest: &sdk.ComposeNewParamsBodyComposeTargetTextRequest{
			Step: sdk.ComposeTargetStepQuote, TargetText: "Read the plan.",
		}}, `{"step":"quote","targetText":"Read the plan."}`},
		{"reply to saved post", sdk.ComposeNewParams{OfComposeTargetIDRequest: &sdk.ComposeNewParamsBodyComposeTargetIDRequest{
			Step: sdk.ComposeTargetStepReply, TweetID: "1900000000000000001",
		}}, `{"step":"reply","tweetId":"1900000000000000001"}`},
		{"quote saved post", sdk.ComposeNewParams{OfComposeTargetIDRequest: &sdk.ComposeNewParamsBodyComposeTargetIDRequest{
			Step: sdk.ComposeTargetStepQuote, TweetID: "1900000000000000001", AdditionalContext: sdk.String("The sort"), StyleUsername: sdk.String("writer"), Tone: sdk.String("plain"),
		}}, `{"step":"quote","tweetId":"1900000000000000001","additionalContext":"The sort","styleUsername":"writer","tone":"plain"}`},
		{"humanize", sdk.ComposeNewParams{OfComposeHumanizeRequest: &sdk.ComposeNewParamsBodyComposeHumanizeRequest{
			Draft: "The sort took two seconds.", AdditionalContext: sdk.String("Keep the timing"), StyleUsername: sdk.String("writer"), Tone: sdk.String("plain"),
		}}, `{"step":"humanize","draft":"The sort took two seconds.","additionalContext":"Keep the timing","styleUsername":"writer","tone":"plain"}`},
		{"thread", sdk.ComposeNewParams{OfComposeThreadRequest: &sdk.ComposeNewParamsBodyComposeThreadRequest{
			Topic: "Plans", Count: sdk.Int(7), AdditionalContext: sdk.String("The sort"), StyleUsername: sdk.String("writer"), Tone: sdk.String("plain"),
		}}, `{"step":"thread","topic":"Plans","count":7,"additionalContext":"The sort","styleUsername":"writer","tone":"plain"}`},
		{"hooks", sdk.ComposeNewParams{OfComposeHooksRequest: &sdk.ComposeNewParamsBodyComposeHooksRequest{
			Topic: "Plans", Count: sdk.Int(5), AdditionalContext: sdk.String("The sort"), StyleUsername: sdk.String("writer"), Tone: sdk.String("plain"),
		}}, `{"step":"hooks","topic":"Plans","count":5,"additionalContext":"The sort","styleUsername":"writer","tone":"plain"}`},
		{"default count", sdk.ComposeNewParams{OfComposeHooksRequest: &sdk.ComposeNewParamsBodyComposeHooksRequest{
			Topic: "Plans",
		}}, `{"step":"hooks","topic":"Plans"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var decoded sdk.ComposeNewParams
			if err := json.Unmarshal([]byte(tt.body), &decoded); err != nil {
				t.Fatal(err)
			}
			for _, params := range []sdk.ComposeNewParams{tt.params, decoded} {
				body, err := json.Marshal(params)
				if err != nil {
					t.Fatal(err)
				}
				(&capturedRequest{body: body}).expectBody(t, tt.body)
			}
		})
	}
}

func TestComposeNullClearsRequest(t *testing.T) {
	params := sdk.ComposeNewParams{OfComposeThreadRequest: &sdk.ComposeNewParamsBodyComposeThreadRequest{Topic: "Plans"}}
	if err := json.Unmarshal([]byte("null"), &params); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(params)
	if err != nil || string(body) != "null" {
		t.Fatalf("empty request encoded as %s, error %v", body, err)
	}
}

func TestComposeAmbiguousRequest(t *testing.T) {
	_, err := json.Marshal(sdk.ComposeNewParams{
		OfComposeTargetTextRequest: &sdk.ComposeNewParamsBodyComposeTargetTextRequest{Step: sdk.ComposeTargetStepReply, TargetText: "Read the plan."},
		OfComposeTargetIDRequest:   &sdk.ComposeNewParamsBodyComposeTargetIDRequest{Step: sdk.ComposeTargetStepReply, TweetID: "42"},
	})
	if err == nil {
		t.Fatal("sent both target variants")
	}
	for _, body := range []string{
		`{}`,
		`{"step":"reply","tweetId":"42","targetText":"Read the plan."}`,
		`{"step":"quote"}`,
		`{"step":"reply","tweetId":42}`,
		`{"step":"unknown"}`,
	} {
		var params sdk.ComposeNewParams
		if err := json.Unmarshal([]byte(body), &params); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
}

func TestComposeHumanize(t *testing.T) {
	client, request := fixtureClient(t, "compose-humanize.json")
	result, err := client.Compose.New(context.Background(), sdk.ComposeNewParams{
		OfComposeHumanizeRequest: &sdk.ComposeNewParamsBodyComposeHumanizeRequest{Draft: "The query spent most of its time on a sort."},
	})
	if err != nil {
		t.Fatal(err)
	}
	request.expect(t, http.MethodPost, "/api/v1/compose", "")
	request.expectBody(t, `{"step":"humanize","draft":"The query spent most of its time on a sort."}`)
	writing := result.AsComposeNewResponseComposeWritingResult()
	expectDecoded(t, writing)
	if result.Step != sdk.ComposeWritingStepHumanize || !result.Generated || result.CreditsCharged != 1 || !result.JSON.Before.Valid() || result.JSON.NextStep.Valid() || result.JSON.FallbackReason.Valid() || len(result.Drafts) != 1 {
		t.Fatalf("unexpected rewrite %s", result.RawJSON())
	}
	if writing.RawJSON() != result.RawJSON() || writing.Before.HumanScore != 34.5 || writing.Before.DetectorScores.Deberta != 22.25 || writing.Before.DetectorScores.Modernbert != 31 || writing.Before.DetectorScores.Roberta != 50.25 {
		t.Fatalf("original scores = %s", writing.Before.RawJSON())
	}
	draft := result.Drafts[0]
	if draft.Text != "The sort took most of the query time." || draft.HumanScore != 79.5 || !draft.VoiceGate.Passed || draft.VoiceGate.Score != 0.875 {
		t.Fatalf("draft = %s", draft.RawJSON())
	}
	if draft.DetectorScores.Deberta != 82.25 || draft.DetectorScores.Modernbert != 86 || draft.DetectorScores.Roberta != 70.25 {
		t.Fatalf("detector scores = %s", draft.DetectorScores.RawJSON())
	}
	if draft.VoiceGate.RawJSON() != draft.JSON.VoiceGate.Raw() || writing.Before.RawJSON() != result.JSON.Before.Raw() {
		t.Fatal("nested fields lost the original response")
	}
}

func TestComposeGeneration(t *testing.T) {
	const body = `{"generated":true,"creditsCharged":1,"nextStep":"Choose a draft.","drafts":[
        {"text":"Read the query plan before adding an index.","humanScore":81,"detectorScores":{"deberta":80,"modernbert":81,"roberta":82},"voiceGate":{"passed":true,"score":1},"rank":1},
        {"text":"Check the row count before adding an index.","humanScore":75,"detectorScores":{"deberta":75,"modernbert":74,"roberta":76},"voiceGate":{"passed":true,"score":0.9},"rank":2}
    ]}`
	var result sdk.ComposeNewResponseUnion
	if err := json.Unmarshal([]byte(body), &result); err != nil {
		t.Fatal(err)
	}
	generated := result.AsComposeNewResponseComposeGenerationResult()
	if generated.RawJSON() != body || !generated.Generated || generated.CreditsCharged != 1 || generated.NextStep != "Choose a draft." || result.JSON.Step.Valid() || generated.JSON.FallbackReason.Valid() || len(generated.Drafts) != 2 {
		t.Fatalf("generation = %s", generated.RawJSON())
	}
	if generated.Drafts[0].JSON.ExtraFields["rank"].Raw() != "1" || generated.Drafts[1].HumanScore != 75 || generated.Drafts[1].VoiceGate.Score != 0.9 {
		t.Fatalf("ranked drafts = %s", generated.JSON.Drafts.Raw())
	}
}

func TestComposeFallback(t *testing.T) {
	const body = `{"step":"thread","generated":false,"creditsCharged":0,"drafts":[],"fallbackReason":"detector_unavailable"}`
	var result sdk.ComposeNewResponseUnion
	if err := json.Unmarshal([]byte(body), &result); err != nil {
		t.Fatal(err)
	}
	writing := result.AsComposeNewResponseComposeWritingResult()
	if !result.JSON.Generated.Valid() || !result.JSON.CreditsCharged.Valid() || result.Generated || result.CreditsCharged != 0 || result.Drafts == nil || len(result.Drafts) != 0 || result.JSON.Before.Valid() || result.FallbackReason != sdk.ComposeFallbackDetectorUnavailable {
		t.Fatalf("fallback = %s", result.RawJSON())
	}
	if writing.Step != sdk.ComposeWritingStepThread || writing.FallbackReason != sdk.ComposeFallbackDetectorUnavailable || !writing.JSON.Drafts.Valid() {
		t.Fatalf("writing result = %s", writing.RawJSON())
	}
}
