package gainflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	// WebhookID receives brand_profile.completed when the profile finishes.
	WebhookID string `json:"webhook_id,omitempty"`
	// Webhook creates an ephemeral per-job webhook and returns a one-time WebhookSecret.
	Webhook *JobWebhook `json:"webhook,omitempty"`
	// DestinationIDs attaches existing webhook, Slack or Telegram destinations.
	DestinationIDs []string `json:"destination_ids,omitempty"`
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
	ID            string                    `json:"id"`
	Status        string                    `json:"status"`
	Completeness  string                    `json:"completeness"`
	StoreDomain   string                    `json:"store_domain"`
	StoreURL      string                    `json:"store_url"`
	ZDR           bool                      `json:"zdr"`
	Progress      StoreBrandProfileProgress `json:"progress"`
	Credits       StoreBrandProfileCredits  `json:"credits"`
	StoreProfile  map[string]any            `json:"store_profile"`
	Pages         []map[string]any          `json:"pages"`
	CreatedAt     time.Time                 `json:"created_at"`
	UpdatedAt     time.Time                 `json:"updated_at"`
	CompletedAt   *time.Time                `json:"completed_at"`
	WebhookSecret string                    `json:"webhook_secret,omitempty"`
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

// StoreBrandProfileWaitOptions controls [BrandsService.WaitForProfile] and
// [BrandsService.CreateProfileAndWait].
type StoreBrandProfileWaitOptions struct {
	// PollInterval is the fallback delay between polls when the server omits
	// Retry-After (default 3s).
	PollInterval time.Duration
	// Sections optionally narrows the returned profile payload.
	Sections []string
	// Consume deletes a finished Zero Data Retention profile after reading.
	Consume bool
	// OnProgress is invoked whenever a poll returns an updated profile snapshot.
	OnProgress func(*StoreBrandProfileResponse)
}

// IsBrandProfileTerminal reports whether status is a final store brand profile
// state ("completed", "failed" or "canceled").
func IsBrandProfileTerminal(status string) bool {
	switch status {
	case "completed", "failed", "canceled":
		return true
	default:
		return false
	}
}

// WaitForProfile polls a store brand profile until it reaches a terminal state
// ("completed", "failed" or "canceled"), using If-None-Match (HTTP 304) and
// server Retry-After hints to minimize latency and bandwidth. Bound total wait
// time with a context deadline (for example context.WithTimeout).
func (s *BrandsService) WaitForProfile(ctx context.Context, profileID string, waitOpts *StoreBrandProfileWaitOptions, opts ...RequestOption) (*StoreBrandProfileResponse, error) {
	if err := requireID("profile", profileID); err != nil {
		return nil, err
	}
	fallbackInterval := 3 * time.Second
	var getParams *StoreBrandProfileGetParams
	var onProgress func(*StoreBrandProfileResponse)
	if waitOpts != nil {
		if waitOpts.PollInterval > 0 {
			fallbackInterval = waitOpts.PollInterval
		}
		if len(waitOpts.Sections) > 0 || waitOpts.Consume {
			getParams = &StoreBrandProfileGetParams{
				Sections: waitOpts.Sections,
				Consume:  waitOpts.Consume,
			}
		}
		onProgress = waitOpts.OnProgress
	}

	path := withQuery("/v1/brands/profiles/"+pathEscape(profileID), getParams.query(""))
	var etag string

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		res, err := s.c.sendConditional(ctx, path, etag, opts)
		if err != nil {
			return nil, err
		}
		if res.ETag != "" {
			etag = res.ETag
		}
		if !res.NotModified {
			var out StoreBrandProfileResponse
			if err := json.Unmarshal(res.Data, &out); err != nil {
				return nil, fmt.Errorf("gainflow: decode GET %s: %w", path, err)
			}
			if onProgress != nil {
				onProgress(&out)
			}
			if IsBrandProfileTerminal(out.Status) {
				return &out, nil
			}
		}
		delay := fallbackInterval
		if res.HasRetryAfter && res.RetryAfter > 0 {
			delay = res.RetryAfter
		}
		if err := s.c.sleep(ctx, delay); err != nil {
			return nil, err
		}
	}
}

// CreateProfileAndWait creates a multi-page store brand profile and polls it
// until it reaches a terminal state. If an inline Webhook was requested, the
// one-time WebhookSecret from creation is preserved on the final response.
// If waiting fails or ctx expires after the profile was created, the initial
// created profile (carrying ID and any one-time WebhookSecret) is returned
// alongside the error so callers can still verify webhooks or resume waiting.
func (s *BrandsService) CreateProfileAndWait(ctx context.Context, req *CreateStoreBrandProfileRequest, waitOpts *StoreBrandProfileWaitOptions, opts ...RequestOption) (*StoreBrandProfileResponse, error) {
	created, err := s.CreateProfile(ctx, req, opts...)
	if err != nil {
		return nil, err
	}
	if waitOpts != nil && waitOpts.OnProgress != nil {
		waitOpts.OnProgress(created)
	}
	if IsBrandProfileTerminal(created.Status) {
		return created, nil
	}
	initialDelay := 3 * time.Second
	if waitOpts != nil && waitOpts.PollInterval > 0 {
		initialDelay = waitOpts.PollInterval
	}
	if err := s.c.sleep(ctx, initialDelay); err != nil {
		return created, err
	}
	done, err := s.WaitForProfile(ctx, created.ID, waitOpts, opts...)
	if err != nil {
		return created, err
	}
	if created.WebhookSecret != "" && done.WebhookSecret == "" {
		done.WebhookSecret = created.WebhookSecret
	}
	return done, nil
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
