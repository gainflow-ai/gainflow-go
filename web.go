package gainflow

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// ScrapeRequest reads one page or PDF. Only URL is required.
type ScrapeRequest struct {
	URL string `json:"url"`
	// Formats defaults to markdown.
	Formats []ScrapeFormat `json:"formats,omitempty"`
	// Transcript configures YouTube video transcript retrieval (included at 1 credit).
	Transcript *TranscriptOption `json:"transcript,omitempty"`
	// OnlyMainContent drops navigation, headers and footers (default true).
	OnlyMainContent *bool `json:"only_main_content,omitempty"`
	// MaxTokens caps the Markdown length (100 to 200,000).
	MaxTokens        int               `json:"max_tokens,omitempty"`
	IncludeSelectors []string          `json:"include_selectors,omitempty"`
	ExcludeSelectors []string          `json:"exclude_selectors,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
	// Parse maps a name to a CSS selector; the texts it matches come back in
	// ScrapeData.Parsed. It costs nothing extra.
	Parse map[string]string `json:"parse,omitempty"`
	// Extract asks an AI model for fields described by a prompt or a JSON schema.
	Extract *ExtractOptions `json:"extract,omitempty"`
	// OCR is "auto" (default), "enhanced", "force" or "off" for PDFs and images.
	OCR string `json:"ocr,omitempty"`
	// Country is an ISO 3166-1 alpha-2 code, such as "US" or "PL".
	Country string `json:"country,omitempty"`
	// MaxAgeSec accepts a cached copy up to this old (default 86400).
	// Ptr(0) always reads the live page.
	MaxAgeSec *int `json:"max_age_sec,omitempty"`
	// ZDR skips caching and result retention (Scale and Enterprise plans).
	ZDR bool `json:"zdr,omitempty"`
	// TimeoutMS is the page load budget (1,000 to 120,000, default 60,000).
	TimeoutMS int `json:"timeout_ms,omitempty"`
	// ReturnPartial returns HTTP 200 with the fetched page and Meta.Partial=true
	// at base page cost (plus any long-PDF page surcharge) when post-fetch extract or OCR fails.
	ReturnPartial bool `json:"return_partial,omitempty"`
	// RenderJS renders the page in a full browser.
	RenderJS           bool           `json:"render_js,omitempty"`
	WaitForMS          int            `json:"wait_for_ms,omitempty"`
	WaitForSelector    string         `json:"wait_for_selector,omitempty"`
	ScreenshotFullPage bool           `json:"screenshot_full_page,omitempty"`
	Actions            []ScrapeAction `json:"actions,omitempty"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
	// ChangeTracking compares the page with the last read of it; the answer is
	// in ScrapeData.ChangeTracking.
	ChangeTracking *ChangeTrackingOptions `json:"change_tracking,omitempty"`
}

// ExtractOptions describes the fields to extract. Schema may be any value that
// encodes to a JSON schema, such as a map or json.RawMessage.
type ExtractOptions struct {
	Prompt string `json:"prompt,omitempty"`
	Schema any    `json:"schema,omitempty"`
	// Grounding set to GroundingQuotes also returns the page quote behind each
	// field in ScrapeData.Grounding. It costs nothing extra.
	Grounding GroundingMode `json:"grounding,omitempty"`
}

// ScrapeAction is a browser step run before the page is read.
type ScrapeAction struct {
	// Type is "wait", "click", "scroll" or "write".
	Type     string `json:"type"`
	Selector string `json:"selector,omitempty"`
	Text     string `json:"text,omitempty"`
	MS       int    `json:"ms,omitempty"`
}

// ScrapeResponse is the page and how it was read.
type ScrapeResponse struct {
	Data ScrapeData `json:"data"`
	Meta ScrapeMeta `json:"meta"`
}

// ScrapeFile is the bounded raw response payload returned when Formats includes FormatFile.
type ScrapeFile struct {
	Base64      string `json:"base64"`
	ContentType string `json:"content_type"`
	SizeBytes   int    `json:"size_bytes"`
	Filename    string `json:"filename,omitempty"`
}

