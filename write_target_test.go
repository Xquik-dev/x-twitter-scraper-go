// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"encoding/json"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
)

func followedTarget(t *testing.T, target string) xtwitterscraper.XUserFollowNewResponseTarget {
	t.Helper()
	var response xtwitterscraper.XUserFollowNewResponse
	if err := json.Unmarshal([]byte(`{"id":"1","action":"follow","status":"success","target":`+target+`}`), &response); err != nil {
		t.Fatal(err)
	}
	return response.Target
}

func TestAWriteNamesThePersonItTargets(t *testing.T) {
	target := followedTarget(t, `{"id":"2","type":"user","username":"example","name":"Example","profilePicture":"https://pbs.twimg.com/profile_images/example_normal.jpg","isBlueVerified":true,"verifiedType":"Business","affiliatesHighlightedLabel":{"description":"Example Org"}}`)
	for field, value := range map[string][2]string{
		"username":                   {target.Username, "example"},
		"name":                       {target.Name, "Example"},
		"profilePicture":             {target.ProfilePicture, "https://pbs.twimg.com/profile_images/example_normal.jpg"},
		"verifiedType":               {target.VerifiedType, "Business"},
		"affiliatesHighlightedLabel": {target.AffiliatesHighlightedLabel.Description, "Example Org"},
	} {
		if value[0] != value[1] {
			t.Errorf("the target has %s = %q, want %q", field, value[0], value[1])
		}
	}
	if !target.IsBlueVerified {
		t.Error("the target has isBlueVerified = false, want true")
	}
}

func TestAWriteWithoutThePersonStillParses(t *testing.T) {
	target := followedTarget(t, `{"id":"2","type":"user"}`)
	if target.ID != "2" {
		t.Errorf("the target has the ID %q, want %q", target.ID, "2")
	}
	for field, present := range map[string]bool{
		"username":                   target.JSON.Username.Valid(),
		"name":                       target.JSON.Name.Valid(),
		"profilePicture":             target.JSON.ProfilePicture.Valid(),
		"isBlueVerified":             target.JSON.IsBlueVerified.Valid(),
		"verifiedType":               target.JSON.VerifiedType.Valid(),
		"affiliatesHighlightedLabel": target.JSON.AffiliatesHighlightedLabel.Valid(),
	} {
		if present {
			t.Errorf("the target has %s, want none", field)
		}
	}
}
