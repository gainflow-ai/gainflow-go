// Package gainflow is the official Go client for the Gainflow API
// (https://api.gainflow.ai): read web pages, search the web, map and crawl
// sites, run batches, look up brand kits with KYB audits, and watch pages for
// changes.
//
// Create a client once and reuse it. It reads the API key from the
// GAINFLOW_API_KEY environment variable unless you pass [WithAPIKey]:
//
//	gf, err := gainflow.NewClient()
//	if err != nil {
//		log.Fatal(err)
//	}
//	page, err := gf.Scrape(ctx, &gainflow.ScrapeRequest{URL: "https://gainflow.ai/pricing"})
//
// Every method takes a [context.Context] first. Transient failures (408, 429,
// 502, 503, 504 and network errors) are retried with exponential backoff, and
// any other non-2xx answer is returned as an [*Error]. Every POST carries an
// Idempotency-Key (a random one unless you pass [WithIdempotencyKey]), so a
// retry never runs a paid call twice.
package gainflow

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

// Version is the version of this SDK, sent in the User-Agent header.
const Version = "0.10.0"

const (
	// DefaultBaseURL is the Gainflow REST API.
	DefaultBaseURL = "https://api.gainflow.ai"
	// DefaultLogoCDNURL serves brand logos as images (see [LogoURL]).
	DefaultLogoCDNURL = "https://img.gainflow.ai"

	defaultTimeout    = 80 * time.Second
	defaultMaxRetries = 2
	maxMaxRetries     = 5
)

// ErrMissingAPIKey is returned by [NewClient] when no API key was passed and
// GAINFLOW_API_KEY is empty.
var ErrMissingAPIKey = errors.New("gainflow: missing API key: pass gainflow.WithAPIKey or set GAINFLOW_API_KEY")

// Client calls the Gainflow API. It is safe for concurrent use.
type Client struct {
	// Ads searches and looks up public ad transparency libraries.
	Ads *AdsService
	// Brands looks up brand kits, KYB audits, company context, DESIGN.md files,
	// store profiles and logos, and finds and follows companies.
	Brands *BrandsService
	// Crawls follows links from a start URL and reads every page it finds.
	Crawls *CrawlsService
	// Batches reads up to 10,000 known URLs (1,000 on Free) in the background.
	Batches *BatchesService
	// Monitors watches pages and reports what changed.
	Monitors *MonitorsService
	// Webhooks registers endpoints that receive job and monitor events.
	Webhooks *WebhooksService
	// Destinations manages where events go: webhooks, Telegram chats, Slack
	// channels and e-mail addresses.
	Destinations *DestinationsService
	// TelegramLinks connects Telegram chats as destinations.
	TelegramLinks *TelegramLinksService
	// Results reads the stored result of an earlier call by its request ID.
	Results *ResultsService
	// Account reads the credit balance and usage history and sets alerts.
	Account *AccountService
	// Billing reads plans, credit packs and the billing summary.
	Billing *BillingService

	apiKey     string
	keyless    bool
	baseURL    string
	logoCDNURL string
	userAgent  string
	httpClient *http.Client
	maxRetries int
	sleep      func(ctx context.Context, d time.Duration) error
}

// Option configures a [Client].
type Option func(*Client)

// WithAPIKey sets the API key (gf_live_...). Without it the client reads
// GAINFLOW_API_KEY.
func WithAPIKey(key string) Option {
	return func(c *Client) { c.apiKey = strings.TrimSpace(key) }
}

// WithKeyless enables keyless trial mode for basic Scrape and Search calls
// without sending an Authorization header (subject to a small daily per-IP cap).
func WithKeyless() Option {
	return func(c *Client) { c.keyless = true }
}

// WithBaseURL overrides the API address. Without it the client reads
// GAINFLOW_BASE_URL, then falls back to [DefaultBaseURL].
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = strings.TrimSpace(url) }
}

// WithHTTPClient sets the HTTP client used for every call. Its Timeout, if
// set, limits each attempt. The default client has an 80 second timeout.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTimeout sets the timeout of each attempt on the default HTTP client.
// Prefer a context deadline to limit a whole call including retries.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.httpClient = &http.Client{Timeout: d} }
}

// WithMaxRetries sets how many times a transient failure is retried
// (default 2, at most 5, 0 turns retries off).
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = min(max(n, 0), maxMaxRetries) }
}

// WithLogoCDNURL overrides the logo image host used by [BrandsService.LogoURL].
func WithLogoCDNURL(url string) Option {
	return func(c *Client) { c.logoCDNURL = strings.TrimSpace(url) }
}

// WithUserAgent appends a product token, such as "my-app/1.2", to the
// User-Agent header.
func WithUserAgent(product string) Option {
	return func(c *Client) {
		if p := strings.TrimSpace(product); p != "" {
			c.userAgent = "gainflow-go/" + Version + " " + p
		}
	}
}

// NewClient creates a client. It returns [ErrMissingAPIKey] when no key was
// passed with [WithAPIKey] and GAINFLOW_API_KEY is empty.
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{
		userAgent:  "gainflow-go/" + Version,
		httpClient: &http.Client{Timeout: defaultTimeout},
		maxRetries: defaultMaxRetries,
		sleep:      sleepContext,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.apiKey == "" && !c.keyless {
		c.apiKey = strings.TrimSpace(os.Getenv("GAINFLOW_API_KEY"))
	}
	if c.apiKey == "" && !c.keyless {
		return nil, ErrMissingAPIKey
	}
	if c.baseURL == "" {
		c.baseURL = strings.TrimSpace(os.Getenv("GAINFLOW_BASE_URL"))
	}
	if c.baseURL == "" {
		c.baseURL = DefaultBaseURL
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.logoCDNURL == "" {
		c.logoCDNURL = DefaultLogoCDNURL
	}

	c.Ads = &AdsService{c: c}
	c.Brands = &BrandsService{c: c}
	c.Crawls = &CrawlsService{c: c}
	c.Batches = &BatchesService{c: c}
	c.Monitors = &MonitorsService{c: c}
	c.Webhooks = &WebhooksService{c: c}
	c.Destinations = &DestinationsService{c: c}
	c.TelegramLinks = &TelegramLinksService{c: c}
	c.Results = &ResultsService{c: c}
	c.Account = &AccountService{c: c}
	c.Billing = &BillingService{c: c}
	return c, nil
}

// RequestOption changes a single call.
type RequestOption func(*requestConfig)

type requestConfig struct {
	idempotencyKey string
	headers        http.Header
	minTimeout     time.Duration
}

func withMinTimeout(d time.Duration) RequestOption {
	return func(rc *requestConfig) {
		if d > rc.minTimeout {
			rc.minTimeout = d
		}
	}
}

// WithIdempotencyKey sends an Idempotency-Key header (at most 128 characters).
// The API stores the answer for 24 hours, so repeating a paid call with the
// same key and body never charges twice. Reusing a key with a different body
// returns a 409 CONFLICT [*Error].
func WithIdempotencyKey(key string) RequestOption {
	return func(rc *requestConfig) { rc.idempotencyKey = key }
}

// WithHeader adds a header to a single call.
func WithHeader(name, value string) RequestOption {
	return func(rc *requestConfig) {
		if rc.headers == nil {
			rc.headers = http.Header{}
		}
		rc.headers.Add(name, value)
	}
}

// Ptr returns a pointer to v. Use it for optional fields whose zero value
// means something, such as MaxAgeSec: gainflow.Ptr(0) asks for a fresh copy.
func Ptr[T any](v T) *T { return &v }

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
