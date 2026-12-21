// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package shared

import (
	"encoding/json"
	"fmt"
	"regexp"
)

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
	return r.batchIDs("failed_ids")
}

// UnprocessedIDs returns the post IDs that the caller's credits did not cover
// in request order. It returns nil when the batch omitted unprocessed_ids.
// These posts cost nothing. Retry them after adding credits.
func (r *PaginatedTweets) UnprocessedIDs() ([]string, error) {
	return r.batchIDs("unprocessed_ids")
}

var batchPostID = regexp.MustCompile(`^[0-9]+$`)

func (r *PaginatedTweets) batchIDs(field string) ([]string, error) {
	raw := r.JSON.ExtraFields[field].Raw()
	if raw == "" {
		return nil, nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil, err
	}
	if ids == nil {
		return nil, fmt.Errorf("%s must be an array of post IDs", field)
	}
	for i, id := range ids {
		if !batchPostID.MatchString(id) {
			return nil, fmt.Errorf("%s[%d] must be a string of digits", field, i)
		}
	}
	return ids, nil
}

// HiddenByAuthor reports whether the author hid this reply and whether
// the reply included a visibility flag.
func (r *SearchTweet) HiddenByAuthor() (hidden, present bool) {
	raw := r.JSON.ExtraFields["hiddenByAuthor"].Raw()
	return raw == "true", raw == "true" || raw == "false"
}
