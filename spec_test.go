package gainflow

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// The types in this package are written by hand. This test keeps them honest
// against the published OpenAPI document (testdata/openapi.json, refreshed by
// `make spec` and checked daily by the spec-drift workflow):
//
//   - every JSON field of a Go type exists in its schema,
//   - every time.Time field is a date-time in the schema,
//   - every schema property has a Go field, unless listed in omittedFields,
//   - every operation is wrapped by a method listed in specOperations.
var specTypes = []struct {
	value  any
	schema string
}{
	{ScrapeRequest{}, "ScrapeRequest"},
	{ExtractOptions{}, "ScrapeExtractOptions"},
	{ScrapeAction{}, "ScrapeAction"},
	{ScrapeData{}, "ScrapeResponse/properties/data"},
	{ScrapeFile{}, "ScrapeFile"},
	{ScrapeGrounding{}, "ScrapeGroundingResult"},
	{GroundingItem{}, "ScrapeGroundingItem"},
	{GroundingChecks{}, "ScrapeGroundingItemChecks"},
	{TranscriptOption{}, "TranscriptOption"},
	{TranscriptMetadata{}, "TranscriptMetadata"},
	{TranscriptPayload{}, "TranscriptPayload"},
	{TranscriptSegment{}, "TranscriptSegment"},
	{TranscriptLanguageOption{}, "TranscriptLanguageOption"},
	{ScrapeMeta{}, "ScrapeResponse/properties/meta"},
	{ChangeTrackingOptions{}, "ChangeTrackingOption"},
	{ChangeTracking{}, "ChangeTrackingResult"},
	{ChangeTrackingDiff{}, "ChangeTrackingDiff"},
	{ChangeTrackingError{}, "ChangeTrackingError"},
	{PageMetadata{}, "PageMetadata"},
	{CitationMetadata{}, "CitationMetadata"},
	{LinkItem{}, "LinkItem"},
	{ImageItem{}, "ImageItem"},
	{CreditsBreakdown{}, "CreditsBreakdown"},
	{MapRequest{}, "MapRequest"},
	{MapData{}, "MapResponse/properties/data"},
	{CallMeta{}, "MapResponse/properties/meta"},
	{SearchRequest{}, "SearchRequest"},
	{SearchScrapeOptions{}, "SearchRequest/properties/scrape_options"},
	{SearchData{}, "SearchResponse/properties/data"},
	{SearchMeta{}, "SearchResponse/properties/meta"},
	{SearchResult{}, "SearchResultItem"},
	{BrandLookupRequest{}, "BrandLookupRequest"},
	{BrandResponse{}, "BrandLookupResponse"},
	{BrandMeta{}, "BrandLookupResponse/properties/meta"},
	{BrandResolvedIdentifier{}, "BrandLookupResponse/properties/meta/properties/resolved_identifier"},
	{BrandResolvedTransaction{}, "BrandLookupResponse/properties/meta/properties/resolved_transaction"},
	{BrandContext{}, "BrandAiContext"},
	{BrandContextProduct{}, "BrandAiContext/properties/products/items"},
	{BrandContextCompetitor{}, "BrandAiContext/properties/competitors/items"},
	{BrandProfile{}, "BrandProfile"},
	{BrandLogo{}, "BrandProfile/properties/logos/items"},
	{BrandProvenance{}, "BrandProfile/properties/provenance"},
	{BrandColor{}, "BrandProfile/properties/colors/items"},
	{BrandFont{}, "BrandProfile/properties/fonts/items"},
	{BrandContact{}, "BrandProfile/properties/contact"},
	{BrandAssets{}, "BrandAssets"},
	{BrandStyleguide{}, "BrandStyleguide"},
	{BrandColorsByRole{}, "BrandStyleguide/properties/colors_by_role"},
	{BrandTypeStyle{}, "BrandStyleguide/properties/typography_scale/items"},
	{BrandSpacing{}, "BrandStyleguide/properties/spacing"},
	{BrandShadow{}, "BrandStyleguide/properties/shadows/items"},
	{BrandRadius{}, "BrandStyleguide/properties/radii/items"},
	{BrandButton{}, "BrandStyleguide/properties/buttons/items"},
	{BrandButtonHover{}, "BrandStyleguide/properties/buttons/items/properties/hover"},
	{BrandCard{}, "BrandStyleguide/properties/cards/items"},
	{BrandInput{}, "BrandStyleguide/properties/inputs/items"},
	{BrandBadge{}, "BrandStyleguide/properties/badges/items"},
	{BrandPalette{}, "BrandStyleguide/properties/palette"},
	{BrandColorUsage{}, "BrandStyleguide/properties/palette/properties/usage/items"},
	{BrandContrastPair{}, "BrandStyleguide/properties/palette/properties/contrast_pairs/items"},
	{BrandGradient{}, "BrandStyleguide/properties/palette/properties/gradients/items"},
	{BrandThemeTokens{}, "BrandStyleguide/properties/palette/properties/theme_tokens"},
	{BrandThemeColors{}, "BrandStyleguide/properties/palette/properties/theme_tokens/properties/light"},
	{BrandThemeColors{}, "BrandStyleguide/properties/palette/properties/theme_tokens/properties/dark"},
	{BrandLayout{}, "BrandStyleguide/properties/layout"},
	{BrandNavLayout{}, "BrandStyleguide/properties/layout/properties/nav"},
	{BrandHeroLayout{}, "BrandStyleguide/properties/layout/properties/hero"},
	{BrandSectionLayout{}, "BrandStyleguide/properties/layout/properties/sections/items"},
	{BrandCompany{}, "BrandCompanyInfo"},
	{KYBAudit{}, "BrandKybAudit"},
	{KYBCode{}, "BrandKybCodeTitle"},
	{KYBMCC{}, "BrandKybAudit/properties/mcc"},
	{KYBCompliance{}, "BrandKybAudit/properties/compliance"},
	{KYBRestrictedFlag{}, "BrandKybAudit/properties/compliance/properties/restricted_flags/items"},
	{KYBEvidence{}, "BrandKybAudit/properties/evidence"},
	{KYBEntity{}, "BrandKybEntity"},
	{KYBRegistrationNumber{}, "BrandKybRegistrationNumber"},
	{KYBPolicies{}, "BrandKybPolicies"},
	{KYBUnderwriting{}, "BrandKybUnderwriting"},
	{KYBRedFlag{}, "BrandKybUnderwriting/properties/red_flags/items"},
	{KYBAnalyzedPage{}, "BrandKybAnalyzedPage"},
	{KYBDomainRegistration{}, "BrandKybDomainRegistration"},
	{KYBRegistryRecord{}, "BrandKybRegistryRecord"},
	{KYBSanctionsScreening{}, "BrandKybSanctionsScreening"},
	{SanctionsMatch{}, "BrandKybSanctionsScreening/properties/matches/items"},
	{BrandBatchRequest{}, "BrandBatchRequest"},
	{BrandBatchData{}, "BrandBatchResponse/properties/data"},
	{BrandBatchItem{}, "BrandBatchResponse/properties/data/properties/items/items"},
	{BrandItemError{}, "BrandBatchResponse/properties/data/properties/items/items/properties/error"},
	{BrandBatchMeta{}, "BrandBatchResponse/properties/meta"},
	{BrandTransactionRequest{}, "BrandTransactionRequest"},
	{BrandPrewarmRequest{}, "BrandPrewarmRequest"},
	{BrandPrewarmResponse{}, "BrandPrewarmResponse"},
	{BrandPrewarmData{}, "BrandPrewarmResponse/properties/data"},
	{BrandPrewarmItem{}, "BrandPrewarmResponse/properties/data/properties/items/items"},
	{BrandPrewarmMeta{}, "BrandPrewarmResponse/properties/meta"},
	{BrandSearchResponse{}, "BrandSearchResponse"},
	{BrandSearchData{}, "BrandSearchResponse/properties/data"},
	{BrandSearchItem{}, "BrandSearchItem"},
	{BrandSearchMeta{}, "BrandSearchResponse/properties/meta"},
	{BrandSubscription{}, "BrandSubscription"},
	{BrandSubscriptionRequest{}, "BrandSubscriptionCreateRequest"},
	{BrandSubscriptionResponse{}, "BrandSubscriptionResponse"},
	{BrandSubscriptionMeta{}, "BrandSubscriptionResponse/properties/meta"},
	{BrandSubscriptionList{}, "BrandSubscriptionListResponse"},
	{BrandSubscriptionListData{}, "BrandSubscriptionListResponse/properties/data"},
	{BrandSubscriptionListMeta{}, "BrandSubscriptionListResponse/properties/meta"},
	{BrandSubscriptionCanceled{}, "BrandSubscriptionDeleteResponse"},
	{BrandSubscriptionCanceledData{}, "BrandSubscriptionDeleteResponse/properties/data"},
	{BrandSubscriptionListMeta{}, "BrandSubscriptionDeleteResponse/properties/meta"},
	{Countries{}, "CountriesResponse"},
	{CreateCrawlRequest{}, "CreateCrawlRequest"},
	{JobWebhook{}, "CreateCrawlRequest/properties/webhook"},
	{CrawlSummary{}, "CrawlSummary"},
	{CrawlDetail{}, "CrawlDetail"},
	{CrawlPage{}, "CrawlPageResult"},
	{Page[CrawlSummary]{}, "CrawlPage"},
	{CreateBatchRequest{}, "CreateBatchRequest"},
	{JobWebhook{}, "CreateBatchRequest/properties/webhook"},
	{BatchSummary{}, "BatchSummary"},
	{BatchDetail{}, "BatchDetail"},
	{BatchItem{}, "BatchItem"},
	{BatchExportMetadata{}, "BatchExportMetadata"},
	{BatchExportFile{}, "BatchExportFile"},
	{BatchExportResponse{}, "BatchExportResponse"},
	{Page[BatchSummary]{}, "BatchPage"},
	{CreateMonitorRequest{}, "CreateMonitorRequest"},
	{UpdateMonitorRequest{}, "UpdateMonitorRequest"},
	{Monitor{}, "Monitor"},
	{MonitorPart{}, "MonitorPart"},
	{MonitorBox{}, "MonitorPart/properties/box"},
	{MonitorThresholdInput{}, "MonitorThresholdInput"},
	{CompiledMonitorRule{}, "CompiledMonitorRule"},
	{MonitorRuleEvaluation{}, "MonitorRuleEvaluation"},
	{MonitorObserved{}, "MonitorObserved"},
	{MonitorObservedValue{}, "MonitorObservedValue"},
	{MonitorAlertMessage{}, "MonitorAlertMessage"},
	{MonitorEvent{}, "MonitorEvent"},
	{MonitorField{}, "MonitorField"},
	{MonitorBatchEvents{}, "MonitorBatchEventsResponse"},
	{MonitorPage{}, "MonitorPage"},
	{MonitorSummary{}, "MonitorSummary"},
	{MonitorLastChange{}, "MonitorSummaryLastChange"},
	{MonitorUpdatedLine{}, "MonitorSummaryUpdatedLine"},
	{MonitorFailing{}, "MonitorSummaryFailing"},
	{MonitorActivity{}, "MonitorSummaryActivity"},
	{MonitorSummaryWindow{}, "MonitorSummaryWindow"},
	{Page[MonitorEvent]{}, "MonitorEventPage"},
	{MonitorTestAlert{}, "MonitorTestAlertResponse"},
	{AccountBalance{}, "AccountBalance"},
	{AccountCapabilities{}, "AccountCapabilities"},
	{UsageEntry{}, "UsageEntry"},
	{Page[UsageEntry]{}, "AccountUsagePage"},
	{RequestResult{}, "RequestResult"},
	{RequestResultError{}, "RequestResultError"},
	{Webhook{}, "WebhookSummary"},
	{CreatedWebhook{}, "CreatedWebhook"},
	{CreateWebhookRequest{}, "CreateWebhookRequest"},
	{WebhookDelivery{}, "WebhookDelivery"},
	{Page[Webhook]{}, "WebhookPage"},
	{Page[WebhookDelivery]{}, "WebhookDeliveryPage"},
	{AccountWebhookDelivery{}, "AccountWebhookDelivery"},
	{Page[AccountWebhookDelivery]{}, "AccountWebhookDeliveryPage"},
	{BillingPrices{}, "BillingPricing"},
	{BillingPlan{}, "BillingPlan"},
	{BillingPack{}, "BillingPack"},
	{BillingSummary{}, "BillingSummary"},
	{BillingBalance{}, "BillingBalance"},
	{BillingSubscription{}, "BillingSubscription"},
	{BillingUsage{}, "BillingUsageSummary"},
	{BillingTopup{}, "BillingTopupItem"},
	{problemBody{}, "ProblemDetails"},
	{ScrapeEstimate{}, "ScrapeEstimate"},
	{ScrapeModeCredits{}, "ScrapeEstimate/properties/estimated_credits"},
	{ScrapeModeCredits{}, "ScrapeEstimate/properties/max_credits"},
	{BulkScrapeEstimateRequest{}, "BulkScrapeEstimateRequest"},
	{BulkScrapeEstimate{}, "BulkScrapeEstimate"},
	{BulkScrapeEstimateTotals{}, "BulkScrapeEstimate/properties/totals"},
	{BulkScrapeEstimateModeTotal{}, "BulkScrapeEstimateModeTotal"},
	{Destination{}, "Destination"},
	{DestinationUsage{}, "Destination/properties/used_by"},
	{DestinationWebhook{}, "Destination/properties/webhook"},
	{DestinationTelegram{}, "Destination/properties/telegram"},
	{DestinationEmail{}, "Destination/properties/email"},
	{DestinationSlack{}, "Destination/properties/slack"},
	{SlackOAuthStartRequest{}, "SlackOAuthStartRequest"},
	{SlackOAuthStart{}, "SlackOAuthStartResponse"},
	{SlackChannel{}, "SlackChannel"},
	{SlackChannels{}, "SlackChannelListResponse"},
	{SelectSlackChannelRequest{}, "SelectSlackChannelRequest"},
	{Page[Destination]{}, "DestinationPage"},
	{CreateDestinationRequest{}, "CreateDestinationRequest"},
	{UpdateDestinationRequest{}, "UpdateDestinationRequest"},
	{DestinationTest{}, "DestinationTest"},
	{DestinationConfirmationResend{}, "DestinationConfirmationResend"},
	{DestinationDelivery{}, "DestinationDelivery"},
	{Page[DestinationDelivery]{}, "DestinationDeliveryPage"},
	{TelegramLink{}, "TelegramLink"},
	{TelegramLinkStatus{}, "TelegramLinkStatus"},
	{AccountAlertSettings{}, "AccountAlertSettings"},
	{MonitorDryRun{}, "MonitorDryRunResponse"},
	{MonitorTarget{}, "MonitorTarget"},
	{MonitorTargetItem{}, "MonitorTargetItem"},
	{MonitorDraftConfig{}, "MonitorDraftConfig"},
	{MonitorExampleAlert{}, "MonitorExampleAlert"},
	{MonitorRecipes{}, "MonitorRecipesResponse"},
	{MonitorRecipe{}, "MonitorRecipe"},
	{MonitorRecipeResolveRequest{}, "MonitorRecipeResolveRequest"},
	{MonitorRecipeResolution{}, "MonitorRecipeResolveResponse"},
	{MonitorRecipeValue{}, "MonitorRecipeResolveResponse/properties/now/items"},
	{CreateMonitorsBatchRequest{}, "CreateMonitorsBatchRequest"},
	{MonitorBatchItemError{}, "MonitorBatchItemError"},
	{MonitorBatchItemResult{}, "MonitorBatchItemResult"},
	{CreateMonitorsBatchResponse{}, "CreateMonitorsBatchResponse"},
	{CreateStoreBrandProfileRequest{}, "CreateStoreBrandProfileRequest"},
	{JobWebhook{}, "CreateStoreBrandProfileRequest/properties/webhook"},
	{StoreBrandProfileResponse{}, "StoreBrandProfileResponse"},
	{StoreBrandProfileProgress{}, "StoreBrandProfileResponse/properties/progress"},
	{StoreBrandProfileCredits{}, "StoreBrandProfileResponse/properties/credits"},
	{StoreBrandProfileListResponse{}, "StoreBrandProfileListResponse"},
	{AdSearchRequest{}, "AdSearchRequest"},
	{AdCompanyRequest{}, "AdCompanyRequest"},
	{AdPlatformAdvertiserIDs{}, "AdCompanyRequest/properties/platform_advertiser_ids"},
	{AdsQueryResponse{}, "AdsQueryResponse"},
}

