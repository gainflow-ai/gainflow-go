package gainflow

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

const brandAnswer = `{"data":{"domain":"nike.com","url":"https://nike.com","name":"Nike","description":null,"language":"en",
	"logos":[{"url":"https://img.gainflow.ai/nike.com","type":"logo","format":"svg","width":120,"height":null}],
	"colors":[],"social_links":{},"contact":{"emails":[],"phones":[]},
	"fonts":[{"family":"Helvetica Now","source":"css","role":"heading","roles":["heading","button"],"weights":[400,700],"origin":"custom","fallbacks":["Arial"],"font_files":["https://nike.com/a.woff2"]}],
	"assets":{"logo_url":null,"icon_url":null,"banner_url":null,"lettermark_svg":"<svg/>","symbol_url":null,"symbol_svg":"<svg id='s'/>","symbol_dark_svg":null,"screenshot_url":"https://img.gainflow.ai/nike.com/screenshot?v=1"},
	"styleguide":{"theme_mode":"light_first","colors_by_role":{"background":"#FFFFFF","text":null,"primary":null,"accent":null,"button_bg":null,"button_text":null},
		"font_stylesheet_urls":[],"border_radius":null,"button_shape":"pill",
		"typography_scale":[{"role":"h1","family":"Helvetica Now","size_px":62.5,"weight":800,"line_height_px":null,"letter_spacing":"-0.02em"}],
		"spacing":{"scale_px":[4,8],"container_max_width_px":null,"section_padding_y_px":96,"grid_gaps_px":[24]},
		"shadows":[{"value":"0 1px 2px #0001","count":3}],"radii":[{"role":"button","value":"30px","count":9}],
		"buttons":[{"variant":"primary","bg_hex":"#111111","text_hex":"#FFFFFF","border_hex":null,"border_width_px":1.5,"border_radius":"30px","padding":"12px 24px","font_weight":500,"hover":{"bg_hex":"#757575"}}],
		"cards":[{"bg_hex":null,"border_hex":null,"border_radius":"0px","padding":"0px"}],
		"inputs":[{"bg_hex":null,"text_hex":null,"border_hex":null,"border_width_px":0,"border_radius":null,"padding":null,"height_px":44.5}],
		"badges":[{"bg_hex":"#F5F5F5","text_hex":null,"border_hex":null,"border_radius":null,"font_size_px":12,"sample_text":"New"}],
		"palette":{"usage":[{"hex":"#111111","used_in":["button"]}],"contrast_pairs":[{"role":"button","foreground":"#FFFFFF","background":"#111111","ratio":18.88,"aa_normal":true,"aa_large":true,"aaa_normal":true}],
			"gradients":[{"css_value":"linear-gradient(#000,#fff)","role":"hero","stops":["#000000","#FFFFFF"]}],"theme_tokens":{"light":{"background":"#FFFFFF","surface":null},"dark":null}},
		"layout":{"nav":{"height_px":60,"sticky":true,"bg_hex":null,"text_hex":null,"link_count":7,"has_search":true,"has_cta":false},"hero":null,
			"sections":[{"tag":"section","landmark":"main","height_px":820.5,"bg_hex":null,"columns":3,"has_grid":true,"has_bg_image":false}]}},
	"company":{"legal_name":"Nike, Inc.","founded_year":1964,"city":null,"country":"US","industry":"Footwear","employees":77800},
	"context":{"summary":"Sportswear.","mission":null,"target_audience":null,"tone_of_voice":null,
		"products":[{"name":"Pegasus","description":null,"price":"$145","source_url":"https://nike.com/pegasus"}],
		"competitors":[{"name":"Example","domain":null,"evidence":"vs Example","source_url":"https://nike.com/vs"}],
		"source_urls":["https://nike.com"],"generated_at":"2027-01-01T18:00:00Z"},
	"context_markdown":"# Nike","provenance":{"engine":"visual","button_on_contrasting_surface":true}},
	"context_md":"# Nike brief",
	"meta":{"request_id":"req_1","fetched_at":"2027-01-01T18:00:00Z","cached":false,"country":"US","credits_used":10,"credits_breakdown":{"base":5,"context":5},"duration_ms":9,
		"resolved_identifier":{"type":"ticker","value":"NKE","domain":"nike.com","source":"sec_edgar"},
		"resolved_transaction":{"descriptor":"NIKE 12","normalized_merchant":"nike","domain":"nike.com","confidence":0.97,"match_source":"brand_index"},
		"missing_includes":["screenshot"],"warnings":["no screenshot"]}}`

