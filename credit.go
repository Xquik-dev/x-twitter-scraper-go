// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apijson"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/apiquery"
	"github.com/Xquik-dev/x-twitter-scraper-go/internal/requestconfig"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/param"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"
)

// Subscription, billing, and credits
//
// CreditService contains methods and other services that help with interacting
// with the x-twitter-scraper API.
//
// You should not instantiate this service directly, and instead use the
// [NewCreditService] method instead.
type CreditService struct {
	options []option.RequestOption
}

// NewCreditService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewCreditService(opts ...option.RequestOption) (r CreditService) {
	r = CreditService{}
	r.options = opts
	return
}

// Redirects to the active hosted top-up checkout.
func (r *CreditService) RedirectTopupCheckout(ctx context.Context, query CreditRedirectTopupCheckoutParams, opts ...option.RequestOption) (err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithSecurity(requestconfig.Security{})}
	opts = slices.Concat(preClientOpts, r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "credits/topup/redirect"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, nil, opts...)
	return err
}

// Returns the account credit balance and usage context.
func (r *CreditService) GetBalance(ctx context.Context, opts ...option.RequestOption) (res *CreditGetBalanceResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "credits"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns verification status for a credit top-up.
func (r *CreditService) GetTopupStatus(ctx context.Context, query CreditGetTopupStatusParams, opts ...option.RequestOption) (res *CreditGetTopupStatusResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "credits/topup/status"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Create a hosted checkout only after the user confirms. The request never
// completes payment or adds credits.
func (r *CreditService) TopupBalance(ctx context.Context, body CreditTopupBalanceParams, opts ...option.RequestOption) (res *CreditTopupBalanceResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "credits/topup"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type CreditGetBalanceResponse struct {
	// Configured dollar amount for each automatic top-up.
	AutoTopupAmountDollars float64 `json:"auto_topup_amount_dollars" api:"required"`
	AutoTopupEnabled       bool    `json:"auto_topup_enabled" api:"required"`
	// Whether declined charges stopped automatic top-up while it is enabled. It stops
	// after 3 declines in a row on 1 card. A paid top-up, a paid plan renewal, or the
	// next automatic top-up on a new card clears it.
	AutoTopupStopped bool `json:"auto_topup_stopped" api:"required"`
	// Credit balance threshold that triggers automatic top-up when enabled,
	// represented as a bigint string.
	AutoTopupThreshold string `json:"auto_topup_threshold" api:"required"`
	// Current credit balance as a bigint string to preserve precision above
	// Number.MAX_SAFE_INTEGER.
	Balance string `json:"balance" api:"required"`
	// Lifetime purchased credits as a bigint string.
	LifetimePurchased string `json:"lifetime_purchased" api:"required"`
	// Lifetime consumed credits as a bigint string.
	LifetimeUsed string `json:"lifetime_used" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AutoTopupAmountDollars respjson.Field
		AutoTopupEnabled       respjson.Field
		AutoTopupStopped       respjson.Field
		AutoTopupThreshold     respjson.Field
		Balance                respjson.Field
		LifetimePurchased      respjson.Field
		LifetimeUsed           respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditGetBalanceResponse) RawJSON() string { return r.JSON.raw }
func (r *CreditGetBalanceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditGetTopupStatusResponse struct {
	// Any of "paid", "processing", "failed", "expired".
	Status CreditGetTopupStatusResponseStatus `json:"status" api:"required"`
	// Dollar amount requested for the top-up.
	AmountDollars int64 `json:"amount_dollars" api:"nullable"`
	// Currency the checkout charged.
	//
	// Any of "USD", "EUR", "GBP", "TRY", "JPY", "CNY", "KRW", "CAD", "AUD", "MXN",
	// "AED", "BRL", "CHF", "CZK", "DKK", "HKD", "HUF", "IDR", "ILS", "INR", "MYR",
	// "NOK", "NZD", "PHP", "PLN", "QAR", "RON", "SAR", "SEK", "SGD", "THB", "ZAR".
	ChargedCurrency Currency `json:"chargedCurrency"`
	// Amount the checkout charged before tax, in the currency's smallest unit.
	// JPY and KRW have no decimals, so 1580 JPY is ¥1,580.
	ChargedMinorUnits int64 `json:"chargedMinorUnits"`
	// Bigint string credit amount granted or pending.
	Credits string `json:"credits"`
	// True only when the paid credit grant for the authenticated account is visible.
	GrantVisible bool `json:"grantVisible"`
	// Maximum number of status_url poll attempts while processing, or 0 when
	// terminal.
	MaxPollAttempts int64 `json:"maxPollAttempts"`
	// Seconds to wait before polling status_url again while processing, or null when
	// terminal.
	//
	// Any of 2.
	PollAfterSeconds int64 `json:"poll_after_seconds" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status            respjson.Field
		AmountDollars     respjson.Field
		ChargedCurrency   respjson.Field
		ChargedMinorUnits respjson.Field
		Credits           respjson.Field
		GrantVisible      respjson.Field
		MaxPollAttempts   respjson.Field
		PollAfterSeconds  respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditGetTopupStatusResponse) RawJSON() string { return r.JSON.raw }
func (r *CreditGetTopupStatusResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreditGetTopupStatusResponseStatus string

const (
	CreditGetTopupStatusResponseStatusPaid       CreditGetTopupStatusResponseStatus = "paid"
	CreditGetTopupStatusResponseStatusProcessing CreditGetTopupStatusResponseStatus = "processing"
	CreditGetTopupStatusResponseStatusFailed     CreditGetTopupStatusResponseStatus = "failed"
	CreditGetTopupStatusResponseStatusExpired    CreditGetTopupStatusResponseStatus = "expired"
)

type CreditTopupBalanceResponse struct {
	// Currency the checkout charges.
	//
	// Any of "USD", "EUR", "GBP", "TRY", "JPY", "CNY", "KRW", "CAD", "AUD", "MXN",
	// "AED", "BRL", "CHF", "CZK", "DKK", "HKD", "HUF", "IDR", "ILS", "INR", "MYR",
	// "NOK", "NZD", "PHP", "PLN", "QAR", "RON", "SAR", "SEK", "SGD", "THB", "ZAR".
	ChargedCurrency Currency `json:"chargedCurrency" api:"required"`
	// Amount the checkout charges before tax, in the currency's smallest unit.
	// JPY and KRW have no decimals, so 1580 JPY is ¥1,580.
	ChargedMinorUnits int64 `json:"chargedMinorUnits" api:"required"`
	// Stable Xquik redirect URL for the active checkout.
	RedirectURL string `json:"redirect_url" api:"required" format:"uri"`
	// Same stable Xquik redirect URL as redirect_url. The response never exposes the
	// hosted checkout URL.
	URL string `json:"url" api:"required" format:"uri"`
	// True only when the paid credit grant for the authenticated account is visible.
	GrantVisible bool `json:"grantVisible"`
	// Maximum number of status_url poll attempts while processing, or 0 when
	// terminal.
	MaxPollAttempts int64 `json:"maxPollAttempts"`
	// Seconds to wait before polling status_url again while processing, or null when
	// terminal.
	//
	// Any of 2.
	PollAfterSeconds int64 `json:"poll_after_seconds" api:"nullable"`
	// Current checkout session status.
	//
	// Any of "paid", "processing", "failed", "expired".
	Status CreditTopupBalanceResponseStatus `json:"status"`
	// Authenticated URL to poll for checkout session status.
	StatusURL string `json:"status_url" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChargedCurrency   respjson.Field
		ChargedMinorUnits respjson.Field
		RedirectURL       respjson.Field
		URL               respjson.Field
		GrantVisible      respjson.Field
		MaxPollAttempts   respjson.Field
		PollAfterSeconds  respjson.Field
		Status            respjson.Field
		StatusURL         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreditTopupBalanceResponse) RawJSON() string { return r.JSON.raw }
func (r *CreditTopupBalanceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current checkout session status.
type CreditTopupBalanceResponseStatus string

const (
	CreditTopupBalanceResponseStatusPaid       CreditTopupBalanceResponseStatus = "paid"
	CreditTopupBalanceResponseStatusProcessing CreditTopupBalanceResponseStatus = "processing"
	CreditTopupBalanceResponseStatusFailed     CreditTopupBalanceResponseStatus = "failed"
	CreditTopupBalanceResponseStatusExpired    CreditTopupBalanceResponseStatus = "expired"
)

type CreditRedirectTopupCheckoutParams struct {
	// Billing session ID returned by the top-up billing flow.
	SessionID string `query:"session_id" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [CreditRedirectTopupCheckoutParams]'s query parameters as
// `url.Values`.
func (r CreditRedirectTopupCheckoutParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CreditGetTopupStatusParams struct {
	// Top-up session ID to inspect.
	SessionID string `query:"session_id" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [CreditGetTopupStatusParams]'s query parameters as
// `url.Values`.
func (r CreditGetTopupStatusParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CreditTopupBalanceParams struct {
	// Currency to pay in. Xquik converts the dollar amount at the latest daily
	// ECB rate. If the newest rates are more than 3 ECB working days old, it
	// charges USD instead, and Checkout shows that before payment.
	// `chargedCurrency` shows the currency charged. Credits always match the
	// dollar amount. Lowercase codes work too.
	//
	// Any of "USD", "EUR", "GBP", "TRY", "JPY", "CNY", "KRW", "CAD", "AUD", "MXN",
	// "AED", "BRL", "CHF", "CZK", "DKK", "HKD", "HUF", "IDR", "ILS", "INR", "MYR",
	// "NOK", "NZD", "PHP", "PLN", "QAR", "RON", "SAR", "SEK", "SGD", "THB", "ZAR".
	Currency Currency `json:"currency,omitzero"`
	// Amount to top up in US dollars. Minimum 10.
	Dollars int64 `json:"dollars" api:"required"`
	// Optional checkout locale. Defaults to en.
	Locale param.Opt[string] `json:"locale,omitzero"`
	// Optional Xquik tool page to return to after Checkout, such as
	// /en/x-article-reader.
	ReturnPath param.Opt[string] `json:"returnPath,omitzero"`
	paramObj
}

func (r CreditTopupBalanceParams) MarshalJSON() (data []byte, err error) {
	type shadow CreditTopupBalanceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CreditTopupBalanceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Currency is an ISO 4217 code of 1 of the 32 currencies Xquik charges in.
type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
	CurrencyGBP Currency = "GBP"
	CurrencyTRY Currency = "TRY"
	CurrencyJPY Currency = "JPY"
	CurrencyCNY Currency = "CNY"
	CurrencyKRW Currency = "KRW"
	CurrencyCAD Currency = "CAD"
	CurrencyAUD Currency = "AUD"
	CurrencyMXN Currency = "MXN"
	CurrencyAED Currency = "AED"
	CurrencyBRL Currency = "BRL"
	CurrencyCHF Currency = "CHF"
	CurrencyCZK Currency = "CZK"
	CurrencyDKK Currency = "DKK"
	CurrencyHKD Currency = "HKD"
	CurrencyHUF Currency = "HUF"
	CurrencyIDR Currency = "IDR"
	CurrencyILS Currency = "ILS"
	CurrencyINR Currency = "INR"
	CurrencyMYR Currency = "MYR"
	CurrencyNOK Currency = "NOK"
	CurrencyNZD Currency = "NZD"
	CurrencyPHP Currency = "PHP"
	CurrencyPLN Currency = "PLN"
	CurrencyQAR Currency = "QAR"
	CurrencyRON Currency = "RON"
	CurrencySAR Currency = "SAR"
	CurrencySEK Currency = "SEK"
	CurrencySGD Currency = "SGD"
	CurrencyTHB Currency = "THB"
	CurrencyZAR Currency = "ZAR"
)
