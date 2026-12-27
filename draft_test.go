// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/testutil"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)

func TestDraftComposer(t *testing.T) {
	const composer = `{
		"mode":"Reply","target":"1880000000000000000","mediaUrls":["https://example.com/image.png"],
		"accountId":"42","audience":"developers","length":"short","tone":"direct",
		"opening":"Plans","styleUsername":"writer",
		"image":{"alt":"A chart of daily active users","dataUrl":"data:image/png;base64,AAAA","name":"image.png"}
	}`
	var list xtwitterscraper.DraftListResponse
	data := `{"drafts":[{"hasComposer":true,"composer":` + composer + `},{"hasComposer":false},{}],"hasMore":false}`
	if err := json.Unmarshal([]byte(data), &list); err != nil {
		t.Fatal(err)
	}
	expectDecoded(t, list)
	if len(list.Drafts) != 3 {
		t.Fatalf("decoded %s", list.RawJSON())
	}
	draft := list.Drafts[0]
	if !draft.HasComposer || !draft.JSON.Composer.Valid() || draft.Composer == nil ||
		draft.Composer.Mode != xtwitterscraper.DraftComposerModeReply || draft.Composer.Image == nil ||
		draft.Composer.Image.Alt != "A chart of daily active users" {
		t.Fatalf("decoded %s", draft.RawJSON())
	}
	if list.Drafts[1].HasComposer || !list.Drafts[1].JSON.HasComposer.Valid() || list.Drafts[1].Composer != nil ||
		list.Drafts[2].JSON.HasComposer.Valid() || list.Drafts[2].JSON.Composer.Valid() {
		t.Fatalf("decoded %s", list.RawJSON())
	}

	client, request := fixtureClient(t, "createDraft.json")
	_, err := client.Drafts.New(t.Context(), xtwitterscraper.DraftNewParams{Text: "Plans", Composer: draft.Composer})
	if err != nil {
		t.Fatal(err)
	}
	request.expectBody(t, `{"text":"Plans","composer":`+composer+`}`)
}

func TestDraftComposerOptionalFields(t *testing.T) {
	client, request := fixtureClient(t, "createDraft.json")
	params := xtwitterscraper.DraftNewParams{Text: "Plans"}
	draft, err := client.Drafts.New(t.Context(), params)
	if err != nil {
		t.Fatal(err)
	}
	request.expectBody(t, `{"text":"Plans"}`)
	if draft.Composer != nil || draft.JSON.HasComposer.Valid() {
		t.Fatalf("decoded %s", draft.RawJSON())
	}
	params.Composer = &xtwitterscraper.DraftComposer{Mode: xtwitterscraper.DraftComposerModeTweet}
	if _, err := client.Drafts.New(t.Context(), params); err != nil {
		t.Fatal(err)
	}
	request.expectBody(t, `{"text":"Plans","composer":{"mode":"Tweet","target":"","mediaUrls":[]}}`)
}

func TestDraftNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := xtwitterscraper.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Drafts.New(context.TODO(), xtwitterscraper.DraftNewParams{
		Text:  "AI is the future of productivity",
		Goal:  xtwitterscraper.DraftNewParamsGoalEngagement,
		Topic: xtwitterscraper.String("AI trends"),
	})
	if err != nil {
		var apierr *xtwitterscraper.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDraftGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := xtwitterscraper.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Drafts.Get(context.TODO(), "id")
	if err != nil {
		var apierr *xtwitterscraper.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDraftListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := xtwitterscraper.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.Drafts.List(context.TODO(), xtwitterscraper.DraftListParams{
		AfterCursor: xtwitterscraper.String("afterCursor"),
		Limit:       xtwitterscraper.Int(1),
	})
	if err != nil {
		var apierr *xtwitterscraper.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDraftDelete(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := xtwitterscraper.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithBearerToken("My Bearer Token"),
	)
	err := client.Drafts.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *xtwitterscraper.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
