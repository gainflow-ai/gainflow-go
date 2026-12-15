package gainflow

import (
	"context"
	"errors"
	"net/http"
)

// MonitorPreviewRequest renders a page to choose what to watch on it. Only
// URL is required.
type MonitorPreviewRequest struct {
	URL string `json:"url"`
	// Country is a two-letter code, such as "US".
	Country string `json:"country,omitempty"`
	// RecipeID tunes the suggestions to a recipe from Recipes.
	RecipeID string `json:"recipe_id,omitempty"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
}

// MonitorPreview is a rendered page: a screenshot, a map of its visible
// elements and suggested parts to watch. Pass PreviewID to Assist. Title is
// empty when the API leaves it null.
type MonitorPreview struct {
	PreviewID string `json:"preview_id"`
	URL       string `json:"url"`
	FinalURL  string `json:"final_url"`
	// StatusCode is what the page answered, such as 200 or 404.
	StatusCode  int                 `json:"status_code"`
	Title       string              `json:"title"`
	Screenshot  PreviewScreenshot   `json:"screenshot"`
	Elements    []PreviewElement    `json:"elements"`
	Suggestions []PreviewSuggestion `json:"suggestions"`
	// Cached is true when the preview came from the 10-minute cache (0
	// credits).
	Cached                   bool `json:"cached"`
	Credits                  int  `json:"credits"`
	EstimatedCreditsPerMonth int  `json:"estimated_credits_per_month"`
}

// PreviewScreenshot is a short-lived signed URL of the page rendered 1280
// pixels wide.
type PreviewScreenshot struct {
	URL    string  `json:"url"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Scale  float64 `json:"scale"`
}

// PreviewElement is one visible element of a previewed page.
type PreviewElement struct {
	ID string `json:"id"`
	// Kind is "heading", "price", "list_item", "paragraph", "cell", "button",
	// "card", "link" or "text".
	Kind     string     `json:"kind"`
	Text     string     `json:"text"`
	Selector string     `json:"selector"`
	Box      PreviewBox `json:"box"`
	// ParentID is the enclosing card element, or empty.
	ParentID string `json:"parent_id"`
	// Label is a readable part label, such as "Pro price".
	Label string `json:"label,omitempty"`
	// Key is a part key, such as "pro_price", ready for MonitorPart.Key.
	Key string `json:"key,omitempty"`
}

// PreviewBox is an element's position on the screenshot, in pixels.
type PreviewBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// PreviewSuggestion is a group of elements worth watching.
type PreviewSuggestion struct {
	Label      string   `json:"label"`
	ElementIDs []string `json:"element_ids"`
	Why        string   `json:"why"`
}

// MonitorAssistRequest asks the setup assistant to refine what a monitor
// watches. Only PreviewID is required.
type MonitorAssistRequest struct {
	PreviewID string `json:"preview_id"`
	// Messages is the conversation so far, up to 40 turns.
	Messages []MonitorAssistMessage `json:"messages,omitempty"`
	// State is the setup the assistant should start from.
	State *MonitorAssistState `json:"state,omitempty"`
}

// MonitorAssistMessage is one turn of the setup conversation.
type MonitorAssistMessage struct {
	// Role is "user" or "assistant".
	Role    string `json:"role"`
	Content string `json:"content"`
}

// MonitorAssistState is a monitor setup in progress.
type MonitorAssistState struct {
	Parts []MonitorPart `json:"parts,omitempty"`
	// Rule is an alert rule in plain words, or empty.
	Rule    string      `json:"rule,omitempty"`
	When    MonitorWhen `json:"when,omitempty"`
	Ignored []string    `json:"ignored,omitempty"`
}

// MonitorAssistResponse is the assistant's reply and the updated setup.
type MonitorAssistResponse struct {
	Reply string `json:"reply"`
	// TurnsRemaining counts down from 20 per preview.
	TurnsRemaining int                   `json:"turns_remaining"`
	State          MonitorAssistState    `json:"state"`
	Now            []MonitorCurrentValue `json:"now"`
	ExampleAlert   MonitorExampleAlert   `json:"example_alert"`
}

// MonitorCurrentValue is the current value of a watched part.
type MonitorCurrentValue struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// MonitorExampleAlert is what an alert for this setup would say.
type MonitorExampleAlert struct {
	Subject string   `json:"subject"`
	Summary string   `json:"summary"`
	Lines   []string `json:"lines"`
}

