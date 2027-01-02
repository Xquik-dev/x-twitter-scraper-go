// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestResponsesDecodeTheNewFields(t *testing.T) {
	cases := []struct {
		fixture string
		decode  func([]byte) (any, error)
		values  []fieldValue
	}{
		{
			"getAccount.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.AccountGetResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"Subscription.Status", "active"},
				{"Subscription.Tier", "pro"},
				{"CreditInfo.AutoTopupStopped", false},
				{"MonitorBilling.CreditsPerActiveMonitorHour", "60"},
				{"MonitorBilling.CreditsPerMonitorHour.Account", "40"},
				{"MonitorBilling.CreditsPerMonitorHour.Keyword", "60"},
				{"MonitorBilling.CreditsPerMonitorHour.Post", "40"},
			},
		},
		{
			"updateAccount.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.AccountUpdateLocaleResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getCredits.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.CreditGetBalanceResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"AutoTopupStopped", false},
			},
		},
		{
			"createDraft.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.DraftDetail
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"listDrafts.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.DraftListResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"Drafts[0].ID", "42"},
				{"Drafts[0].UpdatedAt", "2025-01-16T09:30:00Z"},
			},
		},
		{
			"getEvent.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.EventDetail
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getExtraction.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.ExtractionGetResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"Job.SearchQuery", "xquik lang:en"},
				{"Job.TargetCommunityID", "1500000000000000000"},
				{"Job.TargetTweetID", "1900000000000000000"},
				{"Job.TargetUserID", "11348282"},
				{"Job.TargetUsername", "NASA"},
				{"Results[0].VerifiedType", "Business"},
				{"Results[0].IsDeleted", true},
				{"Results[0].PossiblySensitive", true},
				{"Results[0].QuotedPossiblySensitive", true},
				{"Results[0].QuotedMedia[0].MediaURL", "https://pbs.twimg.com/media/GxQuoted.jpg"},
				{"Results[0].QuotedPost.ID", "1900000000000000000"},
				{"Results[0].QuotedPost.Text", "Liftoff."},
				{"Results[0].QuotedPost.CreatedAt", "2026-08-22T10:00:00.000Z"},
				{"Results[0].QuotedPost.Author.Name", "NASA"},
				{"Results[0].QuotedPost.Author.UserName", "NASA"},
				{"Results[0].QuotedPost.Author.ProfilePicture", "https://pbs.twimg.com/profile_images/1/nasa_normal.jpg"},
			},
		},
		{
			"getMonitor.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.Monitor
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"listMonitors.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.MonitorListResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"HasMore", false},
			},
		},
		{
			"createKeywordMonitor.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.MonitorKeywordNewResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getKeywordMonitor.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.MonitorKeywordGetResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"updateKeywordMonitor.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.MonitorKeywordUpdateResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"listKeywordMonitors.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.MonitorKeywordListResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"HasMore", false},
			},
		},
		{
			"listStyles.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.StyleListResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"HasMore", false},
			},
		},
		{
			"listTickets.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.SupportTicketListResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"HasMore", false},
			},
		},
		{
			"createWebhook.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.WebhookNewResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"updateWebhook.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.Webhook
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"listWebhooks.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.WebhookListResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"HasMore", false},
			},
		},
		{
			"listWebhookDeliveries.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.WebhookListDeliveriesResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"HasMore", false},
			},
		},
		{
			"getArticle.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XGetArticleResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"Article.ArticleID", "2100651802404544512"},
				{"Article.Contents[0].Links[0].Offset", int64(18)},
				{"Article.Contents[0].Links[0].Length", int64(9)},
				{"Article.Contents[0].Links[0].URL", "https://example.com/paragraph"},
				{"Article.RetweetCount", int64(40)},
				{"Article.BookmarkCount", int64(61)},
			},
		},
		{
			"getCommunityInfo.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XCommunityGetInfoResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"checkFollow.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XFollowerCheckResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"SourceID", "11348282"},
				{"TargetID", "34743251"},
			},
		},
		{
			"getListFollowers.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XListGetFollowersResponseUnion
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getListMembers.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XListGetMembersResponseUnion
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getTweetReplies.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XTweetGetRepliesResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			[]fieldValue{
				{"UnreachedReplies", int64(120)},
			},
		},
		{
			"getBatchUsers.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XUserGetBatchResponse
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getUserFollowers.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XUserGetFollowersResponseUnion
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getUserFollowing.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XUserGetFollowingResponseUnion
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
		{
			"getUserVerifiedFollowers.json",
			func(data []byte) (any, error) {
				var v xtwitterscraper.XUserGetVerifiedFollowersResponseUnion
				err := v.UnmarshalJSON(data)
				return v, err
			},
			nil,
		},
	}
	for _, test := range cases {
		t.Run(test.fixture, func(t *testing.T) {
			payload, err := fixtures.ReadFile("testdata/fixtures/" + test.fixture)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := test.decode(payload)
			if err != nil {
				t.Fatal(err)
			}
			expectDecoded(t, decoded)
			expectValues(t, decoded, test.values)
		})
	}
}

