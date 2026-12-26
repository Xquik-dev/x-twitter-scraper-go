// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestAPostNamesTheFieldsItLacks(t *testing.T) {
	for body, want := range map[string][2][]string{
		`{"id":"1","text":"hi","failedFields":["author.followers"],"author":{"id":"2","failedFields":["followers"]}}`: {
			{"author.followers"}, {"followers"},
		},
		`{"id":"1","text":"hi","author":{"id":"2"}}`: {},
	} {
		var post xtwitterscraper.SearchTweet
		if err := json.Unmarshal([]byte(body), &post); err != nil {
			t.Fatal(err)
		}
		if got := post.FailedFields; !slices.Equal(got, want[0]) {
			t.Errorf("the post lacks %v, want %v", got, want[0])
		}
		if got := post.Author.FailedFields; !slices.Equal(got, want[1]) {
			t.Errorf("the author lacks %v, want %v", got, want[1])
		}
	}
}

func TestACommunityNamesTheFieldsItsPeopleLack(t *testing.T) {
	const people = `{"id":"1","creator":{"id":"2","username":"a","failedFields":["followers"]},"membersFacepile":[{"id":"3","failedFields":["createdAt"]}]}`
	var listed xtwitterscraper.Community
	var read xtwitterscraper.XCommunityGetInfoResponseCommunity
	for _, community := range []any{&listed, &read} {
		if err := json.Unmarshal([]byte(people), community); err != nil {
			t.Fatal(err)
		}
	}
	for name, got := range map[string][2][]string{
		"listed": {listed.Creator.FailedFields, listed.MembersFacepile[0].FailedFields},
		"read":   {read.Creator.FailedFields, read.MembersFacepile[0].FailedFields},
	} {
		if !slices.Equal(got[0], []string{"followers"}) || !slices.Equal(got[1], []string{"createdAt"}) {
			t.Errorf("the people of the %s community lack %v", name, got)
		}
	}
}

func TestAnArticleNamesTheFieldsItLacks(t *testing.T) {
	for body, want := range map[string][]string{
		`{"article":{"failedFields":["author.createdAt","author.mediaCount"]}}`: {"author.createdAt", "author.mediaCount"},
		`{"article":{"failedFields":[]}}`:                                       {},
		`{"article":{}}`:                                                        nil,
	} {
		var result xtwitterscraper.XGetArticleResponse
		if err := json.Unmarshal([]byte(body), &result); err != nil {
			t.Fatal(err)
		}
		if got := result.Article.FailedFields; !slices.Equal(got, want) {
			t.Errorf("article.failedFields = %v, want %v", got, want)
		}
		if got := result.Article.JSON.FailedFields.Valid(); got != (want != nil) {
			t.Errorf("article.failedFields present = %t for %s", got, body)
		}
	}
}
