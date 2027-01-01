# Gainflow Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/gainflow-ai/gainflow-go.svg)](https://pkg.go.dev/github.com/gainflow-ai/gainflow-go)
[![CI](https://github.com/gainflow-ai/gainflow-go/actions/workflows/ci.yml/badge.svg)](https://github.com/gainflow-ai/gainflow-go/actions/workflows/ci.yml)

The official Go client for the [Gainflow API](https://docs.gainflow.ai): read any public web page, PDF or YouTube video (with full spoken transcript and timestamps at 1 credit) as clean Markdown or JSON, search the web, map and crawl sites, read thousands of URLs in a batch, look up brand kits with KYB audits, and watch pages for changes with alerts by webhook, e-mail, Slack or Telegram.

- One `*gainflow.Client`, safe for concurrent use, with every method taking a `context.Context` first.
- Reads `GAINFLOW_API_KEY` from the environment.
- Retries transient failures (408, 429, 502, 503, 504 and network errors) with exponential backoff.
- Returns one typed error, `*gainflow.Error`, with the status, code and request ID.
- No dependencies outside the Go standard library. Go 1.22 or newer.

## Install

```bash
go get github.com/gainflow-ai/gainflow-go
```

Create an API key in the [Gainflow console](https://app.gainflow.ai/api-keys) and export it:

```bash
export GAINFLOW_API_KEY="gf_live_..."
```

## First call

```go
package main

import (
	"context"
	"fmt"
	"log"

	gainflow "github.com/gainflow-ai/gainflow-go"
)

func main() {
	gf, err := gainflow.NewClient() // reads GAINFLOW_API_KEY
	if err != nil {
		log.Fatal(err)
	}

	page, err := gf.Scrape(context.Background(), &gainflow.ScrapeRequest{
		URL:   "https://gainflow.ai/pricing",
		Parse: map[string]string{"plans": "h3"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(page.Data.Title)
	fmt.Println(page.Data.Parsed["plans"], page.Meta.CreditsUsed)
}
```

## Client options

```go
gf, err := gainflow.NewClient(
	gainflow.WithAPIKey("gf_live_..."),               // default: GAINFLOW_API_KEY
	gainflow.WithKeyless(),                           // anonymous trial for Scrape / Search (no key needed)
	gainflow.WithBaseURL("https://api.gainflow.ai"),  // default: GAINFLOW_BASE_URL
	gainflow.WithTimeout(80*time.Second),             // per attempt
	gainflow.WithMaxRetries(2),                       // 0 to 5
	gainflow.WithHTTPClient(&http.Client{}),          // bring your own client
	gainflow.WithUserAgent("my-app/1.0"),
)
```

Limit a whole call, retries included, with a context deadline.

## Methods

Request structs use the API's field names in Go style (`OnlyMainContent` for `only_main_content`). Optional fields whose zero value means something are pointers: `MaxAgeSec: gainflow.Ptr(0)` asks for a fresh copy of the page.

`Proxy` picks how pages are fetched on scrapes, crawls, batches and monitors: left empty it is `auto`, which moves to a full browser only when a page needs it (2 credits for such a page); `gainflow.ProxyBasic` never does and `gainflow.ProxyStealth` starts there.

`ChangeTracking` on a scrape or a batch compares each page with your last read of it, at no extra credits:

```go
page, err := gf.Scrape(ctx, &gainflow.ScrapeRequest{URL: url, ChangeTracking: &gainflow.ChangeTrackingOptions{}})
if err != nil {
	log.Fatal(err)
}
if c := page.Data.ChangeTracking; c.Status == gainflow.ChangeTrackingChanged && c.Diff != nil {
	fmt.Println(c.Diff.Text) // a unified diff
}
```

On YouTube video URLs, `Scrape` includes the full spoken transcript with timestamps in `Data.Markdown` at 1 credit. Pass `FormatTranscript` and `Transcript` to pick a caption language or read structured `Data.Transcript.Segments`:

```go
video, err := gf.Scrape(ctx, &gainflow.ScrapeRequest{
	URL:        "https://www.youtube.com/watch?v=arj7oStGLkU",
	Formats:    []gainflow.ScrapeFormat{gainflow.FormatMarkdown, gainflow.FormatTranscript},
	Transcript: &gainflow.TranscriptOption{Language: "pl"},
})
if err != nil {
	log.Fatal(err)
}
if tr := video.Data.Transcript; tr != nil && tr.Status == gainflow.TranscriptStatusOK {
	fmt.Println(len(tr.Segments), *tr.Language)
}
```

`Extract` with `Grounding` also returns the quote on the page behind each field, at no extra credits:

```go
page, err := gf.Scrape(ctx, &gainflow.ScrapeRequest{
	URL:     "https://gainflow.ai/pricing",
	Extract: &gainflow.ExtractOptions{Prompt: "The monthly price of each plan", Grounding: gainflow.GroundingQuotes},
})
if err != nil {
	log.Fatal(err)
}
if g := page.Data.Grounding; g != nil {
	for _, item := range g.Items {
		fmt.Println(item.Path, item.Status, item.Quote)
	}
}
```

```go
// Read the web
gf.Scrape(ctx, &gainflow.ScrapeRequest{URL: url, Formats: []gainflow.ScrapeFormat{gainflow.FormatMarkdown}})
gf.EstimateScrape(ctx, "https://gainflow.ai/pricing", &gainflow.EstimateScrapeParams{Extract: true}) // costs nothing
gf.EstimateScrapeBulk(ctx, &gainflow.BulkScrapeEstimateRequest{URLs: urls})
gf.Map(ctx, &gainflow.MapRequest{URL: "https://docs.gainflow.ai", Search: "pricing"})
gf.Search(ctx, &gainflow.SearchRequest{Query: "web data API", Limit: 5, Freshness: "week"})
gf.Countries(ctx) // countries pages can be read from directly, costs nothing

// Brands and KYB
gf.Brands.Get(ctx, "stripe.com", &gainflow.BrandParams{Include: []gainflow.BrandInclude{gainflow.IncludeStyleguide, gainflow.IncludeKYB}})
gf.Brands.Lookup(ctx, &gainflow.BrandLookupRequest{Email: "jane@linear.app"})
gf.Brands.Batch(ctx, &gainflow.BrandBatchRequest{Domains: []string{"stripe.com", "linear.app"}})
gf.Brands.DesignMD(ctx, "linear.app", nil)  // DESIGN.md as a string
gf.Brands.ContextMD(ctx, "linear.app", nil) // what the company does, as Markdown for a prompt
gf.Brands.ByTicker(ctx, "NKE", nil)         // also ByISIN and ByCrypto
gf.Brands.FromTransaction(ctx, &gainflow.BrandTransactionRequest{Descriptor: "STARBUCKS 1523 OMAHA NE", Country: "US"})
gf.Brands.Search(ctx, "gainfl", &gainflow.BrandSearchParams{Limit: 5}) // autocomplete, costs nothing
gf.Brands.Prewarm(ctx, &gainflow.BrandPrewarmRequest{Domains: []string{"stripe.com", "linear.app"}}) // costs nothing
gf.Brands.Get(ctx, "linear.app", &gainflow.BrandParams{CacheOnly: true})
gf.Brands.Subscribe(ctx, &gainflow.BrandSubscriptionRequest{Domain: "linear.app", WebhookID: webhookID}) // EventBrandChanged
gf.Brands.ListSubscriptions(ctx, nil)
gf.Brands.Unsubscribe(ctx, subscriptionID)
gainflow.LogoURL("stripe.com", &gainflow.LogoOptions{Size: 128, Format: "png"})
gainflow.ScreenshotURL("linear.app", "gf_pub_...") // homepage image, after a lookup with IncludeScreenshot
gf.Brands.CreateProfile(ctx, &gainflow.CreateStoreBrandProfileRequest{StoreURL: "https://gainflow.ai", Pages: []gainflow.StoreBrandProfilePageInput{{URL: "https://gainflow.ai/", Label: "homepage"}, {URL: "https://gainflow.ai/pricing", Label: "pricing"}}, Webhook: &gainflow.JobWebhook{URL: "https://yourapp.com/webhooks/gainflow"}})
gf.Brands.CreateProfileAndWait(ctx, &gainflow.CreateStoreBrandProfileRequest{Pages: []gainflow.StoreBrandProfilePageInput{{URL: "https://gainflow.ai/", Label: "homepage"}}}, nil) // conditional ETag/304 polling with Retry-After
gf.Brands.WaitForProfile(ctx, profileID, nil)
gf.Brands.ListProfiles(ctx, nil)
gf.Brands.GetProfile(ctx, profileID, nil)
gf.Brands.GetProfileDesignMD(ctx, profileID, nil)
gf.Brands.CancelProfile(ctx, profileID)

// Public ad transparency libraries
gf.Ads.Search(ctx, &gainflow.AdSearchRequest{Query: "crm software", Country: "US", Limit: 25})
gf.Ads.Company(ctx, &gainflow.AdCompanyRequest{Domain: "linear.app", Include: []string{"brand"}})
gf.Ads.GetCompany(ctx, "linear.app", &gainflow.AdCompanyParams{Country: "US", Limit: 25})

// Crawls and batches
gf.Crawls.Create(ctx, &gainflow.CreateCrawlRequest{URL: "https://docs.gainflow.ai", MaxPages: 50})
gf.Crawls.Get(ctx, id, &gainflow.ListParams{Limit: 100})
gf.Crawls.List(ctx, nil)
gf.Crawls.Cancel(ctx, id)
gf.Batches.Create(ctx, &gainflow.CreateBatchRequest{URLs: urls})
gf.Batches.Get(ctx, id, nil)
gf.Batches.Export(ctx, id, &gainflow.BatchExportParams{Status: "completed"})
gf.Batches.CreateExport(ctx, id, &gainflow.CreateBatchExportRequest{Status: "completed"})
gf.Batches.GetExport(ctx, id, exportID)

// Monitors
gf.Monitors.Recipes(ctx)
gf.Monitors.ResolveRecipe(ctx, "pricing", &gainflow.MonitorRecipeResolveRequest{Input: "gainflow.ai"})
gf.Monitors.DryRun(ctx, &gainflow.CreateMonitorRequest{URL: "https://gainflow.ai/pricing", Prompt: "Alert when Pro drops below $80"})
gf.Monitors.Create(ctx, &gainflow.CreateMonitorRequest{URL: url, Threshold: &gainflow.MonitorThresholdInput{Op: gainflow.ThresholdLT, Value: 80, Currency: gainflow.Ptr("USD")}, IntervalSec: 3600, DestinationIDs: []string{destinationID}})
gf.Monitors.CreateBatch(ctx, &gainflow.CreateMonitorsBatchRequest{SkipExisting: true, Monitors: []gainflow.CreateMonitorRequest{{URL: "https://gainflow.ai/pricing", IntervalSec: 86400, RecipeID: "pricing", PreferMonthlyBilling: true}}})
gf.Monitors.Update(ctx, id, &gainflow.UpdateMonitorRequest{Status: gainflow.MonitorPaused})
gf.Monitors.Run(ctx, id)
gf.Monitors.Events(ctx, id, nil)
gf.Monitors.EventsBatch(ctx, &gainflow.BatchMonitorEventsParams{MonitorIDs: []string{id}, LimitPerMonitor: 20})
gf.Monitors.TestAlert(ctx, id, destinationID) // costs nothing
gf.Monitors.Delete(ctx, id)

// Where alerts go: webhooks, e-mail, Slack and Telegram
gf.Webhooks.Create(ctx, &gainflow.CreateWebhookRequest{URL: hookURL, Events: []gainflow.WebhookEventType{gainflow.EventMonitorChanged}})
gf.Destinations.Create(ctx, &gainflow.CreateDestinationRequest{Type: gainflow.DestinationTypeEmail, Address: address})
gf.Destinations.Create(ctx, &gainflow.CreateDestinationRequest{Type: gainflow.DestinationTypeSlack, WebhookURL: slackURL, Label: "#alerts"})
gf.TelegramLinks.Create(ctx) // then poll gf.TelegramLinks.Get(ctx, code)
gf.Destinations.List(ctx, nil)
gf.Destinations.Update(ctx, id, &gainflow.UpdateDestinationRequest{Alerts: []gainflow.AccountAlert{gainflow.AlertCreditsLow}})
gf.Destinations.Test(ctx, id) // costs nothing
gf.Destinations.ResendConfirmation(ctx, id)
gf.Destinations.Deliveries(ctx, &gainflow.DestinationDeliveriesParams{DestinationID: id})
gf.Destinations.Delete(ctx, id)

// Account
gf.Account.Balance(ctx)
gf.Account.Usage(ctx, &gainflow.ListParams{Limit: 100})
gf.Account.Alerts(ctx)
gf.Account.UpdateAlerts(ctx, &gainflow.AccountAlertSettings{LowCreditsThreshold: 500})
gf.Results.Get(ctx, requestID)
gf.Billing.Prices(ctx)
```

Full reference with examples: [pkg.go.dev/github.com/gainflow-ai/gainflow-go](https://pkg.go.dev/github.com/gainflow-ai/gainflow-go).

## Brand lookup with KYB

```go
brand, err := gf.Brands.Get(ctx, "stripe.com", &gainflow.BrandParams{
	Include: []gainflow.BrandInclude{gainflow.IncludeStyleguide, gainflow.IncludeKYB},
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(brand.Data.Name, brand.Data.Colors[0].Hex)
fmt.Println(brand.Data.KYB.MCC.Code, brand.Data.KYB.MCC.RiskTier, brand.Data.KYB.NAICS2022.Code)
```

A lookup costs 5 credits with the KYB audit included, and a lookup whose site cannot be read costs nothing. `IncludeContext` adds a description of the company from its own pages (audience, products with stated prices, tone of voice, named competitors) for 5 more credits. `LogoURL` builds an image URL on `img.gainflow.ai` without a request or an API key.

[Preview a company logo](https://gainflow.ai/tools/logo-api) before adding it to your app. The [logo guide](https://docs.gainflow.ai/guides/company-logo-api) covers publishable tokens and attribution. If you have a full URL, see the [brand lookup request and response](https://docs.gainflow.ai/api-reference/brands/look-up-a-brand).

## Crawls and batches

Crawls and batches run in the background. Poll until the status is done, or pass a `WebhookID`:

```go
crawl, err := gf.Crawls.Create(ctx, &gainflow.CreateCrawlRequest{URL: "https://docs.gainflow.ai", MaxPages: 50})
if err != nil {
	log.Fatal(err)
}
for {
	detail, err := gf.Crawls.Get(ctx, crawl.ID, &gainflow.ListParams{Limit: 100})
	if err != nil {
		log.Fatal(err)
	}
	if detail.Status.Done() {
		for _, p := range detail.Pages {
			fmt.Println(p.URL, len(p.Result.Markdown))
		}
		break
	}
	time.Sleep(3 * time.Second)
}
```

## Pagination

List methods take `*gainflow.ListParams` and return a `*gainflow.Page[T]` with `Data`, `HasMore` and `NextCursor`:

```go
params := &gainflow.ListParams{Limit: 100}
for {
	page, err := gf.Account.Usage(ctx, params)
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range page.Data {
		fmt.Println(row.EntryType, row.Credits, row.Target)
	}
	if !page.HasMore {
		break
	}
	params.Cursor = page.NextCursor
}
```

## Idempotency

Every POST carries an idempotency key, so a retry never charges twice. The client makes a random key for each call and sends it again on each retry; if a retry reaches the API while the first attempt still runs (409 with Retry-After), it waits for the first attempt's answer without spending a retry. Pass your own key to keep a call safe across restarts:

```go
gf.Scrape(ctx, &gainflow.ScrapeRequest{URL: "https://gainflow.ai/pricing"}, gainflow.WithIdempotencyKey("job-4821"))
```

## Errors

Any non-2xx answer is a `*gainflow.Error`:

```go
_, err := gf.Scrape(ctx, &gainflow.ScrapeRequest{URL: "https://gainflow.ai/pricing"})
var apiErr *gainflow.Error
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.RequestID, apiErr.Detail, apiErr.RetryAfter)
	if apiErr.Code == gainflow.CodeInsufficientCredit {
		// top up in the console, then retry
	}
}
```

`gainflow.IsCode(err, gainflow.CodeRateLimited)` is a shorter check.

## Webhooks

Verify each delivery against the secret returned once by `Webhooks.Create`:

```go
body, _ := io.ReadAll(r.Body)
err := gainflow.VerifyWebhookSignature(body, r.Header.Get(gainflow.SignatureHeader), secret, 0)
```

## Any other endpoint

`Do` sends any call with the client's key, retries and error handling:

```go
var brand map[string]any
err := gf.Do(ctx, http.MethodGet, "/v1/brands/stripe.com?include=kyb", nil, &brand)
```

## Development

```bash
make test   # go vet and go test -race
make lint   # staticcheck and golangci-lint
make spec   # refresh testdata/openapi.json and check the types against it
GAINFLOW_LIVE_API_KEY=gf_live_... make live   # smoke test against production, about 13 credits
```

The types are written by hand and checked against the published [OpenAPI document](https://api.gainflow.ai/openapi.json) by `TestTypesMatchOpenAPI`, which also fails when the document has an operation no method wraps; a daily workflow runs the same check against the live document.

## Links

- Docs: [docs.gainflow.ai/sdks/go](https://docs.gainflow.ai/sdks/go)
- API reference: [docs.gainflow.ai/api-reference](https://docs.gainflow.ai/api-reference/introduction)
- Other SDKs: [TypeScript](https://www.npmjs.com/package/gainflow-ai), [Python](https://pypi.org/project/gainflow/)

## License

[MIT](LICENSE)
