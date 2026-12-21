package gainflow

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// AccountService reads the credit balance and usage history and sets
// account alerts.
type AccountService struct{ c *Client }

// AccountBalance is the account's plan and credits.
type AccountBalance struct {
	AccountID string `json:"account_id"`
	Plan      string `json:"plan"`
	// Status is "active" or "suspended".
	Status           string               `json:"status"`
	AvailableCredits int                  `json:"available_credits"`
	ReservedCredits  int                  `json:"reserved_credits"`
	Capabilities     *AccountCapabilities `json:"capabilities,omitempty"`
}

// AccountCapabilities lists plan features.
type AccountCapabilities struct {
	// ZDR is "none", "optional" or "always".
	ZDR string `json:"zdr"`
}

// UsageEntry is one row of the credit ledger.
type UsageEntry struct {
	ID string `json:"id"`
	// EntryType is "topup", "reserve", "settle", "release", "expire", "refund"
	// or "adjust".
	EntryType        string            `json:"entry_type"`
	Credits          int               `json:"credits"`
	CreditsBreakdown *CreditsBreakdown `json:"credits_breakdown,omitempty"`
	Cached           bool              `json:"cached"`
	RefType          string            `json:"ref_type,omitempty"`
	RefID            string            `json:"ref_id,omitempty"`
	Target           string            `json:"target,omitempty"`
	StatusCode       *int              `json:"status_code,omitempty"`
	Outcome          SiteOutcome       `json:"outcome,omitempty"`
	// ResultStatus is "available", "zdr", "expired" or "unavailable".
	ResultStatus    string     `json:"result_status,omitempty"`
	ResultExpiresAt *time.Time `json:"result_expires_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Balance returns the plan and credits left.
func (s *AccountService) Balance(ctx context.Context, opts ...RequestOption) (*AccountBalance, error) {
	var out AccountBalance
	if err := s.c.Do(ctx, http.MethodGet, "/v1/account/balance", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Usage lists credit ledger entries, newest first (up to 500 per page).
func (s *AccountService) Usage(ctx context.Context, params *ListParams, opts ...RequestOption) (*Page[UsageEntry], error) {
	var out Page[UsageEntry]
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/account/usage", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AccountAlertSettings sets when account alerts fire.
type AccountAlertSettings struct {
	// LowCreditsThreshold is the credit line (0 to 1,000,000) under which
	// credits.low fires, once, and again only after the balance has been
	// above it. The default is a tenth of the plan's credits, at least 100.
	LowCreditsThreshold int `json:"low_credits_threshold"`
}

// Alerts returns the account's alert settings.
func (s *AccountService) Alerts(ctx context.Context, opts ...RequestOption) (*AccountAlertSettings, error) {
	var out AccountAlertSettings
	if err := s.c.Do(ctx, http.MethodGet, "/v1/account/alerts", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateAlerts changes the account's alert settings. Which destinations get
// each alert is set with [DestinationsService.Update].
func (s *AccountService) UpdateAlerts(ctx context.Context, settings *AccountAlertSettings, opts ...RequestOption) (*AccountAlertSettings, error) {
	if settings == nil {
		return nil, errors.New("gainflow: AccountAlertSettings is required")
	}
	var out AccountAlertSettings
	if err := s.c.Do(ctx, http.MethodPatch, "/v1/account/alerts", settings, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResultsService reads the stored result of an earlier call.
type ResultsService struct{ c *Client }

// RequestResult is a stored call: what was asked and what came back.
type RequestResult struct {
	ID        string `json:"id"`
	RequestID string `json:"request_id"`
	// Operation is the endpoint, such as "scrape", "search" or "brand_lookup".
	Operation  string              `json:"operation"`
	Status     string              `json:"status"`
	Target     string              `json:"target"`
	HTTPStatus *int                `json:"http_status"`
	Outcome    SiteOutcome         `json:"outcome"`
	Request    map[string]any      `json:"request"`
	Response   json.RawMessage     `json:"response"`
	Error      *RequestResultError `json:"error"`
	CreatedAt  time.Time           `json:"created_at"`
	ExpiresAt  time.Time           `json:"expires_at"`
}

// RequestResultError says why a stored call failed.
type RequestResultError struct {
	Code       string      `json:"code"`
	Title      string      `json:"title"`
	Message    string      `json:"message"`
	StatusCode *int        `json:"status_code,omitempty"`
	Outcome    SiteOutcome `json:"outcome,omitempty"`
}

// Get returns a stored result by the request ID of the call (meta.request_id).
func (s *ResultsService) Get(ctx context.Context, requestID string, opts ...RequestOption) (*RequestResult, error) {
	if err := requireID("result", requestID); err != nil {
		return nil, err
	}
	var out RequestResult
	if err := s.c.Do(ctx, http.MethodGet, "/v1/results/"+pathEscape(requestID), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BillingService reads plans, credit packs and the billing summary.
type BillingService struct{ c *Client }

// BillingPrices lists the plans and credit packs on sale.
type BillingPrices struct {
	Currency string        `json:"currency"`
	Plans    []BillingPlan `json:"plans"`
	Packs    []BillingPack `json:"packs"`
}

// BillingPlan is a subscription plan. UnitAmount is in the currency's minor
// unit (cents).
type BillingPlan struct {
	Key                        string `json:"key"`
	PriceKey                   string `json:"price_key"`
	Name                       string `json:"name"`
	UnitAmount                 int    `json:"unit_amount"`
	Currency                   string `json:"currency"`
	Interval                   string `json:"interval"`
	Credits                    int    `json:"credits"`
	CreditsPeriod              string `json:"credits_period"`
	RateLimitPerMinute         *int   `json:"rate_limit_per_minute"`
	MaxConcurrentRequests      *int   `json:"max_concurrent_requests,omitempty"`
	ZDRIncluded                bool   `json:"zdr_included,omitempty"`
	LogoCDNMonthlyRequests     int    `json:"logo_cdn_monthly_requests,omitempty"`
	LogoCDNAttributionRequired bool   `json:"logo_cdn_attribution_required,omitempty"`
}

// BillingPack is a one-time credit pack.
type BillingPack struct {
	Key           string `json:"key"`
	Name          string `json:"name"`
	UnitAmount    int    `json:"unit_amount"`
	Currency      string `json:"currency"`
	Credits       int    `json:"credits"`
	CreditsPeriod string `json:"credits_period,omitempty"`
}

// Prices lists plans and credit packs. It costs nothing.
func (s *BillingService) Prices(ctx context.Context, opts ...RequestOption) (*BillingPrices, error) {
	var out BillingPrices
	if err := s.c.Do(ctx, http.MethodGet, "/v1/billing/prices", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BillingSummaryParams tunes Summary.
type BillingSummaryParams struct {
	// TZ is an IANA time zone for the daily usage, such as "Europe/Warsaw".
	TZ string
	// TopupsLimit caps the number of top-ups returned.
	TopupsLimit int
}

// BillingSummary is the balance by source, subscription, recent usage and
// top-ups.
type BillingSummary struct {
	AccountID    string               `json:"account_id"`
	Plan         string               `json:"plan"`
	Status       string               `json:"status"`
	Balance      BillingBalance       `json:"balance"`
	Subscription *BillingSubscription `json:"subscription"`
	Usage        BillingUsage         `json:"usage"`
	Topups       []BillingTopup       `json:"topups"`
}

// BillingBalance splits available credits by where they came from.
type BillingBalance struct {
	AvailableCredits int `json:"available_credits"`
	ReservedCredits  int `json:"reserved_credits"`
	BySource         struct {
		Plan    int `json:"plan"`
		Pack    int `json:"pack"`
		Welcome int `json:"welcome"`
		Other   int `json:"other"`
	} `json:"by_source"`
}

// BillingSubscription is the active subscription.
type BillingSubscription struct {
	Status             string     `json:"status"`
	Plan               string     `json:"plan"`
	PlanName           string     `json:"plan_name"`
	Interval           string     `json:"interval"`
	UnitAmount         int        `json:"unit_amount"`
	Currency           string     `json:"currency"`
	RenewalCredits     int        `json:"renewal_credits"`
	CurrentPeriodStart time.Time  `json:"current_period_start"`
	CurrentPeriodEnd   time.Time  `json:"current_period_end"`
	CancelAtPeriodEnd  bool       `json:"cancel_at_period_end"`
	NextRenewalAt      *time.Time `json:"next_renewal_at"`
	EndsAt             *time.Time `json:"ends_at"`
	PaymentIssue       *struct {
		Status      string     `json:"status"`
		AmountDue   int        `json:"amount_due"`
		Currency    string     `json:"currency"`
		FailedAt    *time.Time `json:"failed_at"`
		NextRetryAt *time.Time `json:"next_retry_at"`
	} `json:"payment_issue"`
}

// BillingUsage is credits used recently.
type BillingUsage struct {
	Timezone          string `json:"timezone"`
	CreditsLast7Days  int    `json:"credits_last_7_days"`
	CreditsLast30Days int    `json:"credits_last_30_days"`
	Daily14Days       []struct {
		Date    string `json:"date"`
		Credits int    `json:"credits"`
	} `json:"daily_14_days"`
}

// BillingTopup is credits added to the account.
type BillingTopup struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Label      string    `json:"label"`
	Plan       string    `json:"plan"`
	Credits    int       `json:"credits"`
	UnitAmount *int      `json:"unit_amount"`
	Currency   string    `json:"currency"`
	CreatedAt  time.Time `json:"created_at"`
}

// Summary returns the billing summary.
func (s *BillingService) Summary(ctx context.Context, params *BillingSummaryParams, opts ...RequestOption) (*BillingSummary, error) {
	q := url.Values{}
	if params != nil {
		if params.TZ != "" {
			q.Set("tz", params.TZ)
		}
		if params.TopupsLimit > 0 {
			q.Set("topups_limit", strconv.Itoa(params.TopupsLimit))
		}
	}
	var out BillingSummary
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/billing/summary", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
