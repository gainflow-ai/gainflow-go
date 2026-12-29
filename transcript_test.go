package gainflow

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTranscriptOptionMarshalAndScrape(t *testing.T) {
	t.Run("disabled marshals as false", func(t *testing.T) {
		raw, err := json.Marshal(&ScrapeRequest{
			URL:        "https://youtu.be/kJQP7kiw5Fk",
			Transcript: &TranscriptOption{Disabled: true},
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if v, ok := body["transcript"].(bool); !ok || v {
			t.Fatalf("expected transcript=false, got %#v", body["transcript"])
		}
	})

	t.Run("language and timestamps marshal as object", func(t *testing.T) {
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
				t.Errorf("decode request: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"data": {
					"url": "https://www.youtube.com/watch?v=arj7oStGLkU",
					"final_url": "https://www.youtube.com/watch?v=arj7oStGLkU",
					"title": "Inside the mind of a master procrastinator",
					"markdown": "## Transcript\n\nHello world",
					"metadata": {
						"transcript": {
							"status": "ok",
							"language": "pl",
							"language_requested": "pl",
							"is_auto_generated": false,
							"available_languages": [{"code": "pl", "name": "Polish", "is_auto_generated": false}]
						}
					},
					"transcript": {
						"status": "ok",
						"language": "pl",
						"language_requested": "pl",
						"is_auto_generated": false,
						"available_languages": [{"code": "pl", "name": "Polish", "is_auto_generated": false}],
						"text": "Hello world",
						"segments": [{"start_ms": 0, "duration_ms": 1500, "text": "Hello world"}]
					}
				},
				"meta": {
					"request_id": "req-yt-1",
					"status_code": 200,
					"outcome": "ok",
					"content_type": "text/html",
					"fetched_at": "2026-12-29T20:00:00Z",
					"cached": false,
					"country": "US",
					"credits_used": 1,
					"duration_ms": 1200
				}
			}`))
		}))
		defer srv.Close()

		gf, err := NewClient(WithAPIKey("gf_live_test"), WithBaseURL(srv.URL))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		res, err := gf.Scrape(context.Background(), &ScrapeRequest{
			URL:        "https://www.youtube.com/watch?v=arj7oStGLkU",
			Formats:    []ScrapeFormat{FormatMarkdown, FormatTranscript},
			Transcript: &TranscriptOption{Language: "pl", Timestamps: Ptr(false)},
		})
		if err != nil {
			t.Fatalf("Scrape: %v", err)
		}
		trOpt, ok := gotBody["transcript"].(map[string]any)
		if !ok || trOpt["language"] != "pl" || trOpt["timestamps"] != false {
			t.Fatalf("unexpected transcript option: %#v", gotBody["transcript"])
		}
		if res.Data.Transcript == nil || res.Data.Transcript.Status != TranscriptStatusOK {
			t.Fatalf("expected structured transcript ok, got %#v", res.Data.Transcript)
		}
		if res.Data.Metadata == nil || res.Data.Metadata.Transcript == nil || res.Data.Metadata.Transcript.LanguageRequested != "pl" {
			t.Fatalf("expected metadata transcript language_requested=pl, got %#v", res.Data.Metadata)
		}
		if len(res.Data.Transcript.Segments) != 1 || res.Data.Transcript.Segments[0].Text != "Hello world" {
			t.Fatalf("unexpected segments: %#v", res.Data.Transcript.Segments)
		}
	})
}
