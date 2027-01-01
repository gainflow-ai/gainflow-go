package gainflow

import (
	"context"
	"net/http"
	"time"
)

// BrandContext describes the company in words, from its own public pages. Text
// fields the API leaves null decode to an empty string.
type BrandContext struct {
	Summary        string                   `json:"summary"`
	Mission        string                   `json:"mission"`
	TargetAudience string                   `json:"target_audience"`
	ToneOfVoice    string                   `json:"tone_of_voice"`
	Products       []BrandContextProduct    `json:"products"`
	Competitors    []BrandContextCompetitor `json:"competitors"`
	SourceURLs     []string                 `json:"source_urls"`
	GeneratedAt    time.Time                `json:"generated_at"`
}

// BrandContextProduct is a product or plan named on the company's pages.
type BrandContextProduct struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Price is the price as written on the page, or empty when none is stated.
	Price     string `json:"price"`
	SourceURL string `json:"source_url"`
}

// BrandContextCompetitor is a competitor the company itself names.
type BrandContextCompetitor struct {
	Name     string `json:"name"`
	Domain   string `json:"domain"`
	Evidence string `json:"evidence"`
	// SourceURL is the page Evidence was quoted from.
	SourceURL string `json:"source_url"`
}

// ContextMD returns the company context as Markdown, ready to paste into a
// prompt. The context costs 5 credits on top of the lookup, and nothing when
// it could not be written.
func (s *BrandsService) ContextMD(ctx context.Context, domain string, params *BrandParams, opts ...RequestOption) (string, error) {
	if err := requireID("domain", domain); err != nil {
		return "", err
	}
	path := withQuery("/v1/brands/"+pathEscape(domain), params.query("context_md"))
	return s.c.doText(ctx, http.MethodGet, path, opts)
}
