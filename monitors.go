package gainflow

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

// MonitorPartBox is a picked element's position on the page, used to
// re-anchor a selector when a layout shifts.
type MonitorPartBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// MonitorPart is one element of the page to watch, picked by a CSS selector.
type MonitorPart struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Selector   string `json:"selector"`
	AnchorText string `json:"anchor_text,omitempty"`
	// Alert defaults to true; Ptr(false) records the part without alerting.
	Alert *bool           `json:"alert,omitempty"`
	Box   *MonitorPartBox `json:"box,omitempty"`
}

// MonitorAlertMessage shapes the alert text.
type MonitorAlertMessage struct {
	// Style is "short", "before_after" or "every_field".
	Style string `json:"style"`
	// Fields lists part keys to include, in order. Empty means every part.
	Fields []string `json:"fields,omitempty"`
}

// CreateMonitorRequest starts watching a page. Only URL is required; when
// configuration fields are omitted and AutoConfigure is not Ptr(false), the
// API inspects the live page and chooses a watching strategy automatically.
type CreateMonitorRequest struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	// IntervalSec is 300 to 604,800 seconds (default 3,600).
	IntervalSec int `json:"interval_sec,omitempty"`
	// DiffMode is "text", "json" or "semantic". Omit to let auto-configure pick.
	DiffMode string            `json:"diff_mode,omitempty"`
	RenderJS bool              `json:"render_js,omitempty"`
	Prompt   string            `json:"prompt,omitempty"`
	Parse    map[string]string `json:"parse,omitempty"`
	Parts    []MonitorPart     `json:"parts,omitempty"`
	// ExtractSchema is a JSON Schema (type "object") for structured tracking.
	// Cannot be combined with Parts.
	ExtractSchema map[string]any       `json:"extract_schema,omitempty"`
	When          MonitorWhen          `json:"when,omitempty"`
	SourceType    string               `json:"source_type,omitempty"`
	RecipeID      string               `json:"recipe_id,omitempty"`
	AlertMessage  *MonitorAlertMessage `json:"alert_message,omitempty"`
	Country       string               `json:"country,omitempty"`
	// WebhookID receives monitor.changed events.
	WebhookID string `json:"webhook_id,omitempty"`
	// DestinationIDs are e-mail, Slack, Telegram or webhook destinations.
	DestinationIDs []string `json:"destination_ids,omitempty"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
	// DryRun inspects the live page without saving a monitor. Call
	// [MonitorsService.DryRun] to decode the dry-run proposal.
	DryRun bool `json:"dry_run,omitempty"`
	// AutoConfigure controls live setup when explicit strategy fields are
	// omitted; pass Ptr(false) to skip live inspection and use manual defaults.
	AutoConfigure *bool `json:"auto_configure,omitempty"`
}

// UpdateMonitorRequest changes a monitor. Fields left at their zero value are
// not changed; the Clear fields send null to remove a value.
type UpdateMonitorRequest struct {
	Name          *string              `json:"name,omitempty"`
	Status        MonitorStatus        `json:"status,omitempty"`
	IntervalSec   int                  `json:"interval_sec,omitempty"`
	RenderJS      *bool                `json:"render_js,omitempty"`
	Prompt        *string              `json:"prompt,omitempty"`
	Parts         []MonitorPart        `json:"parts,omitempty"`
	ExtractSchema map[string]any       `json:"extract_schema,omitempty"`
	When          MonitorWhen          `json:"when,omitempty"`
	AlertMessage  *MonitorAlertMessage `json:"alert_message,omitempty"`
	WebhookID     *string              `json:"webhook_id,omitempty"`
	// DestinationIDs replaces the destinations when not nil; an empty,
	// non-nil slice detaches them all.
	DestinationIDs []string `json:"destination_ids"`
	// SourceType is "page", "x_posts", "github_releases" or "status_page".
	SourceType string `json:"source_type,omitempty"`
	// RecipeID names the recipe the monitor came from; ClearRecipe removes it.
	RecipeID string `json:"recipe_id,omitempty"`

	ClearName          bool `json:"-"`
	ClearPrompt        bool `json:"-"`
	ClearParts         bool `json:"-"` // watch the whole page again
	ClearExtractSchema bool `json:"-"`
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
		"extract_schema": r.ClearExtractSchema, "alert_message": r.ClearAlertMessage,
		"webhook_id": r.ClearWebhook, "recipe_id": r.ClearRecipe,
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
	ID                       string               `json:"id"`
	Name                     string               `json:"name"`
	URL                      string               `json:"url"`
	IntervalSec              int                  `json:"interval_sec"`
	DiffMode                 string               `json:"diff_mode"`
	RenderJS                 bool                 `json:"render_js"`
	Prompt                   string               `json:"prompt"`
	Parts                    []MonitorPart        `json:"parts,omitempty"`
	ExtractSchema            map[string]any       `json:"extract_schema,omitempty"`
	When                     MonitorWhen          `json:"when,omitempty"`
	SourceType               string               `json:"source_type,omitempty"`
	RecipeID                 string               `json:"recipe_id,omitempty"`
	AlertMessage             *MonitorAlertMessage `json:"alert_message,omitempty"`
	EstimatedCreditsPerMonth int                  `json:"estimated_credits_per_month,omitempty"`
	Country                  string               `json:"country"`
	WebhookID                string               `json:"webhook_id"`
	DestinationIDs           []string             `json:"destination_ids,omitempty"`
	Status                   MonitorStatus        `json:"status"`
	// BaselineStatus is "pending", "ready" or "failed".
	BaselineStatus string     `json:"baseline_status"`
	LastCheckedAt  *time.Time `json:"last_checked_at"`
	NextRunAt      time.Time  `json:"next_run_at"`
	CreatedAt      time.Time  `json:"created_at"`
	// Proxy is the fetch mode the job was created with.
	Proxy ProxyMode `json:"proxy,omitempty"`
	// Observed is the latest snapshot of what the monitor watches, or nil while
	// BaselineStatus is "pending".
	Observed *MonitorObserved `json:"observed"`
}

// MonitorEvent is one check of a monitor: its first copy, a change, a missing
// part, a healed selector or an error.
type MonitorEvent struct {
	ID        string    `json:"id"`
	MonitorID string    `json:"monitor_id"`
	SlotAt    time.Time `json:"slot_at"`
	// ChangeType is "baseline", "changed", "part_missing", "healed" or "error".
	ChangeType       string            `json:"change_type"`
	ContentHash      string            `json:"content_hash"`
	CreditsBreakdown *CreditsBreakdown `json:"credits_breakdown"`
	// DiffSummary details the change; its keys depend on the diff mode.
	DiffSummary map[string]any          `json:"diff_summary"`
	Changed     []string                `json:"changed,omitempty"`
	Fields      map[string]MonitorField `json:"fields,omitempty"`
	CreatedAt   time.Time               `json:"created_at"`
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

// MonitorBatchEventsParams filters EventsBatch across monitors.
type MonitorBatchEventsParams struct {
	// MonitorIDs limits the response to these monitors. Empty returns events
	// across every monitor of the account.
	MonitorIDs []string
	// LimitPerMonitor is the maximum number of events per monitor (1 to 100,
	// default 50).
	LimitPerMonitor int
	// Cursor is an optional pagination cursor.
	Cursor string
}

func (p *MonitorBatchEventsParams) query() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	for _, id := range p.MonitorIDs {
		if id := strings.TrimSpace(id); id != "" {
			q.Add("monitor_ids", id)
		}
	}
	if p.LimitPerMonitor > 0 {
		q.Set("limit_per_monitor", strconv.Itoa(p.LimitPerMonitor))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	return q
}

// MonitorBatchEvents is the answer to EventsBatch.
type MonitorBatchEvents struct {
	Data []MonitorEvent `json:"data"`
}

// Create starts watching a page. When configuration fields are omitted and
// AutoConfigure is not Ptr(false), the API inspects the live page and records
// the initial baseline in the same call. To preview without saving a monitor,
// call [MonitorsService.DryRun].
func (s *MonitorsService) Create(ctx context.Context, req *CreateMonitorRequest, opts ...RequestOption) (*Monitor, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: CreateMonitorRequest.URL is required")
	}
	if req.DryRun {
		return nil, errors.New("gainflow: use Monitors.DryRun instead of Monitors.Create with DryRun set")
	}
	return s.monitor(ctx, http.MethodPost, "/v1/monitors", req, opts)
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
func (s *MonitorsService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*Page[Monitor], error) {
	var out Page[Monitor]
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

// EventsBatch lists recent checks across multiple monitors, partitioned by
// monitor (newest first).
func (s *MonitorsService) EventsBatch(ctx context.Context, params *MonitorBatchEventsParams, opts ...RequestOption) (*MonitorBatchEvents, error) {
	var out MonitorBatchEvents
	path := withQuery("/v1/monitors/events", params.query())
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
