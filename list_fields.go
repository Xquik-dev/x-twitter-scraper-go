// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper

import "github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"

// HasGap reports whether a search page flags missing List details.
// The second result is true when the page includes a boolean hasGap.
func (r *XListGetSearchResponse) HasGap() (gap, present bool) {
	return listPageGap(r.JSON.ExtraFields)
}

// HasGap reports whether a user's Lists page flags missing details.
// The second result is true when the page includes a boolean hasGap.
func (r *XUserGetListsResponse) HasGap() (gap, present bool) {
	return listPageGap(r.JSON.ExtraFields)
}

// HasGap reports whether a memberships page flags missing List details.
// The second result is true when the page includes a boolean hasGap.
func (r *XUserGetListMembershipsResponse) HasGap() (gap, present bool) {
	return listPageGap(r.JSON.ExtraFields)
}

func listPageGap(fields map[string]respjson.Field) (gap, present bool) {
	raw := fields["hasGap"].Raw()
	return raw == "true", raw == "true" || raw == "false"
}
