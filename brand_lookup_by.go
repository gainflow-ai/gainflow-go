package gainflow

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// BrandResolvedIdentifier says which company a ticker, ISIN or crypto symbol
// was matched to.
type BrandResolvedIdentifier struct {
	// Type is "ticker", "isin" or "crypto".
	Type   string `json:"type"`
	Value  string `json:"value"`
	Domain string `json:"domain"`
	Source string `json:"source"`
}

// BrandResolvedTransaction says which company a card or bank descriptor was
// matched to.
type BrandResolvedTransaction struct {
	Descriptor         string  `json:"descriptor"`
	NormalizedMerchant string  `json:"normalized_merchant"`
	Domain             string  `json:"domain"`
	Confidence         float64 `json:"confidence"`
	// MatchSource is "embedded_domain", "merchant_alias" or "brand_index".
	MatchSource string `json:"match_source"`
}

// ByTicker returns the brand profile of a listed company from its stock
// ticker, such as "NKE" or "SAP.DE". An unknown or ambiguous ticker is a
// NOT_FOUND [*Error] and costs nothing.
func (s *BrandsService) ByTicker(ctx context.Context, ticker string, params *BrandParams, opts ...RequestOption) (*BrandResponse, error) {
	return s.byIdentifier(ctx, "ticker", ticker, params, opts)
}

// ByISIN returns the brand profile of a company from its 12-character ISIN,
// such as "US6541061031". An unknown ISIN is a NOT_FOUND [*Error] and costs
// nothing.
func (s *BrandsService) ByISIN(ctx context.Context, isin string, params *BrandParams, opts ...RequestOption) (*BrandResponse, error) {
	return s.byIdentifier(ctx, "isin", isin, params, opts)
}

// ByCrypto returns the brand profile of a cryptocurrency from its symbol, such
// as "BTC". An unknown symbol is a NOT_FOUND [*Error] and costs nothing.
func (s *BrandsService) ByCrypto(ctx context.Context, symbol string, params *BrandParams, opts ...RequestOption) (*BrandResponse, error) {
	return s.byIdentifier(ctx, "crypto", symbol, params, opts)
}

func (s *BrandsService) byIdentifier(ctx context.Context, kind, value string, params *BrandParams, opts []RequestOption) (*BrandResponse, error) {
	if err := requireID(kind, value); err != nil {
		return nil, err
	}
	var out BrandResponse
	path := withQuery("/v1/brands/"+kind+"/"+pathEscape(value), params.query(""))
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BrandTransactionRequest finds the company behind a card or bank statement
// line.
type BrandTransactionRequest struct {
	// Descriptor is the line as it stands on the statement, such as
	// "STARBUCKS 1523 OMAHA NE" (2 to 180 characters).
	Descriptor string `json:"descriptor"`
	// Country is an ISO 3166-1 alpha-2 code that helps with local merchants.
	Country string `json:"country,omitempty"`
	// Include defaults to styleguide.
	Include []BrandInclude `json:"include,omitempty"`
	// Format "design_md" also fills BrandResponse.DesignMD, and "context_md"
	// fills BrandResponse.ContextMD.
	Format    string `json:"format,omitempty"`
	MaxAgeSec *int   `json:"max_age_sec,omitempty"`
	Refresh   bool   `json:"refresh,omitempty"`
	CacheOnly bool   `json:"cache_only,omitempty"`
	ZDR       bool   `json:"zdr,omitempty"`
}

// FromTransaction returns the brand profile of the merchant in a card or bank
// statement line; BrandMeta.ResolvedTransaction says how it was matched. A
// line that is not clear enough is a NOT_FOUND [*Error] and costs nothing.
// Accepts [WithIdempotencyKey].
func (s *BrandsService) FromTransaction(ctx context.Context, req *BrandTransactionRequest, opts ...RequestOption) (*BrandResponse, error) {
	if req == nil || req.Descriptor == "" {
		return nil, errors.New("gainflow: BrandTransactionRequest.Descriptor is required")
	}
	var out BrandResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/transaction", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BrandSearchParams tunes Search.
type BrandSearchParams struct {
	// Limit is 1 to 20 (default 10).
	Limit int
}

// BrandSearchResponse is the companies that match a name.
type BrandSearchResponse struct {
	Data BrandSearchData `json:"data"`
	Meta BrandSearchMeta `json:"meta"`
}

// BrandSearchData is the query and its matches, best first. Results is empty
// when nothing matches.
type BrandSearchData struct {
	Query   string            `json:"query"`
	Results []BrandSearchItem `json:"results"`
}

// BrandSearchItem is one company with its domain and the URL of its icon.
type BrandSearchItem struct {
	Name   string `json:"name"`
	Domain string `json:"domain"`
	Icon   string `json:"icon"`
}

// BrandSearchMeta is the request ID, timing and cost of a search.
type BrandSearchMeta struct {
	RequestID   string `json:"request_id"`
	Cached      bool   `json:"cached"`
	CreditsUsed int    `json:"credits_used"`
	DurationMS  int    `json:"duration_ms"`
}

// Search finds companies by name, the start of a name or a name with a typo,
// for an autocomplete field. It costs no credits and has a monthly limit per
// plan.
func (s *BrandsService) Search(ctx context.Context, query string, params *BrandSearchParams, opts ...RequestOption) (*BrandSearchResponse, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("gainflow: the brand search query is empty")
	}
	q := url.Values{"q": {query}}
	if params != nil && params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	var out BrandSearchResponse
	if err := s.c.Do(ctx, http.MethodGet, withQuery("/v1/brands/search", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BrandPrewarmRequest lists 1 to 100 domains to look up in the background.
type BrandPrewarmRequest struct {
	Domains []string `json:"domains"`
	Country string   `json:"country,omitempty"`
}

// BrandPrewarmResponse says what happened to each domain.
type BrandPrewarmResponse struct {
	Data BrandPrewarmData `json:"data"`
	Meta BrandPrewarmMeta `json:"meta"`
}

// BrandPrewarmData is the domains and how many ended in each status.
type BrandPrewarmData struct {
	Items       []BrandPrewarmItem `json:"items"`
	Queued      int                `json:"queued"`
	AlreadyWarm int                `json:"already_warm"`
	Invalid     int                `json:"invalid"`
	RateLimited int                `json:"rate_limited"`
	Unavailable int                `json:"unavailable"`
}

// BrandPrewarmItem is one domain of a prewarm call.
type BrandPrewarmItem struct {
	Domain string `json:"domain"`
	// Status is "queued", "already_warm", "invalid", "rate_limited" or
	// "unavailable".
	Status string `json:"status"`
}

// BrandPrewarmMeta is the request ID and what is left of the daily limit.
type BrandPrewarmMeta struct {
	RequestID      string `json:"request_id"`
	CreditsUsed    int    `json:"credits_used"`
	DailyLimit     int    `json:"daily_limit"`
	DailyRemaining int    `json:"daily_remaining"`
	DurationMS     int    `json:"duration_ms"`
}

// Prewarm looks up to 100 domains up in the background, so a later lookup with
// CacheOnly answers at once. It costs no credits and has a daily limit per
// plan. Accepts [WithIdempotencyKey].
func (s *BrandsService) Prewarm(ctx context.Context, req *BrandPrewarmRequest, opts ...RequestOption) (*BrandPrewarmResponse, error) {
	if req == nil || len(req.Domains) == 0 {
		return nil, errors.New("gainflow: BrandPrewarmRequest.Domains is required")
	}
	var out BrandPrewarmResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/brands/prewarm", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
