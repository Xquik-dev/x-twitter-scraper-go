// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"slices"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestUnavailablePostIDs(t *testing.T) {
	client, _ := fixtureClient(t, "TweetBatchUnavailable.json")
	page, err := client.X.Tweets.List(t.Context(), xtwitterscraper.XTweetListParams{IDs: "20,30,21"})
	if err != nil {
		t.Fatal(err)
	}
	failed, err := page.FailedIDs()
	if err != nil {
		t.Fatal(err)
	}
	unprocessed, err := page.UnprocessedIDs()
	if err != nil {
		t.Fatal(err)
	}
	if !page.JSON.UnavailableIDs.Valid() || !slices.Equal(page.UnavailableIDs, []string{"30"}) ||
		!slices.Equal(failed, []string{"20"}) || !slices.Equal(unprocessed, []string{"21"}) {
		t.Fatal(page.RawJSON())
	}

	var empty xtwitterscraper.PaginatedTweets
	if err := empty.UnmarshalJSON([]byte(`{"tweets":[]}`)); err != nil {
		t.Fatal(err)
	}
	if empty.UnavailableIDs != nil || empty.JSON.UnavailableIDs.Valid() {
		t.Fatal(empty.RawJSON())
	}
}

func TestHiddenReposters(t *testing.T) {
	for count, body := range map[int64]string{0: `{}`, 3: `{"hiddenUsers":3}`} {
		var users xtwitterscraper.PaginatedUsers
		var ids xtwitterscraper.XTweetGetRetweeterIDsResponse
		if err := users.UnmarshalJSON([]byte(body)); err != nil {
			t.Fatal(err)
		}
		if err := ids.UnmarshalJSON([]byte(body)); err != nil {
			t.Fatal(err)
		}
		if users.HiddenUsers != count || ids.HiddenUsers != count ||
			users.JSON.HiddenUsers.Valid() != (count > 0) || ids.JSON.HiddenUsers.Valid() != (count > 0) {
			t.Fatal(body)
		}
	}
}

func TestUnknownViews(t *testing.T) {
	for _, test := range []struct {
		account string
		end     string
		unknown []string
	}{
		{`{"averages":{"views":0},"medianViews":0}`, "", nil},
		{`{"averages":{"views":0},"medianViews":null,"unknownCounts":["viewCount"]}`, `,"endReason":"stalled"`, []string{"viewCount"}},
	} {
		var result xtwitterscraper.XUserGetInsightsResponse
		var audit xtwitterscraper.XUserGetFollowerAuditResponse
		if err := result.UnmarshalJSON([]byte(`{"insights":` + test.account + test.end + `}`)); err != nil {
			t.Fatal(err)
		}
		if err := audit.UnmarshalJSON([]byte(`{"audit":{"account":` + test.account + `}}`)); err != nil {
			t.Fatal(err)
		}
		if result.JSON.EndReason.Valid() != (test.end != "") || (test.end != "" && result.EndReason != "stalled") {
			t.Fatal(result.RawJSON())
		}
		for _, profile := range []xtwitterscraper.XUserGetInsightsResponseInsights{result.Insights, audit.Audit.Account} {
			if !profile.Averages.JSON.Views.Valid() || profile.Averages.Views != 0 ||
				profile.JSON.MedianViews.Valid() != (test.unknown == nil) ||
				profile.JSON.UnknownCounts.Valid() != (test.unknown != nil) || !slices.Equal(profile.UnknownCounts, test.unknown) {
				t.Fatal(profile.RawJSON())
			}
		}
	}
}
