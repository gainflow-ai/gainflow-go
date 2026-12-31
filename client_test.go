package gainflow

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type recorded struct {
	method, path, query string
	header              http.Header
	body                map[string]any
}

// fakeAPI serves handler and records every request.
func fakeAPI(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, n int)) (*Client, *[]recorded, *[]time.Duration) {
	t.Helper()
	var reqs []recorded
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := recorded{method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery, header: r.Header.Clone()}
		if data, _ := io.ReadAll(r.Body); len(data) > 0 {
			if err := json.Unmarshal(data, &rec.body); err != nil {
				t.Errorf("request body is not JSON: %s", data)
			}
		}
		reqs = append(reqs, rec)
		handler(w, r, int(calls.Add(1)))
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(WithAPIKey("gf_live_test"), WithBaseURL(srv.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}
	var sleeps []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error {
		sleeps = append(sleeps, d)
		return nil
	}
	return c, &reqs, &sleeps
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func TestNewClientKeyAndBaseURL(t *testing.T) {
	t.Setenv("GAINFLOW_API_KEY", "")
	t.Setenv("GAINFLOW_BASE_URL", "")
	if _, err := NewClient(); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("want ErrMissingAPIKey, got %v", err)
	}

	t.Setenv("GAINFLOW_API_KEY", " gf_live_env ")
	t.Setenv("GAINFLOW_BASE_URL", "https://staging.example.com/")
	c, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	if c.apiKey != "gf_live_env" || c.baseURL != "https://staging.example.com" {
		t.Fatalf("env not read: key %q url %q", c.apiKey, c.baseURL)
	}

	c, err = NewClient(WithAPIKey("gf_live_opt"), WithBaseURL("https://other.example.com"), WithMaxRetries(9))
	if err != nil {
		t.Fatal(err)
	}
	if c.apiKey != "gf_live_opt" || c.baseURL != "https://other.example.com" || c.maxRetries != 5 {
		t.Fatalf("options not applied: %+v", c)
	}
}

func TestScrapeSendsRequestAndDecodes(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		writeJSON(w, 200, `{"data":{"url":"https://gainflow.ai/pricing","final_url":"https://gainflow.ai/pricing","markdown":"# Pricing","parsed":{"plans":["Free","Starter"]}},
			"meta":{"request_id":"req_1","status_code":200,"outcome":"ok","content_type":"text/html","fetched_at":"2026-12-11T10:00:00Z","cached":false,"country":"US","credits_used":1,"credits_breakdown":{"base":1},"credits_remaining":999,"duration_ms":420}}`)
	})
	res, err := c.Scrape(context.Background(), &ScrapeRequest{
		URL:       "https://gainflow.ai/pricing",
		Formats:   []ScrapeFormat{FormatMarkdown},
		Parse:     map[string]string{"plans": "h3"},
		MaxAgeSec: Ptr(0),
	}, WithIdempotencyKey("job-1"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Data.Markdown != "# Pricing" || res.Data.Parsed["plans"][1] != "Starter" {
		t.Fatalf("bad data: %+v", res.Data)
	}
	if res.Meta.RequestID != "req_1" || *res.Meta.CreditsRemaining != 999 || res.Meta.Outcome != OutcomeOK {
		t.Fatalf("bad meta: %+v", res.Meta)
	}
	if !res.Meta.FetchedAt.Equal(time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("bad time: %v", res.Meta.FetchedAt)
	}

	got := (*reqs)[0]
	if got.method != "POST" || got.path != "/v1/scrape" {
		t.Fatalf("bad route %s %s", got.method, got.path)
	}
	for name, want := range map[string]string{
		"Authorization":   "Bearer gf_live_test",
		"Idempotency-Key": "job-1",
		"Content-Type":    "application/json",
		"Accept":          "application/json",
		"User-Agent":      "gainflow-go/" + Version,
	} {
		if got.header.Get(name) != want {
			t.Errorf("%s = %q, want %q", name, got.header.Get(name), want)
		}
	}
	if got.body["max_age_sec"] != float64(0) || got.body["url"] != "https://gainflow.ai/pricing" {
		t.Fatalf("bad body: %v", got.body)
	}
	if _, ok := got.body["only_main_content"]; ok {
		t.Fatalf("unset field sent: %v", got.body)
	}
}

func TestRetriesTransientStatuses(t *testing.T) {
	c, reqs, sleeps := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch n {
		case 1:
			writeJSON(w, 503, `{"code":"UPSTREAM_FAILED","title":"busy"}`)
		case 2:
			w.Header().Set("Retry-After", "3")
			writeJSON(w, 429, `{"code":"RATE_LIMITED","title":"slow down"}`)
		default:
			writeJSON(w, 200, `{"account_id":"acc","plan":"free","status":"active","available_credits":10,"reserved_credits":0}`)
		}
	})
	bal, err := c.Account.Balance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if bal.AvailableCredits != 10 || len(*reqs) != 3 {
		t.Fatalf("balance %+v after %d calls", bal, len(*reqs))
	}
	want := []time.Duration{300 * time.Millisecond, 3 * time.Second}
	if len(*sleeps) != 2 || (*sleeps)[0] != want[0] || (*sleeps)[1] != want[1] {
		t.Fatalf("sleeps %v, want %v", *sleeps, want)
	}
}

