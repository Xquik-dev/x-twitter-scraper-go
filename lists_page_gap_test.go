// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

var listsPages = map[string]bool{"PaginatedListsWithGap.json": true, "PaginatedListsWithList.json": false}

var listsReads = map[string]func(client xtwitterscraper.Client) (hasGap, present bool, decoded any, err error){
	"X.Lists.GetSearch": func(client xtwitterscraper.Client) (bool, bool, any, error) {
		res, err := client.X.Lists.GetSearch(context.Background(), xtwitterscraper.XListGetSearchParams{Q: "nasa"})
		if err != nil {
			return false, false, nil, err
		}
		return res.HasGap, res.JSON.HasGap.Valid(), res, nil
	},
	"X.Users.GetLists": func(client xtwitterscraper.Client) (bool, bool, any, error) {
		res, err := client.X.Users.GetLists(context.Background(), "44", xtwitterscraper.XUserGetListsParams{})
		if err != nil {
			return false, false, nil, err
		}
		return res.HasGap, res.JSON.HasGap.Valid(), res, nil
	},
	"X.Users.GetListMemberships": func(client xtwitterscraper.Client) (bool, bool, any, error) {
		res, err := client.X.Users.GetListMemberships(context.Background(), "44", xtwitterscraper.XUserGetListMembershipsParams{})
		if err != nil {
			return false, false, nil, err
		}
		return res.HasGap, res.JSON.HasGap.Valid(), res, nil
	},
}

func TestAListsPageSaysWhenListDetailsFailedToLoad(t *testing.T) {
	for name, read := range listsReads {
		for fixture, want := range listsPages {
			t.Run(name+"/"+fixture, func(t *testing.T) {
				client, _ := fixtureClient(t, fixture)
				hasGap, present, decoded, err := read(client)
				if err != nil {
					t.Fatal(err)
				}
				expectDecoded(t, decoded)
				if hasGap != want || present != want {
					t.Fatalf("HasGap = %t, present = %t, want %t", hasGap, present, want)
				}
			})
		}
	}
}