func assertJSON(t *testing.T, got map[string]any, want string) {
	t.Helper()
	var w map[string]any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, w) {
		t.Errorf("request body %v, want %s", got, want)
	}
}

func TestBrandIdentifierLookups(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) { writeJSON(w, 200, brandAnswer) })
	ctx := context.Background()
	params := &BrandParams{Include: []BrandInclude{IncludeContext, IncludeScreenshot}, CacheOnly: true}
	for _, tc := range []struct {
		call func(context.Context, string, *BrandParams, ...RequestOption) (*BrandResponse, error)
		id   string
		path string
	}{
		{c.Brands.ByTicker, "SAP.DE", "/v1/brands/ticker/SAP.DE"},
		{c.Brands.ByISIN, "US6541061031", "/v1/brands/isin/US6541061031"},
		{c.Brands.ByCrypto, "BTC", "/v1/brands/crypto/BTC"},
	} {
		brand, err := tc.call(ctx, tc.id, params)
		if err != nil || brand.Data.Name != "Nike" {
			t.Fatalf("%s: %+v %v", tc.path, brand, err)
		}
		got := (*reqs)[len(*reqs)-1]
		if got.method != "GET" || got.path != tc.path || got.query != "cache_only=true&include=context%2Cscreenshot" {
			t.Errorf("request %s %s?%s, want GET %s", got.method, got.path, got.query, tc.path)
		}
		before := len(*reqs)
		if _, err := tc.call(ctx, " ", nil); err == nil || len(*reqs) != before {
			t.Errorf("%s: an empty identifier must fail without a request, got %v", tc.path, err)
		}
	}
}

