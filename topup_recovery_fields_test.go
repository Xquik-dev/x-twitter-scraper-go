// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/Xquik-dev/x-twitter-scraper-go/packages/respjson"
)

func jsonResponseClient(t *testing.T, body string) xtwitterscraper.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return xtwitterscraper.NewClient(
		option.WithBaseURL(server.URL+"/api/v1/"),
		option.WithAPIKey("My API Key"),
		option.WithMaxRetries(0),
	)
}

func TestCreditTopupBalanceRecoveryFields(t *testing.T) {
	const statusURL = "https://xquik.com/api/v1/credits/topup/status?session_id=checkout_example"
	const redirectURL = "https://xquik.com/api/v1/credits/topup/redirect?session_id=checkout_example"

	t.Run("all fields present while processing", func(t *testing.T) {
		body := `{"chargedCurrency":"EUR","chargedMinorUnits":892,"redirect_url":"` + redirectURL + `","status_url":"` + statusURL + `","status":"processing","poll_after_seconds":2,"maxPollAttempts":5,"grantVisible":false,"url":"` + redirectURL + `"}`
		client := jsonResponseClient(t, body)
		res, err := client.Credits.TopupBalance(context.Background(), xtwitterscraper.CreditTopupBalanceParams{Dollars: 10})
		if err != nil {
			t.Fatal(err)
		}
		expectDecoded(t, res)
		if res.GrantVisible || !res.JSON.GrantVisible.Valid() {
			t.Fatalf("GrantVisible = %t (valid=%t), want false (valid=true)", res.GrantVisible, res.JSON.GrantVisible.Valid())
		}
		if res.MaxPollAttempts != 5 || !res.JSON.MaxPollAttempts.Valid() {
			t.Fatalf("MaxPollAttempts = %d (valid=%t), want 5 (valid=true)", res.MaxPollAttempts, res.JSON.MaxPollAttempts.Valid())
		}
		if res.PollAfterSeconds != 2 || !res.JSON.PollAfterSeconds.Valid() {
			t.Fatalf("PollAfterSeconds = %d (valid=%t), want 2 (valid=true)", res.PollAfterSeconds, res.JSON.PollAfterSeconds.Valid())
		}
		if res.Status != xtwitterscraper.CreditTopupBalanceResponseStatusProcessing || !res.JSON.Status.Valid() {
			t.Fatalf("Status = %q (valid=%t), want processing (valid=true)", res.Status, res.JSON.Status.Valid())
		}
		if res.StatusURL != statusURL || !res.JSON.StatusURL.Valid() {
			t.Fatalf("StatusURL = %q (valid=%t), want %q (valid=true)", res.StatusURL, res.JSON.StatusURL.Valid(), statusURL)
		}
	})

	t.Run("terminal states with null poll_after_seconds", func(t *testing.T) {
		cases := []struct {
			status       xtwitterscraper.CreditTopupBalanceResponseStatus
			grantVisible bool
			grantRaw     string
		}{
			{xtwitterscraper.CreditTopupBalanceResponseStatusPaid, true, "true"},
			{xtwitterscraper.CreditTopupBalanceResponseStatusFailed, false, "false"},
			{xtwitterscraper.CreditTopupBalanceResponseStatusExpired, false, "false"},
		}
		for _, tc := range cases {
			body := `{"chargedCurrency":"EUR","chargedMinorUnits":892,"redirect_url":"` + redirectURL + `","status_url":"` + statusURL + `","status":"` + string(tc.status) + `","poll_after_seconds":null,"maxPollAttempts":0,"grantVisible":` + tc.grantRaw + `,"url":"` + redirectURL + `"}`
			client := jsonResponseClient(t, body)
			res, err := client.Credits.TopupBalance(context.Background(), xtwitterscraper.CreditTopupBalanceParams{Dollars: 10})
			if err != nil {
				t.Fatal(err)
			}
			expectDecoded(t, res)
			if res.Status != tc.status || !res.JSON.Status.Valid() {
				t.Fatalf("Status = %q (valid=%t), want %q", res.Status, res.JSON.Status.Valid(), tc.status)
			}
			if res.GrantVisible != tc.grantVisible || !res.JSON.GrantVisible.Valid() {
				t.Fatalf("GrantVisible = %t (valid=%t), want %t", res.GrantVisible, res.JSON.GrantVisible.Valid(), tc.grantVisible)
			}
			if res.MaxPollAttempts != 0 || !res.JSON.MaxPollAttempts.Valid() {
				t.Fatalf("MaxPollAttempts = %d (valid=%t), want 0 (valid=true)", res.MaxPollAttempts, res.JSON.MaxPollAttempts.Valid())
			}
			if res.PollAfterSeconds != 0 || res.JSON.PollAfterSeconds.Valid() || res.JSON.PollAfterSeconds.Raw() != respjson.Null {
				t.Fatalf("PollAfterSeconds = %d (valid=%t, raw=%q), want 0 (valid=false, raw=null)", res.PollAfterSeconds, res.JSON.PollAfterSeconds.Valid(), res.JSON.PollAfterSeconds.Raw())
			}
		}
	})

	t.Run("partially present fields", func(t *testing.T) {
		body := `{"chargedCurrency":"EUR","chargedMinorUnits":892,"redirect_url":"` + redirectURL + `","status":"processing","status_url":"` + statusURL + `","url":"` + redirectURL + `"}`
		client := jsonResponseClient(t, body)
		res, err := client.Credits.TopupBalance(context.Background(), xtwitterscraper.CreditTopupBalanceParams{Dollars: 10})
		if err != nil {
			t.Fatal(err)
		}
		expectDecoded(t, res)
		if res.Status != xtwitterscraper.CreditTopupBalanceResponseStatusProcessing || !res.JSON.Status.Valid() {
			t.Fatalf("Status = %q (valid=%t), want processing", res.Status, res.JSON.Status.Valid())
		}
		if res.StatusURL != statusURL || !res.JSON.StatusURL.Valid() {
			t.Fatalf("StatusURL = %q (valid=%t), want %q", res.StatusURL, res.JSON.StatusURL.Valid(), statusURL)
		}
		for name, field := range map[string]respjson.Field{
			"grantVisible":       res.JSON.GrantVisible,
			"maxPollAttempts":    res.JSON.MaxPollAttempts,
			"poll_after_seconds": res.JSON.PollAfterSeconds,
		} {
			if field.Valid() || field.Raw() != respjson.Omitted {
				t.Errorf("%s valid=%t raw=%q, want omitted", name, field.Valid(), field.Raw())
			}
		}
	})

	t.Run("all recovery fields absent for rollback compatibility", func(t *testing.T) {
		body := `{"chargedCurrency":"EUR","chargedMinorUnits":892,"redirect_url":"` + redirectURL + `","url":"` + redirectURL + `"}`
		client := jsonResponseClient(t, body)
		res, err := client.Credits.TopupBalance(context.Background(), xtwitterscraper.CreditTopupBalanceParams{Dollars: 10})
		if err != nil {
			t.Fatal(err)
		}
		expectDecoded(t, res)
		for name, field := range map[string]respjson.Field{
			"grantVisible":       res.JSON.GrantVisible,
			"maxPollAttempts":    res.JSON.MaxPollAttempts,
			"poll_after_seconds": res.JSON.PollAfterSeconds,
			"status":             res.JSON.Status,
			"status_url":         res.JSON.StatusURL,
		} {
			if field.Valid() || field.Raw() != respjson.Omitted {
				t.Errorf("%s valid=%t raw=%q, want omitted", name, field.Valid(), field.Raw())
			}
		}
	})
}