func TestExtractionRunDecodesTheStartedJob(t *testing.T) {
	var res xtwitterscraper.ExtractionRunResponse
	payload := `{"id":"ext_123","pollAfterMs":1000,"status":"running","statusUrl":"/api/v1/extractions/a1b2c3d4","toolType":"follower_explorer","waitUrl":"/api/v1/extractions/id?wait=10&limit=1&outputMode=compact"}`
	if err := res.UnmarshalJSON([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	expectDecoded(t, res)
	expectValues(t, res, []fieldValue{
		{"ID", "ext_123"},
		{"PollAfterMs", int64(1000)},
		{"Status", "running"},
		{"StatusURL", "/api/v1/extractions/a1b2c3d4"},
		{"ToolType", "follower_explorer"},
		{"WaitURL", "/api/v1/extractions/id?wait=10&limit=1&outputMode=compact"},
	})
}

func TestConnectionChallengeSubmitDecodesTheEmailCodeChallenge(t *testing.T) {
	var res xtwitterscraper.XAccountConnectionChallengeSubmitResponse
	payload := `{"object":"x_account_connection_challenge","id":"xch_8vGd8Y9JvH6dV0xA","expiresAt":"2026-05-08T12:10:00Z","message":"Enter the email verification code to continue.","username":"example_user"}`
	if err := res.UnmarshalJSON([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	expectDecoded(t, res)
	expectValues(t, res, []fieldValue{
		{"ID", "xch_8vGd8Y9JvH6dV0xA"},
		{"Object", "x_account_connection_challenge"},
		{"ExpiresAt", "2026-05-08T12:10:00Z"},
		{"Message", "Enter the email verification code to continue."},
		{"Username", "example_user"},
	})
}

func TestCommunityInfoDecodesTheMembersFacepile(t *testing.T) {
	var res xtwitterscraper.XCommunityGetInfoResponse
	payload := `{"community":{"id":"1500000000000000000","name":"Tesla Fans","membersFacepile":[{"id":"44196397","username":"elonmusk","name":"Elon Musk","followers":150000000,"profilePicture":"https://pbs.twimg.com/a_normal.jpg"},{"id":"11348282","profilePictureOriginal":"https://pbs.twimg.com/b.jpg"}]}}`
	if err := res.UnmarshalJSON([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	facepile := res.Community.MembersFacepile
	if len(facepile) != 2 {
		t.Fatalf("decoded %s", res.RawJSON())
	}
	profile := facepile[0].AsUserProfile()
	preview := facepile[1].AsCommunityMembersFacepileCommunityMemberPreview()
	expectValues(t, profile, []fieldValue{{"ID", "44196397"}, {"Username", "elonmusk"}, {"Followers", int64(150000000)}})
	expectValues(t, preview, []fieldValue{{"ID", "11348282"}, {"ProfilePictureOriginal", "https://pbs.twimg.com/b.jpg"}})
}

func TestArticleDecodesTheCountsXDidNotSend(t *testing.T) {
	var res xtwitterscraper.XGetArticleResponseArticle
	if err := res.UnmarshalJSON([]byte(`{"unknownCounts":["viewCount"]}`)); err != nil {
		t.Fatal(err)
	}
	if len(res.UnknownCounts) != 1 || res.UnknownCounts[0] != xtwitterscraper.TweetUnknownCountViewCount {
		t.Fatalf("decoded %s", res.RawJSON())
	}
}

func TestAccountMonitorBillingCreditsPerMonitorHour(t *testing.T) {
	var present xtwitterscraper.AccountGetResponseMonitorBilling
	if err := present.UnmarshalJSON([]byte(`{"activeDailyEstimate":"3360","activeHourlyBurn":"140","creditsPerActiveMonitorDay":"1440","creditsPerActiveMonitorHour":"60","creditsPerMonitorHour":{"account":"40","keyword":"60","post":"40"},"eventsIncluded":true,"instantCheckIntervalSeconds":1,"unlimitedSlots":true}`)); err != nil {
		t.Fatal(err)
	}
	if !present.JSON.CreditsPerMonitorHour.Valid() {
		t.Fatal("expected CreditsPerMonitorHour to be valid")
	}
	rates := present.CreditsPerMonitorHour
	if rates.Account != "40" || rates.Keyword != "60" || rates.Post != "40" {
		t.Fatalf("unexpected rates: %+v", rates)
	}
	if rates.RawJSON() == "" {
		t.Fatal("expected non-empty RawJSON on CreditsPerMonitorHour")
	}

	var absent xtwitterscraper.AccountGetResponseMonitorBilling
	if err := absent.UnmarshalJSON([]byte(`{"activeDailyEstimate":"3360","activeHourlyBurn":"140","creditsPerActiveMonitorDay":"1440","creditsPerActiveMonitorHour":"60","eventsIncluded":true,"instantCheckIntervalSeconds":1,"unlimitedSlots":true}`)); err != nil {
		t.Fatal(err)
	}
	if absent.JSON.CreditsPerMonitorHour.Valid() {
		t.Fatal("expected CreditsPerMonitorHour to be absent")
	}
}
