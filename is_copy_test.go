// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestAPostSaysWhetherItIsACopy(t *testing.T) {
	for body, want := range map[string][2]bool{
		`{"id":"1","text":"hi","isCopy":true,"quoted_tweet":{"id":"2","text":"yo","isCopy":true}}`: {true, true},
		`{"id":"1","text":"hi","isCopy":true,"quoted_tweet":{"id":"2","text":"yo"}}`:               {true, false},
		`{"id":"1","text":"hi","quoted_tweet":{"id":"2","text":"yo"}}`:                             {false, false},
	} {
		var post xtwitterscraper.SearchTweet
		if err := json.Unmarshal([]byte(body), &post); err != nil {
			t.Fatal(err)
		}
		if got := [2]bool{post.IsCopy, post.QuotedTweet.IsCopy}; got != want {
			t.Errorf("post and quoted post are copies: %v, want %v", got, want)
		}
		if got := post.JSON.IsCopy.Valid(); got != want[0] {
			t.Errorf("the post holds isCopy: %v, want %v", got, want[0])
		}
	}
}
