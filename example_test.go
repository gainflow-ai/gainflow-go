package gainflow_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	gainflow "github.com/gainflow-ai/gainflow-go"
)

func Example() {
	gf, err := gainflow.NewClient() // reads GAINFLOW_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	page, err := gf.Scrape(ctx, &gainflow.ScrapeRequest{
		URL:     "https://gainflow.ai/pricing",
		Formats: []gainflow.ScrapeFormat{gainflow.FormatMarkdown},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(page.Data.Title, page.Meta.CreditsUsed)
}

func ExampleClient_Scrape() {
	gf, _ := gainflow.NewClient()
	page, err := gf.Scrape(context.Background(), &gainflow.ScrapeRequest{
		URL:       "https://gainflow.ai/pricing",
		Parse:     map[string]string{"plans": "h3"}, // CSS selectors, no extra cost
		MaxAgeSec: gainflow.Ptr(0),                  // always read the live page
	}, gainflow.WithIdempotencyKey("pricing-check-2026-12-11"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(page.Data.Parsed["plans"])
}

func ExampleClient_Search() {
	gf, _ := gainflow.NewClient()
	res, err := gf.Search(context.Background(), &gainflow.SearchRequest{
		Query:     "web data API for AI agents",
		Limit:     5,
		Freshness: "month",
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range res.Data.Results {
		fmt.Println(r.Position, r.Title, r.URL)
	}
}

func ExampleBrandsService_Get() {
	gf, _ := gainflow.NewClient()
	brand, err := gf.Brands.Get(context.Background(), "stripe.com", &gainflow.BrandParams{
		Include: []gainflow.BrandInclude{gainflow.IncludeStyleguide, gainflow.IncludeKYB},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(brand.Data.Name, brand.Data.Colors[0].Hex)
	if kyb := brand.Data.KYB; kyb != nil {
		fmt.Println(kyb.MCC.Code, kyb.MCC.RiskTier, kyb.NAICS2022.Code)
	}
}

func ExampleLogoURL() {
	fmt.Println(gainflow.LogoURL("stripe.com", &gainflow.LogoOptions{Size: 128, Format: "png"}))
	// Output: https://img.gainflow.ai/stripe.com?format=png&size=128
}

func ExampleCrawlsService_Get() {
	gf, _ := gainflow.NewClient()
	ctx := context.Background()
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
				if p.Result != nil {
					fmt.Println(p.URL, len(p.Result.Markdown))
				}
			}
			break
		}
		time.Sleep(3 * time.Second)
	}
}

func ExampleMonitorsService_Create() {
	gf, _ := gainflow.NewClient()
	m, err := gf.Monitors.Create(context.Background(), &gainflow.CreateMonitorRequest{
		URL:          "https://gainflow.ai/pricing",
		IntervalSec:  3600,
		Parts:        []gainflow.MonitorPart{{Key: "starter", Label: "Starter plan", Selector: "[data-plan=starter] .price"}},
		When:         gainflow.WhenNumberDown,
		AlertMessage: &gainflow.MonitorAlertMessage{Style: "before_after"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(m.ID, m.NextRunAt)
}

func ExampleClient_EstimateScrape() {
	gf, _ := gainflow.NewClient()
	estimate, err := gf.EstimateScrape(context.Background(), "https://gainflow.ai/pricing", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(estimate.Domain, estimate.EstimatedCredits.Auto, estimate.MaxCredits.Auto)
}

func ExampleDestinationsService_Create() {
	gf, _ := gainflow.NewClient()
	ctx := context.Background()
	dest, err := gf.Destinations.Create(ctx, &gainflow.CreateDestinationRequest{
		Type:    gainflow.DestinationTypeEmail,
		Address: "alerts@gainflow.ai",
		Alerts:  []gainflow.AccountAlert{gainflow.AlertCreditsLow},
	})
	if err != nil {
		log.Fatal(err)
	}
	// The address gets a confirmation link and stays pending until it is opened.
	fmt.Println(dest.ID, dest.Status)

	// Send a monitor's alerts there.
	_, err = gf.Monitors.Create(ctx, &gainflow.CreateMonitorRequest{
		URL:            "https://gainflow.ai/pricing",
		DestinationIDs: []string{dest.ID},
	})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleTelegramLinksService_Get() {
	gf, _ := gainflow.NewClient()
	ctx := context.Background()
	link, err := gf.TelegramLinks.Create(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Open", link.URL, "in Telegram")
	for {
		status, err := gf.TelegramLinks.Get(ctx, link.Code)
		if err != nil {
			log.Fatal(err)
		}
		if status.Status != "pending" {
			fmt.Println(status.Status)
			break
		}
		time.Sleep(2 * time.Second)
	}
}

func ExampleAccountService_Usage() {
	gf, _ := gainflow.NewClient()
	ctx := context.Background()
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
}

func ExampleError() {
	gf, _ := gainflow.NewClient()
	_, err := gf.Scrape(context.Background(), &gainflow.ScrapeRequest{URL: "https://gainflow.ai/pricing"})
	var apiErr *gainflow.Error
	switch {
	case errors.As(err, &apiErr) && apiErr.Code == gainflow.CodeInsufficientCredit:
		fmt.Println("top up at https://app.gainflow.ai, then retry")
	case err != nil:
		log.Fatal(err)
	}
}

func ExampleVerifyWebhookSignature() {
	secret := "whsec_..." // from Webhooks.Create, shown once
	http.HandleFunc("/gainflow", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		if err := gainflow.VerifyWebhookSignature(body, r.Header.Get(gainflow.SignatureHeader), secret, 0); err != nil {
			http.Error(w, "bad signature", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
