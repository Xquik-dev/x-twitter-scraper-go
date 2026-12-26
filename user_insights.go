// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper

import (
	"time"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apijson"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"
)

type InsightsVerification string

const (
	InsightsVerificationBlue       InsightsVerification = "blue"
	InsightsVerificationBusiness   InsightsVerification = "business"
	InsightsVerificationGovernment InsightsVerification = "government"
)

type InsightsTopPost struct {
	ID          string              `json:"id" api:"required"`
	Bookmarks   float64             `json:"bookmarks" api:"required"`
	CreatedAt   time.Time           `json:"createdAt" api:"required,nullable" format:"date-time"`
	Engagements float64             `json:"engagements" api:"required"`
	Likes       float64             `json:"likes" api:"required"`
	Media       []TopPostMediaUnion `json:"media" api:"required"`
	Quotes      float64             `json:"quotes" api:"required"`
	Replies     float64             `json:"replies" api:"required"`
	Reposts     float64             `json:"reposts" api:"required"`
	Text        string              `json:"text" api:"required"`
	Views       float64             `json:"views" api:"required"`
	JSON        struct {
		ID          respjson.Field
		Bookmarks   respjson.Field
		CreatedAt   respjson.Field
		Engagements respjson.Field
		Likes       respjson.Field
		Media       respjson.Field
		Quotes      respjson.Field
		Replies     respjson.Field
		Reposts     respjson.Field
		Text        respjson.Field
		Views       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func (r InsightsTopPost) RawJSON() string { return r.JSON.raw }
func (r *InsightsTopPost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TopPostMediaKind string

const (
	TopPostMediaKindPhoto      TopPostMediaKind = "photo"
	TopPostMediaKindVideo      TopPostMediaKind = "video"
	TopPostMediaKindGIF        TopPostMediaKind = "gif"
	TopPostMediaKindStreamOnly TopPostMediaKind = "stream-only"
)

type TopPostStreamMedia string

const (
	TopPostStreamMediaPhoto TopPostStreamMedia = "photo"
	TopPostStreamMediaVideo TopPostStreamMedia = "video"
	TopPostStreamMediaGIF   TopPostStreamMedia = "gif"
)

type TopPostStreamReason string

const (
	TopPostStreamReasonSensitive TopPostStreamReason = "sensitive"
	TopPostStreamReasonUnrated   TopPostStreamReason = "unrated"
)

type TopPostMediaUnion struct {
	ID     string              `json:"id" api:"required"`
	Kind   TopPostMediaKind    `json:"kind" api:"required"`
	Source string              `json:"source" format:"uri"`
	Poster string              `json:"poster" format:"uri"`
	Media  TopPostStreamMedia  `json:"media"`
	Reason TopPostStreamReason `json:"reason"`
	JSON   struct {
		ID          respjson.Field
		Kind        respjson.Field
		Source      respjson.Field
		Poster      respjson.Field
		Media       respjson.Field
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func (r TopPostMediaUnion) RawJSON() string { return r.JSON.raw }
func (r *TopPostMediaUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TopPostPhoto struct {
	ID     string           `json:"id"`
	Kind   TopPostMediaKind `json:"kind"`
	Source string           `json:"source"`
}

type TopPostVideo struct {
	ID     string           `json:"id"`
	Kind   TopPostMediaKind `json:"kind"`
	Poster string           `json:"poster"`
}

type TopPostStreamOnly struct {
	ID     string              `json:"id"`
	Kind   TopPostMediaKind    `json:"kind"`
	Media  TopPostStreamMedia  `json:"media"`
	Reason TopPostStreamReason `json:"reason"`
}

func (u TopPostMediaUnion) AsPhoto() (TopPostPhoto, bool) {
	if u.Kind != TopPostMediaKindPhoto {
		return TopPostPhoto{}, false
	}
	return TopPostPhoto{ID: u.ID, Kind: u.Kind, Source: u.Source}, true
}

func (u TopPostMediaUnion) AsVideo() (TopPostVideo, bool) {
	if u.Kind != TopPostMediaKindVideo && u.Kind != TopPostMediaKindGIF {
		return TopPostVideo{}, false
	}
	return TopPostVideo{ID: u.ID, Kind: u.Kind, Poster: u.Poster}, true
}

func (u TopPostMediaUnion) AsStreamOnly() (TopPostStreamOnly, bool) {
	if u.Kind != TopPostMediaKindStreamOnly {
		return TopPostStreamOnly{}, false
	}
	return TopPostStreamOnly{ID: u.ID, Kind: u.Kind, Media: u.Media, Reason: u.Reason}, true
}
