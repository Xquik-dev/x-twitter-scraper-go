// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestASearchPageSaysThatItEndedEarly(t *testing.T) {
	for body, want := range map[string]bool{
		`{"has_next_page":true,"next_cursor":"DAACCgACGRElMJcAAA","tweets":[],"complete":false}`: true,
		`{"has_next_page":true,"next_cursor":"DAACCgACGRElMJcAAA","tweets":[]}`:                  false,
	} {
		var page xtwitterscraper.XTweetSearchResponseUnion
		if err := json.Unmarshal([]byte(body), &page); err != nil {
			t.Fatal(err)
		}
		if got := page.JSON.Complete.Valid(); got != want {
			t.Errorf("the search page has complete = %t, want %t", got, want)
		}
		if got := page.AsPaginatedTweets().JSON.Complete.Valid(); got != want {
			t.Errorf("the page of posts has complete = %t, want %t", got, want)
		}
	}
}