// ScrapeData is the content of a page. Batches, crawls and search results
// return the same fields.
type ScrapeData struct {
	URL        string              `json:"url"`
	FinalURL   string              `json:"final_url"`
	Title      string              `json:"title,omitempty"`
	Metadata   *PageMetadata       `json:"metadata,omitempty"`
	Markdown   string              `json:"markdown,omitempty"`
	HTML       string              `json:"html,omitempty"`
	RawHTML    string              `json:"raw_html,omitempty"`
	Screenshot string              `json:"screenshot,omitempty"`
	File       *ScrapeFile         `json:"file,omitempty"`
	Links      []LinkItem          `json:"links,omitempty"`
	Images     []ImageItem         `json:"images,omitempty"`
	Parsed     map[string][]string `json:"parsed,omitempty"`
	Structured map[string]any      `json:"structured,omitempty"`
	// Transcript is set on YouTube video reads when Formats includes FormatTranscript.
	Transcript *TranscriptPayload `json:"transcript,omitempty"`
	// Extracted holds the fields asked for in ScrapeRequest.Extract.
	Extracted json.RawMessage `json:"extracted,omitempty"`
	// Grounding is set when ExtractOptions.Grounding asked for quotes.
	Grounding *ScrapeGrounding `json:"grounding,omitempty"`
	// ChangeTracking is set when the request asked for it.
	ChangeTracking *ChangeTracking `json:"change_tracking,omitempty"`
}

// ScrapeMeta describes how a page was read and what it cost.
type ScrapeMeta struct {
	RequestID            string            `json:"request_id"`
	StatusCode           int               `json:"status_code"`
	Outcome              SiteOutcome       `json:"outcome,omitempty"`
	ContentType          string            `json:"content_type"`
	FetchedAt            time.Time         `json:"fetched_at"`
	Cached               bool              `json:"cached"`
	Country              string            `json:"country"`
	Engine               string            `json:"engine,omitempty"`
	TokensEstimated      int               `json:"tokens_estimated,omitempty"`
	TokensTotalEstimated int               `json:"tokens_total_estimated,omitempty"`
	Truncated            bool              `json:"truncated,omitempty"`
	ExtractTruncated     bool              `json:"extract_truncated,omitempty"`
	Partial              bool              `json:"partial,omitempty"`
	PartialReason        string            `json:"partial_reason,omitempty"`
	OCRUsed              bool              `json:"ocr_used,omitempty"`
	AIModel              string            `json:"ai_model,omitempty"`
	CreditsUsed          int               `json:"credits_used"`
	CreditsBreakdown     *CreditsBreakdown `json:"credits_breakdown,omitempty"`
	CreditsRemaining     *int              `json:"credits_remaining,omitempty"`
	DurationMS           int               `json:"duration_ms"`
	Warnings             []string          `json:"warnings,omitempty"`
	// RequestedCountry is set when the page was read from another country
	// (Country) than the one asked for; CountryMismatch is true then.
	RequestedCountry  string `json:"requested_country,omitempty"`
	CountryMismatch   bool   `json:"country_mismatch,omitempty"`
	CountryRequestURL string `json:"country_request_url,omitempty"`
	// PDFPagesTotal and PDFPagesExtracted are set on PDF reads. PDFMissingPages
	// lists the pages (from 1) that could not be read.
	PDFPagesTotal     *int  `json:"pdf_pages_total,omitempty"`
	PDFPagesExtracted *int  `json:"pdf_pages_extracted,omitempty"`
	PDFMissingPages   []int `json:"pdf_missing_pages,omitempty"`
}

