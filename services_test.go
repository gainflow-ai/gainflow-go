package gainflow

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestBrandsGetAndDesignMD(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.URL.Query().Get("format") == "design_md" {
			w.Header().Set("Content-Type", "text/markdown")
			_, _ = io.WriteString(w, "# Stripe\n")
			return
		}
		writeJSON(w, 200, `{"data":{"domain":"stripe.com","url":"https://stripe.com","name":"Stripe","description":null,"language":"en",
			"logos":[{"url":"https://img.gainflow.ai/stripe.com","type":"logo"}],"colors":[{"hex":"#635BFF","role":"primary"}],"fonts":[],
			"social_links":{"x":"https://x.com/stripe"},"contact":{"emails":[],"phones":[]},"company":{"legal_name":"Stripe, Inc.","founded_year":2010,"city":null,"country":"US"},
			"kyb":{"business_model":"B2B","naics_2022":{"code":"522320","title":"Financial Transactions Processing"},"pkd_2025":{"code":"66.19","title":"x"},"sic":{"code":"6099","title":"y"},
			"mcc":{"code":"6012","title":"Financial Institutions","risk_tier":"standard"},"products_and_services":["Payments"],
			"compliance":{"has_terms_of_service":true,"terms_of_service_url":"https://stripe.com/legal","has_refund_policy":false,"refund_policy_url":null,"has_privacy_policy":true,"privacy_policy_url":null,"footer_legal_entity":null,"restricted_flags":[]},
			"evidence":{"evidence_url":"https://stripe.com","evidence_quote":"Financial infrastructure","quote_verified":true,"confidence":0.92,"rationale":"r"}}},
			"meta":{"request_id":"req_b","status_code":200,"fetched_at":"2026-12-11T10:00:00.123Z","cached":true,"cache_layer":"postgres","country":"US","credits_used":5,"duration_ms":30}}`)
	})
	ctx := context.Background()
	brand, err := c.Brands.Get(ctx, "stripe.com", &BrandParams{Include: []BrandInclude{IncludeStyleguide, IncludeKYB}, MaxAgeSec: Ptr(0), Refresh: true})
	if err != nil {
		t.Fatal(err)
	}
	if brand.Data.Name != "Stripe" || brand.Data.Description != "" || *brand.Data.Company.FoundedYear != 2010 {
		t.Fatalf("bad profile: %+v", brand.Data)
	}
	if brand.Data.KYB == nil || brand.Data.KYB.MCC.Code != "6012" || brand.Data.KYB.Evidence.Confidence != 0.92 {
		t.Fatalf("bad kyb: %+v", brand.Data.KYB)
	}
	get := (*reqs)[0]
	if get.method != "GET" || get.path != "/v1/brands/stripe.com" || get.query != "include=styleguide%2Ckyb&max_age_sec=0&refresh=true" {
		t.Fatalf("bad request %s %s?%s", get.method, get.path, get.query)
	}

	md, err := c.Brands.DesignMD(ctx, "stripe.com", &BrandParams{Country: "US"})
	if err != nil || md != "# Stripe\n" {
		t.Fatalf("design md %q %v", md, err)
	}
	dm := (*reqs)[1]
	if dm.query != "country=US&format=design_md" || dm.header.Get("Accept") != acceptMarkdown {
		t.Fatalf("bad design_md request: %s %s", dm.query, dm.header.Get("Accept"))
	}
}

func TestBrandsLookupAndBatch(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.URL.Path == "/v1/brands/batch" {
			writeJSON(w, 200, `{"data":{"items":[{"domain":"stripe.com","ok":true,"cached":true,"status_code":200,"data":{"domain":"stripe.com"}},
				{"domain":"nope.invalid","ok":false,"cached":false,"status_code":422,"error":{"code":"VALIDATION_ERROR","title":"Bad domain"}}],"total":2,"succeeded":1,"cached_count":1},
				"meta":{"request_id":"req_c","credits_used":5,"duration_ms":10}}`)
			return
		}
		writeJSON(w, 200, `{"data":{"domain":"linear.app"},"design_md":"# Linear","meta":{"request_id":"req_l","status_code":200,"fetched_at":"2026-12-11T10:00:00Z","cached":false,"country":"US","credits_used":5,"duration_ms":10}}`)
	})
	ctx := context.Background()
	res, err := c.Brands.Lookup(ctx, &BrandLookupRequest{Email: "jane@linear.app", Format: "design_md"}, WithIdempotencyKey("k1"))
	if err != nil || res.DesignMD != "# Linear" {
		t.Fatalf("lookup %+v %v", res, err)
	}
	if b := (*reqs)[0].body; b["email"] != "jane@linear.app" || b["format"] != "design_md" || len(b) != 2 {
		t.Fatalf("lookup body %v", b)
	}
	batch, err := c.Brands.Batch(ctx, &BrandBatchRequest{Domains: []string{"stripe.com", "nope.invalid"}, Include: []BrandInclude{IncludeKYB}})
	if err != nil {
		t.Fatal(err)
	}
	if batch.Data.Succeeded != 1 || batch.Data.Items[1].Error.Code != CodeValidationError || batch.Data.Items[0].Data.Domain != "stripe.com" {
		t.Fatalf("batch %+v", batch.Data)
	}
}

