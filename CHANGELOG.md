# Changelog

All notable changes to this module are listed here. The module follows
[Semantic Versioning](https://semver.org); until 1.0 a minor version may change
the API.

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