// omittedFields are schema properties this SDK leaves out on purpose: the
// fetch mode is a request field (Proxy), but routing reports are not exposed.
var omittedFields = map[string]bool{
	"proxy_mode": true, "proxy_tier": true,
	"stealth": true, "stealth_used": true, "stealth_recommended": true, "stealth_limit": true,
}

// specOperations maps every operationId in the spec to the method that wraps
// it. An empty value marks an operation left out on purpose.
var specOperations = map[string]string{
	"scrapeUrl":                     "Client.Scrape",
	"mapSite":                       "Client.Map",
	"searchWeb":                     "Client.Search",
	"estimateScrape":                "Client.EstimateScrape",
	"estimateScrapeBulk":            "Client.EstimateScrapeBulk",
	"getBrandByDomain":              "BrandsService.Get, BrandsService.DesignMD",
	"getBrandLogo":                  "", // an image; LogoURL builds its URL
	"getBrandScreenshot":            "", // an image; ScreenshotURL builds its URL
	"searchBrands":                  "BrandsService.Search",
	"getBrandByTicker":              "BrandsService.ByTicker",
	"getBrandByIsin":                "BrandsService.ByISIN",
	"getBrandByCrypto":              "BrandsService.ByCrypto",
	"lookupBrandFromTransaction":    "BrandsService.FromTransaction",
	"prewarmBrands":                 "BrandsService.Prewarm",
	"createBrandSubscription":       "BrandsService.Subscribe",
	"listBrandSubscriptions":        "BrandsService.ListSubscriptions",
	"deleteBrandSubscription":       "BrandsService.Unsubscribe",
	"listCountries":                 "Client.Countries",
	"lookupBrand":                   "BrandsService.Lookup",
	"batchLookupBrands":             "BrandsService.Batch",
	"createStoreBrandProfile":       "BrandsService.CreateProfile",
	"listStoreBrandProfiles":        "BrandsService.ListProfiles",
	"getStoreBrandProfile":          "BrandsService.GetProfile, BrandsService.GetProfileDesignMD",
	"cancelStoreBrandProfile":       "BrandsService.CancelProfile",
	"searchAds":                     "AdsService.Search",
	"lookupCompanyAds":              "AdsService.Company",
	"getCompanyAdsByDomain":         "AdsService.GetCompany",
	"createCrawl":                   "CrawlsService.Create",
	"listCrawls":                    "CrawlsService.List",
	"getCrawl":                      "CrawlsService.Get",
	"cancelCrawl":                   "CrawlsService.Cancel",
	"createBatch":                   "BatchesService.Create",
	"listBatches":                   "BatchesService.List",
	"getBatch":                      "BatchesService.Get",
	"exportBatch":                   "BatchesService.Export",
	"createBatchExport":             "BatchesService.CreateExport",
	"getBatchExport":                "BatchesService.GetExport",
	"cancelBatch":                   "BatchesService.Cancel",
	"createMonitor":                 "MonitorsService.Create",
	"batchCreateMonitors":           "MonitorsService.CreateBatch",
	"listMonitors":                  "MonitorsService.List",
	"getMonitor":                    "MonitorsService.Get",
	"updateMonitor":                 "MonitorsService.Update",
	"deleteMonitor":                 "MonitorsService.Delete",
	"runMonitor":                    "MonitorsService.Run",
	"sendMonitorTestAlert":          "MonitorsService.TestAlert",
	"listMonitorEvents":             "MonitorsService.Events",
	"listMonitorsEventsBatch":       "MonitorsService.EventsBatch",
	"listMonitorRecipes":            "MonitorsService.Recipes",
	"resolveMonitorRecipe":          "MonitorsService.ResolveRecipe",
	"createWebhook":                 "WebhooksService.Create",
	"listWebhooks":                  "WebhooksService.List",
	"deleteWebhook":                 "WebhooksService.Delete",
	"listWebhookDeliveries":         "WebhooksService.Deliveries",
	"listAllWebhookDeliveries":      "WebhooksService.AllDeliveries",
	"listDestinations":              "DestinationsService.List",
	"createDestination":             "DestinationsService.Create",
	"updateDestination":             "DestinationsService.Update",
	"deleteDestination":             "DestinationsService.Delete",
	"testDestination":               "DestinationsService.Test",
	"resendDestinationConfirmation": "DestinationsService.ResendConfirmation",
	"startSlackOAuth":               "DestinationsService.StartSlackOAuth",
	"completeSlackOAuthCallback":    "", // Slack sends the browser here
	"listSlackDestinationChannels":  "DestinationsService.SlackChannels",
	"selectSlackDestinationChannel": "DestinationsService.SelectSlackChannel",
	"listDestinationDeliveries":     "DestinationsService.Deliveries",
	"createTelegramLink":            "TelegramLinksService.Create",
	"getTelegramLink":               "TelegramLinksService.Get",
	"getAccountBalance":             "AccountService.Balance",
	"getAccountUsage":               "AccountService.Usage",
	"getAccountAlerts":              "AccountService.Alerts",
	"updateAccountAlerts":           "AccountService.UpdateAlerts",
	"getRequestResult":              "ResultsService.Get",
	"listBillingPrices":             "BillingService.Prices",
	"getBillingSummary":             "BillingService.Summary",
}