func TestRetriesExhaustedReturnsError(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		w.Header().Set("Retry-After", "60")
		writeJSON(w, 429, `{"type":"about:blank","title":"Too many requests","status":429,"code":"RATE_LIMITED","request_id":"req_9","rate_limit_per_minute":20}`)
	})
	_, err := c.Search(context.Background(), &SearchRequest{Query: "gainflow"})
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *Error, got %v", err)
	}
	if len(*reqs) != 3 {
		t.Fatalf("want 3 attempts, got %d", len(*reqs))
	}
	if apiErr.StatusCode != 429 || apiErr.Code != CodeRateLimited || apiErr.RequestID != "req_9" ||
		apiErr.RateLimitPerMinute != 20 || apiErr.RetryAfter != 15*time.Second {
		t.Fatalf("bad error: %+v", apiErr)
	}
	if !IsCode(err, CodeRateLimited) {
		t.Fatal("IsCode false")
	}
}

func TestClientErrorsAreNotRetried(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		w.Header().Set("X-Request-Id", "req_hdr")
		writeJSON(w, 402, `{"type":"https://docs.gainflow.ai/errors#insufficient-credits","title":"Insufficient credits","status":402,"detail":"Top up to continue.","code":"INSUFFICIENT_CREDITS","retry_after_sec":0}`)
	})
	_, err := c.Brands.Get(context.Background(), "stripe.com", nil)
	if len(*reqs) != 1 {
		t.Fatalf("402 retried %d times", len(*reqs))
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != CodeInsufficientCredit || apiErr.RequestID != "req_hdr" || apiErr.Detail != "Top up to continue." {
		t.Fatalf("bad error: %#v", err)
	}
	want := "gainflow: 402 INSUFFICIENT_CREDITS: Insufficient credits: Top up to continue. (request_id=req_hdr)"
	if err.Error() != want {
		t.Fatalf("message %q", err.Error())
	}
}

func TestNonJSONErrorBody(t *testing.T) {
	c, _, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		w.WriteHeader(500)
		_, _ = io.WriteString(w, "upstream exploded")
	})
	_, err := c.Map(context.Background(), &MapRequest{URL: "https://gainflow.ai"})
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 500 || apiErr.Code != CodeInternalError || apiErr.Detail != "upstream exploded" || apiErr.Title != "Internal Server Error" {
		t.Fatalf("bad error: %#v", err)
	}
}

type flakyTransport struct {
	failures int
	calls    int
	next     http.RoundTripper
}

func (f *flakyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	f.calls++
	if f.calls <= f.failures {
		return nil, errors.New("connection reset")
	}
	return f.next.RoundTrip(r)
}

func TestRetriesNetworkErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, `{"currency":"usd","plans":[],"packs":[]}`)
	}))
	defer srv.Close()
	ft := &flakyTransport{failures: 2, next: http.DefaultTransport}
	c, err := NewClient(WithAPIKey("k"), WithBaseURL(srv.URL), WithHTTPClient(&http.Client{Transport: ft}))
	if err != nil {
		t.Fatal(err)
	}
	c.sleep = func(context.Context, time.Duration) error { return nil }
	if _, err := c.Billing.Prices(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ft.calls != 3 {
		t.Fatalf("want 3 attempts, got %d", ft.calls)
	}

	ft = &flakyTransport{failures: 10, next: http.DefaultTransport}
	c, _ = NewClient(WithAPIKey("k"), WithBaseURL(srv.URL), WithHTTPClient(&http.Client{Transport: ft}), WithMaxRetries(0))
	if _, err := c.Billing.Prices(context.Background()); err == nil || !strings.Contains(err.Error(), "connection reset") || ft.calls != 1 {
		t.Fatalf("want one failed attempt, got %v after %d", err, ft.calls)
	}
}

