package gainflow

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// BrandInclude is a section a brand lookup can return.
type BrandInclude string

// Brand sections. A lookup costs the same with or without the KYB audit and
// the screenshot.
const (
	IncludeStyleguide BrandInclude = "styleguide"
	IncludeKYB        BrandInclude = "kyb"
	// IncludeScreenshot adds an image of the homepage to BrandAssets.
	IncludeScreenshot BrandInclude = "screenshot"
	// IncludeContext adds BrandProfile.Context, a description of the company
	// written by an AI model from its own pages, for 5 more credits. They are
	// not charged when the context could not be written.
	IncludeContext BrandInclude = "context"
)

// BrandsService looks up brand kits (logos, colors, fonts, styleguide), KYB
// audits, company context, DESIGN.md files and logo image URLs, finds companies
// by name, and follows their changes.
type BrandsService struct{ c *Client }

// BrandParams tunes Get, ByTicker, ByISIN, ByCrypto, DesignMD and ContextMD.
type BrandParams struct {
	// Include defaults to styleguide. Add IncludeKYB for the KYB audit.
	Include []BrandInclude
	// Country is an ISO 3166-1 alpha-2 code.
	Country string
	// MaxAgeSec accepts a stored profile up to this old (default 30 days).
	MaxAgeSec *int
	// Refresh reads the site again instead of using a stored profile.
	Refresh bool
	// CacheOnly answers from a stored profile or not at all: a domain without
	// one is a NOT_FOUND [*Error] and costs nothing. See [BrandsService.Prewarm].
	CacheOnly bool
	// ZDR skips caching and result retention (Scale and Enterprise plans).
	ZDR bool
}

func (p *BrandParams) query(format string) url.Values {
	q := url.Values{}
	if format != "" {
		q.Set("format", format)
	}
	if p == nil {
		return q
	}
	if len(p.Include) > 0 {
		parts := make([]string, len(p.Include))
		for i, inc := range p.Include {
			parts[i] = string(inc)
		}
		q.Set("include", strings.Join(parts, ","))
	}
	if p.Country != "" {
		q.Set("country", p.Country)
	}
	if p.MaxAgeSec != nil {
		q.Set("max_age_sec", strconv.Itoa(*p.MaxAgeSec))
	}
	if p.Refresh {
		q.Set("refresh", "true")
	}
	if p.CacheOnly {
		q.Set("cache_only", "true")
	}
	if p.ZDR {
		q.Set("zdr", "true")
	}
	return q
}