// Scrape reads one page or PDF as it is now. Accepts [WithIdempotencyKey].
func (c *Client) Scrape(ctx context.Context, req *ScrapeRequest, opts ...RequestOption) (*ScrapeResponse, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: ScrapeRequest.URL is required")
	}
	callOpts := opts
	if req.TimeoutMS > 0 {
		needed := time.Duration(req.TimeoutMS)*time.Millisecond + 15*time.Second
		callOpts = append(append([]RequestOption(nil), opts...), withMinTimeout(needed))
	}
	var out ScrapeResponse
	if err := c.Do(ctx, http.MethodPost, "/v1/scrape", req, &out, callOpts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// MapRequest lists the URLs of one site.
type MapRequest struct {
	URL string `json:"url"`
	// Search keeps URLs that match this text.
	Search string `json:"search,omitempty"`
	// Limit is 1 to 5,000 (default 100).
	Limit             int    `json:"limit,omitempty"`
	IncludeSubdomains bool   `json:"include_subdomains,omitempty"`
	Country           string `json:"country,omitempty"`
	// Sitemap controls sitemap usage: "include" (default), "skip" or "only".
	Sitemap               string   `json:"sitemap,omitempty"`
	IncludePaths          []string `json:"include_paths,omitempty"`
	ExcludePaths          []string `json:"exclude_paths,omitempty"`
	IgnoreQueryParameters bool     `json:"ignore_query_parameters,omitempty"`
	// MaxAgeSec accepts a cached map up to this old (default 3600).
	MaxAgeSec *int `json:"max_age_sec,omitempty"`
}

// MapResponse is the list of URLs found on a site.
type MapResponse struct {
	Data MapData  `json:"data"`
	Meta CallMeta `json:"meta"`
}

// MapData is the start URL and the links found under it.
type MapData struct {
	URL   string     `json:"url"`
	Links []LinkItem `json:"links"`
}

// CallMeta is the request ID, timing and cost of a call.
type CallMeta struct {
	RequestID        string    `json:"request_id"`
	FetchedAt        time.Time `json:"fetched_at"`
	Cached           bool      `json:"cached,omitempty"`
	CreditsUsed      int       `json:"credits_used"`
	CreditsRemaining *int      `json:"credits_remaining,omitempty"`
	DurationMS       int       `json:"duration_ms"`
}

// Map lists every URL on a site. Accepts [WithIdempotencyKey].
func (c *Client) Map(ctx context.Context, req *MapRequest, opts ...RequestOption) (*MapResponse, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: MapRequest.URL is required")
	}
	var out MapResponse
	if err := c.Do(ctx, http.MethodPost, "/v1/map", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchRequest searches the web. Only Query is required.
type SearchRequest struct {
	Query string `json:"query"`
	// Limit is 1 to 100 results (default 5).
	Limit int `json:"limit,omitempty"`
	// Country defaults to "US".
	Country        string   `json:"country,omitempty"`
	Language       string   `json:"language,omitempty"`
	IncludeDomains []string `json:"include_domains,omitempty"`
	ExcludeDomains []string `json:"exclude_domains,omitempty"`
	// Freshness is "day", "week", "month" or "year".
	Freshness string `json:"freshness,omitempty"`
	// From is a best-effort start date (ISO YYYY-MM-DD).
	From string `json:"from,omitempty"`
	// To is a best-effort end date (ISO YYYY-MM-DD, inclusive).
	To string `json:"to,omitempty"`
	// Category is "news", "research", "developer" or "pdf".
	Category        string `json:"category,omitempty"`
	MaxSnippetChars int    `json:"max_snippet_chars,omitempty"`
	MaxAgeSec       *int   `json:"max_age_sec,omitempty"`
	ZDR             bool   `json:"zdr,omitempty"`
	// ScrapeOptions also reads each result page.
	ScrapeOptions *SearchScrapeOptions `json:"scrape_options,omitempty"`
}

// SearchScrapeOptions reads each search result page.
type SearchScrapeOptions struct {
	Formats         []ScrapeFormat    `json:"formats,omitempty"`
	OnlyMainContent *bool             `json:"only_main_content,omitempty"`
	Parse           map[string]string `json:"parse,omitempty"`
	// OCR is how result PDFs are read, as in ScrapeRequest.OCR.
	OCR string `json:"ocr,omitempty"`
}

// SearchResponse is the ranked results of a search.
type SearchResponse struct {
	Data SearchData `json:"data"`
	Meta SearchMeta `json:"meta"`
}

// SearchData is the query and its results.
type SearchData struct {
	Query   string         `json:"query"`
	Results []SearchResult `json:"results"`
}

// SearchResult is one hit. Snippets come from a search index and can be days
// or months old: read the page with Scrape for current facts.
type SearchResult struct {
	Position    int    `json:"position"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Snippet     string `json:"snippet"`
	PublishedAt string `json:"published_at,omitempty"`
	Domain      string `json:"domain"`
	// Scrape is the page content when SearchRequest.ScrapeOptions was set.
	Scrape *ScrapeData `json:"scrape,omitempty"`
}

// SearchMeta describes a search call.
type SearchMeta struct {
	RequestID   string    `json:"request_id"`
	Provider    string    `json:"provider"`
	FetchedAt   time.Time `json:"fetched_at"`
	Cached      bool      `json:"cached"`
	Country     string    `json:"country"`
	CreditsUsed int       `json:"credits_used"`
	// CreditsBreakdown is set when reading result PDFs cost extra.
	CreditsBreakdown *CreditsBreakdown `json:"credits_breakdown,omitempty"`
	CreditsRemaining *int              `json:"credits_remaining,omitempty"`
	DurationMS       int               `json:"duration_ms"`
}

// Search finds pages on the web. Accepts [WithIdempotencyKey].
func (c *Client) Search(ctx context.Context, req *SearchRequest, opts ...RequestOption) (*SearchResponse, error) {
	if req == nil || req.Query == "" {
		return nil, errors.New("gainflow: SearchRequest.Query is required")
	}
	var out SearchResponse
	if err := c.Do(ctx, http.MethodPost, "/v1/search", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