func TestBrandAnswerDecodesNewFields(t *testing.T) {
	var b BrandResponse
	if err := json.Unmarshal([]byte(brandAnswer), &b); err != nil {
		t.Fatal(err)
	}
	d, sg := b.Data, b.Data.Styleguide
	for name, ok := range map[string]bool{
		"logo":         d.Logos[0].Format == "svg" && *d.Logos[0].Width == 120 && d.Logos[0].Height == nil,
		"font":         d.Fonts[0].Role == "heading" && len(d.Fonts[0].Roles) == 2 && d.Fonts[0].Weights[1] == 700 && d.Fonts[0].Origin == "custom" && d.Fonts[0].Fallbacks[0] == "Arial" && len(d.Fonts[0].FontFiles) == 1,
		"assets":       d.Assets.SymbolSVG != "" && d.Assets.SymbolDarkSVG == "" && strings.HasSuffix(d.Assets.ScreenshotURL, "screenshot?v=1"),
		"type scale":   sg.TypographyScale[0].SizePX == 62.5 && *sg.TypographyScale[0].Weight == 800 && sg.TypographyScale[0].LineHeightPX == nil,
		"spacing":      len(sg.Spacing.ScalePX) == 2 && sg.Spacing.ContainerMaxWidthPX == nil && *sg.Spacing.SectionPaddingYPX == 96,
		"shadow":       sg.Shadows[0].Count == 3 && sg.Radii[0].Value == "30px",
		"button":       sg.Buttons[0].BorderWidthPX == 1.5 && *sg.Buttons[0].FontWeight == 500 && sg.Buttons[0].Hover.BgHex == "#757575",
		"card":         sg.Cards[0].BorderRadius == "0px",
		"input":        *sg.Inputs[0].HeightPX == 44.5,
		"badge":        sg.Badges[0].SampleText == "New" && *sg.Badges[0].FontSizePX == 12,
		"palette":      sg.Palette.Usage[0].UsedIn[0] == "button" && sg.Palette.ContrastPairs[0].Ratio == 18.88 && len(sg.Palette.Gradients[0].Stops) == 2,
		"theme":        sg.Palette.ThemeTokens.Light.Background == "#FFFFFF" && sg.Palette.ThemeTokens.Dark == nil,
		"layout":       sg.Layout.Nav.LinkCount == 7 && sg.Layout.Hero == nil && sg.Layout.Sections[0].HeightPX == 820.5,
		"company":      d.Company.Industry == "Footwear" && *d.Company.Employees == 77800,
		"context":      d.Context.Summary == "Sportswear." && d.Context.Products[0].Price == "$145" && d.Context.Competitors[0].Evidence != "" && !d.Context.GeneratedAt.IsZero(),
		"context text": d.ContextMarkdown == "# Nike" && b.ContextMD == "# Nike brief",
		"provenance":   d.Provenance.ButtonOnContrastingSurface,
		"identifier":   b.Meta.ResolvedIdentifier.Type == "ticker" && b.Meta.ResolvedIdentifier.Source == "sec_edgar",
		"transaction":  b.Meta.ResolvedTransaction.Confidence == 0.97 && b.Meta.ResolvedTransaction.NormalizedMerchant == "nike",
		"partial":      reflect.DeepEqual(b.Meta.MissingIncludes, []BrandInclude{IncludeScreenshot}) && len(b.Meta.Warnings) == 1,
	} {
		if !ok {
			t.Errorf("%s was not decoded", name)
		}
	}
}

func TestBrandsContextMD(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		w.Header().Set("Content-Type", "text/markdown")
		_, _ = w.Write([]byte("# Linear\n"))
	})
	md, err := c.Brands.ContextMD(context.Background(), "linear.app", &BrandParams{CacheOnly: true})
	if err != nil || md != "# Linear\n" {
		t.Fatalf("context md %q %v", md, err)
	}
	got := (*reqs)[0]
	if got.path != "/v1/brands/linear.app" || got.query != "cache_only=true&format=context_md" || got.header.Get("Accept") != acceptMarkdown {
		t.Fatalf("request %s?%s accept %s", got.path, got.query, got.header.Get("Accept"))
	}
	if _, err := c.Brands.ContextMD(context.Background(), "", nil); err == nil || len(*reqs) != 1 {
		t.Fatalf("an empty domain must fail without a request, got %v", err)
	}
}

func TestBrandsLookupByIdentifier(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) { writeJSON(w, 200, brandAnswer) })
	for _, tc := range []struct {
		req  BrandLookupRequest
		body string
	}{
		{BrandLookupRequest{Ticker: "NKE", CacheOnly: true}, `{"ticker":"NKE","cache_only":true}`},
		{BrandLookupRequest{ISIN: "US6541061031"}, `{"isin":"US6541061031"}`},
		{BrandLookupRequest{Crypto: "ETH", Format: "context_md"}, `{"crypto":"ETH","format":"context_md"}`},
	} {
		if _, err := c.Brands.Lookup(context.Background(), &tc.req); err != nil {
			t.Fatal(err)
		}
		assertJSON(t, (*reqs)[len(*reqs)-1].body, tc.body)
	}
	if _, err := c.Brands.Lookup(context.Background(), &BrandLookupRequest{Country: "US"}); err == nil || len(*reqs) != 3 {
		t.Fatalf("a lookup without an identifier must fail without a request, got %v", err)
	}
}