type openAPI struct {
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components struct {
		Schemas map[string]json.RawMessage `json:"schemas"`
	} `json:"components"`
}

type schemaNode struct {
	Ref        string                     `json:"$ref"`
	Type       json.RawMessage            `json:"type"`
	Format     string                     `json:"format"`
	Enum       []any                      `json:"enum"`
	Properties map[string]json.RawMessage `json:"properties"`
	Items      json.RawMessage            `json:"items"`
	AllOf      []json.RawMessage          `json:"allOf"`
	OneOf      []json.RawMessage          `json:"oneOf"`
	AnyOf      []json.RawMessage          `json:"anyOf"`
}

func loadSpec(t *testing.T) *openAPI {
	t.Helper()
	path := os.Getenv("GAINFLOW_SPEC_FILE")
	if path == "" {
		path = "testdata/openapi.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var doc openAPI
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse spec: %v", err)
	}
	return &doc
}

// resolve follows $ref and folds allOf, oneOf and anyOf into one node whose
// properties are the union of the object branches.
func (doc *openAPI) resolve(t *testing.T, raw json.RawMessage) schemaNode {
	t.Helper()
	var n schemaNode
	if err := json.Unmarshal(raw, &n); err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	if n.Ref != "" {
		name := strings.TrimPrefix(n.Ref, "#/components/schemas/")
		ref, ok := doc.Components.Schemas[name]
		if !ok {
			t.Fatalf("missing schema %s", name)
		}
		return doc.resolve(t, ref)
	}
	branches := append(append(append([]json.RawMessage{}, n.AllOf...), n.OneOf...), n.AnyOf...)
	for _, b := range branches {
		sub := doc.resolve(t, b)
		if n.Properties == nil && sub.Properties != nil {
			n.Properties = map[string]json.RawMessage{}
		}
		for k, v := range sub.Properties {
			n.Properties[k] = v
		}
		if n.Items == nil {
			n.Items = sub.Items
		}
	}
	return n
}

