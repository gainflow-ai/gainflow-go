package gainflow

import (
	"context"
	"net/http"
	"testing"
)

func TestEstimateScrape(t *testing.T) {
	estimate := `{"domain":"gainflow.ai","known":true,"protected":false,"method":"http","recommended_proxy":"basic",
		"estimated_credits":{"auto":1,"basic":1,"stealth":2},"max_credits":{"auto":2,"basic":1,"stealth":2},
		"reason":null,"source":"learned","stealth_status":"unknown","stealth_last_failed_at":null}`
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.Method == http.MethodPost {
			writeJSON(w, 200, `{"total_urls":2,"domains":[`+estimate+`],
				"totals":{"auto":{"estimated":2,"min":2,"max":4},"basic":{"estimated":2,"min":2,"max":2},"stealth":{"estimated":4,"min":4,"max":4}}}`)
			return
		}
		writeJSON(w, 200, estimate)
	})
	ctx := context.Background()

	one, err := c.EstimateScrape(ctx, "https://gainflow.ai/pricing", &EstimateScrapeParams{Extract: true})
	if err != nil {
		t.Fatal(err)
	}
	if one.Domain != "gainflow.ai" || one.EstimatedCredits.Stealth != 2 || one.MaxCredits.Auto != 2 || one.Reason != "" || one.StealthLastFailedAt != nil {
		t.Fatalf("estimate %+v", one)
	}
	get := (*reqs)[0]
	if get.method != "GET" || get.path != "/v1/scrape/estimate" || get.query != "extract=true&url=https%3A%2F%2Fgainflow.ai%2Fpricing" || get.body != nil {
		t.Fatalf("bad request %s %s?%s %v", get.method, get.path, get.query, get.body)
	}
	if _, err := c.EstimateScrape(ctx, "https://gainflow.ai/pricing", nil); err != nil || (*reqs)[1].query != "url=https%3A%2F%2Fgainflow.ai%2Fpricing" {
		t.Fatalf("estimate without params: %v %q", err, (*reqs)[1].query)
	}

	bulk, err := c.EstimateScrapeBulk(ctx, &BulkScrapeEstimateRequest{URLs: []string{"https://gainflow.ai/pricing", "https://gainflow.ai/docs"}})
	if err != nil {
		t.Fatal(err)
	}
	if bulk.TotalURLs != 2 || len(bulk.Domains) != 1 || bulk.Totals.Auto.Max != 4 || bulk.Totals.Stealth.Estimated != 4 {
		t.Fatalf("bulk %+v", bulk)
	}
	post := (*reqs)[2]
	if post.method != "POST" || post.path != "/v1/scrape/estimate" || len(post.body) != 1 || len(post.body["urls"].([]any)) != 2 {
		t.Fatalf("bad bulk request %s %s %v", post.method, post.path, post.body)
	}
}

const destinationJSON = `{"id":"d 1","type":"slack","name":"#pricing-alerts","status":"active","alerts":["credits.low"],
	"job_events":["monitor.changed","signals.matched"],"used_by":{"monitors":2,"crawls":0,"batches":1},"created_at":"2026-12-14T10:00:00Z",
	"last_delivery_at":null,"last_delivery_status":null,"webhook":null,"telegram":null,"email":null,
	"slack":{"label":null,"masked_url":"https://hooks.slack.com/services/T000/B000/****"}}`

