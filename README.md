# X (Twitter) API Golang SDK and scraper by Xquik

Use this typed X (Twitter) API Golang SDK and Golang Twitter scraper (`v0.26.0` on [pkg.go.dev](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go)) as an X (Twitter) API Go client to search tweets and posts, scrape profiles, export followers, stream SSE monitor events, and call 26 write endpoints with `context.Context`.
Public reads need no X developer account and no connected X account. Posting and other writes need a connected X account.
Pay-as-you-go reads cost USD 0.15 per 1,000 delivered results (USD 0.00015 per credit, USD 10 minimum top-up), Business drops that rate to USD 0.120 per 1,000, empty or failed reads cost 0 credits, and there is no free tier.

## Install the Twitter API Go SDK

Requires Go 1.27.5 or later.

```sh
go get 'github.com/Xquik-dev/x-twitter-scraper-go@v0.26.0'
```

## Scrape tweets with the Golang Twitter scraper

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup), create an API key at [dashboard.xquik.com/en/api-keys](https://dashboard.xquik.com/en/api-keys), and export `X_TWITTER_SCRAPER_API_KEY`.
Search accepts X (Twitter) search operators and returns typed Go structs.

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

```text
{Tweets:[{ID:2102761519985332442 Text:Example post Author:{Username:elonmusk} LikeCount:4200}] HasNextPage:true NextCursor:DAACCgACGRElMJcAAA}
```

Read the [Go SDK guide](https://docs.xquik.com/sdks/go), [Go SSE stream monitor guide](https://docs.xquik.com/guides/golang-twitter-sse-stream-monitor-worker), [Go package reference](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go), [API map](api.md), [REST reference](https://docs.xquik.com/api-reference/overview), or [Xquik-dev/x-twitter-scraper](https://github.com/Xquik-dev/x-twitter-scraper) for REST, MCP, Agent Skills, and 27 published of 28 Apify Actors.

## Migrate from TwitterAPI.io or go-twitter in Go

TwitterAPI.io permanently discontinued its API on 2026-12-19 and returns HTTP `410` (`service_discontinued`).
Migrate TwitterAPI.io or `go-twitter` workloads to this typed Golang X (Twitter) API SDK with the same `x-api-key` authentication model and `next_cursor` pagination.
Xquik is the cheapest active TwitterAPI.io alternative at USD 0.00015 per unique, delivered, filter-matching result.
Empty searches, failed reads, and filtered-out rows cost 0 credits.

`client.X.Tweets.Search` accepts `Limit`. Timeline, follower, following, and reply reads such as `client.X.Users.GetTweets`, `client.X.Users.GetFollowers`, `client.X.Users.GetFollowing`, and `client.X.Tweets.GetReplies` accept `PageSize`.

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

searchPage, err := client.X.Tweets.Search(ctx, xtwitterscraper.XTweetSearchParams{
	Q:         "from:NASA",
	QueryType: xtwitterscraper.XTweetSearchParamsQueryTypeLatest,
	Limit:     xtwitterscraper.Int(20),
})
if err != nil {
	panic(err)
}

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

## Common Twitter and X tasks

| Task | REST route | Workflow note |
| --- | --- | --- |
| Search tweets without the X API | `GET /x/tweets/search` | Use keyword or advanced operator queries with `Limit`. |
| Read a single tweet or X Article | `GET /x/tweets/{id}`, `GET /x/articles/{tweetId}` | Works with API key, guest wallet, or direct MPP 402. |
| Read an X profile timeline | `GET /x/users/{id}/tweets` | Pass `PageSize` and `Cursor` to read each page. |
| Scrape Twitter followers | `GET /x/users/{id}/followers` | Pass `PageSize` or use an extraction for complete datasets. |
| Scrape following accounts | `GET /x/users/{id}/following` | Pass `PageSize` or use an extraction for complete datasets. |
| Read tweet replies or threads | `GET /x/tweets/{id}/replies`, `GET /x/tweets/{id}/thread` | Collect public conversations by post ID. |
| Export large X datasets | `POST /extractions` | Poll status, then download CSV, HTML, JSON, Markdown, PDF, TXT, or XLSX results. |
| Download or upload media | `/x/media/*` | Use typed file helpers. Uploads require a connected X account and `IdempotencyKey`. |
| Monitor an account or keyword | `POST /monitors`, `POST /monitors/keywords` | Deliver events through [signed HMAC webhooks](https://docs.xquik.com/webhooks/overview) or SSE streams. |
| Post or reply | `POST /x/tweets` | Requires a connected X account and `IdempotencyKey` (30 credits). |
| Send a direct message | `POST /x/dm/{userId}` | Requires a connected X account and `IdempotencyKey` (10 credits). |

## Demo and benchmarks

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)

[Watch Framer build a tweet ticker with Xquik, from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.00015 per tweet. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.000173 per tweet. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

<!-- trust:win:end -->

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

## Remote MCP, guest wallets, and direct MPP

### Remote MCP for AI agents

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

Codex CLI 0.147.0 and later connect to `https://xquik.com/mcp` with Xquik OAuth 2.1. Older Codex CLI builds can export `XQUIK_API_KEY` as a fallback.

```sh
export XQUIK_API_KEY="xq_your_api_key_here"
codex mcp add xquik --url https://xquik.com/mcp --bearer-token-env-var XQUIK_API_KEY
```

Follow the [MCP guide](https://docs.xquik.com/mcp/overview) for Cursor and Windsurf setup.
Use `https://xquik.com/mcp?app=claude` for Claude OAuth 2.1, `https://xquik.com/mcp?app=chatgpt` for ChatGPT OAuth 2.1, and `https://docs.xquik.com/mcp` for public docs search.
Build on the [OpenAPI spec](https://xquik.com/openapi.json) and [webhooks overview](https://docs.xquik.com/webhooks/overview).
AI coding tools can read this SDK through [Context7](https://context7.com/xquik-dev/x-twitter-scraper-go), [Xquik llms.txt](https://xquik.com/llms.txt), and [docs llms.txt](https://docs.xquik.com/llms.txt).

### Prepaid guest wallets

Prepaid [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) fund USD 10 to USD 250 with no signup or Xquik account and cover eligible public reads and AI analysis at USD 0.00015 per credit on top-ups.
Confirm the amount with the user before creating a checkout. A `401` or `402` response never starts a checkout.
Store both the returned `APIKey` and the creation UUID v4 `Idempotency-Key` in a secret manager, and share only `CheckoutURL` with the user.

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
Keep guest keys and creation `Idempotency-Key` values out of source code, URLs, and logs. No email recovery exists, and exact replay with the original `Idempotency-Key` is the only way to recover the initial key.

### Direct MPP HTTP 402 (21 fixed-price GET routes)

Direct [Machine Payments Protocol (MPP)](https://docs.xquik.com/mpp/machine-payments-protocol) calls pay per request over HTTP 402 with Tempo USDC (`charge` intent) and need no account or API key.
Direct MPP covers only the 21 fixed-price `GET` routes marked with `x-payment-info` in [`https://xquik.com/openapi.json`](https://xquik.com/openapi.json).

| Group | Direct MPP `GET` routes (21 total) | Price per call |
| --- | --- | --- |
| Tweets (3) | `/x/tweets/{id}`, `/x/tweets/{id}/translation`, `/x/tweets/{id}/embed` | USD 0.00015 |
| Articles (1) | `/x/articles/{tweetId}` | USD 0.00075 |
| Users, follows, and trends (4) | `/x/users/{id}`, `/x/followers/check`, `/x/trends`, `/trends` | USD 0.00015 |
| Communities, lists, broadcasts, and Spaces (6) | `/x/communities/{id}/info`, `/x/communities/{id}/analytics`, `/x/lists/{id}`, `/x/broadcasts/{id}`, `/x/spaces/{id}`, `/x/spaces/{id}/replay` | USD 0.00015 |
| Sports games (7) | `/x/sports/{league}/games`, `/x/sports/{league}/games/{id}`, `/x/sports/{league}/games/{id}/audience`, `/x/sports/{league}/games/{id}/box-score`, `/x/sports/{league}/games/{id}/plays`, `/x/sports/{league}/games/{id}/roster`, `/x/sports/{league}/games/{id}/player-props` | USD 0.00015 |

Direct MPP never covers `GET /x/tweets/search`, user timelines, replies, followers, writes, monitors, webhooks, or extractions. Follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart) for Tempo USDC setup.

## Usage

See [api.md](api.md) for the complete API.

### Request fields and field projection

Request structs follow Go's [`omitzero`](https://tip.golang.org/doc/go1.24#encodingjsonpkgencodingjson) semantics.
Fields tagged <code>\`api:"required"\`</code> serialize even when zero. Optional scalars use `param.Opt[T]` with helpers like `xtwitterscraper.String`, `param.Null[T]()`, `param.NullStruct[T]()`, `param.IsOmitted(any)`, and `param.Override[T](value)`.

```go
params := xtwitterscraper.XTweetSearchParams{
	Q:                "from:NASA",
	Limit:            xtwitterscraper.Int(10),
	BlueVerifiedOnly: xtwitterscraper.Bool(false),
}
fmt.Println(param.IsOmitted(params.AdvancedQuery)) // true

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

### Response objects and unions

Response fields use value types, and each struct's `JSON` field records `.Valid()`, `.Raw()`, `respjson.Null`, `respjson.Omitted`, and `JSON.ExtraFields`.
Response unions flatten variant fields and expose `.AsFooVariant()` or `.AsAny()`.

```go
raw := `{"id": "1", "text": "Launch day.", "likeCount": 1200, "communityId": null, "source": "web"}`
var tweet xtwitterscraper.SearchTweet
if err := json.Unmarshal([]byte(raw), &tweet); err != nil {
	panic(err)
}
fmt.Println(tweet.LikeCount, tweet.JSON.CommunityID.Raw() == respjson.Null, tweet.JSON.ExtraFields["source"].Raw())
```

```go
raw := `{"id": "xatt_1", "object": "x_account_connection_attempt", "status": "failed", "error": "Wrong password."}`
var attempt xtwitterscraper.XAccountConnectionAttemptGetResponseUnion
if err := json.Unmarshal([]byte(raw), &attempt); err != nil {
	panic(err)
}
switch variant := attempt.AsAny().(type) {
case xtwitterscraper.XAccountConnectionAttemptGetResponseFailed:
	fmt.Println(variant.Error)
case xtwitterscraper.XAccountConnectionAttemptGetResponseSuccess:
	fmt.Println(variant.ID)
default:
	fmt.Println("still pending")
}
```

### Pagination and Server-Sent Events

Each list method returns 1 page. Tweet and user lists report `HasNextPage` and `NextCursor`, while account lists report `HasMore` and `NextCursor`.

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

`Events.StreamStreaming` streams monitor events over SSE for up to 30 minutes per connection. Reconnect with `LastEventID` and pass `option.WithRequestTimeout(0)` when a client-level request timeout is configured. Read the [Go SSE monitor worker guide](https://docs.xquik.com/guides/golang-twitter-sse-stream-monitor-worker) for full worker patterns.

```go
lastID := ""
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

### Errors, batch checks, and page budgets

Non-2xx responses return `*xtwitterscraper.Error` with `StatusCode`, `Code()`, `Detail.Reason`, `Detail.NextStep`, `FieldErrors`, and `AllowedFields`.
After `client.X.Tweets.List`, call `page.Skipped()` (or `apiErr.Skipped` when every input fails). On replies, call `hidden, present := reply.HiddenByAuthor()`.
Set `PageBudgetMs` on `client.X.Tweets.ListTop` to bound latency and pass `0` for an immediate answer.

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
	panic(err.Error())
}
```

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

### Timeouts, retries, file uploads, raw responses, and middleware

The default client waits up to 10 minutes for response headers and retries connection errors and HTTP 408, 409, 429, and 5xx responses 2 times with exponential backoff.
Configure `option.WithRequestTimeout`, `option.WithMaxRetries`, `option.WithResponseInto`, `option.WithDebugLog(nil)`, `option.WithHeader`, `option.WithQuery`, `option.WithJSONSet`, `option.WithMiddleware`, and `option.WithHTTPClient`.
See the [full list of request options](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go/option).

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

var rawResp *http.Response
page, err := client.X.Tweets.Search(
	ctx,
	xtwitterscraper.XTweetSearchParams{Q: "from:elonmusk", Limit: xtwitterscraper.Int(10)},
	option.WithRequestTimeout(20*time.Second),
	option.WithMaxRetries(5),
	option.WithResponseInto(&rawResp),
)
if err != nil {
	panic(err)
}
fmt.Println(rawResp.StatusCode, len(page.Tweets))
```

Multipart uploads accept `io.Reader`, `os.File`, or `xtwitterscraper.File(reader, filename, mediaType)` and detect PNG, JPEG, GIF, WebP, AVIF, and MP4 headers automatically.

```go
_, err = client.X.Media.Upload(context.TODO(), xtwitterscraper.XMediaUploadParams{
	Account:        "@elonmusk",
	File:           xtwitterscraper.File(bytes.NewReader(image), "logo.png", "image/png"),
	IdempotencyKey: os.Getenv("X_WRITE_IDEMPOTENCY_KEY"),
})
```

For undocumented endpoints, call `client.Get`, `client.Post`, or another HTTP verb directly while keeping client options and middleware.

```go
logger := func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	start := time.Now()
	res, err := next(req)
	fmt.Println(req.Method, req.URL.Path, time.Since(start))
	return res, err
}

client := xtwitterscraper.NewClient(option.WithMiddleware(logger))
```

## Verify a release

Go checks every module download against the public checksum database. Inspect `Origin.Hash` for the tagged commit.

```sh
go mod download -json github.com/Xquik-dev/x-twitter-scraper-go@v0.26.0
```

Releases through `v0.18.1` also attach a signed source archive verifiable with `gh attestation verify`.
This package follows [SemVer](https://semver.org/spec/v2.0.0.html), and pre-v1 minor releases may change undocumented internals. Open an [issue](https://github.com/Xquik-dev/x-twitter-scraper-go/issues) before depending on them.

## Pricing and plans

Xquik is the cheapest X (Twitter) API and Twitter scraper service per unique, delivered, filter-matching result.
Empty searches, failed reads, duplicates, invalid input, estimates, exports in all 7 formats (CSV, HTML, JSON, Markdown, PDF, TXT, and XLSX), and filtered-out rows cost 0 credits.
Xquik offers no free tier on xquik.com or on marketplaces such as Apify Store and RapidAPI, and hosted Apify Actors require a paid Apify plan.

| Plan or option | Price | Included credits | Effective rate per result | Rollover |
| --- | --- | --- | --- | --- |
| Pay-as-you-go top-up | From USD 10 | 66,666 credits per USD 10 | USD 0.00015 (USD 0.15 per 1,000) | Credits never expire |
| Starter | USD 20 per month | 140,000 credits | USD 0.000143 (USD 0.143 per 1,000, saves 4% versus PAYG) | Unused credits carry over |
| Pro | USD 99 per month | 770,000 credits | USD 0.000129 (USD 0.129 per 1,000, saves 14% versus PAYG) | Unused credits carry over |
| Business | USD 199 per month | 1,670,000 credits (1.67M) | USD 0.00012 (USD 0.120 per 1,000, saves 20% versus PAYG) | Unused credits carry over |
| Bank transfer | Over USD 1,000 | 10,000,000+ credits | USD 0.00010 (USD 0.10 per 1,000, saves 33% versus PAYG) | Credits never expire |

On 2026-12-07, the official X API listed USD 0.005 per post read and USD 0.01 per user read.
Each metered operation deducts from the same shared credit balance.

| Operation | Credits | PAYG rate |
| --- | --- | --- |
| Tweet, post, profile, follower, and reply reads | 1 credit per delivered result | USD 0.00015 |
| Live trend reads (`GET /x/trends`, `GET /trends`) | 1 credit per request, however many trends it returns | USD 0.00015 per request |
| AI post analysis | 2 credits per analyzed post | USD 0.00030 |
| X Article read (`GET /x/articles/{tweetId}`) | 5 credits per call | USD 0.00075 |
| Direct messages, media uploads, and standard writes (26 write endpoints) | 10 credits per completed write. Pending or failed writes cost 0 credits. When a write needs a fresh X sign-in, each sign-in costs 10 credits (up to 2 per write). Failed sign-ins are refunded, while a completed sign-in stays charged in `signInCredits` even if X refuses the write. | USD 0.0015 |
| Posts, tweets, and replies (`POST /x/tweets`) | 30 credits text-only, plus 2 credits per started media MB | USD 0.0045 |
| Active account or post monitor | Flat 40 credits per active monitor-hour (960 credits a day, regardless of monitor count). Active account monitors check every 1 to 3 seconds for accounts that posted within 2 hours and about every 10 seconds for quieter accounts, and post monitors check every 2 to 4 seconds. Checks, stored events, SSE, and signed webhooks are included. | USD 0.0060 per hour (USD 0.144 a day PAYG, USD 0.0048 per hour on Business) |
| Active keyword monitor | Flat 60 credits per active monitor-hour (1,440 credits a day, regardless of monitor count). Keyword searches can take an hour or more between checks. Checks, stored events, SSE, and signed webhooks are included. | USD 0.0090 per hour (USD 0.216 a day PAYG, USD 0.0072 per hour on Business) |
| Empty, failed, or filtered-out reads | 0 credits | USD 0 |

Standard rate limits allow 500 reads per second, 6,000 Xquik changes per 60 seconds, and 120 connected X write actions per 60 seconds (follow and remove-follower actions cap at 20 per minute and 400 per day).
Read [X (Twitter) API billing](https://docs.xquik.com/guides/billing), [rate limits](https://docs.xquik.com/guides/rate-limits), or [dashboard billing](https://dashboard.xquik.com/en/billing).

## Questions

### Do I need an X (Twitter) developer account?

No. Public reads need only an Xquik API key or a prepaid guest wallet.
Posting and other writes need a connected X account.
Manage connected accounts in the [Xquik dashboard](https://dashboard.xquik.com/en/x-accounts).

### What Go version and dependencies does this SDK require?

The module requires Go 1.27.5 or later (`go get 'github.com/Xquik-dev/x-twitter-scraper-go@v0.26.0'`).
It uses the standard `net/http` client with `context.Context` on every call and exposes typed structs, `param.Opt[T]` helpers, SSE streaming, and middleware options.

### How does X (Twitter) API pricing and zero-credit failed reads work?

Pay-as-you-go top-ups start from USD 10 (66,666 credits) at USD 0.15 per 1,000 results (USD 0.00015 each), Business lowers reads to USD 0.120 per 1,000 (USD 199 for 1,670,000 credits) with credit rollover, and bank transfers over USD 1,000 cost USD 0.10 per 1,000.
Empty searches, exports in all 7 formats, and failed reads cost 0 credits. Pending or failed write actions cost 0 credits, while a completed X sign-in before a failed write stays charged in `signInCredits` (10 credits per sign-in, up to 2, failed sign-ins refunded). No free tier is offered.

### How do I migrate from TwitterAPI.io or go-twitter in Go?

TwitterAPI.io permanently shut down on 2026-12-19 and returns HTTP `410` (`service_discontinued`), while `go-twitter` wraps official X API v2 credentials.
Switch to `client.X.Tweets.Search` with `Limit` for search and `client.X.Users.GetTweets` or `client.X.Users.GetFollowers` with `PageSize` and `NextCursor` pagination, using your Xquik API key in `X_TWITTER_SCRAPER_API_KEY`.
Read the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io) or [X API migration guide](https://docs.xquik.com/alternatives/x-api).

## Create a support ticket

Report bugs, unexpected results, missing fields, slow requests, or feature requests through MCP or `POST /api/v1/support/tickets` with a full-access Xquik API key after user approval.
Include the endpoint, MCP tool, or Actor, sanitized inputs, HTTP status, error code, and `x-request-id`. Remove API keys, credentials, cookies, and private data first.
Generate 1 random UUID v4 `Idempotency-Key` per ticket or reply, and reuse it only on identical retries.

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

_, err = client.Support.Tickets.Reply(ctx, ticket.PublicID, xtwitterscraper.SupportTicketReplyParams{
	Body:           xtwitterscraper.String("Adding the sanitized query parameters and timestamp."),
	IdempotencyKey: xtwitterscraper.String(os.Getenv("X_SUPPORT_REPLY_IDEMPOTENCY_KEY")),
})
if err != nil {
	panic(err)
}
```

## More Xquik tools

- [X (Twitter) scraper API and X (Twitter) MCP server](https://github.com/Xquik-dev/x-twitter-scraper) with REST, MCP, Agent Skills, and 27 published of 28 Apify Actors.
- X (Twitter) API SDKs for [TypeScript](https://github.com/Xquik-dev/x-twitter-scraper-typescript), [Python](https://github.com/Xquik-dev/x-twitter-scraper-python), [Ruby](https://github.com/Xquik-dev/x-twitter-scraper-ruby), [Java](https://github.com/Xquik-dev/x-twitter-scraper-java), [Kotlin](https://github.com/Xquik-dev/x-twitter-scraper-kotlin), [C#](https://github.com/Xquik-dev/x-twitter-scraper-csharp), and [PHP](https://github.com/Xquik-dev/x-twitter-scraper-php).
- [Twitter CLI and X (Twitter) CLI](https://github.com/Xquik-dev/x-twitter-scraper-cli) and [Twitter advanced search operators](https://github.com/Xquik-dev/x-twitter-advanced-search).
- Agent plugins for [OpenClaw](https://github.com/Xquik-dev/tweetclaw) and [Hermes Agent](https://github.com/Xquik-dev/hermes-tweet).
- Integrations for [n8n](https://github.com/Xquik-dev/n8n-nodes-xquik), [Prefect](https://github.com/Xquik-dev/prefect-xquik), [Haystack](https://github.com/Xquik-dev/xquik-haystack), [Paperclip](https://github.com/Xquik-dev/paperclip-plugin-xquik), [Terraform](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper), [Convex](https://github.com/Xquik-dev/xquik-convex), [Supabase](https://github.com/Xquik-dev/xquik-supabase), and [Strapi](https://github.com/Xquik-dev/strapi-plugin-xquik).
- X (Twitter) MCP for [AI agents](https://github.com/Xquik-dev/x-twitter-mcp), [VS Code](https://github.com/Xquik-dev/xquik-vscode), and [Raycast](https://github.com/Xquik-dev/xquik-raycast).
- [Xquik](https://xquik.com), [Xquik docs](https://docs.xquik.com), [docs source](https://github.com/Xquik-dev/xquik-docs), [Xquik llms.txt](https://xquik.com/llms.txt), and [docs llms.txt](https://docs.xquik.com/llms.txt).

## Help and contributing

- Report vulnerabilities through the [security policy](SECURITY.md).
- Ask usage questions through the [organization support policy](https://github.com/Xquik-dev/.github/blob/main/SUPPORT.md).
- Read the [contribution guide](CONTRIBUTING.md), [governance policy](GOVERNANCE.md), [OpenSSF evidence](OPENSSF.md), [changelog](CHANGELOG.md), and [citation metadata](CITATION.cff).

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
