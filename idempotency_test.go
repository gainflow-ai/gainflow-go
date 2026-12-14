package gainflow

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"testing"
	"time"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

const scrapeOK = `{"data":{"url":"https://gainflow.ai"}}`

func keysOf(reqs []recorded) []string {
	keys := make([]string, len(reqs))
	for i, r := range reqs {
		keys[i] = r.header.Get("Idempotency-Key")
	}
	return keys
}

func TestPostGetsOneKeyReusedOnRetry(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, n int) {
		if n == 1 {
			writeJSON(w, http.StatusServiceUnavailable, `{"code":"X","title":"x","status":503}`)
			return
		}
		writeJSON(w, http.StatusOK, scrapeOK)
	})
	if _, err := c.Scrape(context.Background(), &ScrapeRequest{URL: "https://gainflow.ai"}); err != nil {
		t.Fatal(err)
	}
	keys := keysOf(*reqs)
	if len(keys) != 2 || !uuidV4.MatchString(keys[0]) || keys[1] != keys[0] {
		t.Fatalf("keys = %q, want one UUID v4 sent twice", keys)
	}
}

func TestEachCallGetsItsOwnKey(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, http.StatusOK, scrapeOK)
	})
	for range 2 {
		if _, err := c.Scrape(context.Background(), &ScrapeRequest{URL: "https://gainflow.ai"}); err != nil {
			t.Fatal(err)
		}
	}
	if keys := keysOf(*reqs); keys[0] == keys[1] {
		t.Fatalf("two calls shared key %q", keys[0])
	}
}

func TestCallerKeyIsKept(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, http.StatusOK, scrapeOK)
	})
	_, err := c.Scrape(context.Background(), &ScrapeRequest{URL: "https://gainflow.ai"}, WithIdempotencyKey("job-4821"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Scrape(context.Background(), &ScrapeRequest{URL: "https://gainflow.ai"}, WithHeader("Idempotency-Key", "job-4822"))
	if err != nil {
		t.Fatal(err)
	}
	if got := keysOf(*reqs); got[0] != "job-4821" || got[1] != "job-4822" {
		t.Fatalf("keys = %q", got)
	}
}

func TestNoKeyOnGetOrWithoutRetries(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, http.StatusOK, scrapeOK)
	})
	if _, err := c.EstimateScrape(context.Background(), "https://gainflow.ai", nil); err != nil {
		t.Fatal(err)
	}
	c.maxRetries = 0
	if _, err := c.Scrape(context.Background(), &ScrapeRequest{URL: "https://gainflow.ai"}); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(*reqs); got[0] != "" || got[1] != "" {
		t.Fatalf("keys = %q, want none", got)
	}
}

func TestWaitsOnInProgressWithoutSpendingRetries(t *testing.T) {
	c, reqs, sleeps := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusBadGateway, `{"code":"X","title":"x","status":502}`)
		case 2, 3:
			w.Header().Set("Retry-After", "2")
			writeJSON(w, http.StatusConflict, `{"code":"CONFLICT","title":"in progress","status":409}`)
		default:
			writeJSON(w, http.StatusOK, scrapeOK)
		}
	})
	c.maxRetries = 1
	page, err := c.Scrape(context.Background(), &ScrapeRequest{URL: "https://gainflow.ai"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Data.URL != "https://gainflow.ai" {
		t.Fatalf("page = %+v", page)
	}
	keys := keysOf(*reqs)
	if len(keys) != 4 || keys[0] != keys[3] {
		t.Fatalf("keys = %q, want one key on 4 requests", keys)
	}
	want := []time.Duration{300 * time.Millisecond, 2 * time.Second, 2 * time.Second}
	if len(*sleeps) != len(want) {
		t.Fatalf("sleeps = %v, want %v", *sleeps, want)
	}
	for i := range want {
		if (*sleeps)[i] != want[i] {
			t.Fatalf("sleeps = %v, want %v", *sleeps, want)
		}
	}
}

func TestConflictWithoutRetryAfterIsReturned(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, http.StatusConflict, `{"code":"CONFLICT","title":"reused","status":409}`)
	})
	_, err := c.Scrape(context.Background(), &ScrapeRequest{URL: "https://gainflow.ai"}, WithIdempotencyKey("reused"))
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict {
		t.Fatalf("err = %v, want *Error 409", err)
	}
	if len(*reqs) != 1 {
		t.Fatalf("%d requests, want 1", len(*reqs))
	}
}

func TestNewIdempotencyKeyIsUUIDv4(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		k := newIdempotencyKey()
		if !uuidV4.MatchString(k) || seen[k] {
			t.Fatalf("bad or repeated key %q", k)
		}
		seen[k] = true
	}
}
