package gainflow

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// TestLive calls the production API. It runs only when GAINFLOW_LIVE_API_KEY
// is set and spends about 15 credits:
//
//	GAINFLOW_LIVE_API_KEY=gf_live_... go test -run TestLive -v ./...
func TestLive(t *testing.T) {
	key := os.Getenv("GAINFLOW_LIVE_API_KEY")
	if key == "" {
		t.Skip("set GAINFLOW_LIVE_API_KEY to run the live smoke test")
	}
	gf, err := NewClient(WithAPIKey(key), WithUserAgent("gainflow-go-live-test"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	t.Run("scrape", func(t *testing.T) {
		page, err := gf.Scrape(ctx, &ScrapeRequest{
			URL:     "https://gainflow.ai/pricing",
			Formats: []ScrapeFormat{FormatMarkdown, FormatLinks},
		})
		if err != nil {
			t.Fatal(err)
		}
		if page.Meta.StatusCode != 200 || !strings.Contains(page.Data.Markdown, "credits") || len(page.Data.Links) == 0 || page.Meta.FetchedAt.IsZero() {
			t.Fatalf("unexpected page: status %d, %d chars, %d links", page.Meta.StatusCode, len(page.Data.Markdown), len(page.Data.Links))
		}
		t.Logf("scrape: %q, %d chars of Markdown, %d links, %d credits, cached=%v, %d ms",
			page.Data.Title, len(page.Data.Markdown), len(page.Data.Links), page.Meta.CreditsUsed, page.Meta.Cached, page.Meta.DurationMS)

		result, err := gf.Results.Get(ctx, page.Meta.RequestID)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("results: %s %s %s", result.Operation, result.Status, result.Target)
	})

	t.Run("change tracking", func(t *testing.T) {
		req := &ScrapeRequest{
			URL:            "https://gainflow.ai/pricing",
			ChangeTracking: &ChangeTrackingOptions{Tag: "go-live-test"},
		}
		if _, err := gf.Scrape(ctx, req); err != nil {
			t.Fatal(err)
		}
		page, err := gf.Scrape(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		ct := page.Data.ChangeTracking
		if ct == nil || ct.PreviousScrapeAt == nil || ct.Tag != "go-live-test" {
			t.Fatalf("change tracking %+v", ct)
		}
		t.Logf("change tracking: %s since %s", ct.Status, ct.PreviousScrapeAt)
	})

	t.Run("search", func(t *testing.T) {
		res, err := gf.Search(ctx, &SearchRequest{Query: "Gainflow web data API", Limit: 3})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Data.Results) == 0 {
			t.Fatal("no results")
		}
		top := res.Data.Results[0]
		t.Logf("search: %d results, top %q (%s), %d credits", len(res.Data.Results), top.Title, top.Domain, res.Meta.CreditsUsed)
	})

	t.Run("countries and brand search", func(t *testing.T) {
		countries, err := gf.Countries(ctx)
		if err != nil || len(countries.NativeCountries) == 0 {
			t.Fatalf("countries %+v %v", countries, err)
		}
		res, err := gf.Brands.Search(ctx, "gainfl", &BrandSearchParams{Limit: 3})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("countries: %v; brand search: %d results, %d credits", countries.NativeCountries, len(res.Data.Results), res.Meta.CreditsUsed)
	})

	t.Run("brand", func(t *testing.T) {
		brand, err := gf.Brands.Get(ctx, "stripe.com", &BrandParams{Include: []BrandInclude{IncludeStyleguide, IncludeKYB}})
		if err != nil {
			t.Fatal(err)
		}
		d := brand.Data
		if d.Name == "" || len(d.Colors) == 0 || d.KYB == nil || d.KYB.MCC.Code == "" {
			t.Fatalf("thin profile: %+v", d)
		}
		t.Logf("brand: %s, %d logos, %d colors (first %s), MCC %s %q, NAICS %s, %d credits, cached=%v",
			d.Name, len(d.Logos), len(d.Colors), d.Colors[0].Hex, d.KYB.MCC.Code, d.KYB.MCC.Title, d.KYB.NAICS2022.Code, brand.Meta.CreditsUsed, brand.Meta.Cached)

		md, err := gf.Brands.DesignMD(ctx, "stripe.com", nil)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(md, "#") {
			t.Fatalf("DESIGN.md looks empty: %q", md)
		}
		t.Logf("design_md: %d bytes, first line %q", len(md), strings.SplitN(md, "\n", 2)[0])
	})

	t.Run("free reads", func(t *testing.T) {
		bal, err := gf.Account.Balance(ctx)
		if err != nil {
			t.Fatal(err)
		}
		usage, err := gf.Account.Usage(ctx, &ListParams{Limit: 5})
		if err != nil {
			t.Fatal(err)
		}
		prices, err := gf.Billing.Prices(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := gf.Monitors.List(ctx, &ListParams{Limit: 5}); err != nil {
			t.Fatal(err)
		}
		if _, err := gf.Crawls.List(ctx, &ListParams{Limit: 5}); err != nil {
			t.Fatal(err)
		}
		if _, err := gf.Batches.List(ctx, &ListParams{Limit: 5}); err != nil {
			t.Fatal(err)
		}
		if _, err := gf.Webhooks.List(ctx, &ListParams{Limit: 5}); err != nil {
			t.Fatal(err)
		}
		dests, err := gf.Destinations.List(ctx, &ListParams{Limit: 5})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := gf.Destinations.Deliveries(ctx, &DestinationDeliveriesParams{Limit: 5}); err != nil {
			t.Fatal(err)
		}
		alerts, err := gf.Account.Alerts(ctx)
		if err != nil {
			t.Fatal(err)
		}
		recipes, err := gf.Monitors.Recipes(ctx)
		if err != nil {
			t.Fatal(err)
		}
		estimate, err := gf.EstimateScrape(ctx, "https://gainflow.ai/pricing", nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("destinations: %d on page 1, low credits alert under %d, %d monitor recipes, estimate %s = %d credits",
			len(dests.Data), alerts.LowCreditsThreshold, len(recipes.Recipes), estimate.Domain, estimate.EstimatedCredits.Auto)
		t.Logf("account: plan %s, %d credits available, %d usage rows on page 1, %d plans on sale",
			bal.Plan, bal.AvailableCredits, len(usage.Data), len(prices.Plans))
	})

	t.Run("typed error", func(t *testing.T) {
		_, err := gf.Monitors.Get(ctx, "00000000-0000-0000-0000-000000000000")
		var apiErr *Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 || apiErr.RequestID == "" {
			t.Fatalf("want a 404 *Error, got %v", err)
		}
		t.Logf("error: %v", apiErr)
	})
}