func TestBrandsFromTransaction(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) { writeJSON(w, 200, brandAnswer) })
	brand, err := c.Brands.FromTransaction(context.Background(), &BrandTransactionRequest{
		Descriptor: "STARBUCKS 1523 OMAHA NE", Country: "US", Include: []BrandInclude{IncludeStyleguide}, MaxAgeSec: Ptr(0),
	})
	if err != nil || brand.Meta.ResolvedTransaction.MatchSource != "brand_index" {
		t.Fatalf("transaction %+v %v", brand, err)
	}
	got := (*reqs)[0]
	if got.method != "POST" || got.path != "/v1/brands/transaction" {
		t.Fatalf("request %s %s", got.method, got.path)
	}
	assertJSON(t, got.body, `{"descriptor":"STARBUCKS 1523 OMAHA NE","country":"US","include":["styleguide"],"max_age_sec":0}`)
	for _, req := range []*BrandTransactionRequest{nil, {Country: "US"}} {
		if _, err := c.Brands.FromTransaction(context.Background(), req); err == nil || len(*reqs) != 1 {
			t.Fatalf("a missing descriptor must fail without a request, got %v", err)
		}
	}
}

func TestBrandsSearch(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, 200, `{"data":{"query":"nik","results":[{"name":"Nike","domain":"nike.com","icon":"https://img.gainflow.ai/nike.com?size=64"}]},"meta":{"request_id":"req_s","cached":true,"credits_used":0,"duration_ms":3}}`)
	})
	res, err := c.Brands.Search(context.Background(), "nik & co", &BrandSearchParams{Limit: 5})
	if err != nil || len(res.Data.Results) != 1 || res.Data.Results[0].Domain != "nike.com" || !res.Meta.Cached {
		t.Fatalf("search %+v %v", res, err)
	}
	if got := (*reqs)[0]; got.method != "GET" || got.path != "/v1/brands/search" || got.query != "limit=5&q=nik+%26+co" {
		t.Fatalf("request %s %s?%s", got.method, got.path, got.query)
	}
	if _, err := c.Brands.Search(context.Background(), "nike", nil); err != nil || (*reqs)[1].query != "q=nike" {
		t.Fatalf("search without params: %q %v", (*reqs)[1].query, err)
	}
	if _, err := c.Brands.Search(context.Background(), " ", nil); err == nil || len(*reqs) != 2 {
		t.Fatalf("an empty query must fail without a request, got %v", err)
	}
}

func TestBrandsPrewarm(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, 202, `{"data":{"items":[{"domain":"linear.app","status":"already_warm"},{"domain":"stripe.com","status":"queued"}],"queued":1,"already_warm":1,"invalid":0,"rate_limited":0,"unavailable":0},"meta":{"request_id":"req_p","credits_used":0,"daily_limit":500,"daily_remaining":499,"duration_ms":7}}`)
	})
	res, err := c.Brands.Prewarm(context.Background(), &BrandPrewarmRequest{Domains: []string{"linear.app", "stripe.com"}})
	if err != nil || res.Data.Queued != 1 || res.Data.Items[0].Status != "already_warm" || res.Meta.DailyRemaining != 499 {
		t.Fatalf("prewarm %+v %v", res, err)
	}
	if got := (*reqs)[0]; got.method != "POST" || got.path != "/v1/brands/prewarm" {
		t.Fatalf("request %s %s", got.method, got.path)
	}
	assertJSON(t, (*reqs)[0].body, `{"domains":["linear.app","stripe.com"]}`)
	for _, req := range []*BrandPrewarmRequest{nil, {}} {
		if _, err := c.Brands.Prewarm(context.Background(), req); err == nil || len(*reqs) != 1 {
			t.Fatalf("no domains must fail without a request, got %v", err)
		}
	}
}