func TestSlackWorkspaceRoutes(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		switch r.Method {
		case http.MethodPost:
			writeJSON(w, 200, `{"authorize_url":"https://slack.com/oauth/v2/authorize?state=s1","expires_at":"2026-12-17T10:15:00Z"}`)
		case http.MethodGet:
			writeJSON(w, 200, `{"data":[{"id":"C0123","name":"product","is_private":false,"is_member":true}]}`)
		default:
			writeJSON(w, 200, `{"id":"d 1","type":"slack","name":"Acme","status":"active","created_at":"2026-12-17T10:00:00Z",
				"slack":{"auth_mode":"oauth","label":null,"masked_url":"#product","team_id":"T1","team_name":"Acme","channel_id":"C0123","channel_name":"product"}}`)
		}
	})
	ctx := context.Background()

	start, err := c.Destinations.StartSlackOAuth(ctx, nil)
	if err != nil || start.AuthorizeURL == "" || start.ExpiresAt.IsZero() {
		t.Fatalf("start %+v %v", start, err)
	}
	if _, err := c.Destinations.StartSlackOAuth(ctx, &SlackOAuthStartRequest{ReturnTo: "/monitors"}); err != nil {
		t.Fatal(err)
	}
	channels, err := c.Destinations.SlackChannels(ctx, "d 1")
	if err != nil || len(channels.Data) != 1 || channels.Data[0].Name != "product" || !channels.Data[0].IsMember {
		t.Fatalf("channels %+v %v", channels, err)
	}
	d, err := c.Destinations.SelectSlackChannel(ctx, "d 1", &SelectSlackChannelRequest{ChannelID: "C0123", ChannelName: "product"})
	if err != nil || d.Slack == nil || d.Slack.AuthMode != "oauth" || d.Slack.ChannelName != "product" {
		t.Fatalf("select %+v %v", d, err)
	}

	got := *reqs
	if got[0].method != "POST" || got[0].path != "/v1/destinations/slack/oauth/start" || len(got[0].body) != 0 {
		t.Fatalf("start request %+v", got[0])
	}
	if got[1].body["return_to"] != "/monitors" {
		t.Fatalf("start body %v", got[1].body)
	}
	if got[2].method != "GET" || got[2].path != "/v1/destinations/d%201/slack/channels" {
		t.Fatalf("channels request %s %s", got[2].method, got[2].path)
	}
	if got[3].method != "PATCH" || got[3].path != "/v1/destinations/d%201/slack/channel" || len(got[3].body) != 2 || got[3].body["channel_id"] != "C0123" {
		t.Fatalf("select request %s %s %v", got[3].method, got[3].path, got[3].body)
	}

	if _, err := c.Destinations.SlackChannels(ctx, ""); err == nil {
		t.Fatal("channels without an ID must fail")
	}
	if _, err := c.Destinations.SelectSlackChannel(ctx, "d1", nil); err == nil {
		t.Fatal("select without a channel must fail")
	}
	if _, err := c.Destinations.SelectSlackChannel(ctx, "", &SelectSlackChannelRequest{ChannelID: "C1", ChannelName: "x"}); err == nil {
		t.Fatal("select without an ID must fail")
	}
}

