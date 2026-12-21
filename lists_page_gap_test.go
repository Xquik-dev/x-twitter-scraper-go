// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestListPageHasGap(t *testing.T) {
	for _, test := range []struct {
		fixture string
		gap     bool
		present bool
		cursor  string
	}{
		{"PaginatedListsWithGap.json", true, true, ""},
		{"PaginatedListsWithList.json", false, false, "DAACCgACGRElMJcAAA"},
	} {
		t.Run(test.fixture, func(t *testing.T) {
			client, _ := fixtureClient(t, test.fixture)
			search, err := client.X.Lists.GetSearch(context.Background(), xtwitterscraper.XListGetSearchParams{Q: "nasa"})
			if err != nil {
				t.Fatal(err)
			}
			lists, err := client.X.Users.GetLists(context.Background(), "44", xtwitterscraper.XUserGetListsParams{})
			if err != nil {
				t.Fatal(err)
			}
			memberships, err := client.X.Users.GetListMemberships(context.Background(), "44", xtwitterscraper.XUserGetListMembershipsParams{})
			if err != nil {
				t.Fatal(err)
			}
			for name, read := range map[string]func() (bool, bool){
				"GetSearch":          search.HasGap,
				"GetLists":           lists.HasGap,
				"GetListMemberships": memberships.HasGap,
			} {
				if gap, present := read(); gap != test.gap || present != test.present {
					t.Errorf("%s HasGap() = %t, %t, want %t, %t", name, gap, present, test.gap, test.present)
				}
			}
			if len(search.Lists) != 1 || len(lists.Lists) != 1 || len(memberships.Lists) != 1 ||
				search.Lists[0].ID != "4143408" || lists.Lists[0].ID != "4143408" || memberships.Lists[0].ID != "4143408" ||
				search.NextCursor != test.cursor || lists.NextCursor != test.cursor || memberships.NextCursor != test.cursor {
				t.Fatal("lost the returned List or its page cursor")
			}
		})
	}
}

func TestListPageGapRequiresBoolean(t *testing.T) {
	for _, test := range []struct {
		body    string
		present bool
	}{
		{`{"hasGap":false}`, true},
		{`{"hasGap":null}`, false},
		{`{"hasGap":"true"}`, false},
		{`{"hasGap":1}`, false},
	} {
		var page xtwitterscraper.XListGetSearchResponse
		if err := page.UnmarshalJSON([]byte(test.body)); err != nil {
			t.Fatal(err)
		}
		if gap, present := page.HasGap(); gap || present != test.present {
			t.Errorf("%s HasGap() = %t, %t, want false, %t", test.body, gap, present, test.present)
		}
	}
}
