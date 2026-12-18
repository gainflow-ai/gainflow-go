package gainflow

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// MonitorDryRunResponse is the proposal returned by [MonitorsService.DryRun]
// without saving a monitor. The live snapshot is cached for 10 minutes so
// prompt refinements and [MonitorsService.Create] reuse it at 0 extra credits.
// Text fields the API leaves null decode to an empty string.
type MonitorDryRunResponse struct {
	DryRun     bool   `json:"dry_run"`
	DryRunID   string `json:"dry_run_id"`
	URL        string `json:"url"`
	FinalURL   string `json:"final_url"`
	StatusCode int    `json:"status_code"`
	Country    string `json:"country"`
	Title      string `json:"title"`
	// PageKind is "pricing", "product", "listings", "jobs", "changelog",
	// "announcements", "status", "social", "releases", "docs", "legal" or
	// "general".
	PageKind string `json:"page_kind"`
	// SourceType is "page", "x_posts", "github_releases" or "status_page".
	SourceType string `json:"source_type"`
	// FetchMode is "http", "browser" or "feed".
	FetchMode                string              `json:"fetch_mode"`
	ProposedMonitor          MonitorDraftConfig  `json:"proposed_monitor"`
	Observed                 MonitorObserved     `json:"observed"`
	Targets                  []MonitorTarget     `json:"targets"`
	TextPreview              string              `json:"text_preview"`
	Warnings                 []string            `json:"warnings"`
	ExampleAlert             MonitorExampleAlert `json:"example_alert"`
	EstimatedCreditsPerCheck int                 `json:"estimated_credits_per_check"`
	EstimatedCreditsPerMonth int                 `json:"estimated_credits_per_month"`
	Cached                   bool                `json:"cached"`
	Credits                  int                 `json:"credits"`
}

// MonitorDraftConfig is a ready monitor configuration proposed by
// [MonitorsService.DryRun] or [MonitorsService.ResolveRecipe].
type MonitorDraftConfig struct {
	URL  string `json:"url"`
	Name string `json:"name"`
	// SourceType is "page", "x_posts", "github_releases" or "status_page".
	SourceType string `json:"source_type"`
	// DiffMode is "text", "json" or "semantic".
	DiffMode      string         `json:"diff_mode"`
	RenderJS      bool           `json:"render_js"`
	Proxy         ProxyMode      `json:"proxy"`
	Country       string         `json:"country,omitempty"`
	IntervalSec   int            `json:"interval_sec"`
	When          MonitorWhen    `json:"when"`
	Parts         []MonitorPart  `json:"parts,omitempty"`
	ExtractSchema map[string]any `json:"extract_schema,omitempty"`
	Prompt        string         `json:"prompt,omitempty"`
	RecipeID      string         `json:"recipe_id,omitempty"`
}

// MonitorTarget is one detected watch option on a page, such as plan prices or
// changelog entries, with its ready MonitorConfig and example alert.
type MonitorTarget struct {
	ID string `json:"id"`
	// Kind is "prices", "listings", "jobs", "entries", "status", "posts",
	// "releases", "metrics", "headline" or "page".
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	// Strategy is "feed", "parts", "structured" or "page".
	Strategy                 string              `json:"strategy"`
	Recommended              bool                `json:"recommended"`
	SelectableItems          bool                `json:"selectable_items"`
	Items                    []MonitorTargetItem `json:"items"`
	TotalDetected            int                 `json:"total_detected"`
	MonitorConfig            MonitorDraftConfig  `json:"monitor_config"`
	ExampleAlert             MonitorExampleAlert `json:"example_alert"`
	EstimatedCreditsPerCheck int                 `json:"estimated_credits_per_check"`
	EstimatedCreditsPerMonth int                 `json:"estimated_credits_per_month"`
}

// MonitorTargetItem is one detected item inside a [MonitorTarget]. Text fields
// the API leaves null decode to an empty string.
type MonitorTargetItem struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Value    string `json:"value"`
	Date     string `json:"date,omitempty"`
	URL      string `json:"url,omitempty"`
	Selector string `json:"selector,omitempty"`
	PartKey  string `json:"part_key,omitempty"`
}

// MonitorObserved is the latest snapshot of what a monitor watches right now.
// Text fields the API leaves null decode to an empty string.
type MonitorObserved struct {
	// Strategy is "feed", "parts", "structured" or "page".
	Strategy string `json:"strategy"`
	// PageKind is "pricing", "product", "listings", "jobs", "changelog",
	// "announcements", "status", "social", "releases", "docs", "legal",
	// "general" or empty.
	PageKind string `json:"page_kind,omitempty"`
	// FetchMode is "http", "browser", "feed" or empty.
	FetchMode     string                 `json:"fetch_mode,omitempty"`
	ObservedAt    *time.Time             `json:"observed_at"`
	Values        []MonitorObservedValue `json:"values"`
	TotalDetected int                    `json:"total_detected"`
	TextPreview   string                 `json:"text_preview,omitempty"`
	Warnings      []string               `json:"warnings,omitempty"`
}

// MonitorObservedValue is one observed value captured for a monitor. Text
// fields the API leaves null decode to an empty string.
type MonitorObservedValue struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
	URL   string `json:"url,omitempty"`
	Date  string `json:"date,omitempty"`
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

// MonitorRecipeResolution is a ready monitor setup from a recipe: pass fields
// from MonitorConfig to [MonitorsService.Create]. Text fields the API leaves
// null decode to an empty string.
type MonitorRecipeResolution struct {
	RecipeID string   `json:"recipe_id"`
	URLs     []string `json:"urls"`
	// SourceType is "page", "x_posts", "github_releases" or "status_page".
	SourceType        string               `json:"source_type"`
	RecommendedTarget *MonitorTarget       `json:"recommended_target"`
	MonitorConfig     MonitorDraftConfig   `json:"monitor_config"`
	Observed          MonitorObserved      `json:"observed"`
	Now               []MonitorRecipeValue `json:"now"`
	ExampleAlert      MonitorExampleAlert  `json:"example_alert"`
	IntervalSec       int                  `json:"interval_sec"`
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

// DryRun inspects a live page and returns a proposed monitor setup, observed
// values and credit estimate without saving a monitor. The snapshot is cached
// for 10 minutes so prompt refinements and [MonitorsService.Create] reuse it
// at 0 extra credits.
func (s *MonitorsService) DryRun(ctx context.Context, req *CreateMonitorRequest, opts ...RequestOption) (*MonitorDryRunResponse, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: CreateMonitorRequest.URL is required")
	}
	body := *req
	body.DryRun = true
	var out MonitorDryRunResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/monitors", &body, &out, opts...); err != nil {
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

// ResolveRecipe turns a recipe input, such as a site or owner/repo, into a
// ready monitor configuration, observed values, an example alert and a monthly
// credit estimate.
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