func TestBrandSubscriptions(t *testing.T) {
	const sub = `{"id":"sub_1","domain":"linear.app","webhook_id":"wh_1","status":"active","last_notified_at":null,"next_billing_at":"2027-02-01T00:00:00Z","created_at":"2027-01-01T00:00:00Z"}`
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		switch r.Method {
		case http.MethodPost:
			writeJSON(w, 201, `{"data":`+sub+`,"meta":{"request_id":"req_1","credits_used":5,"credits_remaining":95}}`)
		case http.MethodGet:
			writeJSON(w, 200, `{"data":{"items":[`+sub+`],"total":1,"has_more":false,"next_cursor":null},"meta":{"request_id":"req_2"}}`)
		default:
			writeJSON(w, 200, `{"data":{"deleted":true,"id":"sub_1"},"meta":{"request_id":"req_3"}}`)
		}
	})
	ctx := context.Background()
	created, err := c.Brands.Subscribe(ctx, &BrandSubscriptionRequest{Domain: "linear.app", WebhookID: "wh_1"})
	if err != nil || created.Data.ID != "sub_1" || created.Data.LastNotifiedAt != nil || *created.Meta.CreditsRemaining != 95 ||
		!created.Data.NextBillingAt.Equal(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("subscribe %+v %v", created, err)
	}
	assertJSON(t, (*reqs)[0].body, `{"domain":"linear.app","webhook_id":"wh_1"}`)
	list, err := c.Brands.ListSubscriptions(ctx, &ListParams{Limit: 10, Cursor: "c1"})
	if err != nil || list.Data.Total != 1 || list.Data.Items[0].Status != "active" || list.Data.NextCursor != "" {
		t.Fatalf("list %+v %v", list, err)
	}
	gone, err := c.Brands.Unsubscribe(ctx, "sub_1")
	if err != nil || !gone.Data.Deleted {
		t.Fatalf("unsubscribe %+v %v", gone, err)
	}
	var got []string
	for _, r := range *reqs {
		got = append(got, r.method+" "+r.path+"?"+r.query)
	}
	want := []string{"POST /v1/brands/subscriptions?", "GET /v1/brands/subscriptions?cursor=c1&limit=10", "DELETE /v1/brands/subscriptions/sub_1?"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("requests %v, want %v", got, want)
	}
	for _, req := range []*BrandSubscriptionRequest{nil, {Domain: "linear.app"}, {WebhookID: "wh_1"}} {
		if _, err := c.Brands.Subscribe(ctx, req); err == nil || len(*reqs) != 3 {
			t.Fatalf("an incomplete subscription must fail without a request, got %v", err)
		}
	}
	if _, err := c.Brands.Unsubscribe(ctx, ""); err == nil || len(*reqs) != 3 {
		t.Fatalf("an empty ID must fail without a request, got %v", err)
	}
}

func TestCountries(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, 200, `{"native_countries":["US","PL"],"request_country_url":"https://app.gainflow.ai/scrape","request_country_param":"request_country","contact_email":"hello@gainflow.ai"}`)
	})
	got, err := c.Countries(context.Background())
	if err != nil || !reflect.DeepEqual(got.NativeCountries, []string{"US", "PL"}) || got.RequestCountryParam != "request_country" {
		t.Fatalf("countries %+v %v", got, err)
	}
	if r := (*reqs)[0]; r.method != "GET" || r.path != "/v1/countries" {
		t.Fatalf("request %s %s", r.method, r.path)
	}
}

func TestScreenshotAndLogoTokens(t *testing.T) {
	if got := ScreenshotURL(" linear.app ", "gf_pub_x"); got != "https://img.gainflow.ai/linear.app/screenshot?token=gf_pub_x" {
		t.Errorf("screenshot URL %s", got)
	}
	if got := ScreenshotURL("linear.app", ""); got != "https://img.gainflow.ai/linear.app/screenshot" {
		t.Errorf("screenshot URL without a token %s", got)
	}
	c, err := NewClient(WithAPIKey("k"), WithLogoCDNURL("https://cdn.example.com/"))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Brands.ScreenshotURL("linear.app", "t"); got != "https://cdn.example.com/linear.app/screenshot?token=t" {
		t.Errorf("screenshot URL on another host %s", got)
	}
	if got := LogoURL("linear.app", &LogoOptions{Token: "gf_pub_x", Retina: true}); got != "https://img.gainflow.ai/linear.app?retina=true&token=gf_pub_x" {
		t.Errorf("logo URL %s", got)
	}
}

