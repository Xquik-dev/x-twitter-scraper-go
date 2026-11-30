// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

const nextStep = "Send the same request again with cursor set to next_cursor to get the next page."

var steppedReads = map[string]struct {
	fixture string
	want    string
	read    func(client xtwitterscraper.Client) (nextStep string, decoded any, err error)
}{
	"X.Bookmarks.List": {"PaginatedTweets.json", nextStep, func(client xtwitterscraper.Client) (string, any, error) {
		res, err := client.X.Bookmarks.List(context.Background(), xtwitterscraper.XBookmarkListParams{})
		if err != nil {
			return "", nil, err
		}
		return res.NextStep, res, nil
	}},
	"X.Tweets.Search": {"PaginatedTweets.json", nextStep, func(client xtwitterscraper.Client) (string, any, error) {
		res, err := client.X.Tweets.Search(context.Background(), xtwitterscraper.XTweetSearchParams{Q: "rust"})
		if err != nil {
			return "", nil, err
		}
		return res.NextStep, res.AsPaginatedTweets(), nil
	}},
	"X.Communities.GetMembers": {"PaginatedUsers.json", "", func(client xtwitterscraper.Client) (string, any, error) {
		res, err := client.X.Communities.GetMembers(context.Background(), "9", xtwitterscraper.XCommunityGetMembersParams{})
		if err != nil {
			return "", nil, err
		}
		return res.NextStep, res, nil
	}},
	"X.Users.GetFollowers": {"PaginatedUsers.json", "", func(client xtwitterscraper.Client) (string, any, error) {
		res, err := client.X.Users.GetFollowers(context.Background(), "44", xtwitterscraper.XUserGetFollowersParams{})
		if err != nil {
			return "", nil, err
		}
		return res.NextStep, res.AsPaginatedUsers(), nil
	}},
}

func TestAPageWithMorePagesNamesTheNextStep(t *testing.T) {
	for name, test := range steppedReads {
		t.Run(name, func(t *testing.T) {
			client, _ := fixtureClient(t, test.fixture)
			step, decoded, err := test.read(client)
			if err != nil {
				t.Fatal(err)
			}
			expectDecoded(t, decoded)
			if step != test.want {
				t.Fatalf("NextStep = %q, want %q", step, test.want)
			}
		})
	}
}
