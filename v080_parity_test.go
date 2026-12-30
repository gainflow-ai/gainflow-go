package gainflow

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestV080BrandProfilesMonitorsBatchAndAds(t *testing.T) {
	t.Parallel()
	type captured struct {
		method string
		path   string
		query  string
		body   map[string]any
	}
	var got []captured

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		got = append(got, captured{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, body: body})

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/brands/profiles":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"prof_1","status":"queued","completeness":"pending","store_domain":"gainflow.ai","store_url":"https://gainflow.ai","zdr":false,"progress":{"total":2,"completed":0,"failed":0},"credits":{"per_page":150,"total_charged":0,"refunded_pages":0},"store_profile":null,"pages":[],"created_at":"2026-12-30T12:00:00Z","updated_at":"2026-12-30T12:00:00Z","completed_at":null}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/brands/profiles":
			_, _ = w.Write([]byte(`{"data":[{"id":"prof_1","status":"completed"}],"has_more":false,"next_cursor":null}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/brands/profiles/prof_1" && r.URL.Query().Get("format") == "design_md":
			w.Header().Set("Content-Type", "text/markdown")
			_, _ = w.Write([]byte("# Gainflow design system\n"))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/brands/profiles/prof_1":
			_, _ = w.Write([]byte(`{"id":"prof_1","status":"completed","completeness":"full","store_domain":"gainflow.ai","store_url":"https://gainflow.ai","zdr":true,"progress":{"total":2,"completed":2,"failed":0},"credits":{"per_page":150,"total_charged":300,"refunded_pages":0},"store_profile":{"identity":{}},"pages":[],"created_at":"2026-12-30T12:00:00Z","updated_at":"2026-12-30T12:01:00Z","completed_at":"2026-12-30T12:01:00Z"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/brands/profiles/prof_1/cancel":
			_, _ = w.Write([]byte(`{"id":"prof_1","status":"canceled"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/monitors/batch":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"items":[{"index":0,"url":"https://gainflow.ai/pricing","ok":true,"status":"created","monitor":{"id":"mon_1","name":"Pricing","url":"https://gainflow.ai/pricing","interval_sec":86400,"diff_mode":"text","render_js":false,"prefer_monthly_billing":true,"prompt":"","country":"US","webhook_id":"","status":"active","baseline_status":"pending","last_checked_at":null,"next_run_at":"2026-12-31T00:00:00Z","created_at":"2026-12-30T00:00:00Z"}}],"total":1,"created":1,"existing":0,"failed":0}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/ads/search":
			_, _ = w.Write([]byte(`{"ads":[{"ad_id":"ad_1"}],"resolved_advertisers":[],"platform_status":{"google":"ok"},"next_cursor":null,"meta":{"credits_used":5}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/ads/company":
			_, _ = w.Write([]byte(`{"ads":[],"resolved_advertisers":[],"platform_status":{"google":"empty"},"next_cursor":null,"meta":{"credits_used":1}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/ads/company/gainflow.ai":
			_, _ = w.Write([]byte(`{"ads":[],"resolved_advertisers":[],"platform_status":{"google":"empty"},"next_cursor":null,"meta":{"credits_used":1}}`))
		default:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"type":"https://gainflow.ai/errors/rate-limited","title":"Rate limited","status":429,"code":"RATE_LIMITED","request_id":"req_1","reason":"keyless_daily_cap","attempts_remaining":0,"sign_in_url":"https://app.gainflow.ai/api-keys"}`))
		}
	}))
	defer srv.Close()

	gf, err := NewClient(WithAPIKey("gf_live_test"), WithBaseURL(srv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	prof, err := gf.Brands.CreateProfile(ctx, &CreateStoreBrandProfileRequest{
		StoreURL: "https://gainflow.ai",
		Pages:    []StoreBrandProfilePageInput{{URL: "https://gainflow.ai/", Label: "home"}},
	})
	if err != nil || prof.ID != "prof_1" || prof.Credits.PerPage != 150 {
		t.Fatalf("CreateProfile: prof=%+v err=%v", prof, err)
	}
	list, err := gf.Brands.ListProfiles(ctx, &ListParams{Limit: 10})
	if err != nil || len(list.Data) != 1 {
		t.Fatalf("ListProfiles: list=%+v err=%v", list, err)
	}
	full, err := gf.Brands.GetProfile(ctx, "prof_1", &StoreBrandProfileGetParams{Sections: []string{"identity", "colors"}, Consume: true})
	if err != nil || full.Completeness != "full" {
		t.Fatalf("GetProfile: full=%+v err=%v", full, err)
	}
	md, err := gf.Brands.GetProfileDesignMD(ctx, "prof_1", nil)
	if err != nil || md != "# Gainflow design system\n" {
		t.Fatalf("GetProfileDesignMD: md=%q err=%v", md, err)
	}
	canceled, err := gf.Brands.CancelProfile(ctx, "prof_1")
	if err != nil || canceled.Status != "canceled" {
		t.Fatalf("CancelProfile: canceled=%+v err=%v", canceled, err)
	}

	batchMon, err := gf.Monitors.CreateBatch(ctx, &CreateMonitorsBatchRequest{
		SkipExisting: true,
		Monitors: []CreateMonitorRequest{{
			URL:                  "https://gainflow.ai/pricing",
			IntervalSec:          86400,
			RecipeID:             "pricing",
			PreferMonthlyBilling: true,
		}},
	})
	if err != nil || batchMon.Created != 1 || !batchMon.Items[0].Monitor.PreferMonthlyBilling {
		t.Fatalf("CreateBatch: res=%+v err=%v", batchMon, err)
	}

	adsSearch, err := gf.Ads.Search(ctx, &AdSearchRequest{Query: "crm", Platforms: []AdPlatform{AdPlatformGoogle}, Limit: 10})
	if err != nil || len(adsSearch.Ads) != 1 {
		t.Fatalf("Ads.Search: res=%+v err=%v", adsSearch, err)
	}
	if _, err := gf.Ads.Company(ctx, &AdCompanyRequest{Domain: "gainflow.ai", Include: []string{"brand"}}); err != nil {
		t.Fatalf("Ads.Company: %v", err)
	}
	if _, err := gf.Ads.GetCompany(ctx, "gainflow.ai", &AdCompanyParams{Country: "US", Limit: 10, MaxAgeSec: Ptr(0)}); err != nil {
		t.Fatalf("Ads.GetCompany: %v", err)
	}

	err = gf.Do(ctx, http.MethodGet, "/v1/unknown-rate-limit", nil, nil)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Reason != "keyless_daily_cap" || apiErr.SignInURL != "https://app.gainflow.ai/api-keys" || apiErr.AttemptsRemaining == nil || *apiErr.AttemptsRemaining != 0 {
		t.Fatalf("ProblemDetails fields mismatch: err=%+v", apiErr)
	}

	if got[2].query != "consume=true&sections=identity%2Ccolors" {
		t.Fatalf("GetProfile query = %q", got[2].query)
	}
	if got[8].query != "country=US&limit=10&max_age_sec=0" {
		t.Fatalf("GetCompany query = %q", got[8].query)
	}
}