// MonitorRecipes lists the built-in monitor setups.
type MonitorRecipes struct {
	Recipes []MonitorRecipe `json:"recipes"`
}

// MonitorRecipe is a built-in monitor setup, such as a pricing page, a
// changelog or GitHub releases.
type MonitorRecipe struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Blurb    string `json:"blurb"`
	Category string `json:"category"`
	// InputKind is "site", "page", "account", "repo" or "keyword".
	InputKind          string `json:"input_kind"`
	DefaultIntervalSec int    `json:"default_interval_sec"`
	Order              int    `json:"order"`
}

// MonitorRecipeResolveRequest turns a recipe input into a monitor setup. Only
// Input is required.
type MonitorRecipeResolveRequest struct {
	// Input is a site, URL, @account or owner/repo, depending on the recipe's
	// InputKind.
	Input string `json:"input"`
	// Keyword is the word to watch for (keyword recipes).
	Keyword string `json:"keyword,omitempty"`
	// Country is a two-letter code, such as "US".
	Country string `json:"country,omitempty"`
	// Proxy picks how pages are fetched: ProxyAuto (default) moves to a full
	// browser only when a page needs it, ProxyBasic never does, ProxyStealth
	// uses it from the start.
	Proxy ProxyMode `json:"proxy,omitempty"`
}

// MonitorRecipeResolution is a ready monitor setup from a recipe: pass its
// fields to [MonitorsService.Create]. Text fields the API leaves null decode
// to an empty string.
type MonitorRecipeResolution struct {
	RecipeID string   `json:"recipe_id"`
	URLs     []string `json:"urls"`
	// SourceType is "page", "x_posts", "github_releases" or "status_page".
	SourceType string `json:"source_type"`
	PreviewID  string `json:"preview_id"`
	// Preview is the rendered page, nil for feed recipes.
	Preview     *MonitorPreview      `json:"preview"`
	Parts       []MonitorPart        `json:"parts"`
	Rule        string               `json:"rule"`
	IntervalSec int                  `json:"interval_sec"`
	Now         []MonitorRecipeValue `json:"now"`
	// EstimatedCreditsPerMonth is the expected monthly cost of the monitor.
	EstimatedCreditsPerMonth int `json:"estimated_credits_per_month"`
}

// MonitorRecipeValue is a current value or feed item found by a recipe.
type MonitorRecipeValue struct {
	ID    string `json:"id,omitempty"`
	Label string `json:"label"`
	Value string `json:"value"`
	URL   string `json:"url,omitempty"`
	Date  string `json:"date,omitempty"`
}

// Preview renders a page and maps its visible elements, to choose what a
// monitor watches. It costs 1 credit (0 when cached for 10 minutes).
func (s *MonitorsService) Preview(ctx context.Context, req *MonitorPreviewRequest, opts ...RequestOption) (*MonitorPreview, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: MonitorPreviewRequest.URL is required")
	}
	var out MonitorPreview
	if err := s.c.Do(ctx, http.MethodPost, "/v1/monitors/preview", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Assist refines a monitor setup from a preview in plain words. It costs
// nothing and allows 20 turns per preview.
func (s *MonitorsService) Assist(ctx context.Context, req *MonitorAssistRequest, opts ...RequestOption) (*MonitorAssistResponse, error) {
	if req == nil || req.PreviewID == "" {
		return nil, errors.New("gainflow: MonitorAssistRequest.PreviewID is required")
	}
	var out MonitorAssistResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/monitors/assist", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Recipes lists the built-in monitor setups in display order.
func (s *MonitorsService) Recipes(ctx context.Context, opts ...RequestOption) (*MonitorRecipes, error) {
	var out MonitorRecipes
	if err := s.c.Do(ctx, http.MethodGet, "/v1/monitor-recipes", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResolveRecipe turns a recipe input, such as a site or owner/repo, into
// watch URLs, parts, an interval and a monthly credit estimate.
func (s *MonitorsService) ResolveRecipe(ctx context.Context, recipeID string, req *MonitorRecipeResolveRequest, opts ...RequestOption) (*MonitorRecipeResolution, error) {
	if err := requireID("monitor recipe", recipeID); err != nil {
		return nil, err
	}
	if req == nil || req.Input == "" {
		return nil, errors.New("gainflow: MonitorRecipeResolveRequest.Input is required")
	}
	var out MonitorRecipeResolution
	path := "/v1/monitor-recipes/" + pathEscape(recipeID) + "/resolve"
	if err := s.c.Do(ctx, http.MethodPost, path, req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
