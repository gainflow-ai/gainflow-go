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

// MonitorWhen says which change sends an alert.
type MonitorWhen string

// Alert conditions.
const (
	WhenAnyChange  MonitorWhen = "any_change"
	WhenNumberUp   MonitorWhen = "number_up"
	WhenNumberDown MonitorWhen = "number_down"
	WhenAppears    MonitorWhen = "appears"
	WhenDisappears MonitorWhen = "disappears"
)

// MonitorStatus is "active" or "paused".
type MonitorStatus string

// Monitor states.
const (
	MonitorActive MonitorStatus = "active"
	MonitorPaused MonitorStatus = "paused"
)

// MonitorsService watches pages and reports what changed.
type MonitorsService struct{ c *Client }

// MonitorPart is one element of the page to watch, picked by a CSS selector.
type MonitorPart struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Selector   string `json:"selector"`
	AnchorText string `json:"anchor_text,omitempty"`
	// Alert defaults to true; Ptr(false) records the part without alerting.
	Alert *bool       `json:"alert,omitempty"`
	Box   *MonitorBox `json:"box,omitempty"`
}

// MonitorAlertMessage shapes the alert text.
type MonitorAlertMessage struct {
	// Style is "short", "before_after" or "every_field".
	Style string `json:"style"`
	// Fields lists part keys to include, in order. Empty means every part.
	Fields []string `json:"fields,omitempty"`
}

// CreateMonitorRequest starts watching a page. Only URL is required; without
// Parts the whole page is watched.
type CreateMonitorRequest struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	// IntervalSec is 300 to 604,800 seconds (default 3,600).
	IntervalSec int `json:"interval_sec,omitempty"`
	// DiffMode is "text" (default), "json" or "semantic".
	DiffMode             string                 `json:"diff_mode,omitempty"`
	RenderJS             bool                   `json:"render_js,omitempty"`
	PreferMonthlyBilling bool                   `json:"prefer_monthly_billing,omitempty"`
	Prompt               string                 `json:"prompt,omitempty"`
	Parse                map[string]string      `json:"parse,omitempty"`
	Parts                []MonitorPart          `json:"parts,omitempty"`
	ExtractSchema        map[string]any         `json:"extract_schema,omitempty"`
	When                 MonitorWhen            `json:"when,omitempty"`
	Threshold            *MonitorThresholdInput `json:"threshold,omitempty"`
	SourceType           string                 `json:"source_type,omitempty"`
	RecipeID             string                 `json:"recipe_id,omitempty"`
	AlertMessage         *MonitorAlertMessage   `json:"alert_message,omitempty"`
	AlertCadence         string                 `json:"alert_cadence,omitempty"`
	Country              string                 `json:"country,omitempty"`
	// OCR is how a watched PDF is read, as in ScrapeRequest.OCR.
	OCR string `json:"ocr,omitempty"`
	// WebhookID receives monitor.changed events.
	WebhookID string `json:"webhook_id,omitempty"`
	// DestinationIDs are e-mail, Slack, Telegram or webhook destinations.
	DestinationIDs []string `json:"destination_ids,omitempty"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
	// AutoConfigure defaults to true when Prompt is provided without Parts.
	AutoConfigure *bool `json:"auto_configure,omitempty"`
	// DryRun inspects the live page without saving; use [MonitorsService.DryRun]
	// to decode the preview response.
	DryRun bool `json:"dry_run,omitempty"`
}

// UpdateMonitorRequest changes a monitor. Fields left at their zero value are
// not changed; the Clear fields send null to remove a value.
type UpdateMonitorRequest struct {
	Name                 *string                `json:"name,omitempty"`
	Status               MonitorStatus          `json:"status,omitempty"`
	IntervalSec          int                    `json:"interval_sec,omitempty"`
	RenderJS             *bool                  `json:"render_js,omitempty"`
	PreferMonthlyBilling *bool                  `json:"prefer_monthly_billing,omitempty"`
	Prompt               *string                `json:"prompt,omitempty"`
	Parts                []MonitorPart          `json:"parts,omitempty"`
	ExtractSchema        map[string]any         `json:"extract_schema,omitempty"`
	When                 MonitorWhen            `json:"when,omitempty"`
	Threshold            *MonitorThresholdInput `json:"threshold,omitempty"`
	AlertMessage         *MonitorAlertMessage   `json:"alert_message,omitempty"`
	AlertCadence         string                 `json:"alert_cadence,omitempty"`
	WebhookID            *string                `json:"webhook_id,omitempty"`
	// DestinationIDs replaces the destinations when not nil; an empty,
	// non-nil slice detaches them all.
	DestinationIDs []string `json:"destination_ids"`
	// SourceType is "page", "x_posts", "github_releases", "status_page" or "ad_library".
	SourceType string `json:"source_type,omitempty"`
	// RecipeID names the recipe the monitor came from; ClearRecipe removes it.
	RecipeID string `json:"recipe_id,omitempty"`
	// OCR is how a watched PDF is read, as in ScrapeRequest.OCR.
	OCR string `json:"ocr,omitempty"`

	ClearName          bool `json:"-"`
	ClearPrompt        bool `json:"-"`
	ClearParts         bool `json:"-"` // watch the whole page again
	ClearExtractSchema bool `json:"-"`
	ClearThreshold     bool `json:"-"`
	ClearAlertMessage  bool `json:"-"`
	ClearWebhook       bool `json:"-"`
	ClearRecipe        bool `json:"-"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
}

