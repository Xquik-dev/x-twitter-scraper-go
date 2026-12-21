# Context7 Guide

Install, authenticate, and send your first Xquik request from Go.
Use this Go X (Twitter) data API and Golang Twitter scraper SDK to scrape tweets.

## Install

```sh
go get github.com/Xquik-dev/x-twitter-scraper-go@latest
```

Use Go 1.27.5 or newer.

Import the SDK as `xtwitterscraper`.

```go
import (
	xtwitterscraper "github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)
```

## Authenticate

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an X (Twitter) API key at [dashboard.xquik.com](https://dashboard.xquik.com/en/api-keys).
Set that API key in the process environment.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Create a client.

```go
client := xtwitterscraper.NewClient(
	option.WithAPIKey(os.Getenv("X_TWITTER_SCRAPER_API_KEY")),
)
```

Keep API keys, bearer tokens, webhook secrets, user credentials, and local runtime secrets private. Never put them in source files or examples. Never commit, log, or post them in issues.

Public reads need only an Xquik API key and no connected X account.
For prepaid accountless access from $10 with no signup, pass `option.WithBearerToken` per the [Guest Wallets guide](https://docs.xquik.com/guides/guest-wallets).
For per-call HTTP 402 reads with Tempo USDC, follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart).
Writes and private reads require a connected X account.
Private reads include bookmarks, notifications, home timeline, and DM history.
Manage connected accounts at [dashboard.xquik.com/en/x-accounts](https://dashboard.xquik.com/en/x-accounts).

## First request

Search recent tweets with X query operators.

```go
paginatedTweets, err := client.X.Tweets.Search(context.TODO(), xtwitterscraper.XTweetSearchParams{
	Q:     "from:elonmusk",
	Limit: xtwitterscraper.Int(10),
})
if err != nil {
	panic(err)
}

for _, tweet := range paginatedTweets.Tweets {
	fmt.Printf("@%s: %s\n", tweet.Author.Username, tweet.Text)
}
```

## Common workflows

| Workflow | SDK entry point |
| --- | --- |
| Tweet search | `client.X.Tweets.Search` |
| Tweet lookup | `client.X.Tweets.Get` |
| User lookup | `client.X.Users.Get` |
| User search | `client.X.Users.GetSearch` |
| Follower export | `client.X.Users.GetFollowers` |
| Following export | `client.X.Users.GetFollowing` |
| Media upload | `client.X.Media.Upload` |
| Media download | `client.X.Media.Download` |
| Account monitoring | `client.Monitors.New` |
| Monitor events | `client.Events.List` |
| HMAC webhooks | `client.Webhooks.New` |
| Giveaway draws | `client.Draws.Run` |
| Bulk extractions | `client.Extractions.Run` |
| Regional trends | `client.Trends.List` |

Use `api.md` for methods and [pkg.go.dev](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go) for type signatures.

## Pricing and rate limits

Xquik charges only for delivered, unique, filter-matching results.
Monthly plans start from $20, with up to 20% volume discounts.
Pay-as-you-go X (Twitter) API top-ups start from a $10 minimum.
Most reads cost 1 credit, or $0.00015 on top-ups.
Articles cost 5 credits, and analyzed posts cost 2 credits.
Active monitors cost 30 credits per active monitor-hour, events and webhooks included.
X sign-in costs 10 credits.
Compare X (Twitter) API pricing in the [billing guide](https://docs.xquik.com/guides/billing) or [billing dashboard](https://dashboard.xquik.com/en/billing).

Xquik enforces 3 standard X (Twitter) API rate limit windows per user.
Reads allow 500 requests per second.
Xquik changes allow 6,000 requests per 60 seconds.
Connected X (Twitter) actions allow 120 requests per 60 seconds.
Responses return `RateLimit-Policy`, `RateLimit`, and `Retry-After` on HTTP 429.
Read the [rate limit guide](https://docs.xquik.com/guides/rate-limits) for recovery details.

## Public sources

[GitHub](https://github.com/Xquik-dev/x-twitter-scraper-go) | [Go Reference](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go) | [SDK Guide](https://docs.xquik.com/sdks/go) | [REST API](https://docs.xquik.com/api-reference/overview) | [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) | [MPP](https://docs.xquik.com/mpp/quickstart) | [MCP](https://docs.xquik.com/mcp/overview) | [Billing](https://docs.xquik.com/guides/billing) | [Rate limits](https://docs.xquik.com/guides/rate-limits) | [OpenAPI](https://xquik.com/openapi.json) | [Xquik llms.txt](https://xquik.com/llms.txt) | [Docs llms.txt](https://docs.xquik.com/llms.txt) | [Context7](https://context7.com/xquik-dev/x-twitter-scraper-go) | [DeepWiki](https://deepwiki.com/Xquik-dev/x-twitter-scraper-go)

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
