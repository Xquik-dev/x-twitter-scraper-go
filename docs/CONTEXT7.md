# Context7 guide

Install, authenticate, and send your first Xquik request from Go.
Use this Go Twitter API, Go X (Twitter) data API, and Golang Twitter scraper SDK to scrape tweets and posts.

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

Public reads and search run on Xquik's own infrastructure with an Xquik API key or prepaid guest wallet and no connected X account.
For prepaid accountless access from USD 10 to USD 250 with no signup, generate a UUID v4 `Idempotency-Key` with `uuidgen` and pass the returned guest key through `option.WithAPIKey` per the [Guest Wallets guide](https://docs.xquik.com/guides/guest-wallets).
For per-call HTTP 402 reads with Tempo USDC on the 21 fixed-price `x-payment-info` GET routes only (excluding search and timelines), follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart).
Connected X accounts serve only posting and write actions such as creating posts, replies, likes, reposts, bookmarks, follows, media uploads, and direct messages.
Manage connected accounts at [dashboard.xquik.com/en/x-accounts](https://dashboard.xquik.com/en/x-accounts).
For AI agent workflows, connect to the remote MCP server at `https://xquik.com/mcp` per the [MCP guide](https://docs.xquik.com/mcp/overview).
Migrating from TwitterAPI.io (discontinued 2026-12-19)? Follow the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io).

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
	if tweet.JSON.Author.Valid() {
		fmt.Printf("@%s: %s\n", tweet.Author.Username, tweet.Text)
	} else {
		fmt.Println(tweet.Text)
	}
}
```

## Common workflows

| Workflow | SDK entry point |
| --- | --- |
| Tweet search | `client.X.Tweets.Search` |
| Tweet lookup | `client.X.Tweets.Get` |
| Tweet replies | `client.X.Tweets.GetReplies` |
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
| Live trends | `client.X.GetTrends` |
| Regional trends | `client.Trends.List` |
| Support tickets | `client.Support.Tickets.New` |

Use `api.md` for methods and [pkg.go.dev](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go) for type signatures.

## Pricing and rate limits

Xquik is the cheapest X (Twitter) API and charges only for delivered, unique, filter-matching results.
Pay-as-you-go X (Twitter) API top-ups start from USD 10 (66,666 credits) at USD 0.00015 per result, and top-up credits never expire.
Monthly Starter costs USD 20 for 140,000 credits at USD 0.000143 per result and saves 4% versus pay-as-you-go.
Pro costs USD 99 for 770,000 credits at USD 0.000129 per result and saves 14% versus pay-as-you-go.
Business costs USD 199 for 1,670,000 credits at USD 0.00012 per result and saves 20% versus pay-as-you-go.
Unused monthly credits carry over.
Most reads cost 1 credit per delivered result, live trend reads cost 1 credit per request, analyzed posts cost 2 credits, and X Articles cost 5 credits.
Tweets and replies cost 30 credits (plus 2 credits per started media MB), DMs and standard writes cost 10 credits, and X sign-in for writes costs 10 credits when needed.
Active account and post monitors cost 40 credits per active monitor-hour, and active keyword monitors cost 60 credits per active monitor-hour, with events and webhooks included.
Active account monitors check every 1 to 3 seconds for accounts that posted within 2 hours.
They check quieter accounts about every 10 seconds.
Tweet monitors check every 2 to 4 seconds, and keyword searches can take an hour or more between checks.
Empty searches, failed requests, and filtered-out rows cost 0 credits.
Xquik offers no free tier on xquik.com or on marketplaces such as Apify Store and RapidAPI.
Compare X (Twitter) API pricing in the [billing guide](https://docs.xquik.com/guides/billing) or [billing dashboard](https://dashboard.xquik.com/en/billing).

Report bugs or request features through MCP or `POST /api/v1/support/tickets` (`client.Support.Tickets.New` and `client.Support.Tickets.Reply`) using 1 random UUID v4 `Idempotency-Key` per ticket or reply, reused only on identical retries. Check replies with `GET /api/v1/support/tickets/{id}` and follow up with `POST /api/v1/support/tickets/{id}/messages`.

Xquik enforces 3 standard X (Twitter) API rate limit windows per user.
Reads allow 500 requests per second.
Xquik changes allow 6,000 requests per 60 seconds.
Connected X (Twitter) write actions allow 120 requests per 60 seconds.
Responses return `RateLimit-Policy`, `RateLimit`, and `Retry-After` on HTTP 429.
Read the [rate limit guide](https://docs.xquik.com/guides/rate-limits) for recovery details.

## Public sources

[GitHub](https://github.com/Xquik-dev/x-twitter-scraper-go) | [Go Reference](https://pkg.go.dev/github.com/Xquik-dev/x-twitter-scraper-go) | [SDK Guide](https://docs.xquik.com/sdks/go) | [REST API](https://docs.xquik.com/api-reference/overview) | [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) | [MPP](https://docs.xquik.com/mpp/quickstart) | [MCP](https://docs.xquik.com/mcp/overview) | [Billing](https://docs.xquik.com/guides/billing) | [Rate limits](https://docs.xquik.com/guides/rate-limits) | [OpenAPI](https://xquik.com/openapi.json) | [Xquik llms.txt](https://xquik.com/llms.txt) | [Docs llms.txt](https://docs.xquik.com/llms.txt) | [Context7](https://context7.com/xquik-dev/x-twitter-scraper-go) | [DeepWiki](https://deepwiki.com/Xquik-dev/x-twitter-scraper-go)

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
