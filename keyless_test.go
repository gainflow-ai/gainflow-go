package gainflow

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestKeylessClientAndExtendedFields(t *testing.T) {
	var seenAuth string
	var seenBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&seenBody)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/scrape":
			_, _ = w.Write([]byte(`{"data":{"url":"https://gainflow.ai/pricing","final_url":"https://gainflow.ai/pricing","markdown":"ok"},"meta":{"request_id":"r1","status_code":200,"content_type":"text/html","fetched_at":"2026-12-25T00:00:00Z","cached":true,"country":"US","partial":true,"credits_used":0,"duration_ms":5}}`))
		case "/v1/search":
			_, _ = w.Write([]byte(`{"data":{"query":"gainflow","results":[]},"meta":{"request_id":"r2","provider":"gainflow","fetched_at":"2026-12-25T00:00:00Z","cached":true,"country":"US","credits_used":0,"duration_ms":5}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c, err := NewClient(WithKeyless(), WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient(WithKeyless()) failed: %v", err)
	}

	scrapeRes, err := c.Scrape(context.Background(), &ScrapeRequest{
		URL:           "https://gainflow.ai/pricing",
		TimeoutMS:     120_000,
		ReturnPartial: true,
	})
	if err != nil {
		t.Fatalf("Scrape failed: %v", err)
	}
	if seenAuth != "" {
		t.Fatalf("expected empty Authorization header in keyless mode, got %q", seenAuth)
	}
	if seenBody["return_partial"] != true {
		t.Fatalf("expected return_partial=true, got %#v", seenBody["return_partial"])
	}
	if !scrapeRes.Meta.Partial {
		t.Fatalf("expected ScrapeMeta.Partial=true")
	}

	_, err = c.Search(context.Background(), &SearchRequest{
		Query: "gainflow",
		Limit: 50,
		From:  "2026-01-01",
		To:    "2026-12-31",
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if seenBody["from"] != "2026-01-01" || seenBody["to"] != "2026-12-31" {
		t.Fatalf("expected from/to in search body, got %#v", seenBody)
	}
}
