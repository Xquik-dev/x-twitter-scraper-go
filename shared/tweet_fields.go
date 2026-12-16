// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package shared

import "encoding/json"

// SkippedTweetEntry identifies a batch input that did not name a post.
type SkippedTweetEntry struct {
	Entry  string `json:"entry"`
	Reason string `json:"reason"`
}

// Skipped returns the inputs Tweets.List skipped, or nil if it skipped none.
func (r *PaginatedTweets) Skipped() ([]SkippedTweetEntry, error) {
	raw := r.JSON.ExtraFields["skipped"].Raw()
	if raw == "" {
		return nil, nil
	}
	var entries []SkippedTweetEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// HiddenByAuthor reports whether the author hid this reply and whether
// the reply included a visibility flag.
func (r *SearchTweet) HiddenByAuthor() (hidden, present bool) {
	raw := r.JSON.ExtraFields["hiddenByAuthor"].Raw()
	return raw == "true", raw == "true" || raw == "false"
}