func TestScrapeGrounding(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, 200, `{"data":{"url":"https://gainflow.ai/pricing","final_url":"https://gainflow.ai/pricing","extracted":{"price":"$19"},
			"grounding":{"source_url":"https://gainflow.ai/pricing","country":null,"status":"partial","verified_ratio":0.5,"items":[
				{"path":"/price","quote":"Starter $19","section":"Pricing > Starter","char_span":[10,21],"status":"verified","checks":{"quote_exact":true,"value_in_quote":true,"same_section":true,"currency_matches_country":null}},
				{"path":"/seats","quote":null,"section":null,"char_span":null,"status":"unverified","checks":{"quote_exact":false,"value_in_quote":false,"same_section":false,"currency_matches_country":false},"warnings":["no quote"]}]}},
			"meta":{"request_id":"r","status_code":200,"content_type":"application/pdf","fetched_at":"2027-01-01T18:00:00Z","cached":false,"country":"DE","credits_used":5,"duration_ms":1,
				"requested_country":"AT","country_mismatch":true,"country_request_url":"https://app.gainflow.ai/scrape?request_country=AT","pdf_pages_total":12,"pdf_pages_extracted":11,"pdf_missing_pages":[7]}}`)
	})
	page, err := c.Scrape(context.Background(), &ScrapeRequest{
		URL: "https://gainflow.ai/pricing", Extract: &ExtractOptions{Prompt: "Starter price", Grounding: GroundingQuotes},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, (*reqs)[0].body, `{"url":"https://gainflow.ai/pricing","extract":{"prompt":"Starter price","grounding":"quotes"}}`)
	g := page.Data.Grounding
	if g == nil || g.Status != "partial" || g.VerifiedRatio != 0.5 || len(g.Items) != 2 {
		t.Fatalf("grounding %+v", g)
	}
	if first := g.Items[0]; first.Quote != "Starter $19" || !reflect.DeepEqual(first.CharSpan, []int{10, 21}) || !first.Checks.QuoteExact || first.Checks.CurrencyMatchesCountry != nil {
		t.Errorf("verified item %+v", first)
	}
	if second := g.Items[1]; second.CharSpan != nil || *second.Checks.CurrencyMatchesCountry || len(second.Warnings) != 1 {
		t.Errorf("unverified item %+v", second)
	}
	if m := page.Meta; m.RequestedCountry != "AT" || !m.CountryMismatch || m.CountryRequestURL == "" || *m.PDFPagesTotal != 12 || *m.PDFPagesExtracted != 11 || !reflect.DeepEqual(m.PDFMissingPages, []int{7}) {
		t.Errorf("meta %+v", m)
	}
}