func TestDestinationsRoutes(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		switch {
		case r.URL.Path == "/v1/destination-deliveries":
			writeJSON(w, 200, `{"data":[{"id":"del1","destination_id":"d 1","event":"test","status":"delivered","attempts":1,
				"created_at":"2026-12-14T10:00:00Z","delivered_at":"2026-12-14T10:00:01Z","error":null}],"has_more":true,"next_cursor":"c2"}`)
		case r.URL.Path == "/v1/destinations" && r.Method == http.MethodGet:
			writeJSON(w, 200, `{"data":[`+destinationJSON+`],"has_more":false,"next_cursor":null}`)
		case r.URL.Path == "/v1/destinations/d 1/test":
			writeJSON(w, 200, `{"delivery_id":"del2"}`)
		case r.URL.Path == "/v1/destinations/d 1/resend-confirmation":
			writeJSON(w, 200, `{"delivery_id":"del3"}`)
		case r.Method == http.MethodDelete:
			writeJSON(w, 200, `{"deleted":true,"destination_id":"d 1"}`)
		default:
			writeJSON(w, 201, destinationJSON)
		}
	})
	ctx := context.Background()

	list, err := c.Destinations.List(ctx, &ListParams{Limit: 10, Cursor: "c1"})
	if err != nil || len(list.Data) != 1 || list.Data[0].UsedBy.Monitors != 2 || list.Data[0].Slack == nil || list.Data[0].Email != nil {
		t.Fatalf("list %+v %v", list, err)
	}
	if r := (*reqs)[0]; r.method != "GET" || r.path != "/v1/destinations" || r.query != "cursor=c1&limit=10" {
		t.Fatalf("list request %+v", r)
	}

	d, err := c.Destinations.Create(ctx, &CreateDestinationRequest{
		Type: DestinationTypeSlack, WebhookURL: "https://hooks.slack.com/services/T000/B000/XXXX", Label: "#pricing-alerts",
		Alerts: []AccountAlert{AlertCreditsLow},
	})
	if err != nil || d.Type != DestinationTypeSlack || d.Slack.MaskedURL == "" || d.Slack.Label != "" || d.JobEvents[1] != EventSignalsMatched {
		t.Fatalf("create %+v %v", d, err)
	}
	if r := (*reqs)[1]; r.method != "POST" || r.path != "/v1/destinations" || r.body["type"] != "slack" ||
		r.body["webhook_url"] != "https://hooks.slack.com/services/T000/B000/XXXX" || r.body["label"] != "#pricing-alerts" || len(r.body) != 4 {
		t.Fatalf("create request %+v", r)
	}
	if _, err := c.Destinations.Create(ctx, &CreateDestinationRequest{Type: DestinationTypeEmail, Address: "alerts@gainflow.ai"}); err != nil {
		t.Fatal(err)
	}
	if b := (*reqs)[2].body; b["type"] != "email" || b["address"] != "alerts@gainflow.ai" || len(b) != 2 {
		t.Fatalf("email body %v", b)
	}

	if _, err := c.Destinations.Update(ctx, "d 1", &UpdateDestinationRequest{Alerts: []AccountAlert{AlertCreditsDepleted, AlertPaymentFailed}}); err != nil {
		t.Fatal(err)
	}
	if r := (*reqs)[3]; r.method != "PATCH" || r.path != "/v1/destinations/d%201" || len(r.body["alerts"].([]any)) != 2 {
		t.Fatalf("update request %+v", r)
	}
	if _, err := c.Destinations.Update(ctx, "d 1", nil); err != nil {
		t.Fatal(err)
	}
	if alerts, ok := (*reqs)[4].body["alerts"].([]any); !ok || len(alerts) != 0 {
		t.Fatalf("nil update must send an empty list: %v", (*reqs)[4].body)
	}

	test, err := c.Destinations.Test(ctx, "d 1")
	if err != nil || test.DeliveryID != "del2" {
		t.Fatalf("test %+v %v", test, err)
	}
	if r := (*reqs)[5]; r.method != "POST" || r.path != "/v1/destinations/d%201/test" || r.body != nil {
		t.Fatalf("test request %+v", r)
	}
	resend, err := c.Destinations.ResendConfirmation(ctx, "d 1")
	if err != nil || resend.DeliveryID != "del3" {
		t.Fatalf("resend %+v %v", resend, err)
	}
	if r := (*reqs)[6]; r.method != "POST" || r.path != "/v1/destinations/d%201/resend-confirmation" {
		t.Fatalf("resend request %+v", r)
	}
	del, err := c.Destinations.Delete(ctx, "d 1")
	if err != nil || !del.Deleted || del.DestinationID != "d 1" {
		t.Fatalf("delete %+v %v", del, err)
	}
	if r := (*reqs)[7]; r.method != "DELETE" || r.path != "/v1/destinations/d%201" {
		t.Fatalf("delete request %+v", r)
	}

	deliveries, err := c.Destinations.Deliveries(ctx, &DestinationDeliveriesParams{Limit: 5, Cursor: "c1", DestinationID: "d 1"})
	if err != nil || !deliveries.HasMore || deliveries.NextCursor != "c2" || deliveries.Data[0].DeliveredAt == nil || deliveries.Data[0].Error != "" {
		t.Fatalf("deliveries %+v %v", deliveries, err)
	}
	if r := (*reqs)[8]; r.method != "GET" || r.path != "/v1/destination-deliveries" || r.query != "cursor=c1&destination_id=d+1&limit=5" {
		t.Fatalf("deliveries request %+v", r)
	}
	if _, err := c.Destinations.Deliveries(ctx, nil); err != nil || (*reqs)[9].query != "" {
		t.Fatalf("deliveries without params: %v %q", err, (*reqs)[9].query)
	}
}

