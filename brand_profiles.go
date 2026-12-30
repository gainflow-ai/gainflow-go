package gainflow

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// StoreBrandProfilePageInput identifies one store page to measure in a
// multi-page store brand profile.
type StoreBrandProfilePageInput struct {
	URL   string `json:"url"`
	Label string `json:"label,omitempty"`
}

// CreateStoreBrandProfileRequest starts an async multi-page store brand and
// layout profile across 1 to 15 pages on one store (150 credits per page read
// successfully; 0 credits for failed or 404 pages).
type CreateStoreBrandProfileRequest struct {
	StoreURL string                       `json:"store_url,omitempty"`
	Pages    []StoreBrandProfilePageInput `json:"pages"`
	Country  string                       `json:"country,omitempty"`
	ZDR      bool                         `json:"zdr,omitempty"`
}

// StoreBrandProfileProgress tracks page completion inside a brand profile.
type StoreBrandProfileProgress struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
}

// StoreBrandProfileCredits reports credit billing for a brand profile.
type StoreBrandProfileCredits struct {
	PerPage       int `json:"per_page"`
	TotalCharged  int `json:"total_charged"`
	RefundedPages int `json:"refunded_pages"`
}

// StoreBrandProfileResponse is the status, merged brand tokens and grounded
// per-page layouts of a multi-page store brand profile.
type StoreBrandProfileResponse struct {
	ID           string                    `json:"id"`
	Status       string                    `json:"status"`
	Completeness string                    `json:"completeness"`
	StoreDomain  string                    `json:"store_domain"`
	StoreURL     string                    `json:"store_url"`
	ZDR          bool                      `json:"zdr"`
	Progress     StoreBrandProfileProgress `json:"progress"`
	Credits      StoreBrandProfileCredits  `json:"credits"`
	StoreProfile map[string]any            `json:"store_profile"`
	Pages        []map[string]any          `json:"pages"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
	CompletedAt  *time.Time                `json:"completed_at"`
}

// StoreBrandProfileListResponse is a page of multi-page store brand profiles.
type StoreBrandProfileListResponse struct {
	Data       []map[string]any `json:"data"`
	HasMore    bool             `json:"has_more"`
	NextCursor *string          `json:"next_cursor"`
}

// StoreBrandProfileGetParams filters or consumes a store brand profile read.
type StoreBrandProfileGetParams struct {
	// Sections filters the response to selected parts (e.g. "identity", "colors", "pages").
	Sections []string
	// Consume deletes a completed Zero Data Retention profile after reading.
	Consume bool
}

// StoreBrandProfileCanceled is the answer to [BrandsService.CancelProfile].
type StoreBrandProfileCanceled struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func (p *StoreBrandProfileGetParams) query(format string) url.Values {
	q := url.Values{}
	if format != "" {
		q.Set("format", format)
	}
	if p == nil {
		return q
	}
	if len(p.Sections) > 0 {
		q.Set("sections", strings.Join(p.Sections, ","))
	}
	if p.Consume {
		q.Set("consume", "true")
	}
	return q
}

// CreateProfile starts an async multi-page store brand and layout profile.
// Accepts [WithIdempotencyKey].
func (s *BrandsService) CreateProfile(ctx context.Context, req *CreateStoreBrandProfileRequest, opts ...RequestOption) (*StoreBrandProfileResponse, error) {
	if req == nil || len(req.Pages) == 0 {
		return nil, errors.New("gainflow: CreateStoreBrandProfileRequest.Pages is required")
	}
	var out StoreBrandProfileResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/profiles", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListProfiles lists recent multi-page store brand profiles for the account.
func (s *BrandsService) ListProfiles(ctx context.Context, params *ListParams, opts ...RequestOption) (*StoreBrandProfileListResponse, error) {
	var out StoreBrandProfileListResponse
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/brands/profiles", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetProfile retrieves progress, merged brand tokens and grounded per-page
// layouts for a store brand profile.
func (s *BrandsService) GetProfile(ctx context.Context, profileID string, params *StoreBrandProfileGetParams, opts ...RequestOption) (*StoreBrandProfileResponse, error) {
	if err := requireID("profile", profileID); err != nil {
		return nil, err
	}
	var out StoreBrandProfileResponse
	path := withQuery("/v1/brands/profiles/"+pathEscape(profileID), params.query(""))
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetProfileDesignMD retrieves a finished store brand profile as a DESIGN.md
// document.
func (s *BrandsService) GetProfileDesignMD(ctx context.Context, profileID string, params *StoreBrandProfileGetParams, opts ...RequestOption) (string, error) {
	if err := requireID("profile", profileID); err != nil {
		return "", err
	}
	path := withQuery("/v1/brands/profiles/"+pathEscape(profileID), params.query("design_md"))
	return s.c.doText(ctx, http.MethodGet, path, opts)
}

// CancelProfile stops a queued or running multi-page store brand profile.
func (s *BrandsService) CancelProfile(ctx context.Context, profileID string, opts ...RequestOption) (*StoreBrandProfileCanceled, error) {
	if err := requireID("profile", profileID); err != nil {
		return nil, err
	}
	var out StoreBrandProfileCanceled
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/profiles/"+pathEscape(profileID)+"/cancel", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