func (doc *openAPI) lookup(t *testing.T, path string) schemaNode {
	t.Helper()
	parts := strings.Split(path, "/")
	raw, ok := doc.Components.Schemas[parts[0]]
	if !ok {
		t.Fatalf("missing schema %s", parts[0])
	}
	n := doc.resolve(t, raw)
	for i := 1; i < len(parts); i++ {
		switch parts[i] {
		case "properties":
			i++
			prop, ok := n.Properties[parts[i]]
			if !ok {
				t.Fatalf("%s: no property %s", path, parts[i])
			}
			n = doc.resolve(t, prop)
		case "items":
			n = doc.resolve(t, n.Items)
		default:
			t.Fatalf("%s: bad segment %s", path, parts[i])
		}
	}
	return n
}

var timeType = reflect.TypeOf(time.Time{})

// jsonFields lists a struct's JSON fields, flattening embedded structs.
func jsonFields(typ reflect.Type) map[string]reflect.StructField {
	out := map[string]reflect.StructField{}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		tag := f.Tag.Get("json")
		if f.Anonymous && tag == "" {
			for k, v := range jsonFields(f.Type) {
				out[k] = v
			}
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" || !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		out[name] = f
	}
	return out
}

func (doc *openAPI) checkType(t *testing.T, typ reflect.Type, path string) {
	t.Helper()
	node := doc.lookup(t, path)
	fields := jsonFields(typ)
	for name, f := range fields {
		raw, ok := node.Properties[name]
		if !ok {
			t.Errorf("%s.%s: field %q is not in schema %s", typ.Name(), f.Name, name, path)
			continue
		}
		prop := doc.resolve(t, raw)
		ft := f.Type
		for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice {
			ft = ft.Elem()
		}
		if ft == timeType && prop.Format != "date-time" {
			t.Errorf("%s.%s: time.Time but schema %s/%s is not date-time", typ.Name(), f.Name, path, name)
		}
		if ft.Kind() == reflect.Struct && ft.Name() == "" {
			sub := path + "/properties/" + name
			if f.Type.Kind() == reflect.Slice {
				sub += "/items"
			}
			doc.checkType(t, ft, sub)
		}
	}
	var missing []string
	for name := range node.Properties {
		if _, ok := fields[name]; !ok && !omittedFields[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	for _, name := range missing {
		t.Errorf("%s: schema %s has property %q with no Go field", typ.Name(), path, name)
	}
}

func TestTypesMatchOpenAPI(t *testing.T) {
	doc := loadSpec(t)
	t.Run("value kinds", func(t *testing.T) {
		got := []any{
			string(ValueKindPrice), string(ValueKindNumber), string(ValueKindPercent),
			string(ValueKindStatus), string(ValueKindText),
		}
		if want := doc.lookup(t, "MonitorValueKind").Enum; !reflect.DeepEqual(got, want) {
			t.Errorf("MonitorValueKind constants are %v, the spec has %v", got, want)
		}
	})
	t.Run("webhook events", func(t *testing.T) {
		got := []any{
			string(EventMonitorChanged), string(EventBatchCompleted), string(EventCrawlCompleted),
			string(EventBrandChanged), string(EventBrandProfileCompleted), string(EventSignalsMatched), string(EventAISearchChanged), string(EventAISearchCompleted),
		}
		if want := doc.lookup(t, "WebhookEventType").Enum; !reflect.DeepEqual(got, want) {
			t.Errorf("WebhookEventType constants are %v, the spec has %v", got, want)
		}
	})
	t.Run("error codes", func(t *testing.T) {
		got := []any{
			CodeUnauthorized, CodeForbidden, CodeFreeStealthLimit, CodeSiteNotSupported, CodeInsufficientCredit,
			CodeRateLimited, CodeValidationError, CodeNotFound, CodeConflict, CodeResultZDR, CodeResultExpired,
			CodeResultUnavailable, CodeServiceUnavailable, CodeZDRIncompatible, CodeUpstreamFailed, CodeInternalError,
		}
		if want := doc.lookup(t, "ProblemDetails/properties/code").Enum; !reflect.DeepEqual(got, want) {
			t.Errorf("error codes are %v, the spec has %v", got, want)
		}
	})
	t.Run("brand includes", func(t *testing.T) {
		got := []any{string(IncludeStyleguide), string(IncludeKYB), string(IncludeScreenshot), string(IncludeContext)}
		if want := doc.lookup(t, "BrandLookupRequest/properties/include/items").Enum; !reflect.DeepEqual(got, want) {
			t.Errorf("BrandInclude constants are %v, the spec has %v", got, want)
		}
	})
	for _, st := range specTypes {
		typ := reflect.TypeOf(st.value)
		t.Run(st.schema, func(t *testing.T) {
			doc.checkType(t, typ, st.schema)
		})
	}
	t.Run("operations", func(t *testing.T) {
		seen := map[string]bool{}
		for path, ops := range doc.Paths {
			for method, raw := range ops {
				var op struct {
					OperationID string `json:"operationId"`
				}
				if json.Unmarshal(raw, &op) != nil || op.OperationID == "" {
					continue
				}
				seen[op.OperationID] = true
				if _, ok := specOperations[op.OperationID]; !ok {
					t.Errorf("%s %s (%s) has no method in specOperations", strings.ToUpper(method), path, op.OperationID)
				}
			}
		}
		for id := range specOperations {
			if !seen[id] {
				t.Errorf("specOperations lists %s, which is not in the spec", id)
			}
		}
	})
}
