package gainflow

import (
	"encoding/json"
	"strings"
	"testing"
)

// Proxy is sent when set and left out when not, so the API keeps its
// default (auto).
func TestProxyField(t *testing.T) {
	cases := []any{
		ScrapeRequest{URL: "https://gainflow.ai/pricing", Proxy: ProxyStealth},
		CreateMonitorRequest{URL: "https://gainflow.ai/pricing", Proxy: ProxyStealth},
		UpdateMonitorRequest{Proxy: ProxyStealth},
		MonitorPreviewRequest{URL: "https://gainflow.ai/pricing", Proxy: ProxyStealth},
		MonitorRecipeResolveRequest{Input: "gainflow.ai", Proxy: ProxyStealth},
		CreateBatchRequest{URLs: []string{"https://gainflow.ai"}, Proxy: ProxyStealth},
		CreateCrawlRequest{URL: "https://gainflow.ai", Proxy: ProxyStealth},
	}
	for _, c := range cases {
		b, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"proxy":"stealth"`) {
			t.Errorf("%T: proxy not sent: %s", c, b)
		}
	}
	b, _ := json.Marshal(ScrapeRequest{URL: "https://gainflow.ai/pricing"})
	if strings.Contains(string(b), "proxy") {
		t.Errorf("unset proxy was sent: %s", b)
	}
	var m Monitor
	if err := json.Unmarshal([]byte(`{"id":"m1","proxy":"basic"}`), &m); err != nil || m.Proxy != ProxyBasic {
		t.Errorf("Monitor.Proxy not decoded: %v %q", err, m.Proxy)
	}
}