func TestLogoURL(t *testing.T) {
	if got := LogoURL("stripe.com", nil); got != "https://img.gainflow.ai/stripe.com" {
		t.Fatal(got)
	}
	got := LogoURL(" stripe.com ", &LogoOptions{Size: 128, Format: "png", Theme: "dark", Greyscale: true, Fallback: "404"})
	if got != "https://img.gainflow.ai/stripe.com?fallback=404&format=png&greyscale=true&size=128&theme=dark" {
		t.Fatal(got)
	}
	c, _ := NewClient(WithAPIKey("k"), WithLogoCDNURL("https://cdn.example.com/"))
	if got := c.Brands.LogoURL("linear.app", &LogoOptions{Size: 64}); got != "https://cdn.example.com/linear.app?size=64" {
		t.Fatal(got)
	}
}

func TestCrawlsAndBatchesRoutes(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/crawl":
			writeJSON(w, 202, `{"id":"cr_1","start_url":"https://docs.gainflow.ai","status":"queued","max_pages":10,"max_depth":0,"discovered_pages":0,"completed_pages":0,"failed_pages":0,"created_at":"2026-12-11T10:00:00Z","completed_at":null}`)
		case r.URL.Path == "/v1/crawls/cr_1":
			writeJSON(w, 200, `{"id":"cr_1","status":"completed","created_at":"2026-12-11T10:00:00Z","completed_at":"2026-12-11T10:01:00Z",
				"pages":[{"id":"p1","url":"https://docs.gainflow.ai","depth":0,"status":"completed","http_status":200,"credits_breakdown":{"base":1},"result":{"url":"https://docs.gainflow.ai","final_url":"https://docs.gainflow.ai","markdown":"# Docs"},"error":null}],
				"has_more":true,"next_cursor":"c2"}`)
		case r.URL.Path == "/v1/batches":
			if r.Method == "GET" {
				writeJSON(w, 200, `{"data":[{"id":"b1","status":"running","total_items":2,"completed_items":1,"failed_items":0,"created_at":"2026-12-11T10:00:00Z","completed_at":null}],"has_more":false,"next_cursor":null}`)
				return
			}
			writeJSON(w, 202, `{"id":"b1","status":"queued","total_items":2,"completed_items":0,"failed_items":0,"created_at":"2026-12-11T10:00:00Z","completed_at":null}`)
		default:
			writeJSON(w, 200, `{"id":"x","status":"canceled"}`)
		}
	})
	ctx := context.Background()
	crawl, err := c.Crawls.Create(ctx, &CreateCrawlRequest{URL: "https://docs.gainflow.ai", MaxPages: 10, MaxDepth: Ptr(0)})
	if err != nil || crawl.Status != JobQueued || crawl.Status.Done() || crawl.CompletedAt != nil {
		t.Fatalf("crawl %+v %v", crawl, err)
	}
	if (*reqs)[0].body["max_depth"] != float64(0) {
		t.Fatalf("max_depth 0 dropped: %v", (*reqs)[0].body)
	}
	detail, err := c.Crawls.Get(ctx, "cr_1", &ListParams{Limit: 1, Cursor: "c1"})
	if err != nil || !detail.Status.Done() || detail.Pages[0].Result.Markdown != "# Docs" || detail.NextCursor != "c2" || detail.CompletedAt == nil {
		t.Fatalf("detail %+v %v", detail, err)
	}
	if (*reqs)[1].query != "cursor=c1&limit=1" {
		t.Fatalf("query %q", (*reqs)[1].query)
	}
	if _, err := c.Crawls.Cancel(ctx, "cr/1"); err != nil {
		t.Fatal(err)
	}
	if (*reqs)[2].path != "/v1/crawls/cr%2F1/cancel" {
		t.Fatalf("id not escaped: %s", (*reqs)[2].path)
	}

	if _, err := c.Batches.Create(ctx, &CreateBatchRequest{URLs: []string{"https://gainflow.ai", "https://gainflow.ai/pricing"}}); err != nil {
		t.Fatal(err)
	}
	page, err := c.Batches.List(ctx, nil)
	if err != nil || len(page.Data) != 1 || page.HasMore || page.NextCursor != "" {
		t.Fatalf("list %+v %v", page, err)
	}
}

