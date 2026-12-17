package gainflow

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// DestinationType is where a destination delivers.
type DestinationType string

// Destination types.
const (
	DestinationTypeWebhook  DestinationType = "webhook"
	DestinationTypeTelegram DestinationType = "telegram"
	DestinationTypeEmail    DestinationType = "email"
	DestinationTypeSlack    DestinationType = "slack"
)

// AccountAlert is an account event a destination can receive.
type AccountAlert string

// Account alerts.
const (
	AlertCreditsLow      AccountAlert = "credits.low"
	AlertCreditsDepleted AccountAlert = "credits.depleted"
	AlertPaymentFailed   AccountAlert = "payment.failed"
)

// DestinationsService manages where Gainflow sends events: webhook endpoints,
// Telegram chats, Slack channels and e-mail addresses. A monitor, crawl or
// batch names its destinations in DestinationIDs; account alerts go to every
// destination that lists them in Alerts.
type DestinationsService struct{ c *Client }

// Destination is one place events are sent. Exactly one of Webhook, Telegram,
// Email and Slack is set, matching Type. Text fields the API leaves null
// decode to an empty string.
type Destination struct {
	// ID of a webhook destination is its webhook's ID.
	ID   string          `json:"id"`
	Type DestinationType `json:"type"`
	// Name is the URL, the chat title, the Slack label or the address.
	Name string `json:"name"`
	// Status is "active", "pending" (e-mail not confirmed yet),
	// "disconnected" (the bot was removed or blocked) or "failing" (the last
	// 5 deliveries failed).
	Status string `json:"status"`
	// Alerts are the account alerts this destination gets.
	Alerts []AccountAlert `json:"alerts"`
	// JobEvents are the job events it accepts when a job names it.
	JobEvents      []WebhookEventType `json:"job_events"`
	UsedBy         DestinationUsage   `json:"used_by"`
	CreatedAt      time.Time          `json:"created_at"`
	LastDeliveryAt *time.Time         `json:"last_delivery_at"`
	// LastDeliveryStatus is "delivered", "failed" or empty.
	LastDeliveryStatus string               `json:"last_delivery_status"`
	Webhook            *DestinationWebhook  `json:"webhook"`
	Telegram           *DestinationTelegram `json:"telegram"`
	Email              *DestinationEmail    `json:"email"`
	Slack              *DestinationSlack    `json:"slack,omitempty"`
}

// DestinationUsage counts the active monitors and running crawls and batches
// that name a destination.
type DestinationUsage struct {
	Monitors int `json:"monitors"`
	Crawls   int `json:"crawls"`
	Batches  int `json:"batches"`
}

// DestinationWebhook is a webhook destination's endpoint.
type DestinationWebhook struct {
	URL string `json:"url"`
}

// DestinationTelegram is a connected Telegram chat.
type DestinationTelegram struct {
	// ChatType is "private" or "group".
	ChatType    string `json:"chat_type"`
	Title       string `json:"title"`
	Username    string `json:"username"`
	MemberCount *int   `json:"member_count"`
}

// DestinationEmail is an e-mail destination.
type DestinationEmail struct {
	Address string `json:"address"`
	// Owner is true for the account owner's sign-in address, which always
	// gets payment.failed and cannot be removed.
	Owner     bool `json:"owner"`
	Confirmed bool `json:"confirmed"`
}

// DestinationSlack is a Slack channel, through an approved workspace or an
// Incoming Webhook. Secrets are never returned.
type DestinationSlack struct {
	Label string `json:"label"`
	// MaskedURL is the masked webhook URL, or "#channel" for an approved
	// workspace.
	MaskedURL string `json:"masked_url"`
	// AuthMode is "oauth" for a workspace approved in Slack or "webhook" for an
	// Incoming Webhook URL.
	AuthMode string `json:"auth_mode,omitempty"`
	TeamID   string `json:"team_id,omitempty"`
	TeamName string `json:"team_name,omitempty"`
	// ChannelID and ChannelName are empty until a channel is chosen.
	ChannelID   string `json:"channel_id,omitempty"`
	ChannelName string `json:"channel_name,omitempty"`
}

// SlackOAuthStartRequest tunes StartSlackOAuth.
type SlackOAuthStartRequest struct {
	// ReturnTo is the console path the browser lands on after the approval
	// (default "/destinations").
	ReturnTo string `json:"return_to,omitempty"`
}

