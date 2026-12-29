// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestUncheckedProfilesOnUserPages(t *testing.T) {
	client, _ := fixtureClient(t, "UncheckedUsers.json")
	followers, err := client.X.Users.GetFollowers(t.Context(), "1", xtwitterscraper.XUserGetFollowersParams{
		MaxFollowers: xtwitterscraper.Int(100),
	})
	if err != nil {
		t.Fatal(err)
	}
	if followers.Complete || !followers.JSON.Complete.Valid() ||
		followers.UncheckedCount != 2 || !followers.JSON.UncheckedCount.Valid() {
		t.Fatalf("decoded followers %s", followers.RawJSON())
	}
	members, err := client.X.Lists.GetMembers(t.Context(), "2", xtwitterscraper.XListGetMembersParams{
		MaxFollowers: xtwitterscraper.Int(100),
	})
	if err != nil {
		t.Fatal(err)
	}
	if members.Complete || !members.JSON.Complete.Valid() ||
		members.UncheckedCount != 2 || !members.JSON.UncheckedCount.Valid() {
		t.Fatalf("decoded members %s", members.RawJSON())
	}
	for _, page := range []xtwitterscraper.PaginatedUsers{followers.AsPaginatedUsers(), members.AsPaginatedUsers()} {
		if page.Complete || !page.JSON.Complete.Valid() || page.UncheckedCount != 2 || !page.JSON.UncheckedCount.Valid() ||
			page.FilteredCount != 1 || page.NextCursor != "next" || len(page.Users) != 1 || page.Users[0].ID != "1" {
			t.Fatalf("decoded page %s", page.RawJSON())
		}
	}
}

func TestUncheckedProfilesInBatch(t *testing.T) {
	client, _ := fixtureClient(t, "UncheckedBatch.json")
	batch, err := client.X.Users.GetBatch(t.Context(), xtwitterscraper.XUserGetBatchParams{
		IDs: "1,2,3,4,5", MaxFollowers: xtwitterscraper.Int(100),
	})
	if err != nil {
		t.Fatal(err)
	}
	if batch.Complete || !batch.JSON.Complete.Valid() || batch.UncheckedCount != 2 || !batch.JSON.UncheckedCount.Valid() ||
		batch.FilteredCount != 1 || batch.ReturnedCount != 1 || len(batch.FailedIDs) != 1 || batch.FailedIDs[0] != "5" {
		t.Fatalf("decoded batch %s", batch.RawJSON())
	}
}

func TestUncheckedProfileFieldPresence(t *testing.T) {
	for body, present := range map[string]bool{
		`{}`:                                     false,
		`{"complete":false,"unchecked_count":0}`: true,
	} {
		var page xtwitterscraper.PaginatedUsers
		var batch xtwitterscraper.XUserGetBatchResponse
		var list xtwitterscraper.XListGetFollowersResponseUnion
		var following xtwitterscraper.XUserGetFollowingResponseUnion
		var verified xtwitterscraper.XUserGetVerifiedFollowersResponseUnion
		for _, result := range []json.Unmarshaler{&page, &batch, &list, &following, &verified} {
			if err := result.UnmarshalJSON([]byte(body)); err != nil {
				t.Fatal(err)
			}
		}
		if page.JSON.Complete.Valid() != present || page.JSON.UncheckedCount.Valid() != present ||
			batch.JSON.Complete.Valid() != present || batch.JSON.UncheckedCount.Valid() != present ||
			list.JSON.Complete.Valid() != present || list.JSON.UncheckedCount.Valid() != present ||
			following.JSON.Complete.Valid() != present || following.JSON.UncheckedCount.Valid() != present ||
			verified.JSON.Complete.Valid() != present || verified.JSON.UncheckedCount.Valid() != present {
			t.Errorf("expected field presence %t for %s", present, body)
		}
	}
}