// MarshalJSON encodes only the fields being changed.
func (r UpdateMonitorRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateMonitorRequest
	data, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if r.DestinationIDs == nil {
		delete(fields, "destination_ids")
	}
	null := json.RawMessage("null")
	for key, clear := range map[string]bool{
		"name": r.ClearName, "prompt": r.ClearPrompt, "parts": r.ClearParts,
		"extract_schema": r.ClearExtractSchema, "threshold": r.ClearThreshold,
		"alert_message": r.ClearAlertMessage, "webhook_id": r.ClearWebhook, "recipe_id": r.ClearRecipe,
	} {
		if clear {
			fields[key] = null
		}
	}
	return json.Marshal(fields)
}

// Monitor is a watched page. Text fields the API leaves null decode to an
// empty string.
type Monitor struct {
	ID                        string                 `json:"id"`
	Name                      string                 `json:"name"`
	URL                       string                 `json:"url"`
	IntervalSec               int                    `json:"interval_sec"`
	DiffMode                  string                 `json:"diff_mode"`
	RenderJS                  bool                   `json:"render_js"`
	PreferMonthlyBilling      bool                   `json:"prefer_monthly_billing"`
	Prompt                    string                 `json:"prompt"`
	Parts                     []MonitorPart          `json:"parts,omitempty"`
	ExtractSchema             map[string]any         `json:"extract_schema,omitempty"`
	When                      MonitorWhen            `json:"when,omitempty"`
	CompiledRule              *CompiledMonitorRule   `json:"compiled_rule,omitempty"`
	RuleEvaluation            *MonitorRuleEvaluation `json:"rule_evaluation,omitempty"`
	Observed                  *MonitorObserved       `json:"observed,omitempty"`
	SourceType                string                 `json:"source_type,omitempty"`
	RecipeID                  string                 `json:"recipe_id,omitempty"`
	AlertMessage              *MonitorAlertMessage   `json:"alert_message,omitempty"`
	AlertCadence              string                 `json:"alert_cadence,omitempty"`
	EstimatedCreditsPerMonth  int                    `json:"estimated_credits_per_month,omitempty"`
	Country                   string                 `json:"country"`
	WebhookID                 string                 `json:"webhook_id"`
	DestinationIDs            []string               `json:"destination_ids,omitempty"`
	Status                    MonitorStatus          `json:"status"`
	HealthStatus              string                 `json:"health_status,omitempty"`
	PauseReason               string                 `json:"pause_reason,omitempty"`
	ConsecutiveFailures       int                    `json:"consecutive_failures,omitempty"`
	ConsecutiveCreditFailures int                    `json:"consecutive_credit_failures,omitempty"`
	DegradedSince             *time.Time             `json:"degraded_since,omitempty"`
	ConfigVersion             int                    `json:"config_version,omitempty"`
	// BaselineStatus is "pending", "ready" or "failed".
	BaselineStatus string     `json:"baseline_status"`
	LastCheckedAt  *time.Time `json:"last_checked_at"`
	NextRunAt      time.Time  `json:"next_run_at"`
	CreatedAt      time.Time  `json:"created_at"`
	// Proxy is the fetch mode the job was created with.
	Proxy ProxyMode `json:"proxy,omitempty"`
	// Summary is the last change, failures and activity of the last 14 days.
	Summary *MonitorSummary `json:"summary,omitempty"`
	// OCR is how a watched PDF is read: "auto", "enhanced", "force" or "off".
	OCR string `json:"ocr,omitempty"`
}