// SlackOAuthStart is a one-time link that connects a Slack workspace.
type SlackOAuthStart struct {
	AuthorizeURL string    `json:"authorize_url"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// SlackChannel is a channel of a connected Slack workspace.
type SlackChannel struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsPrivate bool   `json:"is_private"`
	IsMember  bool   `json:"is_member"`
}

// SlackChannels is the answer to SlackChannels.
type SlackChannels struct {
	Data []SlackChannel `json:"data"`
}

// SelectSlackChannelRequest picks the channel of a connected workspace.
type SelectSlackChannelRequest struct {
	ChannelID   string `json:"channel_id"`
	ChannelName string `json:"channel_name"`
	IsPrivate   *bool  `json:"is_private,omitempty"`
	Label       string `json:"label,omitempty"`
}

// CreateDestinationRequest adds an e-mail address or a Slack channel. Set
// Type to [DestinationTypeEmail] with Address, or to [DestinationTypeSlack] with
// WebhookURL. Webhooks are added with [WebhooksService.Create], Telegram
// chats with [TelegramLinksService.Create].
type CreateDestinationRequest struct {
	Type DestinationType `json:"type"`
	// Address is the e-mail address (e-mail only).
	Address string `json:"address,omitempty"`
	// WebhookURL is a Slack Incoming Webhook URL on hooks.slack.com (Slack
	// only).
	WebhookURL string `json:"webhook_url,omitempty"`
	// Label names the Slack channel, such as "#pricing-alerts" (Slack only).
	Label  string         `json:"label,omitempty"`
	Alerts []AccountAlert `json:"alerts,omitempty"`
}

// UpdateDestinationRequest replaces the account alerts a destination gets. A
// nil or empty Alerts turns them all off.
type UpdateDestinationRequest struct {
	Alerts []AccountAlert `json:"alerts"`
}

// DestinationDeleted is the answer to Delete.
type DestinationDeleted struct {
	Deleted       bool   `json:"deleted"`
	DestinationID string `json:"destination_id"`
}

// DestinationTest is the answer to Test.
type DestinationTest struct {
	DeliveryID string `json:"delivery_id"`
}

// DestinationConfirmationResend is the answer to ResendConfirmation. Its
// delivery is not listed by Deliveries.
type DestinationConfirmationResend struct {
	DeliveryID string `json:"delivery_id"`
}

// DestinationDelivery is one message sent to a destination.
type DestinationDelivery struct {
	ID            string `json:"id"`
	DestinationID string `json:"destination_id"`
	// Event is a job event ("monitor.changed", "crawl.completed",
	// "batch.completed", "signals.matched"), an account alert
	// ("credits.low", "credits.depleted", "payment.failed") or "test".
	Event string `json:"event"`
	// Status is "pending", "delivered", "failed" or "coalesced" (folded into
	// one summary message with other changes from the same monitor).
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	CreatedAt   time.Time  `json:"created_at"`
	DeliveredAt *time.Time `json:"delivered_at"`
	// Error is a short reason, such as "HTTP 504" or "Bounced".
	Error string `json:"error"`
}

// DestinationDeliveriesParams pages through deliveries, optionally for one
// destination.
type DestinationDeliveriesParams struct {
	// Limit is the page size, up to 100.
	Limit int
	// Cursor is NextCursor from the previous page.
	Cursor string
	// DestinationID keeps deliveries to this destination only.
	DestinationID string
}

// List returns every destination of the account, the owner's address first.
// It costs nothing.
func (s *DestinationsService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*Page[Destination], error) {
	var out Page[Destination]
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/destinations", listQuery(params)), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create adds an e-mail address or a Slack channel. An e-mail destination
// stays pending and gets only a confirmation link until the recipient opens
// it; a Slack destination is active at once.
func (s *DestinationsService) Create(ctx context.Context, req *CreateDestinationRequest, opts ...RequestOption) (*Destination, error) {
	if req == nil {
		return nil, errors.New("gainflow: CreateDestinationRequest is required")
	}
	switch req.Type {
	case DestinationTypeEmail:
		if req.Address == "" {
			return nil, errors.New("gainflow: CreateDestinationRequest.Address is required for an e-mail destination")
		}
	case DestinationTypeSlack:
		if req.WebhookURL == "" {
			return nil, errors.New("gainflow: CreateDestinationRequest.WebhookURL is required for a Slack destination")
		}
	default:
		return nil, errors.New(`gainflow: CreateDestinationRequest.Type must be "email" or "slack"`)
	}
	var out Destination
	if err := s.c.Do(ctx, http.MethodPost, "/v1/destinations", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes which account alerts a destination gets.
func (s *DestinationsService) Update(ctx context.Context, id string, req *UpdateDestinationRequest, opts ...RequestOption) (*Destination, error) {
	if err := requireID("destination", id); err != nil {
		return nil, err
	}
	body := UpdateDestinationRequest{Alerts: []AccountAlert{}}
	if req != nil && req.Alerts != nil {
		body.Alerts = req.Alerts
	}
	var out Destination
	if err := s.c.Do(ctx, http.MethodPatch, "/v1/destinations/"+pathEscape(id), body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a webhook, Slack channel or e-mail address, or disconnects a
// Telegram chat. Monitors, crawls and batches stop sending there. The owner's
// address cannot be removed.
func (s *DestinationsService) Delete(ctx context.Context, id string, opts ...RequestOption) (*DestinationDeleted, error) {
	if err := requireID("destination", id); err != nil {
		return nil, err
	}
	var out DestinationDeleted
	if err := s.c.Do(ctx, http.MethodDelete, "/v1/destinations/"+pathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Test sends a test message (a "test" event to a webhook). It costs nothing.
func (s *DestinationsService) Test(ctx context.Context, id string, opts ...RequestOption) (*DestinationTest, error) {
	if err := requireID("destination", id); err != nil {
		return nil, err
	}
	var out DestinationTest
	if err := s.c.Do(ctx, http.MethodPost, "/v1/destinations/"+pathEscape(id)+"/test", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResendConfirmation sends a pending e-mail destination a new confirmation
// link. Older links keep working until they expire after 48 hours. At most one
// e-mail a minute and 5 a day per address; past that the API answers 429. A
// confirmed, disconnected or non-e-mail destination answers 409. It costs
// nothing.
func (s *DestinationsService) ResendConfirmation(ctx context.Context, id string, opts ...RequestOption) (*DestinationConfirmationResend, error) {
	if err := requireID("destination", id); err != nil {
		return nil, err
	}
	var out DestinationConfirmationResend
	if err := s.c.Do(ctx, http.MethodPost, "/v1/destinations/"+pathEscape(id)+"/resend-confirmation", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// StartSlackOAuth starts connecting a Slack workspace. Open AuthorizeURL in
// the browser of somebody signed in to this account at app.gainflow.ai; the
// console then adds a pending Slack destination. Choose its channel there, or
// with SlackChannels and SelectSlackChannel. It costs nothing.
func (s *DestinationsService) StartSlackOAuth(ctx context.Context, req *SlackOAuthStartRequest, opts ...RequestOption) (*SlackOAuthStart, error) {
	if req == nil {
		req = &SlackOAuthStartRequest{}
	}
	var out SlackOAuthStart
	if err := s.c.Do(ctx, http.MethodPost, "/v1/destinations/slack/oauth/start", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SlackChannels lists the public channels, and the private ones Gainflow was
// invited to, of a destination's Slack workspace. It costs nothing.
func (s *DestinationsService) SlackChannels(ctx context.Context, id string, opts ...RequestOption) (*SlackChannels, error) {
	if err := requireID("destination", id); err != nil {
		return nil, err
	}
	var out SlackChannels
	if err := s.c.Do(ctx, http.MethodGet, "/v1/destinations/"+pathEscape(id)+"/slack/channels", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SelectSlackChannel picks the channel events go to and turns the destination
// on. It costs nothing.
func (s *DestinationsService) SelectSlackChannel(ctx context.Context, id string, req *SelectSlackChannelRequest, opts ...RequestOption) (*Destination, error) {
	if err := requireID("destination", id); err != nil {
		return nil, err
	}
	if req == nil || req.ChannelID == "" || req.ChannelName == "" {
		return nil, errors.New("gainflow: SelectSlackChannelRequest needs ChannelID and ChannelName")
	}
	var out Destination
	if err := s.c.Do(ctx, http.MethodPatch, "/v1/destinations/"+pathEscape(id)+"/slack/channel", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Deliveries lists what was sent where, newest first, across every
// destination or for the one in params.DestinationID.
func (s *DestinationsService) Deliveries(ctx context.Context, params *DestinationDeliveriesParams, opts ...RequestOption) (*Page[DestinationDelivery], error) {
	var lp *ListParams
	if params != nil {
		lp = &ListParams{Limit: params.Limit, Cursor: params.Cursor}
	}
	q := listQuery(lp)
	if params != nil && params.DestinationID != "" {
		q.Set("destination_id", params.DestinationID)
	}
	var out Page[DestinationDelivery]
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/destination-deliveries", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// TelegramLinksService connects Telegram chats as destinations.
type TelegramLinksService struct{ c *Client }

// TelegramLink is a one-time code, valid 15 minutes. Open URL to connect a
// private chat or GroupURL to add the bot to a group; the chat becomes a
// destination when the bot receives the code.
type TelegramLink struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	GroupURL  string    `json:"group_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// TelegramLinkStatus says whether a code has connected a chat yet.
type TelegramLinkStatus struct {
	// Status is "pending", "connected" or "expired".
	Status string `json:"status"`
	// Destination is the connected chat, nil until Status is "connected".
	Destination *Destination `json:"destination"`
}

// Create starts connecting a Telegram chat.
func (s *TelegramLinksService) Create(ctx context.Context, opts ...RequestOption) (*TelegramLink, error) {
	var out TelegramLink
	if err := s.c.Do(ctx, http.MethodPost, "/v1/telegram-links", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get checks whether the chat for a code has been connected. Poll it every
// few seconds until Status is no longer "pending".
func (s *TelegramLinksService) Get(ctx context.Context, code string, opts ...RequestOption) (*TelegramLinkStatus, error) {
	if err := requireID("telegram link code", code); err != nil {
		return nil, err
	}
	var out TelegramLinkStatus
	if err := s.c.Do(ctx, http.MethodGet, "/v1/telegram-links/"+pathEscape(code), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
