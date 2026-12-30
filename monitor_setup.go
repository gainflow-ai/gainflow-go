package gainflow

import (
	"context"
	"errors"
	"net/http"
)

// MonitorExampleAlert is what an alert for a monitor setup would say.
type MonitorExampleAlert struct {
	Subject string   `json:"subject"`
	Summary string   `json:"summary"`
	Lines   []string `json:"lines"`
}

// MonitorTargetItem is one detected item inside a [MonitorTarget].
type MonitorTargetItem struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Value    string `json:"value"`
	Date     string `json:"date,omitempty"`
	URL      string `json:"url,omitempty"`
	Selector string `json:"selector,omitempty"`
	PartKey  string `json:"part_key,omitempty"`
}

// MonitorDraftConfig is a ready-to-POST monitor configuration derived from a
// live dry-run or recipe resolution.
type MonitorDraftConfig struct {
	URL                  string         `json:"url"`
	Name                 string         `json:"name"`
	SourceType           string         `json:"source_type"`
	DiffMode             string         `json:"diff_mode"`
	RenderJS             bool           `json:"render_js"`
	PreferMonthlyBilling bool           `json:"prefer_monthly_billing,omitempty"`
	Proxy                ProxyMode      `json:"proxy"`
	Country              string         `json:"country,omitempty"`
	IntervalSec          int            `json:"interval_sec"`
	When                 MonitorWhen    `json:"when"`
	Parts                []MonitorPart  `json:"parts,omitempty"`
	ExtractSchema        map[string]any `json:"extract_schema,omitempty"`
	Prompt               string         `json:"prompt,omitempty"`
	RecipeID             string         `json:"recipe_id,omitempty"`
	// Threshold is the numeric rule of this setup, nil when it has none.
	Threshold *MonitorThresholdInput `json:"threshold,omitempty"`
}

// MonitorTarget is one ranked watch target detected on a page during dry-run or
// recipe resolution.
type MonitorTarget struct {
	ID                       string              `json:"id"`
	Kind                     string              `json:"kind"`
	Title                    string              `json:"title"`
	Description              string              `json:"description"`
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

// MonitorDryRun is the preview returned by [MonitorsService.DryRun] (POST
// /v1/monitors with dry_run: true). Nothing is saved; a follow-up Create within
// 10 minutes reuses the snapshot at 0 extra credits.
type MonitorDryRun struct {
	DryRun                   bool                `json:"dry_run"`
	DryRunID                 string              `json:"dry_run_id"`
	URL                      string              `json:"url"`
	FinalURL                 string              `json:"final_url"`
	StatusCode               int                 `json:"status_code"`
	Country                  string              `json:"country"`
	Title                    string              `json:"title"`
	PageKind                 string              `json:"page_kind"`
	SourceType               string              `json:"source_type"`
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
	// CompiledRule is the alert rule ProposedMonitor would run.
	CompiledRule *CompiledMonitorRule `json:"compiled_rule,omitempty"`
	// RuleEvaluation says whether that rule runs with or without AI and whether
	// it matches the values on the page now.
	RuleEvaluation *MonitorRuleEvaluation `json:"rule_evaluation,omitempty"`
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

// MonitorRecipeResolution is a ready monitor setup from a recipe: pass
// MonitorConfig fields to [MonitorsService.Create].
type MonitorRecipeResolution struct {
	RecipeID string   `json:"recipe_id"`
	URLs     []string `json:"urls"`
	// SourceType is "page", "x_posts", "github_releases" or "status_page".
	SourceType        string               `json:"source_type"`
	RecommendedTarget *MonitorTarget       `json:"recommended_target,omitempty"`
	Targets           []MonitorTarget      `json:"targets,omitempty"`
	MonitorConfig     *MonitorDraftConfig  `json:"monitor_config,omitempty"`
	Observed          *MonitorObserved     `json:"observed,omitempty"`
	Now               []MonitorRecipeValue `json:"now"`
	ExampleAlert      *MonitorExampleAlert `json:"example_alert,omitempty"`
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

// DryRun inspects the live page and previews what a monitor will watch without
// saving it. It copies req and forces DryRun to true.
func (s *MonitorsService) DryRun(ctx context.Context, req *CreateMonitorRequest, opts ...RequestOption) (*MonitorDryRun, error) {
	if req == nil || req.URL == "" {
		return nil, errors.New("gainflow: CreateMonitorRequest.URL is required")
	}
	copyReq := *req
	copyReq.DryRun = true
	var out MonitorDryRun
	if err := s.c.Do(ctx, http.MethodPost, "/v1/monitors", &copyReq, &out, opts...); err != nil {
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
// watch URLs, observed values, a draft config and a monthly credit estimate.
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
