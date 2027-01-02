// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestTweetAuthorOptionalFollowersAndVerified(t *testing.T) {
	cases := []struct {
		name          string
		authorJSON    string
		wantFollowers int64
		wantHasFollow bool
		wantVerified  bool
		wantHasVerify bool
	}{
		{
			name:          "omitted",
			authorJSON:    `{"id":"11348282","name":"NASA","username":"NASA"}`,
			wantFollowers: 0,
			wantHasFollow: false,
			wantVerified:  false,
			wantHasVerify: false,
		},
		{
			name:          "explicit zero and false",
			authorJSON:    `{"id":"11348282","name":"NASA","username":"NASA","followers":0,"verified":false}`,
			wantFollowers: 0,
			wantHasFollow: true,
			wantVerified:  false,
			wantHasVerify: true,
		},
		{
			name:          "present positive and true",
			authorJSON:    `{"id":"11348282","name":"NASA","username":"NASA","followers":150000000,"verified":true}`,
			wantFollowers: 150000000,
			wantHasFollow: true,
			wantVerified:  true,
			wantHasVerify: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"tweet":{"id":"1900000000000000001","text":"Launch window open","bookmarkCount":0,"likeCount":0,"quoteCount":0,"replyCount":0,"retweetCount":0,"viewCount":0,"author":` + tc.authorJSON + `},"author":` + tc.authorJSON + `}`
			var res xtwitterscraper.XTweetGetResponse
			if err := json.Unmarshal([]byte(body), &res); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			for label, author := range map[string]xtwitterscraper.TweetAuthor{
				"author":       res.Author,
				"tweet.author": res.Tweet.Author,
			} {
				if author.ID != "11348282" || author.Name != "NASA" || author.Username != "NASA" {
					t.Errorf("%s identity = (%q, %q, %q), want (11348282, NASA, NASA)", label, author.ID, author.Name, author.Username)
				}
				if author.Followers != tc.wantFollowers {
					t.Errorf("%s.Followers = %d, want %d", label, author.Followers, tc.wantFollowers)
				}
				if author.JSON.Followers.Valid() != tc.wantHasFollow {
					t.Errorf("%s.JSON.Followers.Valid() = %v, want %v", label, author.JSON.Followers.Valid(), tc.wantHasFollow)
				}
				if author.Verified != tc.wantVerified {
					t.Errorf("%s.Verified = %v, want %v", label, author.Verified, tc.wantVerified)
				}
				if author.JSON.Verified.Valid() != tc.wantHasVerify {
					t.Errorf("%s.JSON.Verified.Valid() = %v, want %v", label, author.JSON.Verified.Valid(), tc.wantHasVerify)
				}
			}
		})
	}
}