func TestTelegramLinks(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.Method == http.MethodPost {
			writeJSON(w, 201, `{"code":"gf_tg_8f2a9c41","url":"https://t.me/gainflow_alerts_bot?start=gf_tg_8f2a9c41",
				"group_url":"https://t.me/gainflow_alerts_bot?startgroup=gf_tg_8f2a9c41","expires_at":"2026-12-14T10:15:00Z"}`)
			return
		}
		writeJSON(w, 200, `{"status":"connected","destination":{"id":"d2","type":"telegram","name":"Pricing team","status":"active","alerts":[],
			"job_events":["monitor.changed"],"used_by":{"monitors":0,"crawls":0,"batches":0},"created_at":"2026-12-14T10:01:00Z",
			"last_delivery_at":null,"last_delivery_status":null,"webhook":null,
			"telegram":{"chat_type":"group","title":"Pricing team","username":null,"member_count":7},"email":null}}`)
	})
	ctx := context.Background()
	link, err := c.TelegramLinks.Create(ctx)
	if err != nil || link.Code != "gf_tg_8f2a9c41" || link.ExpiresAt.IsZero() {
		t.Fatalf("create %+v %v", link, err)
	}
	if r := (*reqs)[0]; r.method != "POST" || r.path != "/v1/telegram-links" || r.body != nil {
		t.Fatalf("create request %+v", r)
	}
	status, err := c.TelegramLinks.Get(ctx, "gf_tg_8f2a9c41")
	if err != nil || status.Status != "connected" || status.Destination == nil || *status.Destination.Telegram.MemberCount != 7 {
		t.Fatalf("get %+v %v", status, err)
	}
	if r := (*reqs)[1]; r.method != "GET" || r.path != "/v1/telegram-links/gf_tg_8f2a9c41" {
		t.Fatalf("get request %+v", r)
	}
}

func TestAccountAlerts(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.Method == http.MethodPatch {
			writeJSON(w, 200, `{"low_credits_threshold":0}`)
			return
		}
		writeJSON(w, 200, `{"low_credits_threshold":500}`)
	})
	ctx := context.Background()
	got, err := c.Account.Alerts(ctx)
	if err != nil || got.LowCreditsThreshold != 500 {
		t.Fatalf("alerts %+v %v", got, err)
	}
	if r := (*reqs)[0]; r.method != "GET" || r.path != "/v1/account/alerts" {
		t.Fatalf("alerts request %+v", r)
	}
	updated, err := c.Account.UpdateAlerts(ctx, &AccountAlertSettings{LowCreditsThreshold: 0})
	if err != nil || updated.LowCreditsThreshold != 0 {
		t.Fatalf("update %+v %v", updated, err)
	}
	r := (*reqs)[1]
	if v, ok := r.body["low_credits_threshold"].(float64); r.method != "PATCH" || r.path != "/v1/account/alerts" || !ok || v != 0 || len(r.body) != 1 {
		t.Fatalf("update request %+v", r)
	}
}

