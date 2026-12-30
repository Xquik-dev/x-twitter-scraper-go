// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"testing"
	"time"
)

func TestMonitorKeywordGetUnreadableAuthors(t *testing.T) {
	client, _ := fixtureClient(t, "getKeywordMonitorUnreadableAuthors.json")
	res, err := client.Monitors.Keywords.Get(context.Background(), "21")
	if err != nil {
		t.Fatal(err)
	}
	expectDecoded(t, res)
	if len(res.UnreadableAuthors) != 1 ||
		res.UnreadableAuthors[0].Username != "nasa" ||
		!res.UnreadableAuthors[0].Since.Equal(time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("decoded %s", res.RawJSON())
	}
}

func TestMonitorKeywordGetReadsEveryAuthor(t *testing.T) {
	client, _ := fixtureClient(t, "getKeywordMonitor.json")
	res, err := client.Monitors.Keywords.Get(context.Background(), "21")
	if err != nil {
		t.Fatal(err)
	}
	if res.JSON.UnreadableAuthors.Valid() || len(res.UnreadableAuthors) != 0 {
		t.Fatalf("decoded %s", res.RawJSON())
	}
}
