// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"testing"
	"time"

	sdk "github.com/Xquik-dev/x-twitter-scraper-go"
)

func decodeUserReports(t *testing.T, account string) []sdk.XUserGetInsightsResponseInsights {
	t.Helper()
	var insights sdk.XUserGetInsightsResponse
	var audit sdk.XUserGetFollowerAuditResponse
	if err := insights.UnmarshalJSON([]byte(`{"insights":` + account + `}`)); err != nil {
		t.Fatal(err)
	}
	if err := audit.UnmarshalJSON([]byte(`{"audit":{"account":` + account + `}}`)); err != nil {
		t.Fatal(err)
	}
	expectDecoded(t, insights)
	expectDecoded(t, audit)
	return []sdk.XUserGetInsightsResponseInsights{insights.Insights, audit.Audit.Account}
}

func TestUserReportsTopPosts(t *testing.T) {
	const account = `{
		"name":"NASA", "joinedAt":"2007-12-19T20:20:32Z", "verification":"government",
		"profilePicture":"https://pbs.twimg.com/profile_images/1/photo.jpg",
		"postTimes":["2026-11-02T22:12:05Z","2026-10-28T13:15:28Z"], "topPostId":"42",
		"topPosts":[{
			"id":"42", "text":"Orbit", "createdAt":"2026-10-28T13:15:28Z",
			"likes":14, "replies":3, "reposts":2, "quotes":1, "bookmarks":5, "views":350, "engagements":20,
			"media":[
				{"id":"1","kind":"photo","source":"https://pbs.twimg.com/media/photo.jpg"},
				{"id":"2","kind":"video","poster":"https://pbs.twimg.com/media/video.jpg"},
				{"id":"3","kind":"gif","poster":"https://pbs.twimg.com/media/gif.jpg"},
				{"id":"4","kind":"stream-only","media":"video","reason":"sensitive"}
			]
		}]
	}`
	for _, report := range decodeUserReports(t, account) {
		if report.Name != "NASA" || report.Verification != sdk.InsightsVerificationGovernment ||
			report.ProfilePicture != "https://pbs.twimg.com/profile_images/1/photo.jpg" ||
			!report.JoinedAt.Equal(time.Date(2007, 12, 19, 20, 20, 32, 0, time.UTC)) ||
			len(report.PostTimes) != 2 || !report.PostTimes[0].Equal(time.Date(2026, 11, 2, 22, 12, 5, 0, time.UTC)) ||
			!report.PostTimes[1].Equal(time.Date(2026, 10, 28, 13, 15, 28, 0, time.UTC)) || len(report.TopPosts) != 1 {
			t.Fatalf("profile = %s", report.RawJSON())
		}
		post := report.TopPosts[0]
		if post.ID != report.TopPostID || post.Text != "Orbit" || !post.CreatedAt.Equal(report.PostTimes[1]) ||
			post.Likes != 14 || post.Replies != 3 || post.Reposts != 2 || post.Quotes != 1 ||
			post.Bookmarks != 5 || post.Views != 350 || post.Engagements != 20 || len(post.Media) != 4 {
			t.Fatalf("top post = %s", post.RawJSON())
		}
		photo, ok := post.Media[0].AsPhoto()
		if !ok || photo.ID != "1" || photo.Kind != sdk.TopPostMediaKindPhoto || photo.Source != "https://pbs.twimg.com/media/photo.jpg" {
			t.Fatalf("photo = %s", post.Media[0].RawJSON())
		}
		video, ok := post.Media[1].AsVideo()
		if !ok || video.ID != "2" || video.Kind != sdk.TopPostMediaKindVideo || video.Poster != "https://pbs.twimg.com/media/video.jpg" {
			t.Fatalf("video = %s", post.Media[1].RawJSON())
		}
		gif, ok := post.Media[2].AsVideo()
		if !ok || gif.ID != "3" || gif.Kind != sdk.TopPostMediaKindGIF || gif.Poster != "https://pbs.twimg.com/media/gif.jpg" {
			t.Fatalf("GIF = %s", post.Media[2].RawJSON())
		}
		stream, ok := post.Media[3].AsStreamOnly()
		if !ok || stream.ID != "4" || stream.Kind != sdk.TopPostMediaKindStreamOnly ||
			stream.Media != sdk.TopPostStreamMediaVideo || stream.Reason != sdk.TopPostStreamReasonSensitive {
			t.Fatalf("stream = %s", post.Media[3].RawJSON())
		}
		if _, ok := post.Media[3].AsVideo(); ok {
			t.Fatal("stream-only video exposed a poster")
		}
	}
}

func TestPrivateUserReports(t *testing.T) {
	const account = `{"postsPrivate":true,"name":"Orbit","profilePicture":null,"verification":null,"joinedAt":null,"topPosts":[],"postTimes":[]}`
	for _, report := range decodeUserReports(t, account) {
		if !report.PostsPrivate || report.JSON.ProfilePicture.Raw() != "null" ||
			report.JSON.JoinedAt.Raw() != "null" || report.JSON.Verification.Raw() != "null" ||
			report.TopPosts == nil || len(report.TopPosts) != 0 || report.PostTimes == nil || len(report.PostTimes) != 0 {
			t.Fatalf("private profile = %s", report.RawJSON())
		}
	}
}

func TestUnknownTopPostMedia(t *testing.T) {
	var media sdk.TopPostMediaUnion
	if err := media.UnmarshalJSON([]byte(`{"id":"5","kind":"unknown"}`)); err != nil {
		t.Fatal(err)
	}
	_, photo := media.AsPhoto()
	_, video := media.AsVideo()
	_, stream := media.AsStreamOnly()
	if photo || video || stream || media.Kind != "unknown" {
		t.Fatalf("unexpected media variant for %s", media.RawJSON())
	}
}