func TestCreditGetTopupStatusRecoveryFields(t *testing.T) {
	t.Run("all fields present while processing", func(t *testing.T) {
		body := `{"amount_dollars":25,"chargedCurrency":"EUR","chargedMinorUnits":2231,"credits":"166666","status":"processing","poll_after_seconds":2,"maxPollAttempts":5,"grantVisible":false}`
		client := jsonResponseClient(t, body)
		res, err := client.Credits.GetTopupStatus(context.Background(), xtwitterscraper.CreditGetTopupStatusParams{SessionID: "checkout_example"})
		if err != nil {
			t.Fatal(err)
		}
		expectDecoded(t, res)
		if res.Status != xtwitterscraper.CreditGetTopupStatusResponseStatusProcessing {
			t.Fatalf("Status = %q, want processing", res.Status)
		}
		if res.GrantVisible || !res.JSON.GrantVisible.Valid() {
			t.Fatalf("GrantVisible = %t (valid=%t), want false (valid=true)", res.GrantVisible, res.JSON.GrantVisible.Valid())
		}
		if res.MaxPollAttempts != 5 || !res.JSON.MaxPollAttempts.Valid() {
			t.Fatalf("MaxPollAttempts = %d (valid=%t), want 5 (valid=true)", res.MaxPollAttempts, res.JSON.MaxPollAttempts.Valid())
		}
		if res.PollAfterSeconds != 2 || !res.JSON.PollAfterSeconds.Valid() {
			t.Fatalf("PollAfterSeconds = %d (valid=%t), want 2 (valid=true)", res.PollAfterSeconds, res.JSON.PollAfterSeconds.Valid())
		}
	})

	t.Run("terminal state with null poll_after_seconds", func(t *testing.T) {
		body := `{"amount_dollars":25,"chargedCurrency":"EUR","chargedMinorUnits":2231,"credits":"166666","status":"paid","poll_after_seconds":null,"maxPollAttempts":0,"grantVisible":true}`
		client := jsonResponseClient(t, body)
		res, err := client.Credits.GetTopupStatus(context.Background(), xtwitterscraper.CreditGetTopupStatusParams{SessionID: "checkout_example"})
		if err != nil {
			t.Fatal(err)
		}
		expectDecoded(t, res)
		if !res.GrantVisible || !res.JSON.GrantVisible.Valid() {
			t.Fatalf("GrantVisible = %t (valid=%t), want true (valid=true)", res.GrantVisible, res.JSON.GrantVisible.Valid())
		}
		if res.MaxPollAttempts != 0 || !res.JSON.MaxPollAttempts.Valid() {
			t.Fatalf("MaxPollAttempts = %d (valid=%t), want 0 (valid=true)", res.MaxPollAttempts, res.JSON.MaxPollAttempts.Valid())
		}
		if res.PollAfterSeconds != 0 || res.JSON.PollAfterSeconds.Valid() || res.JSON.PollAfterSeconds.Raw() != respjson.Null {
			t.Fatalf("PollAfterSeconds = %d (valid=%t, raw=%q), want 0 (valid=false, raw=null)", res.PollAfterSeconds, res.JSON.PollAfterSeconds.Valid(), res.JSON.PollAfterSeconds.Raw())
		}
	})

	t.Run("partially present fields", func(t *testing.T) {
		body := `{"status":"processing","grantVisible":false}`
		client := jsonResponseClient(t, body)
		res, err := client.Credits.GetTopupStatus(context.Background(), xtwitterscraper.CreditGetTopupStatusParams{SessionID: "checkout_example"})
		if err != nil {
			t.Fatal(err)
		}
		expectDecoded(t, res)
		if res.GrantVisible || !res.JSON.GrantVisible.Valid() {
			t.Fatalf("GrantVisible = %t (valid=%t), want false (valid=true)", res.GrantVisible, res.JSON.GrantVisible.Valid())
		}
		for name, field := range map[string]respjson.Field{
			"maxPollAttempts":    res.JSON.MaxPollAttempts,
			"poll_after_seconds": res.JSON.PollAfterSeconds,
		} {
			if field.Valid() || field.Raw() != respjson.Omitted {
				t.Errorf("%s valid=%t raw=%q, want omitted", name, field.Valid(), field.Raw())
			}
		}
	})

	t.Run("all recovery fields absent for rollback compatibility", func(t *testing.T) {
		body := `{"amount_dollars":25,"chargedCurrency":"EUR","chargedMinorUnits":2231,"credits":"166666","status":"paid"}`
		client := jsonResponseClient(t, body)
		res, err := client.Credits.GetTopupStatus(context.Background(), xtwitterscraper.CreditGetTopupStatusParams{SessionID: "checkout_example"})
		if err != nil {
			t.Fatal(err)
		}
		expectDecoded(t, res)
		for name, field := range map[string]respjson.Field{
			"grantVisible":       res.JSON.GrantVisible,
			"maxPollAttempts":    res.JSON.MaxPollAttempts,
			"poll_after_seconds": res.JSON.PollAfterSeconds,
		} {
			if field.Valid() || field.Raw() != respjson.Omitted {
				t.Errorf("%s valid=%t raw=%q, want omitted", name, field.Valid(), field.Raw())
			}
		}
	})
}