func TestUpdateMonitorRequestJSON(t *testing.T) {
	cases := []struct {
		req  UpdateMonitorRequest
		want string
	}{
		{UpdateMonitorRequest{}, `{}`},
		{UpdateMonitorRequest{Status: MonitorPaused}, `{"status":"paused"}`},
		{UpdateMonitorRequest{Name: Ptr("Pricing"), RenderJS: Ptr(false)}, `{"name":"Pricing","render_js":false}`},
		{UpdateMonitorRequest{ClearParts: true, ClearWebhook: true, DestinationIDs: []string{}}, `{"destination_ids":[],"parts":null,"webhook_id":null}`},
		{UpdateMonitorRequest{SourceType: "page", ClearRecipe: true}, `{"recipe_id":null,"source_type":"page"}`},
		{UpdateMonitorRequest{ExtractSchema: map[string]any{"type": "object"}}, `{"extract_schema":{"type":"object"}}`},
		{UpdateMonitorRequest{ClearExtractSchema: true}, `{"extract_schema":null}`},
		{UpdateMonitorRequest{DestinationIDs: []string{"d1"}, IntervalSec: 300}, `{"destination_ids":["d1"],"interval_sec":300}`},
	}
	for _, tc := range cases {
		got, err := json.Marshal(&tc.req)
		if err != nil || string(got) != tc.want {
			t.Errorf("got %s %v, want %s", got, err, tc.want)
		}
	}
}

func TestMonitorsRoutes(t *testing.T) {
	monitor := `{"id":"m1","name":null,"url":"https://gainflow.ai/pricing","interval_sec":3600,"diff_mode":"text","render_js":false,"prompt":null,"country":"US","webhook_id":null,"status":"active","baseline_status":"ready","last_checked_at":"2026-12-11T10:00:00Z","next_run_at":"2026-12-11T11:00:00Z","created_at":"2026-12-11T10:00:00Z",
		"observed":{"strategy":"parts","fetch_mode":"http","observed_at":"2026-12-11T10:00:00Z","values":[{"key":"pro","label":"Pro","value":"$49"}],"total_detected":1}}`
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		switch {
		case r.URL.Path == "/v1/monitors/m1/run":
			writeJSON(w, 202, `{"monitor_id":"m1","status":"queued","slot_at":"2026-12-11T10:05:00Z"}`)
		case r.URL.Path == "/v1/monitors/m1/test-alert":
			writeJSON(w, 202, `{"delivery_id":"d","monitor_id":"m1","destination_id":"dest","status":"queued"}`)
		case r.URL.Path == "/v1/monitors/events":
			writeJSON(w, 200, `{"data":[{"id":"e2","monitor_id":"m1","slot_at":"2026-12-11T10:05:00Z","change_type":"healed","content_hash":"h","credits_breakdown":{"base":1},"diff_summary":null,"created_at":"2026-12-11T10:05:01Z"}]}`)
		case r.URL.Path == "/v1/monitors/m1/events":
			writeJSON(w, 200, `{"data":[{"id":"e1","monitor_id":"m1","slot_at":"2026-12-11T10:05:00Z","change_type":"changed","content_hash":"h","credits_breakdown":null,"diff_summary":{"added_count":1},
				"fields":{"pro":{"label":"Pro","before":"$49","after":"$39","changed":true,"direction":"down","number_before":49,"number_after":39,"alert":true}},"created_at":"2026-12-11T10:05:01Z"}],"has_more":false,"next_cursor":null}`)
		case r.Method == "DELETE":
			writeJSON(w, 200, `{"deleted":true,"monitor_id":"m1"}`)
		default:
			writeJSON(w, 200, monitor)
		}
	})
	ctx := context.Background()
	m, err := c.Monitors.Create(ctx, &CreateMonitorRequest{
		URL:           "https://gainflow.ai/pricing",
		Parts:         []MonitorPart{{Key: "pro", Label: "Pro", Selector: "[data-plan=pro] .price", Box: &MonitorPartBox{X: 10, Y: 20, W: 80, H: 30}}},
		When:          WhenNumberDown,
		AlertMessage:  &MonitorAlertMessage{Style: "before_after"},
		AutoConfigure: Ptr(false),
	})
	if err != nil || m.ID != "m1" || m.LastCheckedAt == nil || m.Name != "" || m.Observed == nil || m.Observed.Values[0].Value != "$49" || m.Observed.ObservedAt == nil {
		t.Fatalf("create %+v %v", m, err)
	}
	if (*reqs)[0].body["auto_configure"] != false {
		t.Fatalf("auto_configure not sent: %v", (*reqs)[0].body)
	}
	if _, err := c.Monitors.Update(ctx, "m1", &UpdateMonitorRequest{Status: MonitorPaused}); err != nil {
		t.Fatal(err)
	}
	if (*reqs)[1].method != "PATCH" || len((*reqs)[1].body) != 1 {
		t.Fatalf("update %+v", (*reqs)[1])
	}
	run, err := c.Monitors.Run(ctx, "m1")
	if err != nil || run.Status != "queued" {
		t.Fatalf("run %+v %v", run, err)
	}
	if _, err := c.Monitors.TestAlert(ctx, "m1", "dest"); err != nil || (*reqs)[3].body["destination_id"] != "dest" {
		t.Fatalf("test alert %v %v", err, (*reqs)[3].body)
	}
	events, err := c.Monitors.Events(ctx, "m1", &ListParams{Limit: 5})
	if err != nil || events.Data[0].Fields["pro"].NumberAfter == nil || *events.Data[0].Fields["pro"].NumberAfter != 39 {
		t.Fatalf("events %+v %v", events, err)
	}
	batchEvents, err := c.Monitors.EventsBatch(ctx, &MonitorBatchEventsParams{
		MonitorIDs:      []string{"m1", "m2"},
		LimitPerMonitor: 10,
		Cursor:          "c1",
	})
	if err != nil || len(batchEvents.Data) != 1 || batchEvents.Data[0].ChangeType != "healed" {
		t.Fatalf("events batch %+v %v", batchEvents, err)
	}
	if r := (*reqs)[5]; r.method != "GET" || r.path != "/v1/monitors/events" || r.query != "cursor=c1&limit_per_monitor=10&monitor_ids=m1&monitor_ids=m2" {
		t.Fatalf("events batch request %+v", r)
	}
	if _, err := c.Monitors.EventsBatch(ctx, nil); err != nil || (*reqs)[6].query != "" {
		t.Fatalf("events batch without params: %v %q", err, (*reqs)[6].query)
	}
	del, err := c.Monitors.Delete(ctx, "m1")
	if err != nil || !del.Deleted {
		t.Fatalf("delete %+v %v", del, err)
	}
}

