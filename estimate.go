package gainflow

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// EstimateScrapeParams tunes EstimateScrape.
type EstimateScrapeParams struct {
	// Extract counts JSON extraction (+4 credits) in the estimate.
	Extract bool
}

// ScrapeEstimate is what reading a page on one domain is expected to cost.
// Text fields the API leaves null decode to an empty string.
type ScrapeEstimate struct {
	Domain string `json:"domain"`
	// Known is true when Gainflow has a record for the domain.
	Known bool `json:"known"`
	// Protected is true when the domain is read with the Stealth browser
	// (2 credits a page).
	Protected bool `json:"protected"`
	// Method is "http", "http_l3", "browser", "browser_l3" or empty.
	Method string `json:"method"`
	// RecommendedProxy is "auto", "basic" or "stealth".
	RecommendedProxy string            `json:"recommended_proxy"`
	EstimatedCredits ScrapeModeCredits `json:"estimated_credits"`
	MaxCredits       ScrapeModeCredits `json:"max_credits"`
	Reason           string            `json:"reason"`
	// Source is "predefined", "learned", "manual" or empty.
	Source string `json:"source"`
	// StealthStatus is "working", "failing" or "unknown".
	StealthStatus       string     `json:"stealth_status"`
	StealthLastFailedAt *time.Time `json:"stealth_last_failed_at"`
}

// ScrapeModeCredits is a credit count for each routing mode.
type ScrapeModeCredits struct {
	Auto    int `json:"auto"`
	Basic   int `json:"basic"`
	Stealth int `json:"stealth"`
}

// BulkScrapeEstimateRequest estimates up to 1,000 URLs at once.
type BulkScrapeEstimateRequest struct {
	URLs []string `json:"urls"`
	// Extract counts JSON extraction (+4 credits per URL) in the estimate.
	Extract bool `json:"extract,omitempty"`
	// IgnoreInvalidURLs skips non-public or malformed URLs instead of returning 400.
	IgnoreInvalidURLs bool `json:"ignore_invalid_urls,omitempty"`
}

// BulkScrapeEstimate is one estimate per domain plus totals for every URL.
type BulkScrapeEstimate struct {
	// TotalURLs counts the URLs sent, before grouping by domain.
	TotalURLs int `json:"total_urls"`
	// Domains holds one estimate per domain, in input order.
	Domains []ScrapeEstimate         `json:"domains"`
	Totals  BulkScrapeEstimateTotals `json:"totals"`
}

// BulkScrapeEstimateTotals sums the credits of every URL for each routing
// mode.
type BulkScrapeEstimateTotals struct {
	Auto    BulkScrapeEstimateModeTotal `json:"auto"`
	Basic   BulkScrapeEstimateModeTotal `json:"basic"`
	Stealth BulkScrapeEstimateModeTotal `json:"stealth"`
}

// BulkScrapeEstimateModeTotal is the expected, lowest and highest credit total.
type BulkScrapeEstimateModeTotal struct {
	Estimated int `json:"estimated"`
	Min       int `json:"min"`
	Max       int `json:"max"`
}

// EstimateScrape says what reading pageURL would cost, before reading it. It
// costs nothing.
func (c *Client) EstimateScrape(ctx context.Context, pageURL string, params *EstimateScrapeParams, opts ...RequestOption) (*ScrapeEstimate, error) {
	pageURL = strings.TrimSpace(pageURL)
	if pageURL == "" {
		return nil, errors.New("gainflow: EstimateScrape needs a URL")
	}
	q := url.Values{}
	q.Set("url", pageURL)
	if params != nil && params.Extract {
		q.Set("extract", "true")
	}
	var out ScrapeEstimate
	if err := c.Do(ctx, http.MethodGet, withQuery("/v1/scrape/estimate", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// EstimateScrapeBulk says what reading up to 1,000 URLs would cost, grouped by
// domain. It costs nothing.
func (c *Client) EstimateScrapeBulk(ctx context.Context, req *BulkScrapeEstimateRequest, opts ...RequestOption) (*BulkScrapeEstimate, error) {
	if req == nil || len(req.URLs) == 0 {
		return nil, errors.New("gainflow: BulkScrapeEstimateRequest.URLs is required")
	}
	var out BulkScrapeEstimate
	if err := c.Do(ctx, http.MethodPost, "/v1/scrape/estimate", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
