// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestDeliveryHistoryFields(t *testing.T) {
	t.Run("present", func(t *testing.T) {
		raw := `{
			"id": "del_1",
			"streamEventId": "evt_1",
			"status": "exhausted",
			"attempts": 3,
			"createdAt": "2026-12-01T00:00:00Z",
			"firstAttemptedAt": "2026-12-01T00:00:05Z",
			"nextRetryAt": "2026-12-01T00:05:00Z",
			"exhaustedAt": "2026-12-31T00:00:00Z",
			"replay": true
		}`
		var got xtwitterscraper.Delivery
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			t.Fatalf("unmarshal delivery: %v", err)
		}
		if !got.JSON.FirstAttemptedAt.Valid() || !got.FirstAttemptedAt.Equal(time.Date(2026, 12, 1, 0, 0, 5, 0, time.UTC)) {
			t.Fatalf("FirstAttemptedAt = %v (valid=%v)", got.FirstAttemptedAt, got.JSON.FirstAttemptedAt.Valid())
		}
		if !got.JSON.NextRetryAt.Valid() || !got.NextRetryAt.Equal(time.Date(2026, 12, 1, 0, 5, 0, 0, time.UTC)) {
			t.Fatalf("NextRetryAt = %v (valid=%v)", got.NextRetryAt, got.JSON.NextRetryAt.Valid())
		}
		if !got.JSON.ExhaustedAt.Valid() || !got.ExhaustedAt.Equal(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("ExhaustedAt = %v (valid=%v)", got.ExhaustedAt, got.JSON.ExhaustedAt.Valid())
		}
		if !got.JSON.Replay.Valid() || !got.Replay {
			t.Fatalf("Replay = %v (valid=%v)", got.Replay, got.JSON.Replay.Valid())
		}
	})

	t.Run("omitted", func(t *testing.T) {
		raw := `{
			"id": "del_2",
			"streamEventId": "evt_2",
			"status": "delivered",
			"attempts": 1,
			"createdAt": "2026-12-02T00:00:00Z"
		}`
		var got xtwitterscraper.Delivery
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			t.Fatalf("unmarshal delivery: %v", err)
		}
		if got.JSON.FirstAttemptedAt.Valid() || got.JSON.NextRetryAt.Valid() || got.JSON.ExhaustedAt.Valid() || got.JSON.Replay.Valid() {
			t.Fatalf("expected optional delivery history fields to be invalid when omitted")
		}
	})
}