const dryRunJSON = `{"dry_run":true,"dry_run_id":"dr1","url":"https://gainflow.ai/pricing","final_url":"https://gainflow.ai/pricing","status_code":200,"country":"US","title":null,
	"page_kind":"pricing","source_type":"page","fetch_mode":"http",
	"proposed_monitor":{"url":"https://gainflow.ai/pricing","name":"Gainflow pricing","source_type":"page","diff_mode":"json","render_js":false,"proxy":"auto","country":"US","interval_sec":3600,"when":"number_down",
		"parts":[{"key":"pro_price","label":"Pro price","selector":"[data-plan=pro] .price","anchor_text":"$49","alert":true}],"prompt":"Tell me when the Pro plan gets cheaper"},
	"observed":{"strategy":"parts","page_kind":"pricing","fetch_mode":"http","observed_at":"2026-12-18T10:00:00Z","values":[{"key":"pro_price","label":"Pro price","value":"$49"}],"total_detected":1,"text_preview":null,"warnings":[]},
	"targets":[{"id":"t1","kind":"prices","title":"Plan prices","description":"Track plan prices","strategy":"parts","recommended":true,"selectable_items":true,
		"items":[{"id":"e1","label":"Pro price","value":"$49","date":null,"url":null,"selector":"[data-plan=pro] .price","part_key":"pro_price"}],
		"total_detected":1,
		"monitor_config":{"url":"https://gainflow.ai/pricing","name":"Gainflow pricing","source_type":"page","diff_mode":"json","render_js":false,"proxy":"auto","interval_sec":3600,"when":"any_change"},
		"example_alert":{"subject":"Pro price dropped","summary":"$49 to $39","lines":["Pro price: $49 to $39"]},
		"estimated_credits_per_check":1,"estimated_credits_per_month":720}],
	"text_preview":"Pricing. Pro $49.","warnings":[],
	"example_alert":{"subject":"Pro price dropped","summary":"$49 to $39","lines":["Pro price: $49 to $39"]},
	"estimated_credits_per_check":1,"estimated_credits_per_month":720,"cached":false,"credits":1}`

func TestMonitorSetupRoutes(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		switch r.URL.Path {
		case "/v1/monitors":
			writeJSON(w, 200, dryRunJSON)
		case "/v1/monitor-recipes":
			writeJSON(w, 200, `{"recipes":[{"id":"pricing-page","title":"Pricing page watch","blurb":"Track plan prices","category":"pricing","input_kind":"site","default_interval_sec":86400,"order":1}]}`)
		default:
			writeJSON(w, 200, `{"recipe_id":"github-releases","urls":["https://github.com/gainflow-ai/gainflow-go/releases"],"source_type":"github_releases",
				"recommended_target":null,
				"monitor_config":{"url":"https://github.com/gainflow-ai/gainflow-go/releases","name":"gainflow-go releases","source_type":"github_releases","diff_mode":"json","render_js":false,"proxy":"auto","interval_sec":3600,"when":"any_change","recipe_id":"github-releases"},
				"observed":{"strategy":"feed","page_kind":"releases","fetch_mode":"feed","observed_at":"2026-12-18T10:00:00Z","values":[{"key":"v0.5.0","label":"v0.5.0","value":"Slack workspaces"}],"total_detected":1},
				"now":[{"id":"v0.5.0","label":"v0.5.0","value":"Slack workspaces","url":"https://github.com/gainflow-ai/gainflow-go/releases/tag/v0.5.0","date":null}],
				"example_alert":{"subject":"New release","summary":"v0.6.0 published","lines":["v0.6.0: unified monitor setup"]},
				"interval_sec":3600,"estimated_credits_per_month":0}`)
		}
	})
	ctx := context.Background()

	in := &CreateMonitorRequest{
		URL:      "https://gainflow.ai/pricing",
		Country:  "US",
		Prompt:   "Tell me when the Pro plan gets cheaper",
		RecipeID: "pricing-page",
	}
	proposal, err := c.Monitors.DryRun(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if in.DryRun {
		t.Fatal("DryRun must not mutate the caller's request")
	}
	if !proposal.DryRun || proposal.DryRunID != "dr1" || proposal.Title != "" || proposal.PageKind != "pricing" ||
		proposal.ProposedMonitor.When != WhenNumberDown || proposal.Observed.Values[0].Value != "$49" ||
		proposal.Observed.ObservedAt == nil || proposal.Targets[0].Items[0].PartKey != "pro_price" ||
		len(proposal.ExampleAlert.Lines) != 1 {
		t.Fatalf("dry run %+v", proposal)
	}
	if r := (*reqs)[0]; r.method != "POST" || r.path != "/v1/monitors" || r.body["url"] != "https://gainflow.ai/pricing" ||
		r.body["country"] != "US" || r.body["prompt"] != "Tell me when the Pro plan gets cheaper" ||
		r.body["recipe_id"] != "pricing-page" || r.body["dry_run"] != true || len(r.body) != 5 {
		t.Fatalf("dry run request %+v", r)
	}

	recipes, err := c.Monitors.Recipes(ctx)
	if err != nil || len(recipes.Recipes) != 1 || recipes.Recipes[0].DefaultIntervalSec != 86400 {
		t.Fatalf("recipes %+v %v", recipes, err)
	}
	if r := (*reqs)[1]; r.method != "GET" || r.path != "/v1/monitor-recipes" {
		t.Fatalf("recipes request %+v", r)
	}

	res, err := c.Monitors.ResolveRecipe(ctx, "github releases", &MonitorRecipeResolveRequest{Input: "gainflow-ai/gainflow-go"})
	if err != nil {
		t.Fatal(err)
	}
	if res.SourceType != "github_releases" || res.RecommendedTarget != nil || res.MonitorConfig.RecipeID != "github-releases" ||
		res.Observed.Strategy != "feed" || res.ExampleAlert.Subject != "New release" || res.IntervalSec != 3600 ||
		res.Now[0].ID != "v0.5.0" || res.Now[0].Date != "" {
		t.Fatalf("resolve %+v", res)
	}
	if r := (*reqs)[2]; r.method != "POST" || r.path != "/v1/monitor-recipes/github%20releases/resolve" || r.body["input"] != "gainflow-ai/gainflow-go" || len(r.body) != 1 {
		t.Fatalf("resolve request %+v", r)
	}
}

