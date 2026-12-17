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

// Brand sections. A lookup costs the same with or without the KYB audit.
const (
	IncludeStyleguide BrandInclude = "styleguide"
	IncludeKYB        BrandInclude = "kyb"
)

// BrandsService looks up brand kits (logos, colors, fonts, styleguide), KYB
// audits, DESIGN.md files and logo image URLs.
type BrandsService struct{ c *Client }

// BrandParams tunes Get and DesignMD.
type BrandParams struct {
	// Include defaults to styleguide. Add IncludeKYB for the KYB audit.
	Include []BrandInclude
	// Country is an ISO 3166-1 alpha-2 code.
	Country string
	// MaxAgeSec accepts a stored profile up to this old (default 30 days).
	MaxAgeSec *int
	// Refresh reads the site again instead of using a stored profile.
	Refresh bool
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

// BrandLookupRequest looks up a brand by domain, URL or e-mail address.
type BrandLookupRequest struct {
	Domain string `json:"domain,omitempty"`
	URL    string `json:"url,omitempty"`
	Email  string `json:"email,omitempty"`
	// Include defaults to styleguide. Add IncludeKYB for the KYB audit.
	Include []BrandInclude `json:"include,omitempty"`
	// Format "design_md" also fills BrandResponse.DesignMD.
	Format    string `json:"format,omitempty"`
	Country   string `json:"country,omitempty"`
	MaxAgeSec *int   `json:"max_age_sec,omitempty"`
	Refresh   bool   `json:"refresh,omitempty"`
	ZDR       bool   `json:"zdr,omitempty"`
}

// Lookup finds a brand from a domain, a page URL or an e-mail address.
// Accepts [WithIdempotencyKey].
func (s *BrandsService) Lookup(ctx context.Context, req *BrandLookupRequest, opts ...RequestOption) (*BrandResponse, error) {
	if req == nil || (req.Domain == "" && req.URL == "" && req.Email == "") {
		return nil, errors.New("gainflow: BrandLookupRequest needs Domain, URL or Email")
	}
	var out BrandResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/lookup", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BrandBatchRequest looks up to 25 domains in one call.
type BrandBatchRequest struct {
	Domains []string       `json:"domains"`
	Include []BrandInclude `json:"include,omitempty"`
	// Format "design_md" also fills BrandBatchItem.DesignMD.
	Format    string `json:"format,omitempty"`
	Country   string `json:"country,omitempty"`
	MaxAgeSec *int   `json:"max_age_sec,omitempty"`
	Refresh   bool   `json:"refresh,omitempty"`
	ZDR       bool   `json:"zdr,omitempty"`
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
	DesignMD string          `json:"design_md,omitempty"`
	Error    *BrandItemError `json:"error,omitempty"`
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

// Batch looks up to 25 domains at once. Accepts [WithIdempotencyKey].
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
	DesignMD string    `json:"design_md,omitempty"`
	Meta     BrandMeta `json:"meta"`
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
	return withQuery(u, q)
}
