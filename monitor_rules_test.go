package gainflow

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestMonitorRulesSerializationAndDecoding(t *testing.T) {
	partKey := "pro_price"
	currency := "USD"
	createReq := CreateMonitorRequest{
		URL: "https://resend.com/pricing",
		Threshold: &MonitorThresholdInput{
			PartKey:  &partKey,
			Op:       ThresholdLT,
			Value:    15,
			Currency: &currency,
		},
	}
	rawCreate, err := json.Marshal(createReq)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawCreate), `"op":"lt"`) || !strings.Contains(string(rawCreate), `"value":15`) || !strings.Contains(string(rawCreate), `"currency":"USD"`) {
		t.Fatalf("unexpected create payload: %s", rawCreate)
	}

	clearUpdate := UpdateMonitorRequest{ClearThreshold: true, ClearExtractSchema: true}
	rawClear, err := json.Marshal(clearUpdate)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawClear), `"threshold":null`) || !strings.Contains(string(rawClear), `"extract_schema":null`) {
		t.Fatalf("unexpected clear update payload: %s", rawClear)
	}

	c, _, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		writeJSON(w, 201, `{
			"id":"m1","name":"Resend","url":"https://resend.com/pricing","interval_sec":3600,
			"diff_mode":"json","render_js":false,"prompt":"Alert when Pro drops below $15",
			"compiled_rule":{"v":1,"kind":"numeric_threshold","part_key":"pro_price","op":"lt","op_label":"<","value":15,"currency":"$","hysteresis_pct":0.02,"new_extreme_pct":0.05,"fingerprint":"abc123"},
			"rule_evaluation":{"mode":"deterministic","kind":"numeric_threshold","matches_current_value":false},
			"observed":{"strategy":"parts","observed_at":"2026-12-21T00:00:00Z","values":[{"key":"pro_price","label":"Pro price","value":"$20 / mo","value_kind":"price","numeric_value":20,"currency":"$"}],"total_detected":1},
			"health_status":"active","config_version":2,"baseline_status":"ready",
			"country":"US","webhook_id":"","status":"active",
			"last_checked_at":"2026-12-21T00:00:00Z","next_run_at":"2026-12-21T01:00:00Z","created_at":"2026-12-21T00:00:00Z"
		}`)
	})
	m, err := c.Monitors.Create(context.Background(), &createReq)
	if err != nil {
		t.Fatal(err)
	}
	if m.CompiledRule == nil || m.CompiledRule.Kind != RuleNumericThreshold || m.CompiledRule.Op != "lt" || *m.CompiledRule.Value != 15 {
		t.Fatalf("compiled_rule mismatch: %+v", m.CompiledRule)
	}
	if m.RuleEvaluation == nil || m.RuleEvaluation.Mode != RuleModeDeterministic || m.RuleEvaluation.MatchesCurrentValue == nil || *m.RuleEvaluation.MatchesCurrentValue {
		t.Fatalf("rule_evaluation mismatch: %+v", m.RuleEvaluation)
	}
	if m.Observed == nil || len(m.Observed.Values) != 1 || m.Observed.Values[0].ValueKind != ValueKindPrice || *m.Observed.Values[0].NumericValue != 20 {
		t.Fatalf("observed mismatch: %+v", m.Observed)
	}
	if m.HealthStatus != "active" || m.ConfigVersion != 2 {
		t.Fatalf("health/version mismatch: %s %d", m.HealthStatus, m.ConfigVersion)
	}
}

func TestMonitorEventMatchedPartsAndAllWebhookDeliveries(t *testing.T) {
	var ev MonitorEvent
	if err := json.Unmarshal([]byte(`{
		"id":"ev-1","monitor_id":"m1","slot_at":"2026-12-21T12:00:00Z","change_type":"changed",
		"content_hash":"h1","diff_summary":{"summary":"Product B is In stock (contains \"In stock\").","matched_parts":["product_b"]},
		"changed":["product_b"],"created_at":"2026-12-21T12:00:02Z"
	}`), &ev); err != nil {
		t.Fatal(err)
	}
	got := ev.MatchedParts()
	if len(got) != 1 || got[0] != "product_b" {
		t.Fatalf("MatchedParts = %v, want [product_b]", got)
	}

	var gotPath string
	c, _, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		gotPath = r.URL.RequestURI()
		writeJSON(w, 200, `{"data":[{"id":"d1","webhook_id":"wh-1","url":"https://example.com/hook","event_type":"monitor.changed","event_id":"ev-1","status":"delivered","attempts":1,"last_status_code":200,"last_error":"","next_retry_at":null,"delivered_at":"2026-12-21T12:00:04Z","created_at":"2026-12-21T12:00:02Z"}],"has_more":false,"next_cursor":""}`)
	})
	page, err := c.Webhooks.AllDeliveries(context.Background(), &WebhookDeliveriesParams{WebhookID: "wh-1", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/webhooks/deliveries?limit=10&webhook_id=wh-1" {
		t.Fatalf("unexpected request URI: %s", gotPath)
	}
	if len(page.Data) != 1 || page.Data[0].WebhookID != "wh-1" {
		t.Fatalf("unexpected deliveries: %+v", page.Data)
	}
}
