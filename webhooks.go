package gainflow

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// WebhookEventType is an event a webhook can receive.
type WebhookEventType string

// Webhook events.
const (
	EventMonitorChanged WebhookEventType = "monitor.changed"
	EventBatchCompleted WebhookEventType = "batch.completed"
	EventCrawlCompleted WebhookEventType = "crawl.completed"
	// EventBrandChanged is sent for companies followed with [BrandsService.Subscribe].
	EventBrandChanged          WebhookEventType = "brand.changed"
	EventBrandProfileCompleted WebhookEventType = "brand_profile.completed"
	EventSignalsMatched        WebhookEventType = "signals.matched"
	EventAISearchChanged       WebhookEventType = "ai_search.changed"
	EventAISearchCompleted     WebhookEventType = "ai_search.completed"
)

// WebhooksService registers endpoints that receive job and monitor events.
type WebhooksService struct{ c *Client }

// Webhook is a registered endpoint.
type Webhook struct {
	ID        string             `json:"id"`
	URL       string             `json:"url"`
	Events    []WebhookEventType `json:"events"`
	Enabled   bool               `json:"enabled"`
	CreatedAt time.Time          `json:"created_at"`
}

// CreatedWebhook is a new webhook with its signing secret. The secret is shown
// only once: store it to verify deliveries with [VerifyWebhookSignature].
type CreatedWebhook struct {
	Webhook
	Secret string `json:"secret"`
}

// CreateWebhookRequest registers an HTTPS endpoint for some events.
type CreateWebhookRequest struct {
	URL    string             `json:"url"`
	Events []WebhookEventType `json:"events"`
}

// WebhookDelivery is one attempt to send an event.
type WebhookDelivery struct {
	ID        string           `json:"id"`
	EventType WebhookEventType `json:"event_type"`
	EventID   string           `json:"event_id"`
	// Status is "pending", "delivered", "coalesced" or "failed".
	Status         string     `json:"status"`
	Attempts       int        `json:"attempts"`
	LastStatusCode *int       `json:"last_status_code"`
	LastError      string     `json:"last_error"`
	NextRetryAt    *time.Time `json:"next_retry_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// AccountWebhookDelivery is one delivery attempt returned across all account webhooks.
type AccountWebhookDelivery struct {
	WebhookDelivery
	WebhookID string `json:"webhook_id"`
	URL       string `json:"url"`
}

// WebhookDeliveriesParams filters [WebhooksService.AllDeliveries].
type WebhookDeliveriesParams struct {
	WebhookID string
	Limit     int
	Cursor    string
}

// WebhookDeleted is the answer to Delete.
type WebhookDeleted struct {
	Deleted   bool   `json:"deleted"`
	WebhookID string `json:"webhook_id"`
}

// Create registers a webhook. Its ID also works as a destination ID.
func (s *WebhooksService) Create(ctx context.Context, req *CreateWebhookRequest, opts ...RequestOption) (*CreatedWebhook, error) {
	if req == nil || req.URL == "" || len(req.Events) == 0 {
		return nil, errors.New("gainflow: CreateWebhookRequest needs URL and Events")
	}
	var out CreatedWebhook
	if err := s.c.Do(ctx, http.MethodPost, "/v1/webhooks", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the account's webhooks.
func (s *WebhooksService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*Page[Webhook], error) {
	var out Page[Webhook]
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/webhooks", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a webhook.
func (s *WebhooksService) Delete(ctx context.Context, id string, opts ...RequestOption) (*WebhookDeleted, error) {
	if err := requireID("webhook", id); err != nil {
		return nil, err
	}
	var out WebhookDeleted
	if err := s.c.Do(ctx, http.MethodDelete, "/v1/webhooks/"+pathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Deliveries lists a webhook's delivery attempts, newest first.
func (s *WebhooksService) Deliveries(ctx context.Context, id string, params *ListParams, opts ...RequestOption) (*Page[WebhookDelivery], error) {
	if err := requireID("webhook", id); err != nil {
		return nil, err
	}
	var out Page[WebhookDelivery]
	path := withQuery("/v1/webhooks/"+pathEscape(id)+"/deliveries", listQuery(params))
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AllDeliveries lists delivery attempts across all account webhook endpoints, newest first.
func (s *WebhooksService) AllDeliveries(ctx context.Context, params *WebhookDeliveriesParams, opts ...RequestOption) (*Page[AccountWebhookDelivery], error) {
	q := listQuery(nil)
	if params != nil {
		q = listQuery(&ListParams{Limit: params.Limit, Cursor: params.Cursor})
		if params.WebhookID != "" {
			q.Set("webhook_id", params.WebhookID)
		}
	}
	var out Page[AccountWebhookDelivery]
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/webhooks/deliveries", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SignatureHeader carries the signature of every webhook delivery.
const SignatureHeader = "X-Gainflow-Signature"

// DefaultSignatureTolerance is how old a delivery may be before
// [VerifyWebhookSignature] rejects it.
const DefaultSignatureTolerance = 5 * time.Minute

// ErrInvalidSignature is returned when a webhook signature does not match.
var ErrInvalidSignature = errors.New("gainflow: invalid webhook signature")

// VerifyWebhookSignature checks a delivery against the webhook's secret.
// payload must be the raw request body, header the X-Gainflow-Signature value
// ("t=<unix seconds>,v1=<hex HMAC-SHA256 of "<t>.<body>">"). A tolerance of 0
// uses [DefaultSignatureTolerance]. It returns nil when the signature is valid
// and recent.
func VerifyWebhookSignature(payload []byte, header, secret string, tolerance time.Duration) error {
	return verifySignature(payload, header, secret, tolerance, time.Now())
}

func verifySignature(payload []byte, header, secret string, tolerance time.Duration, now time.Time) error {
	if tolerance <= 0 {
		tolerance = DefaultSignatureTolerance
	}
	var ts string
	var sigs [][]byte
	for _, part := range strings.Split(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch key {
		case "t":
			ts = value
		case "v1":
			if sig, err := hex.DecodeString(value); err == nil {
				sigs = append(sigs, sig)
			}
		}
	}
	unix, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || len(sigs) == 0 {
		return ErrInvalidSignature
	}
	if age := now.Sub(time.Unix(unix, 0)); age > tolerance || age < -tolerance {
		return ErrInvalidSignature
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "."))
	mac.Write(payload)
	want := mac.Sum(nil)
	for _, sig := range sigs {
		if hmac.Equal(sig, want) {
			return nil
		}
	}
	return ErrInvalidSignature
}