func TestParityRequiredFields(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {})
	ctx := context.Background()
	checks := map[string]error{}
	_, checks["estimate url"] = c.EstimateScrape(ctx, " ", nil)
	_, checks["bulk urls"] = c.EstimateScrapeBulk(ctx, &BulkScrapeEstimateRequest{})
	_, checks["create nil"] = c.Destinations.Create(ctx, nil)
	_, checks["create type"] = c.Destinations.Create(ctx, &CreateDestinationRequest{Type: DestinationTypeWebhook, WebhookURL: "https://gainflow.ai/hook"})
	_, checks["email address"] = c.Destinations.Create(ctx, &CreateDestinationRequest{Type: DestinationTypeEmail})
	_, checks["slack url"] = c.Destinations.Create(ctx, &CreateDestinationRequest{Type: DestinationTypeSlack, Address: "a@b.co"})
	_, checks["update id"] = c.Destinations.Update(ctx, "", nil)
	_, checks["delete id"] = c.Destinations.Delete(ctx, " ")
	_, checks["test id"] = c.Destinations.Test(ctx, "")
	_, checks["resend id"] = c.Destinations.ResendConfirmation(ctx, "")
	_, checks["telegram code"] = c.TelegramLinks.Get(ctx, "")
	_, checks["alerts nil"] = c.Account.UpdateAlerts(ctx, nil)
	_, checks["dry run url"] = c.Monitors.DryRun(ctx, &CreateMonitorRequest{})
	_, checks["create dry run"] = c.Monitors.Create(ctx, &CreateMonitorRequest{URL: "https://gainflow.ai/pricing", DryRun: true})
	_, checks["recipe id"] = c.Monitors.ResolveRecipe(ctx, "", &MonitorRecipeResolveRequest{Input: "gainflow.ai"})
	_, checks["recipe input"] = c.Monitors.ResolveRecipe(ctx, "pricing-page", nil)
	for name, err := range checks {
		if err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if len(*reqs) != 0 {
		t.Fatalf("invalid input reached the API %d times", len(*reqs))
	}
}
