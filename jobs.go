package gainflow

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// CrawlsService follows links from a start URL and reads every page it finds.
type CrawlsService struct{ c *Client }

// JobWebhook configures an ephemeral per-job HTTPS callback signed with the
// one-time webhook_secret returned on creation.
type JobWebhook struct {
	URL    string   `json:"url"`
	Events []string `json:"events,omitempty"`
}

// CreateCrawlRequest starts a crawl. Only URL is required.
type CreateCrawlRequest struct {
	URL string `json:"url"`
	// MaxPages is 1 to 500 (default 25).
	MaxPages int `json:"max_pages,omitempty"`
	// MaxDepth is 0 to 5 link hops from URL (default 2).
	MaxDepth              *int              `json:"max_depth,omitempty"`
	IncludePaths          []string          `json:"include_paths,omitempty"`
	ExcludePaths          []string          `json:"exclude_paths,omitempty"`
	AllowSubdomains       bool              `json:"allow_subdomains,omitempty"`
	IgnoreQueryParameters bool              `json:"ignore_query_parameters,omitempty"`
	Formats               []ScrapeFormat    `json:"formats,omitempty"`
	OnlyMainContent       *bool             `json:"only_main_content,omitempty"`
	Parse                 map[string]string `json:"parse,omitempty"`
	Country               string            `json:"country,omitempty"`
	MaxAgeSec             *int              `json:"max_age_sec,omitempty"`
	// OCR is how PDFs are read, as in ScrapeRequest.OCR.
	OCR string `json:"ocr,omitempty"`
	// ZDR skips caching and result retention (Scale and Enterprise plans).
	ZDR bool `json:"zdr,omitempty"`
	// WebhookID receives crawl.completed.
	WebhookID      string      `json:"webhook_id,omitempty"`
	Webhook        *JobWebhook `json:"webhook,omitempty"`
	DestinationIDs []string    `json:"destination_ids,omitempty"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
}

// CrawlSummary is the state of a crawl.
type CrawlSummary struct {
	ID              string     `json:"id"`
	StartURL        string     `json:"start_url"`
	Status          JobStatus  `json:"status"`
	MaxPages        int        `json:"max_pages"`
	MaxDepth        int        `json:"max_depth"`
	DiscoveredPages int        `json:"discovered_pages"`
	CompletedPages  int        `json:"completed_pages"`
	FailedPages     int        `json:"failed_pages"`
	CreatedAt       time.Time  `json:"created_at"`
	CompletedAt     *time.Time `json:"completed_at"`
	// WebhookSecret is returned once on creation when an inline Webhook was set.
	WebhookSecret string `json:"webhook_secret,omitempty"`
	// Proxy is the fetch mode the job was created with.
	Proxy ProxyMode `json:"proxy,omitempty"`
}

// CrawlDetail is the state of a crawl and one page of its pages.
type CrawlDetail struct {
	CrawlSummary
	Pages      []CrawlPage `json:"pages"`
	HasMore    bool        `json:"has_more"`
	NextCursor string      `json:"next_cursor"`
}

// CrawlPage is one page a crawl found.
type CrawlPage struct {
	ID    string `json:"id"`
	URL   string `json:"url"`
	Depth int    `json:"depth"`
	// Status is "queued", "completed", "failed" or "canceled".
	Status           string            `json:"status"`
	HTTPStatus       *int              `json:"http_status"`
	CreditsBreakdown *CreditsBreakdown `json:"credits_breakdown"`
	Result           *ScrapeData       `json:"result"`
	Error            string            `json:"error"`
}

// Create starts a crawl in the background. Poll it with Get until
// Status.Done(), or pass a WebhookID.
func (s *CrawlsService) Create(ctx context.Context, req *CreateCrawlRequest, opts ...RequestOption) (*CrawlSummary, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: CreateCrawlRequest.URL is required")
	}
	var out CrawlSummary
	if err := s.c.Do(ctx, http.MethodPost, "/v1/crawl", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a crawl and a page of its results.
func (s *CrawlsService) Get(ctx context.Context, id string, params *ListParams, opts ...RequestOption) (*CrawlDetail, error) {
	if err := requireID("crawl", id); err != nil {
		return nil, err
	}
	var out CrawlDetail
	path := withQuery("/v1/crawls/"+pathEscape(id), listQuery(params))
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the account's crawls, newest first.
func (s *CrawlsService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*Page[CrawlSummary], error) {
	var out Page[CrawlSummary]
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/crawls", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel stops a crawl. Pages already read stay available.
func (s *CrawlsService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*CancelResult, error) {
	if err := requireID("crawl", id); err != nil {
		return nil, err
	}
	var out CancelResult
	if err := s.c.Do(ctx, http.MethodPost, "/v1/crawls/"+pathEscape(id)+"/cancel", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BatchesService reads up to 10,000 known URLs (1,000 on Free) in the background.
type BatchesService struct{ c *Client }

// CreateBatchRequest starts a batch. Only URLs is required.
type CreateBatchRequest struct {
	URLs              []string          `json:"urls"`
	CustomIDs         []*string         `json:"custom_ids,omitempty"`
	IgnoreInvalidURLs bool              `json:"ignore_invalid_urls,omitempty"`
	Formats           []ScrapeFormat    `json:"formats,omitempty"`
	Transcript        *TranscriptOption `json:"transcript,omitempty"`
	OnlyMainContent   *bool             `json:"only_main_content,omitempty"`
	IncludeSelectors  []string          `json:"include_selectors,omitempty"`
	ExcludeSelectors  []string          `json:"exclude_selectors,omitempty"`
	Parse             map[string]string `json:"parse,omitempty"`
	RenderJS          bool              `json:"render_js,omitempty"`
	Actions           []ScrapeAction    `json:"actions,omitempty"`
	Country           string            `json:"country,omitempty"`
	MaxAgeSec         *int              `json:"max_age_sec,omitempty"`
	ZDR               bool              `json:"zdr,omitempty"`
	// OCR is how PDFs are read, as in ScrapeRequest.OCR.
	OCR string `json:"ocr,omitempty"`
	// WebhookID receives batch.completed.
	WebhookID      string      `json:"webhook_id,omitempty"`
	Webhook        *JobWebhook `json:"webhook,omitempty"`
	DestinationIDs []string    `json:"destination_ids,omitempty"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
	// ChangeTracking compares every page with the last read of it; the answer
	// is in each item's Result.ChangeTracking.
	ChangeTracking *ChangeTrackingOptions `json:"change_tracking,omitempty"`
}