// MonitorEvent is one check of a monitor: its first copy, a change, a missing
// part, a healed selector, or an error.
type MonitorEvent struct {
	ID        string    `json:"id"`
	MonitorID string    `json:"monitor_id"`
	SlotAt    time.Time `json:"slot_at"`
	// ChangeType is "baseline", "changed", "healed", "part_missing" or "error".
	ChangeType       string            `json:"change_type"`
	ContentHash      string            `json:"content_hash"`
	CreditsBreakdown *CreditsBreakdown `json:"credits_breakdown"`
	// DiffSummary details the change; its keys depend on the diff mode.
	// For deterministic rules, "matched_parts" lists the keys that satisfied the rule
	// alongside a field-named "summary".
	DiffSummary map[string]any          `json:"diff_summary"`
	Changed     []string                `json:"changed,omitempty"`
	Fields      map[string]MonitorField `json:"fields,omitempty"`
	CreatedAt   time.Time               `json:"created_at"`
}

// MatchedParts returns the watched part or structured field keys reported in
// DiffSummary["matched_parts"] when a deterministic rule satisfied an alert.
func (e *MonitorEvent) MatchedParts() []string {
	if e == nil || e.DiffSummary == nil {
		return nil
	}
	raw, ok := e.DiffSummary["matched_parts"]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

// MonitorField is one watched part before and after a check.
type MonitorField struct {
	Label   string `json:"label"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Changed bool   `json:"changed"`
	// Direction is "up", "down", "changed", "appeared", "disappeared" or empty.
	Direction    string   `json:"direction"`
	NumberBefore *float64 `json:"number_before"`
	NumberAfter  *float64 `json:"number_after"`
	Alert        bool     `json:"alert"`
	// EvidenceBefore and EvidenceAfter quote the page around each value, and
	// Section is the headings above it, such as "Pricing > Plus".
	EvidenceBefore string `json:"evidence_before,omitempty"`
	EvidenceAfter  string `json:"evidence_after,omitempty"`
	Section        string `json:"section,omitempty"`
}

// MonitorRun is the answer to Run.
type MonitorRun struct {
	MonitorID string    `json:"monitor_id"`
	Status    string    `json:"status"`
	SlotAt    time.Time `json:"slot_at"`
}

// MonitorTestAlert is the answer to TestAlert.
type MonitorTestAlert struct {
	DeliveryID    string `json:"delivery_id"`
	MonitorID     string `json:"monitor_id"`
	DestinationID string `json:"destination_id"`
	Status        string `json:"status"`
}

// MonitorDeleted is the answer to Delete.
type MonitorDeleted struct {
	Deleted   bool   `json:"deleted"`
	MonitorID string `json:"monitor_id"`
}

// Create starts watching a page. Its first check takes a baseline copy.
func (s *MonitorsService) Create(ctx context.Context, req *CreateMonitorRequest, opts ...RequestOption) (*Monitor, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: CreateMonitorRequest.URL is required")
	}
	return s.monitor(ctx, http.MethodPost, "/v1/monitors", req, opts)
}

// CreateMonitorsBatchRequest creates up to 20 monitors in one transaction.
type CreateMonitorsBatchRequest struct {
	Monitors     []CreateMonitorRequest `json:"monitors"`
	SkipExisting bool                   `json:"skip_existing,omitempty"`
}

// MonitorBatchItemError describes why one item in a monitor batch failed.
type MonitorBatchItemError struct {
	Code   string `json:"code"`
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
}

// MonitorBatchItemResult is the outcome for one item in a monitor batch.
type MonitorBatchItemResult struct {
	Index      int                    `json:"index"`
	URL        *string                `json:"url"`
	OK         bool                   `json:"ok"`
	Status     string                 `json:"status,omitempty"`
	Monitor    *Monitor               `json:"monitor,omitempty"`
	StatusCode int                    `json:"status_code,omitempty"`
	Error      *MonitorBatchItemError `json:"error,omitempty"`
}

// CreateMonitorsBatchResponse is the answer to [MonitorsService.CreateBatch].
type CreateMonitorsBatchResponse struct {
	Items    []MonitorBatchItemResult `json:"items"`
	Total    int                      `json:"total"`
	Created  int                      `json:"created"`
	Existing int                      `json:"existing"`
	Failed   int                      `json:"failed"`
}

// CreateBatch creates up to 20 monitors in one transaction and queues their
// baselines asynchronously. Accepts [WithIdempotencyKey].
func (s *MonitorsService) CreateBatch(ctx context.Context, req *CreateMonitorsBatchRequest, opts ...RequestOption) (*CreateMonitorsBatchResponse, error) {
	if req == nil || len(req.Monitors) == 0 {
		return nil, errors.New("gainflow: CreateMonitorsBatchRequest.Monitors is required")
	}
	var out CreateMonitorsBatchResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/monitors/batch", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a monitor.
func (s *MonitorsService) Get(ctx context.Context, id string, opts ...RequestOption) (*Monitor, error) {
	if err := requireID("monitor", id); err != nil {
		return nil, err
	}
	return s.monitor(ctx, http.MethodGet, "/v1/monitors/"+pathEscape(id), nil, opts)
}

// Update pauses, resumes or changes a monitor.
func (s *MonitorsService) Update(ctx context.Context, id string, req *UpdateMonitorRequest, opts ...RequestOption) (*Monitor, error) {
	if err := requireID("monitor", id); err != nil {
		return nil, err
	}
	if req == nil {
		req = &UpdateMonitorRequest{}
	}
	return s.monitor(ctx, http.MethodPatch, "/v1/monitors/"+pathEscape(id), req, opts)
}

func (s *MonitorsService) monitor(ctx context.Context, method, path string, body any, opts []RequestOption) (*Monitor, error) {
	var out Monitor
	if err := s.c.Do(ctx, method, path, body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the account's monitors.
func (s *MonitorsService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*MonitorPage, error) {
	var out MonitorPage
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/monitors", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete stops and removes a monitor.
func (s *MonitorsService) Delete(ctx context.Context, id string, opts ...RequestOption) (*MonitorDeleted, error) {
	if err := requireID("monitor", id); err != nil {
		return nil, err
	}
	var out MonitorDeleted
	if err := s.c.Do(ctx, http.MethodDelete, "/v1/monitors/"+pathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Run queues a check now instead of waiting for the next interval.
func (s *MonitorsService) Run(ctx context.Context, id string, opts ...RequestOption) (*MonitorRun, error) {
	if err := requireID("monitor", id); err != nil {
		return nil, err
	}
	var out MonitorRun
	if err := s.c.Do(ctx, http.MethodPost, "/v1/monitors/"+pathEscape(id)+"/run", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// TestAlert sends a sample alert in the monitor's style to one of its
// destinations. It costs nothing.
func (s *MonitorsService) TestAlert(ctx context.Context, id, destinationID string, opts ...RequestOption) (*MonitorTestAlert, error) {
	if err := requireID("monitor", id); err != nil {
		return nil, err
	}
	if err := requireID("destination", destinationID); err != nil {
		return nil, err
	}
	body := map[string]string{"destination_id": destinationID}
	var out MonitorTestAlert
	if err := s.c.Do(ctx, http.MethodPost, "/v1/monitors/"+pathEscape(id)+"/test-alert", body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BatchMonitorEventsParams filters [MonitorsService.EventsBatch].
type BatchMonitorEventsParams struct {
	MonitorIDs      []string
	LimitPerMonitor int
	Cursor          string
}

// MonitorBatchEvents is the response from [MonitorsService.EventsBatch].
type MonitorBatchEvents struct {
	Data []MonitorEvent `json:"data"`
}

// Events lists a monitor's checks, newest first.
func (s *MonitorsService) Events(ctx context.Context, id string, params *ListParams, opts ...RequestOption) (*Page[MonitorEvent], error) {
	if err := requireID("monitor", id); err != nil {
		return nil, err
	}
	var out Page[MonitorEvent]
	path := withQuery("/v1/monitors/"+pathEscape(id)+"/events", listQuery(params))
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// EventsBatch lists recent events across monitors for the authenticated account.
func (s *MonitorsService) EventsBatch(ctx context.Context, params *BatchMonitorEventsParams, opts ...RequestOption) (*MonitorBatchEvents, error) {
	q := url.Values{}
	if params != nil {
		for _, id := range params.MonitorIDs {
			q.Add("monitor_ids", id)
		}
		if params.LimitPerMonitor > 0 {
			q.Set("limit_per_monitor", strconv.Itoa(params.LimitPerMonitor))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
	}
	var out MonitorBatchEvents
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/monitors/events", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
