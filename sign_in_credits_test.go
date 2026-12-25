// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func TestAWriteNamesTheSignInItCharged(t *testing.T) {
	for body, want := range map[string]string{
		`{"billing":{"charged":false,"chargedCredits":"0","plannedCredits":"10","signInCredits":"10","status":"not_charged"}}`: "10",
		`{"billing":{"charged":false,"chargedCredits":"0","plannedCredits":"10","status":"not_charged"}}`:                      "",
	} {
		var write xtwitterscraper.XWriteActionGetResponse
		if err := json.Unmarshal([]byte(body), &write); err != nil {
			t.Fatal(err)
		}
		if got := write.Billing.SignInCredits; got != want {
			t.Errorf("the write has signInCredits = %q, want %q", got, want)
		}
	}
}
