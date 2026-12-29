// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestDmHistorySaysItLeavesOutEncryptedMessages(t *testing.T) {
	for body, sent := range map[string]bool{
		`{"messages":[],"has_next_page":false,"next_cursor":"","encrypted_messages_included":false}`: true,
		`{"messages":[],"has_next_page":false,"next_cursor":""}`:                                     false,
	} {
		var history xtwitterscraper.XDmGetHistoryResponse
		if err := json.Unmarshal([]byte(body), &history); err != nil {
			t.Fatal(err)
		}
		if history.EncryptedMessagesIncluded || history.JSON.EncryptedMessagesIncluded.Valid() != sent {
			t.Errorf("read %+v from %s", history, body)
		}
	}
}
