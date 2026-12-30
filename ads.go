package gainflow

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// AdPlatform identifies a public ad transparency library.
type AdPlatform string

// Supported public ad transparency libraries.
const (
	AdPlatformGoogle AdPlatform = "google"
	AdPlatformMeta   AdPlatform = "meta"
)

// AdPlatformAdvertiserIDs pins specific platform advertiser or page IDs when
// querying company ads.
type AdPlatformAdvertiserIDs struct {
	Google []string `json:"google,omitempty"`
	Meta   []string `json:"meta,omitempty"`
}

// AdSearchRequest searches public ad transparency libraries by keyword.
type AdSearchRequest struct {
	Query        string       `json:"query"`
	Platforms    []AdPlatform `json:"platforms,omitempty"`
	Country      string       `json:"country,omitempty"`
	Format       string       `json:"format,omitempty"`
	Status       string       `json:"status,omitempty"`
	Limit        int          `json:"limit,omitempty"`
	Cursor       string       `json:"cursor,omitempty"`
	ArchiveMedia *bool        `json:"archive_media,omitempty"`
	MaxAgeSec    *int         `json:"max_age_sec,omitempty"`
	ZDR          bool         `json:"zdr,omitempty"`
}

// AdCompanyRequest reads public ads for a company domain with optional brand
// kit and landing-page enrichment.
type AdCompanyRequest struct {
	Domain                string                   `json:"domain"`
	Platforms             []AdPlatform             `json:"platforms,omitempty"`
	PlatformAdvertiserIDs *AdPlatformAdvertiserIDs `json:"platform_advertiser_ids,omitempty"`
	Country               string                   `json:"country,omitempty"`
	Format                string                   `json:"format,omitempty"`
	Status                string                   `json:"status,omitempty"`
	Limit                 int                      `json:"limit,omitempty"`
	Cursor                string                   `json:"cursor,omitempty"`
	Include               []string                 `json:"include,omitempty"`
	MaxLandingPages       int                      `json:"max_landing_pages,omitempty"`
	ArchiveMedia          *bool                    `json:"archive_media,omitempty"`
	MaxAgeSec             *int                     `json:"max_age_sec,omitempty"`
	ZDR                   bool                     `json:"zdr,omitempty"`
}

// AdCompanyParams tunes [AdsService.GetCompany].
type AdCompanyParams struct {
	Country   string
	Limit     int
	Cursor    string
	MaxAgeSec *int
}

// AdsQueryResponse holds normalized public ad creatives, resolved advertisers
// and per-platform status.
type AdsQueryResponse struct {
	Ads                 []map[string]any  `json:"ads"`
	ResolvedAdvertisers []map[string]any  `json:"resolved_advertisers"`
	PlatformStatus      map[string]string `json:"platform_status"`
	NextCursor          *string           `json:"next_cursor"`
	Brand               map[string]any    `json:"brand,omitempty"`
	LandingPages        []map[string]any  `json:"landing_pages,omitempty"`
	Meta                map[string]any    `json:"meta"`
}

// AdsService searches and looks up public ad transparency libraries (Google
// Ads Transparency Center and Meta Ad Library).
type AdsService struct{ c *Client }

// Search searches public ad transparency libraries by keyword.
// Accepts [WithIdempotencyKey].
func (s *AdsService) Search(ctx context.Context, req *AdSearchRequest, opts ...RequestOption) (*AdsQueryResponse, error) {
	if req == nil || req.Query == "" {
		return nil, errors.New("gainflow: AdSearchRequest.Query is required")
	}
	var out AdsQueryResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/ads/search", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Company looks up public ads for a company domain, with optional brand kit
// and landing-page reads. Accepts [WithIdempotencyKey].
func (s *AdsService) Company(ctx context.Context, req *AdCompanyRequest, opts ...RequestOption) (*AdsQueryResponse, error) {
	if req == nil || req.Domain == "" {
		return nil, errors.New("gainflow: AdCompanyRequest.Domain is required")
	}
	var out AdsQueryResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/ads/company", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCompany reads active public ads for a company domain via GET.
func (s *AdsService) GetCompany(ctx context.Context, domain string, params *AdCompanyParams, opts ...RequestOption) (*AdsQueryResponse, error) {
	if err := requireID("domain", domain); err != nil {
		return nil, err
	}
	q := url.Values{}
	if params != nil {
		if params.Country != "" {
			q.Set("country", params.Country)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if params.MaxAgeSec != nil {
			q.Set("max_age_sec", strconv.Itoa(*params.MaxAgeSec))
		}
	}
	var out AdsQueryResponse
	path := withQuery("/v1/ads/company/"+pathEscape(domain), q)
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
