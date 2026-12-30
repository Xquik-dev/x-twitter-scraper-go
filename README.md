# X (Twitter) API Golang SDK and scraper by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)

[Watch Framer build a tweet ticker with Xquik, from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This X (Twitter) API Go SDK calls the Xquik X (Twitter) REST API.
It is a typed Go client for the Xquik X (Twitter) data API.

Use this Twitter scraper Golang client and Twitter scraper Go SDK.
Search tweets and posts, monitor X (Twitter) account updates, and receive X (Twitter) webhook events.
Most methods return typed Go structs. Every call takes a `context.Context`.

Xquik is the cheapest X (Twitter) API and Twitter scraper service per unique, delivered, filter-matching result.
Pay-as-you-go (PAYG) top-ups cost USD 0.00015 per result, and Business plans drop that rate to USD 0.00012.
Empty searches, failed requests, duplicates, and filtered-out rows cost 0 credits.
Xquik offers no free tier on xquik.com or marketplaces.
Public reads and search run on Xquik's own infrastructure with no X (Twitter) developer account, no cookies, and no connected X account.
Connected X accounts serve only posting and write actions.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.00015 per tweet. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.000173 per tweet. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

<!-- trust:win:end -->

## Install the Go X (Twitter) API and scraper SDK

The SDK requires Go 1.27.5 or later.

```sh
go get 'github.com/Xquik-dev/x-twitter-scraper-go@v0.26.0'
```

## Scrape tweets with the Golang X (Twitter) API

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an API key at [dashboard.xquik.com](https://dashboard.xquik.com/en/api-keys).
Set `X_TWITTER_SCRAPER_API_KEY` to that Xquik X (Twitter) API key, then run this tweet search.
Search takes X (Twitter) search operators and returns typed tweets.

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Xquik-dev/x-twitter-scraper-go" // imported as xtwitterscraper
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)

func main() {
	client := xtwitterscraper.NewClient(
		option.WithAPIKey(os.Getenv("X_TWITTER_SCRAPER_API_KEY")),
	)
	response, err := client.X.Tweets.Search(context.TODO(), xtwitterscraper.XTweetSearchParams{
		Q:     "from:elonmusk",
		Limit: xtwitterscraper.Int(10),
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", response)
}
```

Next, read the [Go SDK guide](https://docs.xquik.com/sdks/go), [Go reference](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go) or [REST API reference](https://docs.xquik.com/api-reference/overview).

<!-- trust:start -->

## Benchmarks & usage

[![X (Twitter) API package downloads](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Fdownloads.json)](https://xquik.com/en/benchmarks#downloads)
[![X (Twitter) API p99 server read time](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Frest-p99.json)](https://xquik.com/en/benchmarks#speed)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/13734/badge)](https://www.bestpractices.dev/projects/13734)

- 90,000+ downloads of Xquik's X (Twitter) API packages across 6 registries ([source](https://xquik.com/en/benchmarks#downloads)) <!-- trust:downloads 90758 -->
- 24.2 s p99 REST server read time over 7 days, failures included ([source](https://xquik.com/en/benchmarks#speed)) <!-- trust:rest-p99 24197 -->
- This repo meets the OpenSSF Best Practices passing criteria ([source](https://www.bestpractices.dev/projects/13734)) <!-- trust:openssf-x-twitter-scraper-go 1 -->

Checked on 2026-12-28. See each number with its date & source on [xquik.com/en/benchmarks](https://xquik.com/en/benchmarks) or as [JSON](https://xquik.com/trust.json).

<!-- trust:end -->

## X (Twitter) API alternative and remote MCP

This package does not call or emulate the official X API.
Use this Go REST SDK in application code, and connect AI agents to the remote X (Twitter) MCP server at `https://xquik.com/mcp` over Streamable HTTP.
Code Mode loads 4 tools (`docs`, `search`, `execute`, and `whoami`) to keep agent context small.

For Claude Code, add this configuration to `.mcp.json` and sign in with OAuth 2.1 through `/mcp` or `claude mcp login xquik`.

```json
{
  "mcpServers": {
    "xquik": {
      "type": "http",
      "url": "https://xquik.com/mcp"
    }
  }
}
```

For Codex CLI, export `XQUIK_API_KEY` and register the remote server. Codex connects with `XQUIK_API_KEY` only, without OAuth 2.1.

```sh
export XQUIK_API_KEY="xq_your_api_key_here"
codex mcp add xquik --url https://xquik.com/mcp --bearer-token-env-var XQUIK_API_KEY
```

Follow the [MCP guide](https://docs.xquik.com/mcp/overview) for Cursor and Windsurf setup.
Use `https://xquik.com/mcp?app=claude` for Claude OAuth 2.1, `https://xquik.com/mcp?app=chatgpt` for ChatGPT OAuth 2.1, and `https://docs.xquik.com/mcp` for public docs search.
Build on the [OpenAPI spec](https://xquik.com/openapi.json) and [webhooks](https://docs.xquik.com/api-reference/webhooks/create).
AI coding tools can read this SDK through [Context7](https://context7.com/xquik-dev/x-twitter-scraper-go), [Xquik llms.txt](https://xquik.com/llms.txt), and [docs llms.txt](https://docs.xquik.com/llms.txt).
AI agents can file bugs or feature requests through MCP or `client.Support.Tickets.New()` (`POST /api/v1/support/tickets`), documented under [Create a support ticket](#create-a-support-ticket).

## Migrate from TwitterAPI.io in Go

TwitterAPI.io permanently discontinued its API on 2026-12-19 and now returns HTTP `410` (`service_discontinued`).
Migrate TwitterAPI.io Go workloads to this typed Golang X (Twitter) API SDK with the same `x-api-key` authentication model and `next_cursor` pagination.
Xquik is the cheapest active TwitterAPI.io alternative at USD 0.00015 per unique, delivered, filter-matching result.
Empty searches, failed requests, and filtered-out rows cost 0 credits.

`client.X.Tweets.Search` accepts `Limit`, while timeline, follower, following, and reply reads such as `client.X.Users.GetTweets`, `client.X.Users.GetFollowers`, `client.X.Users.GetFollowing`, and `client.X.Tweets.GetReplies` accept `PageSize`.

| Discontinued TwitterAPI.io route | Xquik Go SDK call | REST route |
| --- | --- | --- |
| `GET /twitter/tweet/advanced_search` | `client.X.Tweets.Search(ctx, xtwitterscraper.XTweetSearchParams{Q: q, Limit: xtwitterscraper.Int(20)})` | `GET /x/tweets/search` |
| `GET /twitter/tweets` | `client.X.Tweets.Get(ctx, tweetID)` | `GET /x/tweets/{id}` |
| `GET /twitter/tweet/replies` | `client.X.Tweets.GetReplies(ctx, tweetID, xtwitterscraper.XTweetGetRepliesParams{PageSize: xtwitterscraper.Int(20)})` | `GET /x/tweets/{id}/replies` |
| `GET /twitter/user/info` | `client.X.Users.Get(ctx, username)` | `GET /x/users/{id}` |
| `GET /twitter/user/last_tweets` | `client.X.Users.GetTweets(ctx, username, xtwitterscraper.XUserGetTweetsParams{PageSize: xtwitterscraper.Int(20)})` | `GET /x/users/{id}/tweets` |
| `GET /twitter/user/followers` | `client.X.Users.GetFollowers(ctx, username, xtwitterscraper.XUserGetFollowersParams{PageSize: xtwitterscraper.Int(50)})` | `GET /x/users/{id}/followers` |
| `GET /twitter/user/followings` | `client.X.Users.GetFollowing(ctx, username, xtwitterscraper.XUserGetFollowingParams{PageSize: xtwitterscraper.Int(50)})` | `GET /x/users/{id}/following` |
| `GET /twitter/trends` | `client.X.GetTrends(ctx, xtwitterscraper.XGetTrendsParams{})` | `GET /x/trends` |
| `POST /twitter/create_tweet_v2` | `client.X.Tweets.New(ctx, xtwitterscraper.XTweetNewParams{Account: account, Text: xtwitterscraper.String(text), IdempotencyKey: idempotencyKey})` | `POST /x/tweets` |

```sh
export X_WRITE_IDEMPOTENCY_KEY=$(uuidgen | tr '[:upper:]' '[:lower:]')
```

```go
ctx := context.Background()

// Search tweets using Q and Limit.
searchPage, err := client.X.Tweets.Search(ctx, xtwitterscraper.XTweetSearchParams{
	Q:         "from:NASA",
	QueryType: xtwitterscraper.XTweetSearchParamsQueryTypeLatest,
	Limit:     xtwitterscraper.Int(20),
})
if err != nil {
	panic(err)
}

// Read timelines and followers using PageSize.
timeline, err := client.X.Users.GetTweets(ctx, "NASA", xtwitterscraper.XUserGetTweetsParams{
	PageSize: xtwitterscraper.Int(20),
})
if err != nil {
	panic(err)
}
followers, err := client.X.Users.GetFollowers(ctx, "NASA", xtwitterscraper.XUserGetFollowersParams{
	PageSize: xtwitterscraper.Int(50),
})
if err != nil {
	panic(err)
}

// Write actions require a connected X account and a unique UUID v4 Idempotency-Key.
_, err = client.X.Tweets.New(ctx, xtwitterscraper.XTweetNewParams{
	Account:        "@your_connected_account",
	Text:           xtwitterscraper.String("Hello from Xquik."),
	IdempotencyKey: os.Getenv("X_WRITE_IDEMPOTENCY_KEY"),
})
if err != nil {
	panic(err)
}
fmt.Println(len(searchPage.Tweets), len(timeline.Tweets), len(followers.Users))
```

Read the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io) or the [official X API migration guide](https://docs.xquik.com/alternatives/x-api).

## Guest wallets and direct MPP HTTP 402 access

### Prepaid guest wallets

Prepaid [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) fund USD 10 to USD 250 with no signup or Xquik account.
A guest wallet covers eligible public reads including `GET /x/tweets/search`, user timelines, followers, following, replies, threads, profiles, communities, lists, trends, articles, and AI analysis at USD 0.00015 per credit on top-ups.
Confirm the amount with the user before creating a checkout. A `401` or `402` response never starts a checkout.

Generate a cryptographically random UUID v4 `Idempotency-Key` with `uuidgen` before calling `POST /api/v1/guest-wallets`.

```sh
idempotency_key=$(uuidgen | tr '[:upper:]' '[:lower:]')
curl -fsS -X POST https://xquik.com/api/v1/guest-wallets \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $idempotency_key" \
  -d '{"amount_minor": 1000, "currency": "usd"}'
```

Or create, poll, search, and top up through the Go SDK.
Store both the returned `APIKey` and the creation `Idempotency-Key` in a secret manager, and share only `CheckoutURL` with the user.

```sh
export X_GUEST_WALLET_IDEMPOTENCY_KEY=$(uuidgen | tr '[:upper:]' '[:lower:]')
export X_GUEST_TOPUP_IDEMPOTENCY_KEY=$(uuidgen | tr '[:upper:]' '[:lower:]')
```

```go
anonClient := xtwitterscraper.NewClient(option.WithAPIKey(""))
checkout, err := anonClient.GuestWallets.New(ctx, xtwitterscraper.GuestWalletNewParams{
	AmountMinor:    1000,
	IdempotencyKey: os.Getenv("X_GUEST_WALLET_IDEMPOTENCY_KEY"),
})
if err != nil {
	panic(err)
}
// Store checkout.APIKey and X_GUEST_WALLET_IDEMPOTENCY_KEY as secrets.
// Share only checkout.CheckoutURL with the user.
_ = checkout.CheckoutURL

guestClient := xtwitterscraper.NewClient(
	option.WithAPIKey(os.Getenv("X_TWITTER_SCRAPER_GUEST_KEY")),
)
wallet, err := guestClient.GuestWallets.GetStatus(ctx)
if err != nil {
	panic(err)
}
if wallet.Usable {
	page, err := guestClient.X.Tweets.Search(ctx, xtwitterscraper.XTweetSearchParams{
		Q:     "from:NASA",
		Limit: xtwitterscraper.Int(10),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(page.Tweets))
}

// Top up an existing wallet with a new UUID v4 Idempotency-Key after user confirmation.
topup, err := guestClient.GuestWallets.Topup(ctx, xtwitterscraper.GuestWalletTopupParams{
	AmountMinor:    2500,
	IdempotencyKey: os.Getenv("X_GUEST_TOPUP_IDEMPOTENCY_KEY"),
})
if err != nil {
	panic(err)
}
fmt.Println(topup.CheckoutURL)
```

Direct REST requests also accept the guest key as `Authorization: Bearer <guest-key>`.
Keep guest keys and creation `Idempotency-Key` values out of source code, URLs, and logs.
No email recovery exists, and exact replay with the original `Idempotency-Key` is the only way to recover the initial key.

### Direct MPP HTTP 402 (21 fixed-price GET routes)

Direct [Machine Payments Protocol (MPP)](https://docs.xquik.com/mpp/machine-payments-protocol) calls pay per request over HTTP 402 with Tempo USDC (`charge` intent) and require no account or API key.
Direct MPP covers only the 21 fixed-price `GET` routes marked with `x-payment-info` in [`https://xquik.com/openapi.json`](https://xquik.com/openapi.json).

| Group | Direct MPP `GET` routes (21 total) | Price per call |
| --- | --- | --- |
| Tweets (3) | `/x/tweets/{id}`, `/x/tweets/{id}/translation`, `/x/tweets/{id}/embed` | USD 0.00015 |
| Articles (1) | `/x/articles/{tweetId}` | USD 0.00075 |
| Users, follows, and trends (4) | `/x/users/{id}`, `/x/followers/check`, `/x/trends`, `/trends` | USD 0.00015 |
| Communities, lists, broadcasts, and Spaces (6) | `/x/communities/{id}/info`, `/x/communities/{id}/analytics`, `/x/lists/{id}`, `/x/broadcasts/{id}`, `/x/spaces/{id}`, `/x/spaces/{id}/replay` | USD 0.00015 |
| Sports games (7) | `/x/sports/{league}/games`, `/x/sports/{league}/games/{id}`, `/x/sports/{league}/games/{id}/audience`, `/x/sports/{league}/games/{id}/box-score`, `/x/sports/{league}/games/{id}/plays`, `/x/sports/{league}/games/{id}/roster`, `/x/sports/{league}/games/{id}/player-props` | USD 0.00015 |

Direct MPP HTTP 402 never covers `GET /x/tweets/search`, user timelines (`GET /x/users/{id}/tweets`), replies, followers, writes, monitors, webhooks, or extractions.
Use a prepaid Guest Wallet or an Xquik API key for search and multi-page reads.
Follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart) for Tempo USDC setup.

## Common Twitter and X tasks

| Task | REST route | Workflow note |
| --- | --- | --- |
| Search tweets without the X API | `GET /x/tweets/search` | Use keyword or advanced operator queries with `Limit`. |
| Read a single tweet or X Article | `GET /x/tweets/{id}`, `GET /x/articles/{tweetId}` | Works with API key, guest wallet, or direct MPP 402. |
| Read an X profile timeline | `GET /x/users/{id}/tweets` | Pass `PageSize` and `Cursor` to read each page. |
| Scrape Twitter followers | `GET /x/users/{id}/followers` | Pass `PageSize` or use an extraction for complete datasets. |
| Scrape following accounts | `GET /x/users/{id}/following` | Pass `PageSize` or use an extraction for complete datasets. |
| Read tweet replies or threads | `GET /x/tweets/{id}/replies`, `GET /x/tweets/{id}/thread` | Collect public conversations by post ID. |
| Export large X datasets | `POST /extractions` | Poll status, then download CSV, JSON, or XLSX results. |
| Download or upload media | `/x/media/*` | Use typed file helpers. Uploads require a connected X account and `IdempotencyKey`. |
| Monitor an account | `POST /monitors` | Deliver events through HMAC webhooks or SSE streams. |
| Post or reply | `POST /x/tweets` | Requires a connected X account and `IdempotencyKey` (30 credits). |
| Send a direct message | `POST /x/dm/{userId}` | Requires a connected X account and `IdempotencyKey` (10 credits). |

## Verify a release

Go checks every module download against the public checksum database.
Run this command to see the commit behind a release.

```sh
go mod download -json github.com/Xquik-dev/x-twitter-scraper-go@v0.26.0
```

`Origin.Hash` names the tagged commit.

Releases through v0.18.1 also attach a source archive signed by the former release workflow.
Verify a signed archive before upgrading.

```sh
release_tag=v0.18.1
archive="x-twitter-scraper-go-$release_tag.zip"

gh release download "$release_tag" \
  --repo Xquik-dev/x-twitter-scraper-go \
  --pattern "$archive"

gh attestation verify "$archive" \
  --repo Xquik-dev/x-twitter-scraper-go \
  --signer-workflow Xquik-dev/x-twitter-scraper-go/.github/workflows/release-provenance.yml \
  --source-ref "refs/tags/$release_tag" \
  --deny-self-hosted-runners
```

GitHub verifies the digest, signer identity, and transparency proof.

## Usage

See [api.md](api.md) for the complete API.

### Request fields

Request structs follow Go's [`omitzero`](https://tip.golang.org/doc/go1.24#encodingjsonpkgencodingjson) semantics.
Fields tagged <code>\`api:"required"\`</code> serialize even when their value is zero.
Optional scalar fields use `param.Opt[T]` and constructors such as `xtwitterscraper.String`.
Maps, slices, structs, and enums tagged <code>\`json:"...,omitzero"\`</code> omit zero values.
Use `param.IsOmitted(any)` to test any `omitzero` field.

```go
params := xtwitterscraper.XTweetSearchParams{
	Q:                "from:NASA",                 // Required.
	Limit:            xtwitterscraper.Int(10),     // Optional.
	BlueVerifiedOnly: xtwitterscraper.Bool(false), // Optional, and sends false.
}

fmt.Println(param.IsOmitted(params.AdvancedQuery)) // true
```

To send `null` instead of a `param.Opt[T]`, use `param.Null[T]()`.
To send `null` instead of a struct `T`, use `param.NullStruct[T]()`.

```go
params := xtwitterscraper.XTweetSearchParams{Q: "from:NASA"}
params.Limit = param.Null[int64]()

fmt.Println(param.IsNull(params.Limit)) // true
```

Use `option.WithQuery()` or `option.WithJSONSet()` to send a field the struct lacks.
To send a custom value instead of a struct, use `param.Override[T](value)`.

Pass request options to reads without a params struct to select fields or resume a list.

```go
post, err := client.X.Tweets.Get(ctx, id,
	option.WithFields("id", "text", "author.username"),
	option.WithOmit("entities", "media"),
)
if err != nil {
	return err
}
fmt.Println(post.Tweet.Text)
```

For the next page of account monitors, pass `option.WithCursor(cursor)` and `option.WithLimit(25)` to `client.Monitors.List`.

### Response objects

Response fields use value types. Each struct's `JSON` field records decoding metadata.
`.Valid()` reports whether a field was present, non-null, and decoded without error.
Invalid or omitted fields keep their zero value.
`JSON.ExtraFields` retains response properties absent from the response struct.

```go
raw := `{"id": "1", "text": "Launch day.", "likeCount": 1200, "communityId": null, "source": "web"}`

var tweet xtwitterscraper.SearchTweet
if err := json.Unmarshal([]byte(raw), &tweet); err != nil {
	panic(err)
}

// Values.
fmt.Println(tweet.LikeCount)   // 1200
fmt.Println(tweet.CommunityID) // ""
fmt.Println(tweet.ViewCount)   // 0

// Presence checks.
fmt.Println(tweet.JSON.LikeCount.Valid())   // true
fmt.Println(tweet.JSON.CommunityID.Valid()) // false
fmt.Println(tweet.JSON.ViewCount.Valid())   // false

// Raw JSON.
fmt.Println(tweet.JSON.LikeCount.Raw())                       // 1200
fmt.Println(tweet.JSON.CommunityID.Raw() == respjson.Null)    // true
fmt.Println(tweet.JSON.ViewCount.Raw() == respjson.Omitted)   // true
fmt.Println(tweet.JSON.ExtraFields["source"].Raw())           // "web"
```

### Response unions

Response unions flatten fields from every object variant.
Use `.AsFooVariant()` or `.AsAny()` to select a variant.

```go
raw := `{"id": "xatt_1", "object": "x_account_connection_attempt", "status": "failed", "error": "Wrong password."}`

var attempt xtwitterscraper.XAccountConnectionAttemptGetResponseUnion
if err := json.Unmarshal([]byte(raw), &attempt); err != nil {
	panic(err)
}

// Read a shared field.
fmt.Println(attempt.Status) // failed

// Select the variant.
switch variant := attempt.AsAny().(type) {
case xtwitterscraper.XAccountConnectionAttemptGetResponseFailed:
	fmt.Println(variant.Error) // Wrong password.
case xtwitterscraper.XAccountConnectionAttemptGetResponseSuccess:
	fmt.Println(variant.ID)
default:
	fmt.Println("still pending")
}
```

### RequestOptions

The `option` package returns `RequestOption` closures that update `RequestConfig`.
Apply them to the client or an individual request.

```go
client := xtwitterscraper.NewClient(
	// Add a header to every request.
	option.WithHeader("X-Some-Header", "custom_header_info"),
)

response, err := client.X.Tweets.Search(
	context.TODO(),
	xtwitterscraper.XTweetSearchParams{Q: "from:NASA", Limit: xtwitterscraper.Int(10)},
	// Override the client header.
	option.WithHeader("X-Some-Header", "some_other_custom_header_info"),
	// Add a query field the params struct lacks.
	option.WithQuery("queryType", "Latest"),
)
if err != nil {
	panic(err)
}
fmt.Println(len(response.Tweets))
```

`option.WithDebugLog(nil)` writes request and response metadata to the default logger.
It logs method, path, query parameter names, status, and header names, masks other values as `***`, and leaves bodies unread.
Use it only with safe local data.

See the [full list of request options](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go/option).

### Pagination

Each list method returns 1 page.
Pass the cursor from the last response to read the next page.

```go
params := xtwitterscraper.XAccountListParams{Limit: xtwitterscraper.Int(100)}
for {
	page, err := client.X.Accounts.List(context.TODO(), params)
	if err != nil {
		panic(err)
	}
	for _, account := range page.Accounts {
		fmt.Println(account.XUsername)
	}
	if !page.HasMore || page.NextCursor == "" {
		break
	}
	params.Cursor = xtwitterscraper.String(page.NextCursor)
}
```

Tweet and user lists report `HasNextPage` and `NextCursor` instead of `HasMore`.

### Server-sent events

`Events.StreamStreaming` streams monitor events as they happen.
Call `Next` until it returns false, then check `Err`.
Close the stream when you finish.

```go
lastID := "" // The last event ID you saw, if any.

params := xtwitterscraper.EventStreamParams{}
if lastID != "" {
	params.LastEventID = xtwitterscraper.String(lastID)
}
stream := client.Events.StreamStreaming(context.TODO(), params)
defer stream.Close()
for stream.Next() {
	event := stream.Current()
	lastID = event.ID
	fmt.Println(event.Type, event.ID)
}
if err := stream.Err(); err != nil {
	panic(err.Error())
}
```

The API ends each connection after 30 minutes at most.
Start a new stream with `LastEventID` set to your last event ID.
Leave `LastEventID` unset on the first connection.
The stream skips the keep-alive comments the API sends while idle.
A client-level `option.WithRequestTimeout` also ends the stream.
Pass `option.WithRequestTimeout(0)` to the stream call to lift it.

### Errors

Non-2xx responses return `*xtwitterscraper.Error`.
It contains the status, request, response, and decoded error body.
Use `errors.As` to inspect those details. `Code()` reads either error format. For a structured error, read `Detail.Reason` and `Detail.NextStep`. For a legacy error, read `Reason` and `NextStep`.
When the API rejects a field, check `FieldErrors` for a suggested name. Read `AllowedFields` for valid names.

```go
_, err := client.X.Tweets.Search(context.TODO(), xtwitterscraper.XTweetSearchParams{
	Q:     "from:elonmusk",
	Limit: xtwitterscraper.Int(10),
})
if err != nil {
	var apierr *xtwitterscraper.Error
	if errors.As(err, &apierr) {
		fmt.Printf("Request failed with HTTP %d\n", apierr.StatusCode)
	}
	panic(err.Error()) // GET "/x/tweets/search": 400 Bad Request { ... }
}
```

Other errors remain unwrapped. Transport failures may return `*url.Error` wrapping `*net.OpError`.

### Check batch inputs and reply visibility

Call `page.Skipped()` after `client.X.Tweets.List` to inspect skipped inputs. If every input fails, read `apiErr.Skipped` on the 400 response. Each entry contains the original input in `Entry` and an explanation in `Reason`.

For replies and nested replies, call `hidden, present := reply.HiddenByAuthor()`. The `present` flag shows whether the API returned that field.

### Limit the wait for top posts

Set `PageBudgetMs` to cap the wait for 1 page. Pass `xtwitterscraper.Int(0)` for an immediate answer. The API can return a partial page. Pass `NextCursor` as `Cursor` to continue.

```go
page, err := client.X.Tweets.ListTop(ctx, xtwitterscraper.XTweetListTopParams{
	Country:      xtwitterscraper.String("US"),
	PageBudgetMs: xtwitterscraper.Int(9000),
})
if err != nil {
	return err
}
fmt.Println(page.Tweets)
```

### Timeouts

The default client waits up to 10 minutes for response headers.
It sets no other timeout. Use a context for the full request lifecycle.
Retries share that context deadline. Use `option.WithRequestTimeout()` to limit each attempt.

```go
// Set one deadline across all attempts.
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()
client.X.Tweets.Search(
	ctx,
	xtwitterscraper.XTweetSearchParams{
		Q:     "from:elonmusk",
		Limit: xtwitterscraper.Int(10),
	},
	// Limit each attempt.
	option.WithRequestTimeout(20*time.Second),
)
```

### File uploads

Multipart file parameters accept `io.Reader`.
Media, avatar and banner uploads read the file type from the first bytes.
They know PNG, JPEG, GIF, WebP, AVIF and MP4.
An unnamed upload gets a name like `upload.png`, or `upload` for other bytes.
Other upload bytes go out as `application/octet-stream`.
Ticket attachments default to `anonymous_file` and `application/octet-stream`.
Implement `Name() string` or `ContentType() string` to override either value.
`os.File` already supplies its disk filename through `Name()`.
Use `xtwitterscraper.File` to wrap any reader with explicit metadata.

```go
download, err := http.Get("https://xquik.com/logo.png")
if err != nil {
	panic(err)
}
image, err := io.ReadAll(download.Body)
download.Body.Close()
if err != nil {
	panic(err)
}
if err := os.WriteFile("logo.png", image, 0o600); err != nil {
	panic(err)
}

// Read from disk.
file, err := os.Open("logo.png")
if err != nil {
	panic(err)
}
defer file.Close()

uploads := []xtwitterscraper.XMediaUploadParams{
	{Account: "@elonmusk", File: file, IdempotencyKey: "upload-disk"},
	// Read from memory.
	{Account: "@elonmusk", File: bytes.NewReader(image), IdempotencyKey: "upload-memory"},
	// Set a filename and media type.
	{Account: "@elonmusk", File: xtwitterscraper.File(bytes.NewReader(image), "logo.png", "image/png"), IdempotencyKey: "upload-named"},
}
for _, params := range uploads {
	if _, err := client.X.Media.Upload(context.TODO(), params); err != nil {
		panic(err)
	}
}
```

### Retries

The SDK retries connection errors and HTTP 408, 409, 429, and 5xx responses.
It uses exponential backoff with 2 retries by default.
Use `WithMaxRetries` to change or disable retries.

```go
// Set the client default.
client := xtwitterscraper.NewClient(
	option.WithMaxRetries(0), // default is 2
)

// Override one request.
client.X.Tweets.Search(
	context.TODO(),
	xtwitterscraper.XTweetSearchParams{
		Q:     "from:elonmusk",
		Limit: xtwitterscraper.Int(10),
	},
	option.WithMaxRetries(5),
)
```

### Raw response data

Use `option.WithResponseInto()` to inspect response headers and status codes.

```go
var response *http.Response
paginatedTweets, err := client.X.Tweets.Search(
	context.TODO(),
	xtwitterscraper.XTweetSearchParams{
		Q:     "from:elonmusk",
		Limit: xtwitterscraper.Int(10),
	},
	option.WithResponseInto(&response),
)
if err != nil {
	panic(err)
}
fmt.Printf("%+v\n", paginatedTweets)

fmt.Printf("Status Code: %d\n", response.StatusCode)
fmt.Printf("Headers: %+#v\n", response.Header)
```

### Custom requests

Use `client.Get`, `client.Post`, or another verb for undocumented endpoints.
These methods retain client options such as retries.

```go
var (
	// Accepts io.Reader, []byte, JSON-compatible values, or SDK params.
	params map[string]any

	// Accepts []byte, *http.Response, JSON-compatible values, or SDK models.
	result *http.Response
)
err := client.Get(context.Background(), "x/tweets/search?q=from:NASA&limit=1", params, &result)
if err != nil {
	panic(err)
}
fmt.Println(result.StatusCode)
```

Use `option.WithQuery()` or `option.WithJSONSet()` for undocumented parameters.

```go
response, err := client.X.Tweets.Search(
	context.Background(),
	xtwitterscraper.XTweetSearchParams{Q: "from:NASA", Limit: xtwitterscraper.Int(1)},
	option.WithQuery("queryType", "Top"),
)
if err != nil {
	panic(err)
}
fmt.Println(len(response.RawJSON()) > 0)
```

Use `result.RawJSON()` for the full body and `.Foo.Raw()` for 1 field.
`result.JSON.ExtraFields` returns fields absent from the response struct.

### Middleware

Use `option.WithMiddleware` to wrap requests.

```go
logger := func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	// Before the request.
	start := time.Now()

	// Run the next handler.
	res, err := next(req)

	// After the request.
	fmt.Println(req.Method, req.URL.Path, time.Since(start))

	return res, err
}

client := xtwitterscraper.NewClient(
	option.WithMiddleware(logger),
)

if _, err := client.X.Tweets.Search(context.TODO(), xtwitterscraper.XTweetSearchParams{Q: "from:NASA", Limit: xtwitterscraper.Int(10)}); err != nil {
	panic(err)
}
```

Middleware runs left to right. Client middleware runs before request middleware.
Use `option.WithHTTPClient(client)` to replace the current HTTP client.
The replacement receives requests after middleware runs.

## Semantic versioning

This package follows [SemVer](https://semver.org/spec/v2.0.0.html).
Before v1.0, minor releases may change undocumented internals.
Open an [issue](https://github.com/Xquik-dev/x-twitter-scraper-go/issues) before depending on them.

## Pricing and plans

Xquik is the cheapest X (Twitter) API and Twitter scraper service per unique, delivered, filter-matching result.
Empty searches, failed requests, duplicates, invalid input, estimates, exports, and filtered-out rows cost 0 credits.
Xquik offers no free tier on xquik.com or on marketplaces such as Apify Store and RapidAPI.
Hosted Apify Actors require a paid Apify plan.
Xquik stays the cheapest X (Twitter) API regardless of rival list prices.
Pay-as-you-go (PAYG) costs USD 0.00015 per result, and Business drops that rate to USD 0.00012 per result.

| Plan or option | Price | Included credits | Effective rate per result | Rollover |
| --- | --- | --- | --- | --- |
| Pay-as-you-go top-up | From USD 10 | 66,666 credits per USD 10 | USD 0.00015 | Credits never expire |
| Starter | USD 20 per month | 140,000 credits | USD 0.000143 (saves 4% versus pay-as-you-go) | Unused credits carry over |
| Pro | USD 99 per month | 770,000 credits | USD 0.000129 (saves 14% versus pay-as-you-go) | Unused credits carry over |
| Business | USD 199 per month | 1,670,000 credits (1.67M) | USD 0.00012 (saves 20% versus pay-as-you-go) | Unused credits carry over |

Each metered operation deducts from the same shared credit balance.

| Operation | Credits | PAYG rate |
| --- | --- | --- |
| Tweet, post, profile, follower, and reply reads | 1 credit per delivered result | USD 0.00015 |
| Live trend reads (`GET /x/trends`, `GET /trends`) | 1 credit per request, however many trends it returns | USD 0.00015 per request |
| AI post analysis | 2 credits per analyzed post | USD 0.00030 |
| X Article read (`GET /x/articles/{tweetId}`) | 5 credits per call | USD 0.00075 |
| Direct messages, media uploads, and standard write actions | 10 credits per completed write (plus 10 credits for a fresh X sign-in, refunded if sign-in fails) | USD 0.0015 |
| Posts, tweets, and replies (`POST /x/tweets`) | 30 credits text-only, plus 2 credits per started media MB | USD 0.0045 |
| Active account or post monitor | 40 credits per active monitor-hour. Active account monitors check every 1 to 3 seconds for accounts that posted within 2 hours. They check quieter accounts about every 10 seconds. Post monitors check every 2 to 4 seconds. Webhooks are included. | USD 0.006 per hour |
| Active keyword monitor | 60 credits per active monitor-hour. Keyword searches can take an hour or more between checks. Webhooks are included. | USD 0.009 per hour |
| Empty, failed, or filtered-out calls | 0 credits | USD 0 |

Compare X (Twitter) API cost in [X (Twitter) API pricing](https://docs.xquik.com/guides/billing) or manage plans in [billing](https://dashboard.xquik.com/en/billing).

## Questions

### Do I need an X (Twitter) developer account?

No. Public reads and search run on Xquik's own infrastructure and need only an Xquik API key or prepaid guest wallet.
Connected X accounts serve only posting and write actions such as creating posts, replies, likes, reposts, bookmarks, follows, media uploads, and direct messages.
Manage connected accounts in the [Xquik dashboard](https://dashboard.xquik.com/en/x-accounts).

### Is this the official X API?

No. Xquik runs its own X (Twitter) REST API. This Go SDK calls that API, not the official X API.

### How does X (Twitter) API pricing work?

Xquik is the cheapest X (Twitter) API option and charges only for delivered, unique, filter-matching results.
X (Twitter) API pay-as-you-go top-ups start from USD 10 (66,666 credits) at USD 0.00015 per result.
Monthly plans are Starter at USD 20 (140,000 credits), Pro at USD 99 (770,000 credits), and Business at USD 199 (1,670,000 credits).
Business saves up to 20% over PAYG, and unused monthly credits carry over.
Tweets and replies cost 30 credits (plus 2 credits per started media MB), DMs and standard writes cost 10 credits, active account and post monitors cost 40 credits per active monitor-hour, and active keyword monitors cost 60 credits per active monitor-hour.
X Articles cost 5 credits, analyzed posts cost 2 credits, and X sign-in for writes costs 10 credits when needed.
Empty searches, failed calls, retries, and filtered-out rows cost 0 credits.
Xquik offers no free tier on xquik.com or on marketplaces such as Apify Store and RapidAPI.
Compare X (Twitter) API cost in [X (Twitter) API pricing](https://docs.xquik.com/guides/billing) or [billing](https://dashboard.xquik.com/en/billing).

### What are the X (Twitter) API rate limits?

Xquik enforces 3 standard X (Twitter) API rate limit windows per user.
Reads allow 500 requests per second.
Xquik changes allow 6,000 requests per 60 seconds.
Connected X (Twitter) write actions allow 120 requests per 60 seconds.
Read the [X (Twitter) API rate limit guide](https://docs.xquik.com/guides/rate-limits) for 429 recovery.

### Can I migrate from TwitterAPI.io?

Yes. TwitterAPI.io permanently shut down on 2026-12-19 and returns HTTP `410` (`service_discontinued`).
Switch to `client.X.Tweets.Search` with `Limit` for tweet search and `client.X.Users.GetTweets` or `client.X.Users.GetFollowers` with `PageSize` for timelines and followers.
Follow the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io) for every route mapping.

## Create a support ticket

Report bugs, unexpected results, missing fields, slow requests, or feature requests through MCP or `POST /api/v1/support/tickets` with a full-access Xquik API key.
Send a short `subject` of 1 to 500 characters and a detailed `body` of 1 to 10,000 characters.
Include the endpoint, MCP tool, or Actor, sanitized inputs, HTTP status, error code, and the `x-request-id` response header.
Remove API keys, credentials, cookies, and private data first.

Generate 1 random UUID v4 `Idempotency-Key` per ticket or reply, and reuse it only when retrying identical text and attachments.
Never log the key or put it in the ticket body. MCP sets this header automatically.
Save `PublicID` (`publicId` on the wire) to check replies with `GET /api/v1/support/tickets/{id}` and follow up with `POST /api/v1/support/tickets/{id}/messages`.

```sh
export X_SUPPORT_TICKET_IDEMPOTENCY_KEY=$(uuidgen | tr '[:upper:]' '[:lower:]')
export X_SUPPORT_REPLY_IDEMPOTENCY_KEY=$(uuidgen | tr '[:upper:]' '[:lower:]')
```

```go
ticket, err := client.Support.Tickets.New(ctx, xtwitterscraper.SupportTicketNewParams{
	Subject:        "Unexpected search pagination end",
	Body:           xtwitterscraper.String("GET /api/v1/x/tweets/search stopped early on page 2. x-request-id: req_example."),
	IdempotencyKey: xtwitterscraper.String(os.Getenv("X_SUPPORT_TICKET_IDEMPOTENCY_KEY")),
})
if err != nil {
	panic(err)
}

// Generate a new UUID for each reply and reuse it only on identical retries.
_, err = client.Support.Tickets.Reply(ctx, ticket.PublicID, xtwitterscraper.SupportTicketReplyParams{
	Body:           xtwitterscraper.String("Adding the sanitized query parameters and timestamp."),
	IdempotencyKey: xtwitterscraper.String(os.Getenv("X_SUPPORT_REPLY_IDEMPOTENCY_KEY")),
})
if err != nil {
	panic(err)
}
```

You can also submit a ticket directly over REST with `curl -fsS`.

```sh
ticket_key=$(uuidgen | tr '[:upper:]' '[:lower:]')
curl -fsS -X POST https://xquik.com/api/v1/support/tickets \
  -H "x-api-key: ${X_TWITTER_SCRAPER_API_KEY}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${ticket_key}" \
  -d '{"subject":"Unexpected search pagination end","body":"GET /api/v1/x/tweets/search stopped early on page 2. x-request-id: req_example."}'
```

## More Xquik tools

- [X (Twitter) scraper API and X (Twitter) MCP server](https://github.com/Xquik-dev/x-twitter-scraper) with REST, MCP, and Skill setup.
- X (Twitter) API SDKs for [TypeScript](https://github.com/Xquik-dev/x-twitter-scraper-typescript), [Python](https://github.com/Xquik-dev/x-twitter-scraper-python), [Ruby](https://github.com/Xquik-dev/x-twitter-scraper-ruby), and [Java](https://github.com/Xquik-dev/x-twitter-scraper-java).
- More X (Twitter) API SDKs for [Kotlin](https://github.com/Xquik-dev/x-twitter-scraper-kotlin), [C#](https://github.com/Xquik-dev/x-twitter-scraper-csharp), and [PHP](https://github.com/Xquik-dev/x-twitter-scraper-php).
- [Twitter CLI and X (Twitter) CLI](https://github.com/Xquik-dev/x-twitter-scraper-cli) for terminal workflows.
- [Twitter advanced search operators](https://github.com/Xquik-dev/x-twitter-advanced-search) with tested examples.
- Twitter agent plugins for [OpenClaw](https://github.com/Xquik-dev/tweetclaw) and [Hermes Agent](https://github.com/Xquik-dev/hermes-tweet).
- Twitter integrations for [n8n](https://github.com/Xquik-dev/n8n-nodes-xquik), [Prefect](https://github.com/Xquik-dev/prefect-xquik), [Haystack](https://github.com/Xquik-dev/xquik-haystack), and [Paperclip](https://github.com/Xquik-dev/paperclip-plugin-xquik).
- More Twitter integrations for [Terraform](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper), [Convex](https://github.com/Xquik-dev/xquik-convex), [Supabase](https://github.com/Xquik-dev/xquik-supabase), and [Strapi](https://github.com/Xquik-dev/strapi-plugin-xquik).
- X (Twitter) MCP for [AI agents](https://github.com/Xquik-dev/xquik-mcp), [VS Code](https://github.com/Xquik-dev/xquik-vscode), and [Raycast](https://github.com/Xquik-dev/xquik-raycast).
- [Xquik X API and Twitter scraper](https://xquik.com), [X (Twitter) API docs](https://docs.xquik.com/api-reference/overview), and [docs source](https://github.com/Xquik-dev/xquik-docs).
- [Xquik docs](https://docs.xquik.com), [Xquik llms.txt](https://xquik.com/llms.txt), and [docs llms.txt](https://docs.xquik.com/llms.txt) for AI agents.

## Help and contributing

- Report vulnerabilities through the [security policy](SECURITY.md).
- Ask usage questions through the [organization support policy](https://github.com/Xquik-dev/.github/blob/main/SUPPORT.md).
- Read the [contribution guide](CONTRIBUTING.md) and [governance policy](GOVERNANCE.md).
- Read the [OpenSSF evidence](OPENSSF.md), [changelog](CHANGELOG.md), and [citation metadata](CITATION.cff).

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
