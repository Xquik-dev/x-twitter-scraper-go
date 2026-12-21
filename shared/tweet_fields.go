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

// FailedIDs returns the requested post IDs Tweets.List failed to read, in
// request order, or nil if it read every post. They cost nothing, so retry them.
func (r *PaginatedTweets) FailedIDs() ([]string, error) {
	raw := r.JSON.ExtraFields["failed_ids"].Raw()
	if raw == "" {
		return nil, nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

// HiddenByAuthor reports whether the author hid this reply and whether
// the reply included a visibility flag.
func (r *SearchTweet) HiddenByAuthor() (hidden, present bool) {
	raw := r.JSON.ExtraFields["hiddenByAuthor"].Raw()
	return raw == "true", raw == "true" || raw == "false"
}

// UnprocessedIDs returns the requested post IDs Tweets.List skipped because your
// credits ran out, in request order, or nil if your credits covered every post.
// They cost nothing. Retry them after you add credits.
func (r *PaginatedTweets) UnprocessedIDs() ([]string, error) {
	raw := r.JSON.ExtraFields["unprocessed_ids"].Raw()
	if raw == "" {
		return nil, nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil, err
	}
	return ids, nil
}