// BatchSummary is the state of a batch.
type BatchSummary struct {
	ID             string     `json:"id"`
	Status         JobStatus  `json:"status"`
	TotalItems     int        `json:"total_items"`
	CompletedItems int        `json:"completed_items"`
	FailedItems    int        `json:"failed_items"`
	InvalidURLs    []string   `json:"invalid_urls,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at"`
	// WebhookSecret is returned once on creation when an inline Webhook was set.
	WebhookSecret string `json:"webhook_secret,omitempty"`
	// Proxy is the fetch mode the job was created with.
	Proxy ProxyMode `json:"proxy,omitempty"`
}

// BatchDetail is the state of a batch and one page of its items.
type BatchDetail struct {
	BatchSummary
	Items      []BatchItem          `json:"items"`
	HasMore    bool                 `json:"has_more"`
	NextCursor string               `json:"next_cursor"`
	Export     *BatchExportMetadata `json:"export,omitempty"`
}

// BatchItem is one URL of a batch.
type BatchItem struct {
	ItemIndex int    `json:"item_index"`
	URL       string `json:"url"`
	CustomID  string `json:"custom_id,omitempty"`
	// Status is "queued", "completed", "failed" or "canceled".
	Status           string            `json:"status"`
	HTTPStatus       *int              `json:"http_status"`
	CreditsBreakdown *CreditsBreakdown `json:"credits_breakdown"`
	Result           *ScrapeData       `json:"result"`
	Error            string            `json:"error"`
}

// Create starts a batch in the background. Poll it with Get until
// Status.Done(), or pass a WebhookID.
func (s *BatchesService) Create(ctx context.Context, req *CreateBatchRequest, opts ...RequestOption) (*BatchSummary, error) {
	if req == nil || len(req.URLs) == 0 {
		return nil, errors.New("gainflow: CreateBatchRequest.URLs is required")
	}
	var out BatchSummary
	if err := s.c.Do(ctx, http.MethodPost, "/v1/batches", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a batch and a page of its items.
func (s *BatchesService) Get(ctx context.Context, id string, params *ListParams, opts ...RequestOption) (*BatchDetail, error) {
	if err := requireID("batch", id); err != nil {
		return nil, err
	}
	var out BatchDetail
	path := withQuery("/v1/batches/"+pathEscape(id), listQuery(params))
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the account's batches, newest first.
func (s *BatchesService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*Page[BatchSummary], error) {
	var out Page[BatchSummary]
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/batches", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel stops a batch. Items already read stay available.
func (s *BatchesService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*CancelResult, error) {
	if err := requireID("batch", id); err != nil {
		return nil, err
	}
	var out CancelResult
	if err := s.c.Do(ctx, http.MethodPost, "/v1/batches/"+pathEscape(id)+"/cancel", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
