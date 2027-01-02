// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"testing"
)

func TestCreditTopupRecoveryFieldsMatchOpenAPI(t *testing.T) {
	creditSource, err := os.ReadFile("../../credit.go")
	if err != nil {
		t.Fatal(err)
	}
	tree := sdkTree("[]", map[string]string{"credit.go": string(creditSource)})
	spec := map[string]any{
		"openapi": "3.1.0",
		"servers": []any{map[string]any{"url": "https://xquik.com/api/v1"}},
		"paths": map[string]any{
			"/credits/topup": map[string]any{
				"post": map[string]any{
					"requestBody": map[string]any{
						"required": true,
						"content": jsonContent(objectSchema([]string{"dollars"}, map[string]any{
							"currency":   str(),
							"dollars":    map[string]any{"type": "integer"},
							"locale":     str(),
							"returnPath": str(),
						})),
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "Top-up checkouts",
							"content": jsonContent(objectSchema(
								[]string{"url", "redirect_url", "chargedCurrency", "chargedMinorUnits"},
								map[string]any{
									"chargedCurrency":    str(),
									"chargedMinorUnits":  map[string]any{"type": "integer"},
									"redirect_url":       map[string]any{"type": "string", "format": "uri"},
									"status_url":         map[string]any{"type": "string", "format": "uri"},
									"status":             map[string]any{"type": "string", "enum": []any{"paid", "processing", "failed", "expired"}},
									"poll_after_seconds": map[string]any{"$ref": "#/components/schemas/TopupPollAfterSeconds"},
									"maxPollAttempts":    map[string]any{"$ref": "#/components/schemas/TopupMaxPollAttempts"},
									"grantVisible":       map[string]any{"$ref": "#/components/schemas/TopupGrantVisible"},
									"url":                map[string]any{"type": "string", "format": "uri"},
								},
							)),
						},
					},
				},
			},
			"/credits/topup/status": map[string]any{
				"get": map[string]any{
					"parameters": []any{
						map[string]any{"name": "session_id", "in": "query", "required": true, "schema": str()},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "Top-up billing status",
							"content": jsonContent(objectSchema(
								[]string{"status"},
								map[string]any{
									"amount_dollars":     map[string]any{"anyOf": []any{map[string]any{"type": "integer"}, map[string]any{"type": "null"}}},
									"chargedCurrency":    str(),
									"chargedMinorUnits":  map[string]any{"type": "integer"},
									"credits":            str(),
									"status":             map[string]any{"type": "string", "enum": []any{"paid", "processing", "failed", "expired"}},
									"poll_after_seconds": map[string]any{"$ref": "#/components/schemas/TopupPollAfterSeconds"},
									"maxPollAttempts":    map[string]any{"$ref": "#/components/schemas/TopupMaxPollAttempts"},
									"grantVisible":       map[string]any{"$ref": "#/components/schemas/TopupGrantVisible"},
								},
							)),
						},
					},
				},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{
				"TopupPollAfterSeconds": map[string]any{
					"anyOf": []any{
						map[string]any{"type": "integer", "const": float64(2)},
						map[string]any{"type": "null"},
					},
				},
				"TopupMaxPollAttempts": map[string]any{"type": "integer", "minimum": float64(0), "maximum": float64(5)},
				"TopupGrantVisible":    map[string]any{"type": "boolean"},
			},
		},
	}
	expectPass(t, tree, spec, "The SDK's fields match the API for 2 operations, and accepted-field-differences.json lists 0 accepted differences.")
}
