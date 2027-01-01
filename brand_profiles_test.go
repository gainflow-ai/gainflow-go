package gainflow

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestBrandProfilesWaitAndWebhooks(t *testing.T) {
	t.Parallel()
	var getCalls atomic.Int32
	var seenIfNoneMatch []string
	var createBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/brands/profiles":
			_ = json.NewDecoder(r.Body).Decode(&createBody)
			w.Header().Set("Location", "/v1/brands/profiles/prof_wait_1")
			w.Header().Set("Retry-After", "3")
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"prof_wait_1","status":"queued","completeness":"pending","store_domain":"gainflow.ai","store_url":"https://gainflow.ai/","zdr":false,"progress":{"total":2,"completed":0,"failed":0},"credits":{"per_page":150,"total_charged":0,"refunded_pages":0},"store_profile":null,"pages":[],"created_at":"2027-01-01T12:00:00Z","updated_at":"2027-01-01T12:00:00Z","completed_at":null,"webhook_secret":"whsec_test_123"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/brands/profiles/prof_wait_1":
			n := getCalls.Add(1)
			seenIfNoneMatch = append(seenIfNoneMatch, r.Header.Get("If-None-Match"))
			switch n {
			case 1:
				w.Header().Set("ETag", `W/"bp-running-1-0-100"`)
				w.Header().Set("Retry-After", "3")
				_, _ = w.Write([]byte(`{"id":"prof_wait_1","status":"running","completeness":"pending","store_domain":"gainflow.ai","store_url":"https://gainflow.ai/","zdr":false,"progress":{"total":2,"completed":1,"failed":0},"credits":{"per_page":150,"total_charged":0,"refunded_pages":0},"store_profile":null,"pages":[],"created_at":"2027-01-01T12:00:00Z","updated_at":"2027-01-01T12:00:10Z","completed_at":null}`))
			case 2:
				if r.Header.Get("If-None-Match") != `W/"bp-running-1-0-100"` {
					t.Errorf("poll 2 If-None-Match = %q, want ETag from poll 1", r.Header.Get("If-None-Match"))
				}
				w.Header().Set("ETag", `W/"bp-running-1-0-100"`)
				w.Header().Set("Retry-After", "3")
				w.WriteHeader(http.StatusNotModified)
			default:
				w.Header().Set("ETag", `W/"bp-completed-2-0-200"`)
				_, _ = w.Write([]byte(`{"id":"prof_wait_1","status":"completed","completeness":"full","store_domain":"gainflow.ai","store_url":"https://gainflow.ai/","zdr":false,"progress":{"total":2,"completed":2,"failed":0},"credits":{"per_page":150,"total_charged":300,"refunded_pages":0},"store_profile":{"brand_identity":{"store_name":"Gainflow"}},"pages":[],"created_at":"2027-01-01T12:00:00Z","updated_at":"2027-01-01T12:00:45Z","completed_at":"2027-01-01T12:00:45Z"}`))
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	gf, err := NewClient(WithAPIKey("gf_live_test"), WithBaseURL(srv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	var sleeps []time.Duration
	gf.sleep = func(_ context.Context, d time.Duration) error {
		sleeps = append(sleeps, d)
		return nil
	}

	var statuses []string
	done, err := gf.Brands.CreateProfileAndWait(
		context.Background(),
		&CreateStoreBrandProfileRequest{
			Pages: []StoreBrandProfilePageInput{
				{URL: "https://gainflow.ai/", Label: "homepage"},
				{URL: "https://gainflow.ai/pricing", Label: "pricing"},
			},
			Webhook: &JobWebhook{
				URL:    "https://hooks.example.com/brand-profile",
				Events: []string{string(EventBrandProfileCompleted)},
			},
		},
		&StoreBrandProfileWaitOptions{
			PollInterval: time.Second,
			OnProgress: func(p *StoreBrandProfileResponse) {
				statuses = append(statuses, p.Status)
			},
		},
	)
	if err != nil {
		t.Fatalf("CreateProfileAndWait: %v", err)
	}
	if done.Status != "completed" || done.Credits.TotalCharged != 300 {
		t.Fatalf("unexpected final profile: %+v", done)
	}
	if done.WebhookSecret != "whsec_test_123" {
		t.Fatalf("WebhookSecret = %q, want whsec_test_123 preserved from creation", done.WebhookSecret)
	}
	if len(statuses) != 3 || statuses[0] != "queued" || statuses[1] != "running" || statuses[2] != "completed" {
		t.Fatalf("OnProgress statuses = %v, want [queued running completed]", statuses)
	}
	if len(seenIfNoneMatch) != 3 || seenIfNoneMatch[0] != "" || seenIfNoneMatch[1] != `W/"bp-running-1-0-100"` || seenIfNoneMatch[2] != `W/"bp-running-1-0-100"` {
		t.Fatalf("If-None-Match sequence = %v", seenIfNoneMatch)
	}
	// First sleep uses PollInterval (1s); subsequent two sleeps honor server Retry-After (3s).
	if len(sleeps) != 3 || sleeps[0] != time.Second || sleeps[1] != 3*time.Second || sleeps[2] != 3*time.Second {
		t.Fatalf("sleep delays = %v, want [1s 3s 3s]", sleeps)
	}
	hook, _ := createBody["webhook"].(map[string]any)
	if hook == nil || hook["url"] != "https://hooks.example.com/brand-profile" {
		t.Fatalf("webhook payload not forwarded: %+v", createBody)
	}
}

func TestWaitForProfileHonorsContextCancel(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `W/"bp-running-0-0-1"`)
		w.Header().Set("Retry-After", "3")
		_, _ = w.Write([]byte(`{"id":"prof_2","status":"running","completeness":"pending","store_domain":"gainflow.ai","store_url":"https://gainflow.ai/","zdr":false,"progress":{"total":1,"completed":0,"failed":0},"credits":{"per_page":150,"total_charged":0,"refunded_pages":0},"store_profile":null,"pages":[],"created_at":"2027-01-01T12:00:00Z","updated_at":"2027-01-01T12:00:00Z","completed_at":null}`))
	}))
	defer srv.Close()

	gf, err := NewClient(WithAPIKey("gf_live_test"), WithBaseURL(srv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()

	_, err = gf.Brands.WaitForProfile(ctx, "prof_2", nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestCreateProfileAndWaitPreservesSecretOnTimeout(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/v1/brands/profiles" {
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"prof_timeout","status":"queued","completeness":"pending","store_domain":"gainflow.ai","store_url":"https://gainflow.ai/","zdr":false,"progress":{"total":1,"completed":0,"failed":0},"credits":{"per_page":150,"total_charged":0,"refunded_pages":0},"store_profile":null,"pages":[],"created_at":"2027-01-01T12:00:00Z","updated_at":"2027-01-01T12:00:00Z","completed_at":null,"webhook_secret":"whsec_survives_timeout"}`))
			return
		}
		w.Header().Set("Retry-After", "3")
		_, _ = w.Write([]byte(`{"id":"prof_timeout","status":"running","completeness":"pending","store_domain":"gainflow.ai","store_url":"https://gainflow.ai/","zdr":false,"progress":{"total":1,"completed":0,"failed":0},"credits":{"per_page":150,"total_charged":0,"refunded_pages":0},"store_profile":null,"pages":[],"created_at":"2027-01-01T12:00:00Z","updated_at":"2027-01-01T12:00:00Z","completed_at":null}`))
	}))
	defer srv.Close()

	gf, err := NewClient(WithAPIKey("gf_live_test"), WithBaseURL(srv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()

	created, err := gf.Brands.CreateProfileAndWait(ctx, &CreateStoreBrandProfileRequest{
		Pages:   []StoreBrandProfilePageInput{{URL: "https://gainflow.ai/"}},
		Webhook: &JobWebhook{URL: "https://example.com/hooks/brand-profile"},
	}, &StoreBrandProfileWaitOptions{PollInterval: 200 * time.Millisecond})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if created == nil || created.ID != "prof_timeout" || created.WebhookSecret != "whsec_survives_timeout" {
		t.Fatalf("created = %+v, want prof_timeout with preserved WebhookSecret", created)
	}
}
