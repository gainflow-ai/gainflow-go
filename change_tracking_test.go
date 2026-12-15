package gainflow

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

const changedJSON = `{"status":"changed","tag":"weekly","previous_scrape_at":"2026-12-14T09:00:12.000Z",
	"last_changed_at":"2026-12-15T09:00:09.000Z","content_hash":"sha256:b","previous_content_hash":"sha256:a",
	"diff":{"format":"unified","text":"@@ -1,1 +1,1 @@\n-$12\n+$21","added_lines":1,"removed_lines":1,"truncated":false}}`

func TestChangeTracking(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch {
		case r.URL.Path == "/v1/batches":
			writeJSON(w, 202, `{"id":"b1","status":"queued"}`)
		case r.URL.Path == "/v1/batches/b1":
			writeJSON(w, 200, `{"id":"b1","status":"completed","items":[
				{"item_index":0,"url":"https://gainflow.ai/pricing","status":"completed","http_status":200,"result":{"url":"https://gainflow.ai/pricing","change_tracking":`+changedJSON+`}},
				{"item_index":1,"url":"https://gainflow.ai/x","status":"failed","http_status":404,"result":{"change_tracking":{"status":"unavailable","tag":null,"previous_scrape_at":null,"error":{"code":"SCRAPE_FAILED","message":"m"}}}}],
				"has_more":false,"next_cursor":null}`)
		default:
			writeJSON(w, 200, `{"data":{"url":"https://gainflow.ai/pricing","change_tracking":`+changedJSON+`},"meta":{}}`)
		}
	})
	ctx := context.Background()

	page, err := c.Scrape(ctx, &ScrapeRequest{
		URL:            "https://gainflow.ai/pricing",
		ChangeTracking: &ChangeTrackingOptions{Tag: "weekly"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := (*reqs)[0].body["change_tracking"]; !reflect.DeepEqual(got, map[string]any{"tag": "weekly"}) {
		t.Fatalf("sent %v", got)
	}
	ct := page.Data.ChangeTracking
	if ct == nil || ct.Status != ChangeTrackingChanged || ct.PreviousScrapeAt == nil || ct.Diff == nil || ct.Diff.AddedLines != 1 || ct.Error != nil {
		t.Fatalf("change %+v", ct)
	}

	// The empty value compares with the defaults; no value sends nothing.
	if _, err := c.Batches.Create(ctx, &CreateBatchRequest{
		URLs:             []string{"https://gainflow.ai/pricing"},
		ExcludeSelectors: []string{"footer"},
		ChangeTracking:   &ChangeTrackingOptions{},
	}); err != nil {
		t.Fatal(err)
	}
	body := (*reqs)[1].body
	if got, ok := body["change_tracking"].(map[string]any); !ok || len(got) != 0 || len(body["exclude_selectors"].([]any)) != 1 {
		t.Fatalf("sent %v", body)
	}
	if _, err := c.Scrape(ctx, &ScrapeRequest{URL: "https://gainflow.ai/pricing"}); err != nil {
		t.Fatal(err)
	}
	if _, sent := (*reqs)[2].body["change_tracking"]; sent {
		t.Fatal("change_tracking was sent without being asked for")
	}

	batch, err := c.Batches.Get(ctx, "b1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := batch.Items[0].Result.ChangeTracking; got == nil || got.Status != ChangeTrackingChanged {
		t.Fatalf("item 0 %+v", got)
	}
	failed := batch.Items[1].Result.ChangeTracking
	if failed == nil || failed.Status != ChangeTrackingUnavailable || failed.PreviousScrapeAt != nil || failed.Error.Code != "SCRAPE_FAILED" {
		t.Fatalf("item 1 %+v", failed)
	}
}