func TestCanceledContextStopsRetries(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		writeJSON(w, 503, `{}`)
	})
	ctx, cancel := context.WithCancel(context.Background())
	c.sleep = func(ctx context.Context, d time.Duration) error {
		cancel()
		return sleepContext(ctx, d)
	}
	_, err := c.Account.Balance(ctx)
	if !errors.Is(err, context.Canceled) || len(*reqs) != 1 {
		t.Fatalf("want context.Canceled after 1 call, got %v after %d", err, len(*reqs))
	}
}

func TestDoEscapeHatch(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		writeJSON(w, 200, `{"credits":1}`)
	})
	var out map[string]any
	err := c.Do(context.Background(), http.MethodGet, "v1/scrape/estimate?url=https://gainflow.ai", nil, &out, WithHeader("X-Trace", "abc"))
	if err != nil || out["credits"] != float64(1) {
		t.Fatalf("out %v err %v", out, err)
	}
	got := (*reqs)[0]
	if got.path != "/v1/scrape/estimate" || got.header.Get("X-Trace") != "abc" || got.header.Get("Content-Type") != "" {
		t.Fatalf("bad request: %+v", got)
	}
}

func TestRequiredFields(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {})
	ctx := context.Background()
	checks := []error{}
	_, err := c.Scrape(ctx, &ScrapeRequest{})
	checks = append(checks, err)
	_, err = c.Search(ctx, nil)
	checks = append(checks, err)
	_, err = c.Brands.Get(ctx, " ", nil)
	checks = append(checks, err)
	_, err = c.Brands.Lookup(ctx, &BrandLookupRequest{})
	checks = append(checks, err)
	_, err = c.Monitors.Get(ctx, "")
	checks = append(checks, err)
	_, err = c.Crawls.Cancel(ctx, "")
	checks = append(checks, err)
	for i, err := range checks {
		if err == nil {
			t.Errorf("check %d: want an error", i)
		}
	}
	if len(*reqs) != 0 {
		t.Fatalf("invalid input reached the API %d times", len(*reqs))
	}
}

func TestParseRetryAfter(t *testing.T) {
	for in, want := range map[string]time.Duration{"2": 2 * time.Second, "0.5": 500 * time.Millisecond, "120": 15 * time.Second} {
		if got, ok := parseRetryAfter(in); !ok || got != want {
			t.Errorf("%q: got %v %v", in, got, ok)
		}
	}
	if _, ok := parseRetryAfter("soon"); ok {
		t.Error("garbage parsed")
	}
	if got, ok := parseRetryAfter(time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)); !ok || got != 15*time.Second {
		t.Errorf("date: %v %v", got, ok)
	}
}

func TestDefaultAndScrapeAutoScalingTimeout(t *testing.T) {
	c, err := NewClient(WithAPIKey("gf_live_test"))
	if err != nil {
		t.Fatal(err)
	}
	if c.httpClient.Timeout != 80*time.Second {
		t.Fatalf("default timeout = %v, want 80s", c.httpClient.Timeout)
	}

	// Verify Scrape extends per-call HTTP timeout when req.TimeoutMS + 15s exceeds client timeout
	// without mutating the shared Client.httpClient.
	var sawDeadline time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, `{"data":{"url":"https://example.com","final_url":"https://example.com","markdown":"ok"},"meta":{"request_id":"r1","status_code":200,"outcome":"ok","content_type":"text/html","fetched_at":"2026-12-31T10:00:00Z","cached":false,"country":"US","credits_used":1,"duration_ms":10}}`)
	}))
	t.Cleanup(srv.Close)
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if dl, ok := req.Context().Deadline(); ok {
			sawDeadline = time.Until(dl)
		}
		return http.DefaultTransport.RoundTrip(req)
	})
	sc, err := NewClient(
		WithAPIKey("gf_live_test"),
		WithBaseURL(srv.URL),
		WithHTTPClient(&http.Client{Timeout: 80 * time.Second, Transport: rt}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sc.Scrape(context.Background(), &ScrapeRequest{
		URL:       "https://example.com",
		TimeoutMS: 120_000,
	}); err != nil {
		t.Fatal(err)
	}
	if sawDeadline < 130*time.Second || sawDeadline > 140*time.Second {
		t.Fatalf("expected scaled HTTP deadline ~135s, got %v", sawDeadline)
	}
	if sc.httpClient.Timeout != 80*time.Second {
		t.Fatalf("shared client timeout mutated to %v", sc.httpClient.Timeout)
	}
}