func TestMonitorListSummary(t *testing.T) {
	c, _, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		writeJSON(w, 200, `{"data":[
			{"id":"m1","next_run_at":"2027-01-02T00:00:00Z","created_at":"2027-01-01T00:00:00Z","last_checked_at":null,"summary":{"state":"changed","last_change":{"at":"2027-01-01T10:00:00Z","kind":"field","label":"Price","before":null,"after":"$19","more_count":2},"activity":{"changed":[13],"known_since":"2027-01-01T00:00:00Z"}}},
			{"id":"m2","next_run_at":"2027-01-02T00:00:00Z","created_at":"2027-01-01T00:00:00Z","last_checked_at":null,"summary":{"state":"failing","last_change":{"at":"2027-01-01T10:00:00Z","kind":"content","added":"New","item_url":"https://gainflow.ai/a","added_count":1,"updated":{"before":"a","after":"b"}},"failing":{"count":3,"at":"2027-01-01T11:00:00Z","reason_code":null,"auto_paused":false},"activity":{"failed":[12,13]}}},
			{"id":"m3","next_run_at":"2027-01-02T00:00:00Z","created_at":"2027-01-01T00:00:00Z","last_checked_at":null,"summary":{"state":"pending","last_change":null,"activity":{}}}],
			"has_more":true,"next_cursor":"c2","summary_window":{"timezone":"Europe/Warsaw","days":14,"from":"2026-12-19","to":"2027-01-01","dates":["2026-12-19","2027-01-01"]}}`)
	})
	page, err := c.Monitors.List(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 3 || !page.HasMore || page.NextCursor != "c2" || page.SummaryWindow == nil || page.SummaryWindow.Days != 14 || page.SummaryWindow.To != "2027-01-01" {
		t.Fatalf("page %+v", page)
	}
	if s := page.Data[0].Summary; s.State != "changed" || s.LastChange.Kind != "field" || s.LastChange.Before != "" || s.LastChange.After != "$19" || s.LastChange.MoreCount != 2 || s.Activity.KnownSince == nil {
		t.Errorf("changed summary %+v", s)
	}
	if s := page.Data[1].Summary; s.LastChange.Updated.After != "b" || s.LastChange.ItemURL == "" || s.Failing.Count != 3 || len(s.Activity.Failed) != 2 {
		t.Errorf("failing summary %+v", s)
	}
	if s := page.Data[2].Summary; s.LastChange != nil || s.Failing != nil {
		t.Errorf("pending summary %+v", s)
	}
}

func TestOCRModeOnEveryRead(t *testing.T) {
	c, reqs, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.URL.Path == "/v1/search" {
			writeJSON(w, 200, `{"data":{"query":"q","results":[]},"meta":{"request_id":"r","fetched_at":"2027-01-01T18:00:00Z","credits_used":9,"credits_breakdown":{"base":3,"pdf_pages":2,"ocr":4}}}`)
			return
		}
		writeJSON(w, 200, `{"id":"x","ocr":"enhanced","created_at":"2027-01-01T18:00:00Z","next_run_at":"2027-01-01T18:00:00Z"}`)
	})
	ctx := context.Background()
	const url = "https://gainflow.ai/report.pdf"
	found, err := c.Search(ctx, &SearchRequest{Query: "q", ScrapeOptions: &SearchScrapeOptions{OCR: "off"}})
	if err != nil || found.Meta.CreditsBreakdown == nil || found.Meta.CreditsBreakdown.OCR != 4 || found.Meta.CreditsBreakdown.PDFPages != 2 {
		t.Fatalf("search meta %+v %v", found, err)
	}
	if _, err := c.Crawls.Create(ctx, &CreateCrawlRequest{URL: url, OCR: "force"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Batches.Create(ctx, &CreateBatchRequest{URLs: []string{url}, OCR: "auto"}); err != nil {
		t.Fatal(err)
	}
	mon, err := c.Monitors.Create(ctx, &CreateMonitorRequest{URL: url, OCR: "enhanced"})
	if err != nil || mon.OCR != "enhanced" {
		t.Fatalf("monitor %+v %v", mon, err)
	}
	if _, err := c.Monitors.Update(ctx, "x", &UpdateMonitorRequest{OCR: "off"}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{
		`{"query":"q","scrape_options":{"ocr":"off"}}`,
		`{"url":"` + url + `","ocr":"force"}`,
		`{"urls":["` + url + `"],"ocr":"auto"}`,
		`{"url":"` + url + `","ocr":"enhanced"}`,
		`{"ocr":"off"}`,
	} {
		assertJSON(t, (*reqs)[i].body, want)
	}
}
