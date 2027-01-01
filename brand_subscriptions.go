package gainflow

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// BrandSubscription sends an EventBrandChanged to a webhook when a company
// changes its logo, main color, name or company facts.
type BrandSubscription struct {
	ID        string `json:"id"`
	Domain    string `json:"domain"`
	WebhookID string `json:"webhook_id"`
	// Status is "active", "paused" or "canceled".
	Status         string     `json:"status"`
	LastNotifiedAt *time.Time `json:"last_notified_at"`
	NextBillingAt  time.Time  `json:"next_billing_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// BrandSubscriptionRequest follows one company.
type BrandSubscriptionRequest struct {
	Domain string `json:"domain"`
	// WebhookID is a webhook registered for EventBrandChanged.
	WebhookID string `json:"webhook_id"`
}

// BrandSubscriptionResponse is a subscription and what it cost.
type BrandSubscriptionResponse struct {
	Data BrandSubscription     `json:"data"`
	Meta BrandSubscriptionMeta `json:"meta"`
}

// BrandSubscriptionMeta is the request ID and cost of Subscribe.
type BrandSubscriptionMeta struct {
	RequestID        string `json:"request_id"`
	CreditsUsed      int    `json:"credits_used"`
	CreditsRemaining *int   `json:"credits_remaining,omitempty"`
}

// BrandSubscriptionList is one page of subscriptions.
type BrandSubscriptionList struct {
	Data BrandSubscriptionListData `json:"data"`
	Meta BrandSubscriptionListMeta `json:"meta"`
}

// BrandSubscriptionListData holds the subscriptions. Pass NextCursor as
// ListParams.Cursor while HasMore is true.
type BrandSubscriptionListData struct {
	Items      []BrandSubscription `json:"items"`
	Total      int                 `json:"total"`
	HasMore    bool                `json:"has_more"`
	NextCursor string              `json:"next_cursor"`
}

// BrandSubscriptionListMeta is the request ID of a call that costs nothing.
type BrandSubscriptionListMeta struct {
	RequestID string `json:"request_id"`
}

// BrandSubscriptionCanceled is the answer to Unsubscribe.
type BrandSubscriptionCanceled struct {
	Data BrandSubscriptionCanceledData `json:"data"`
	Meta BrandSubscriptionListMeta     `json:"meta"`
}

// BrandSubscriptionCanceledData names the subscription that was canceled.
type BrandSubscriptionCanceledData struct {
	Deleted bool   `json:"deleted"`
	ID      string `json:"id"`
}

// Subscribe follows a company for 5 credits a month. Repeating a call with the
// same domain and webhook returns the subscription you have and costs nothing.
// Accepts [WithIdempotencyKey].
func (s *BrandsService) Subscribe(ctx context.Context, req *BrandSubscriptionRequest, opts ...RequestOption) (*BrandSubscriptionResponse, error) {
	if req == nil || req.Domain == "" || req.WebhookID == "" {
		return nil, errors.New("gainflow: BrandSubscriptionRequest needs Domain and WebhookID")
	}
	var out BrandSubscriptionResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/subscriptions", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSubscriptions returns the active and paused subscriptions.
func (s *BrandsService) ListSubscriptions(ctx context.Context, params *ListParams, opts ...RequestOption) (*BrandSubscriptionList, error) {
	var out BrandSubscriptionList
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/brands/subscriptions", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Unsubscribe cancels a subscription and its monthly charge.
func (s *BrandsService) Unsubscribe(ctx context.Context, id string, opts ...RequestOption) (*BrandSubscriptionCanceled, error) {
	if err := requireID("subscription", id); err != nil {
		return nil, err
	}
	var out BrandSubscriptionCanceled
	if err := s.c.Do(ctx, http.MethodDelete, "/v1/brands/subscriptions/"+pathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