func sign(t *testing.T, secret string, ts int64, body string) string {
	t.Helper()
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(ts, 10) + "." + body))
	return "t=" + strconv.FormatInt(ts, 10) + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookSignature(t *testing.T) {
	now := time.Unix(1764676800, 0)
	body := `{"id":"7a0f","event":"crawl.completed"}`
	header := sign(t, "whsec", now.Unix(), body)

	if err := verifySignature([]byte(body), header, "whsec", 0, now.Add(time.Minute)); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	bad := []struct {
		name, body, header, secret string
		at                         time.Time
	}{
		{"wrong secret", body, header, "other", now},
		{"changed body", body + " ", header, "whsec", now},
		{"too old", body, header, "whsec", now.Add(6 * time.Minute)},
		{"no v1", body, "t=1764676800", "whsec", now},
		{"garbage", body, "nonsense", "whsec", now},
	}
	for _, tc := range bad {
		if err := verifySignature([]byte(tc.body), tc.header, tc.secret, 0, tc.at); !errors.Is(err, ErrInvalidSignature) {
			t.Errorf("%s: want ErrInvalidSignature, got %v", tc.name, err)
		}
	}
	if err := VerifyWebhookSignature([]byte(body), sign(t, "whsec", time.Now().Unix(), body), "whsec", 0); err != nil {
		t.Fatalf("current signature rejected: %v", err)
	}
}

func TestAccountUsageAndResults(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.URL.Path == "/v1/account/usage" {
			writeJSON(w, 200, `{"data":[{"id":"u1","entry_type":"settle","credits":-1,"cached":false,"stealth_used":false,"created_at":"2026-12-11T10:00:00Z","result_expires_at":null}],"has_more":true,"next_cursor":"n"}`)
			return
		}
		writeJSON(w, 200, `{"id":"r1","request_id":"req_1","operation":"scrape","status":"ok","target":"https://gainflow.ai","http_status":200,"outcome":"ok","request":{"url":"https://gainflow.ai"},"response":{"data":{}},"error":null,"created_at":"2026-12-11T10:00:00Z","expires_at":"2026-12-18T10:00:00Z"}`)
	})
	ctx := context.Background()
	usage, err := c.Account.Usage(ctx, &ListParams{Limit: 500})
	if err != nil || usage.Data[0].Credits != -1 || usage.NextCursor != "n" || (*reqs)[0].query != "limit=500" {
		t.Fatalf("usage %+v %v", usage, err)
	}
	res, err := c.Results.Get(ctx, "req_1")
	if err != nil || res.Operation != "scrape" || string(res.Response) != `{"data":{}}` {
		t.Fatalf("result %+v %v", res, err)
	}
}