// Get returns the brand profile of a domain, such as "stripe.com". A lookup
// whose site cannot be read costs nothing.
func (s *BrandsService) Get(ctx context.Context, domain string, params *BrandParams, opts ...RequestOption) (*BrandResponse, error) {
	if err := requireID("domain", domain); err != nil {
		return nil, err
	}
	var out BrandResponse
	path := withQuery("/v1/brands/"+pathEscape(domain), params.query(""))
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DesignMD returns the brand as a DESIGN.md file, ready for a coding agent.
func (s *BrandsService) DesignMD(ctx context.Context, domain string, params *BrandParams, opts ...RequestOption) (string, error) {
	if err := requireID("domain", domain); err != nil {
		return "", err
	}
	path := withQuery("/v1/brands/"+pathEscape(domain), params.query("design_md"))
	return s.c.doText(ctx, http.MethodGet, path, opts)
}

// BrandLookupRequest looks up a brand by one of: domain, URL, e-mail address,
// stock ticker, ISIN or crypto symbol.
type BrandLookupRequest struct {
	Domain string `json:"domain,omitempty"`
	URL    string `json:"url,omitempty"`
	Email  string `json:"email,omitempty"`
	// Ticker is a stock ticker, such as "NKE" or "SAP.DE".
	Ticker string `json:"ticker,omitempty"`
	ISIN   string `json:"isin,omitempty"`
	// Crypto is a cryptocurrency symbol, such as "BTC".
	Crypto string `json:"crypto,omitempty"`
	// Include defaults to styleguide. Add IncludeKYB for the KYB audit.
	Include []BrandInclude `json:"include,omitempty"`
	// Format "design_md" also fills BrandResponse.DesignMD, and "context_md"
	// fills BrandResponse.ContextMD.
	Format    string `json:"format,omitempty"`
	Country   string `json:"country,omitempty"`
	MaxAgeSec *int   `json:"max_age_sec,omitempty"`
	Refresh   bool   `json:"refresh,omitempty"`
	// CacheOnly answers from a stored profile or with a NOT_FOUND [*Error].
	CacheOnly bool `json:"cache_only,omitempty"`
	ZDR       bool `json:"zdr,omitempty"`
}

// Lookup finds a brand from a domain, a page URL, an e-mail address, a stock
// ticker, an ISIN or a crypto symbol.
// Accepts [WithIdempotencyKey].
func (s *BrandsService) Lookup(ctx context.Context, req *BrandLookupRequest, opts ...RequestOption) (*BrandResponse, error) {
	if req == nil || req.Domain+req.URL+req.Email+req.Ticker+req.ISIN+req.Crypto == "" {
		return nil, errors.New("gainflow: BrandLookupRequest needs Domain, URL, Email, Ticker, ISIN or Crypto")
	}
	var out BrandResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/lookup", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BrandBatchRequest looks up to 100 domains in one call.
type BrandBatchRequest struct {
	Domains []string       `json:"domains"`
	Include []BrandInclude `json:"include,omitempty"`
	// Format "design_md" also fills BrandBatchItem.DesignMD, and "context_md"
	// fills BrandBatchItem.ContextMD.
	Format    string `json:"format,omitempty"`
	Country   string `json:"country,omitempty"`
	MaxAgeSec *int   `json:"max_age_sec,omitempty"`
	Refresh   bool   `json:"refresh,omitempty"`
	// CacheOnly reads stored profiles only; a domain without one fails as an
	// item and costs nothing.
	CacheOnly bool `json:"cache_only,omitempty"`
	ZDR       bool `json:"zdr,omitempty"`
}

// BrandBatchResponse holds one item per domain, in request order.
type BrandBatchResponse struct {
	Data BrandBatchData `json:"data"`
	Meta BrandBatchMeta `json:"meta"`
}

// BrandBatchData is the per-domain results of a batch lookup.
type BrandBatchData struct {
	Items       []BrandBatchItem `json:"items"`
	Total       int              `json:"total"`
	Succeeded   int              `json:"succeeded"`
	CachedCount int              `json:"cached_count"`
}

// BrandBatchItem is the result for one domain: Data when OK, Error otherwise.
type BrandBatchItem struct {
	Domain     string        `json:"domain"`
	OK         bool          `json:"ok"`
	Cached     bool          `json:"cached"`
	StatusCode int           `json:"status_code"`
	Data       *BrandProfile `json:"data,omitempty"`
	// DesignMD is set when the batch asked for Format "design_md".
	DesignMD string `json:"design_md,omitempty"`
	// ContextMD is set when the batch asked for Format "context_md".
	ContextMD string `json:"context_md,omitempty"`
	// MissingIncludes lists the sections that could not be made for the domain,
	// and Warnings says why.
	MissingIncludes []BrandInclude  `json:"missing_includes,omitempty"`
	Warnings        []string        `json:"warnings,omitempty"`
	Error           *BrandItemError `json:"error,omitempty"`
}

// BrandItemError says why one domain of a batch failed.
type BrandItemError struct {
	Code   string `json:"code"`
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
}

// BrandBatchMeta is the request ID, timing and cost of a batch lookup.
type BrandBatchMeta struct {
	RequestID        string `json:"request_id"`
	CreditsUsed      int    `json:"credits_used"`
	CreditsRemaining *int   `json:"credits_remaining,omitempty"`
	DurationMS       int    `json:"duration_ms"`
}

// Batch looks up to 100 domains at once. Accepts [WithIdempotencyKey].
func (s *BrandsService) Batch(ctx context.Context, req *BrandBatchRequest, opts ...RequestOption) (*BrandBatchResponse, error) {
	if req == nil || len(req.Domains) == 0 {
		return nil, errors.New("gainflow: BrandBatchRequest.Domains is required")
	}
	var out BrandBatchResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/batch", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BrandResponse is a brand profile and how it was found.
type BrandResponse struct {
	Data BrandProfile `json:"data"`
	// DesignMD is set when the lookup asked for Format "design_md".
	DesignMD string `json:"design_md,omitempty"`
	// ContextMD is set when the lookup asked for Format "context_md".
	ContextMD string    `json:"context_md,omitempty"`
	Meta      BrandMeta `json:"meta"`
}

// BrandMeta describes a brand lookup and what it cost.
type BrandMeta struct {
	RequestID  string      `json:"request_id"`
	StatusCode int         `json:"status_code"`
	Outcome    SiteOutcome `json:"outcome,omitempty"`
	FetchedAt  time.Time   `json:"fetched_at"`
	Cached     bool        `json:"cached"`
	// CacheLayer is "redis", "postgres" or "origin".
	CacheLayer string `json:"cache_layer,omitempty"`
	Country    string `json:"country"`
	Engine     string `json:"engine,omitempty"`
	// ResolutionMode is "offsite_fallback" when the homepage was unavailable
	// and public sources, listed in OffsiteSources, were used.
	ResolutionMode   string         `json:"resolution_mode,omitempty"`
	OffsiteSources   []string       `json:"offsite_sources,omitempty"`
	CreditsUsed      int            `json:"credits_used"`
	CreditsBreakdown map[string]int `json:"credits_breakdown,omitempty"`
	CreditsRemaining *int           `json:"credits_remaining,omitempty"`
	DurationMS       int            `json:"duration_ms"`
	// ResolvedIdentifier is set when the lookup used a ticker, ISIN or crypto
	// symbol, and ResolvedTransaction when it used a statement line.
	ResolvedIdentifier  *BrandResolvedIdentifier  `json:"resolved_identifier,omitempty"`
	ResolvedTransaction *BrandResolvedTransaction `json:"resolved_transaction,omitempty"`
	// MissingIncludes lists the sections that could not be made for the site,
	// and Warnings says why.
	MissingIncludes []BrandInclude `json:"missing_includes,omitempty"`
	Warnings        []string       `json:"warnings,omitempty"`
}

// LogoOptions shapes a logo image URL. Every field is optional.
type LogoOptions struct {
	// Size is the edge in pixels (16 to 512).
	Size int
	// Theme is "light" or "dark".
	Theme     string
	Greyscale bool
	// Format is "auto", "svg", "png" or "webp". Spreadsheets need "png".
	Format string
	// Fallback is "lettermark" (default) or "404".
	Fallback string
	// Retina doubles the pixels for the same Size.
	Retina bool
	// Token is a publishable token (gf_pub_...) from your API keys page. It is
	// safe to show in a browser.
	Token string
}

// LogoURL returns the image URL of a domain's logo on the logo CDN set with
// [WithLogoCDNURL]. It makes no request and costs nothing.
func (s *BrandsService) LogoURL(domain string, opts *LogoOptions) string {
	return logoURL(s.c.logoCDNURL, domain, opts)
}

// LogoURL returns the image URL of a domain's logo on img.gainflow.ai, for
// use in an <img> tag or a spreadsheet IMAGE formula. It makes no request and
// needs no API key.
func LogoURL(domain string, opts *LogoOptions) string {
	return logoURL(DefaultLogoCDNURL, domain, opts)
}

func logoURL(base, domain string, opts *LogoOptions) string {
	u := strings.TrimRight(base, "/") + "/" + pathEscape(domain)
	if opts == nil {
		return u
	}
	q := url.Values{}
	if opts.Size > 0 {
		q.Set("size", strconv.Itoa(opts.Size))
	}
	if opts.Theme != "" {
		q.Set("theme", opts.Theme)
	}
	if opts.Greyscale {
		q.Set("greyscale", "true")
	}
	if opts.Format != "" {
		q.Set("format", opts.Format)
	}
	if opts.Fallback != "" {
		q.Set("fallback", opts.Fallback)
	}
	if opts.Retina {
		q.Set("retina", "true")
	}
	if opts.Token != "" {
		q.Set("token", opts.Token)
	}
	return withQuery(u, q)
}

// ScreenshotURL returns the image URL of a company's homepage on the host set
// with [WithLogoCDNURL]. See the function [ScreenshotURL].
func (s *BrandsService) ScreenshotURL(domain, token string) string {
	return screenshotURL(s.c.logoCDNURL, domain, token)
}

// ScreenshotURL returns the image URL of a company's homepage on
// img.gainflow.ai. The image exists once a lookup included IncludeScreenshot.
// token is a publishable token (gf_pub_...) from your API keys page. It makes
// no request and costs nothing.
func ScreenshotURL(domain, token string) string {
	return screenshotURL(DefaultLogoCDNURL, domain, token)
}

func screenshotURL(base, domain, token string) string {
	q := url.Values{}
	if token != "" {
		q.Set("token", token)
	}
	return withQuery(strings.TrimRight(base, "/")+"/"+pathEscape(domain)+"/screenshot", q)
}
