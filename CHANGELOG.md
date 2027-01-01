# Changelog

All notable changes to this module are listed here. The module follows
[Semantic Versioning](https://semver.org); until 1.0 a minor version may change
the API.

## v0.10.0 - 2027-01-01

- Store Brand Profiles webhooks and destinations: added `WebhookID`, `Webhook` (ephemeral
  per-job webhook returning one-time `WebhookSecret`), and `DestinationIDs` on
  `CreateStoreBrandProfileRequest`, plus `EventBrandProfileCompleted` (`"brand_profile.completed"`).
- Store Brand Profiles LRO polling helpers: added `Brands.WaitForProfile`,
  `Brands.CreateProfileAndWait`, `StoreBrandProfileWaitOptions`, and `IsBrandProfileTerminal`,
  using conditional `If-None-Match` (`HTTP 304 Not Modified`) and server `Retry-After` headers.
- Refreshed vendored OpenAPI spec (`testdata/openapi.json` -> `3.4.0`).

## v0.9.1 - 2027-01-01

- `OCR` sets how PDFs are read on `CreateCrawlRequest`, `CreateBatchRequest`,
  `CreateMonitorRequest`, `UpdateMonitorRequest` and `SearchScrapeOptions`, as it does on
  `ScrapeRequest`. `Monitor.OCR` returns it.
- `SearchMeta.CreditsBreakdown` shows what reading result PDFs cost.
- Refreshed vendored OpenAPI spec (`testdata/openapi.json`).

## v0.9.0 - 2027-01-01

- Brands by other identifiers: `Brands.ByTicker`, `Brands.ByISIN` and `Brands.ByCrypto`,
  `Ticker`, `ISIN` and `Crypto` on `BrandLookupRequest`, and `BrandMeta.ResolvedIdentifier`.
- `Brands.FromTransaction` finds the merchant in a card or bank statement line.
- `Brands.Search` finds companies by name for an autocomplete field.
- AI company context: `IncludeContext`, `BrandProfile.Context`, `Brands.ContextMD` and
  `Format: "context_md"`. It costs 5 credits on top of a lookup.
- Homepage screenshots: `IncludeScreenshot`, `BrandAssets.ScreenshotURL` and `ScreenshotURL`.
- `Brands.Prewarm` and `CacheOnly` read many brands at once without waiting for each site.
- `Brands.Subscribe`, `Brands.ListSubscriptions` and `Brands.Unsubscribe` follow a company;
  changes arrive as `EventBrandChanged`.
- The measured styleguide: type scale, spacing, shadows, radii, buttons, cards, inputs,
  badges, palette with contrast, and page layout. Fonts have roles, weights and files, logos
  have a format and size, and assets have the symbol without the wordmark.
- `ExtractOptions.Grounding` returns the page quote behind each extracted field in
  `ScrapeData.Grounding`.
- `ScrapeMeta` says when a page was read from another country than the one asked for, and how
  many pages of a PDF were read.
- Monitors: `Monitor.Summary` with the last change and 14 days of activity, and the quote and
  section behind each observed value.
- `Client.Countries` lists the countries pages can be read from directly.
- `LogoOptions.Token` and `LogoOptions.Retina`, `CodeFreeStealthLimit`, `CodeZDRIncompatible`,
  and the events `EventAISearchChanged` and `EventAISearchCompleted`.
- Changed: `Monitors.List` returns `*MonitorPage` instead of `*Page[Monitor]`. `Data`, `HasMore`
  and `NextCursor` work as before; only code that names the old type has to change.
- Refreshed vendored OpenAPI spec (`testdata/openapi.json`).

## v0.8.3 - 2027-01-01

- Corrects the brand lookup price in the README: 5 credits with the KYB audit included.
  The 10 credits named in v0.8.2 are out of date. Nothing in the API of the module changed.

## v0.8.2 - 2027-01-01

- The README states the current price of a brand lookup: 10 credits with the KYB audit
  included (5 before 2027-01-01). Nothing in the API of the module changed.

## v0.8.1 - 2026-12-31

- Default HTTP client timeout raised from 65 s to 80 s to cover the new 60,000 ms
  default `POST /v1/scrape` budget plus server-side blocked-site escalation headroom.
- `Client.Scrape` now automatically extends the per-call HTTP client timeout to
  `timeout_ms + 15 s` when `ScrapeRequest.TimeoutMS` exceeds the client's timeout
  (without mutating the shared `*http.Client` or shrinking larger custom timeouts).
- Updated `ScrapeRequest.TimeoutMS` documentation and vendored `testdata/openapi.json`
  for the `60,000` ms default.

## v0.8.0 - 2026-12-30

- Academic citation metadata parity: `CitationMetadata` on `PageMetadata` (`data.metadata.citation`).
- Multi-page store brand profiles: added `Brands.CreateProfile` (`POST /v1/brands/profiles`),
  `Brands.ListProfiles` (`GET /v1/brands/profiles`), `Brands.GetProfile` (`GET /v1/brands/profiles/{profile_id}`),
  `Brands.GetProfileDesignMD` (`format=design_md`), and `Brands.CancelProfile` (`POST /v1/brands/profiles/{profile_id}/cancel`).
- Batch monitor creation & monitor parity: added `Monitors.CreateBatch` (`POST /v1/monitors/batch`),
  `PreferMonthlyBilling` on `CreateMonitorRequest`, `UpdateMonitorRequest`, `Monitor`, and `MonitorDraftConfig`,
  and `"ad_library"` source type support.
- Public ad transparency libraries: added `Ads.Search` (`POST /v1/ads/search`),
  `Ads.Company` (`POST /v1/ads/company`), and `Ads.GetCompany` (`GET /v1/ads/company/{domain}`).
- Error metadata parity: added `Reason`, `AttemptsRemaining`, and `SignInURL` on `*gainflow.Error`.
- Refreshed vendored OpenAPI spec (`testdata/openapi.json`).

## v0.7.3 - 2026-12-29

- YouTube video transcript parity (1 credit): added `FormatTranscript` (`"transcript"`),
  `TranscriptStatus`, `TranscriptLanguageOption`, `TranscriptSegment`, `TranscriptMetadata`,
  `TranscriptPayload`, and `TranscriptOption` (with `Disabled: true` marshaling to `false`,
  or `Language` / `Timestamps`).
- Wired `Transcript` on `ScrapeRequest`, `CreateBatchRequest`, `ScrapeData`, and `PageMetadata`.
- Refreshed vendored OpenAPI spec (`testdata/openapi.json`).

## v0.7.2 - 2026-12-28

- Long-PDF tiered pricing parity: added `CreditsBreakdown.PDFPages` (`pdf_pages`).
- Direct binary retrieval parity: added `FormatFile` (`"file"`), `ScrapeFile`, and `ScrapeData.File`.
- Truncation visibility parity: added `ScrapeMeta.TokensTotalEstimated` (`tokens_total_estimated`) and `ScrapeMeta.ExtractTruncated` (`extract_truncated`).
- Bulk estimate parity: added `BulkScrapeEstimateRequest.IgnoreInvalidURLs` (`ignore_invalid_urls`).
- Refreshed vendored OpenAPI spec (`testdata/openapi.json`).

## v0.7.1 - 2026-12-25

- Async GCS batch exports: added `Batches.Export` (`GET /v1/batches/{batch_id}/export`
  with automatic `400 -> mode=async` fallback for >100-item batches, polling,
  host/status_url validation, no-redirect download without forwarding
  `Authorization`, SHA-256 verification and gzip decompression),
  `Batches.CreateExport` (`POST /v1/batches/{batch_id}/exports`),
  `Batches.GetExport` (`GET /v1/batches/{batch_id}/exports/{export_id}`), and
  `BatchDetail.Export` (`BatchExportMetadata`).
- Updated batch documentation for up to 10,000 URLs (1,000 on Free) and
  refreshed vendored OpenAPI spec (`testdata/openapi.json`).

## v0.7.0 - 2026-12-25

- Keyless trial option: `WithKeyless()` lets callers omit `GAINFLOW_API_KEY`
  for unauthenticated `Scrape` and `Search` trials (strict rate/feature limits;
  for higher limits create a free API key).
- Scrape parity: `ScrapeRequest.ReturnPartial` (`return_partial`),
  `ScrapeMeta.Partial` (`partial`), and sync `TimeoutMS` up to `120000` ms.
- Search parity: `SearchRequest.From` / `SearchRequest.To` (`YYYY-MM-DD` date
  window) and `SearchRequest.Limit` up to `100`.
- Async job parity: `CreateCrawlRequest.Parse` and
  `CreateBatchRequest.RenderJS` / `CreateBatchRequest.Actions`.
- Refreshed vendored OpenAPI spec (`testdata/openapi.json`).

## v0.6.2 - 2026-12-24

- `Monitors.DryRun` returns the rule a monitor would run before you save it:
  `CompiledRule` and `RuleEvaluation` on `MonitorDryRun`, and `Threshold` on
  `MonitorDraftConfig` (also in `Monitors.ResolveRecipe`).
- Fixed: `ValueKindPercent` is now `"percentage"`, the value the API sends. It
  was `"percent"` and never matched.
- Fixed: the `User-Agent` header names the released version again.
- `KYBRegistrationNumber.Type` can be `"LEI"` (Legal Entity Identifier).

## v0.6.1 - 2026-12-21

- `Webhooks.AllDeliveries` (`GET /v1/webhooks/deliveries`) with
  `AccountWebhookDelivery` and `WebhookDeliveriesParams` for full OpenAPI
  operation parity.
- `MonitorEvent.MatchedParts()` helper reading `diff_summary["matched_parts"]`
  for deterministic rule alerts, plus refreshed vendored OpenAPI spec and
  updated README examples (`DryRun`, `EventsBatch`, `Threshold`).

## v0.6.0 - 2026-12-21

- Monitor rule engine: `Threshold` (`MonitorThresholdInput`) and `ExtractSchema`
  on `CreateMonitorRequest` and `UpdateMonitorRequest` (with `ClearThreshold`
  and `ClearExtractSchema`), plus `CompiledRule`, `RuleEvaluation`, `Observed`
  (typed `ValueKind`, `NumericValue`, `Currency`), `HealthStatus`, `PauseReason`
  and `ConfigVersion` on `Monitor`.
- Monitor setup v3: `Monitors.DryRun` (`POST /v1/monitors` with `dry_run: true`)
  and `Monitors.EventsBatch` (`GET /v1/monitors/events`) replace the removed
  `Preview` and `Assist` endpoints; `MonitorRecipeResolution` exposes
  `Targets`, `RecommendedTarget`, `MonitorConfig`, `Observed` and `ExampleAlert`.
- Full OpenAPI parity: `MapRequest` path/sitemap/cache options, `CallMeta.Cached`,
  `ScrapeMeta.Warnings`, `LinkItem.Title`, inline `JobWebhook` and `WebhookSecret`
  on crawls and batches, `CreateCrawlRequest.ZDR`, `CreateBatchRequest.CustomIDs`
  and `IgnoreInvalidURLs`, and logo CDN quota fields on `BillingPlan`.

## v0.5.0 - 2026-12-17

- Slack workspaces: `Destinations.StartSlackOAuth`, `SlackChannels` and
  `SelectSlackChannel` connect a workspace in one approval and pick the
  channel. `DestinationSlack` says how it is connected (`AuthMode`) and names
  the workspace and channel.
- `Format: "design_md"` on `BrandBatchRequest` fills `BrandBatchItem.DesignMD`.
- Brand profiles carry `ResolutionStatus`, `Provenance` and, on each logo, the
  background it is made for (`Mode`). `BrandMeta` has `ResolutionMode` and
  `OffsiteSources`.
- `SourceType`, `RecipeID` and `ClearRecipe` on `UpdateMonitorRequest`.

## v0.4.0 - 2026-12-15

- Change detection: `ChangeTracking: &gainflow.ChangeTrackingOptions{}` on
  `ScrapeRequest` and `CreateBatchRequest` compares a page with the account's
  last read of it. `ScrapeData.ChangeTracking` says whether it is new,
  changed (with a unified diff), unchanged or was not compared, at no extra
  credits.
- `IncludeSelectors` and `ExcludeSelectors` on `CreateBatchRequest`, as on a
  scrape.
- `MonitorPreview.StatusCode`, what the previewed page answered.

## v0.3.0 - 2026-12-14

- Every POST sends an `Idempotency-Key`: a random UUID v4 unless the call
  passes `WithIdempotencyKey` (or the header with `WithHeader`), reused on each
  retry of that call. A retry after a timeout returns the first attempt's
  answer instead of charging twice, as in the TypeScript and Python SDKs.
- A `409` with `Retry-After` (the first attempt with that key still running)
  is waited out, up to 30 times, without spending a retry. A `409` without
  `Retry-After` (a key reused with another body) is returned as before.
- With `WithMaxRetries(0)` no key is added.

## v0.2.1 - 2026-12-14

- `Proxy` (`ProxyAuto`, `ProxyBasic`, `ProxyStealth`) on `ScrapeRequest`,
  `CreateCrawlRequest`, `CreateBatchRequest`, `CreateMonitorRequest`,
  `UpdateMonitorRequest`, `MonitorPreviewRequest` and
  `MonitorRecipeResolveRequest`, and reported on `Monitor`, `BatchSummary` and
  `CrawlSummary`, as in the TypeScript and Python SDKs. Left empty, the API
  uses `auto`.

## v0.2.0 - 2026-12-14

Every operation of the public API now has a method (the logo image is served
by `LogoURL`).

- `EstimateScrape` and `EstimateScrapeBulk`: what reading one URL, or up to
  1,000, would cost before reading it. Free.
- `Destinations`: `List`, `Create` (e-mail or Slack), `Update` (account
  alerts), `Delete`, `Test`, `ResendConfirmation`, `Deliveries`.
- `TelegramLinks`: `Create` and `Get`, to connect a Telegram chat as a
  destination.
- `Account.Alerts` and `Account.UpdateAlerts`: the credit line under which
  `credits.low` fires.
- `Monitors.Preview`, `Monitors.Assist`, `Monitors.Recipes` and
  `Monitors.ResolveRecipe`: choose what a monitor watches from a rendered page,
  in plain words or from a built-in recipe.
- `EventSignalsMatched` webhook event and `OutcomeNotFound` site outcome.
- `TestTypesMatchOpenAPI` also fails when the OpenAPI document has an
  operation no method wraps, so the daily spec drift run catches new
  endpoints.
- `testdata/openapi.json` refreshed from the live API (2.2.0).

## v0.1.1 - 2026-12-11

- KYB audits now carry `DomainRegistration` (public RDAP record: registrar,
  age, DNSSEC, statuses), `RegistryVerification` (matches in SEC EDGAR, GLEIF
  LEI, UK Companies House, PL KRS and PL VAT) and `SanctionsScreening` (OFAC
  and UN lists).
- Red flags and restricted flags carry `Evidence`, the excerpt behind the flag.
- `testdata/openapi.json` refreshed from the live API.

## v0.1.0 - 2026-12-11

First release.

- `NewClient` reads `GAINFLOW_API_KEY` and `GAINFLOW_BASE_URL`, with options for
  the key, base URL, HTTP client, timeout, retries, logo host and User-Agent.
- `Scrape`, `Map` and `Search`.
- `Brands.Get` (styleguide and KYB), `Brands.Lookup` (domain, URL or e-mail),
  `Brands.Batch` (up to 25 domains), `Brands.DesignMD` and `LogoURL`.
- `Crawls` and `Batches`: `Create`, `Get`, `List`, `Cancel`.
- `Monitors`: `Create`, `Get`, `List`, `Update`, `Delete`, `Run`, `TestAlert`,
  `Events`.
- `Webhooks` (`Create`, `List`, `Delete`, `Deliveries`) and
  `VerifyWebhookSignature`.
- `Account.Balance`, `Account.Usage`, `Results.Get`, `Billing.Prices`,
  `Billing.Summary`.
- Retries with exponential backoff on 408, 429, 502, 503, 504 and network
  errors, honoring `Retry-After` up to 15 seconds.
- One error type, `*gainflow.Error`, with status, code, request ID, detail and
  retry delay.
- `Do` for any endpoint the client does not wrap yet.
- Types checked against the published OpenAPI document in tests.
