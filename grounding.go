package gainflow

// GroundingMode asks an extraction for the page quotes behind its fields.
type GroundingMode string

// Grounding modes.
const (
	GroundingOff    GroundingMode = "off"
	GroundingQuotes GroundingMode = "quotes"
)

// ScrapeGrounding shows where on the page each extracted field comes from. The
// quotes are cut from the page by the API, not written by the model.
type ScrapeGrounding struct {
	SourceURL string `json:"source_url"`
	Country   string `json:"country"`
	// Status is "verified", "partial", "unverified" or "currency_mismatch".
	Status string `json:"status"`
	// VerifiedRatio is the share of fields with a verified quote, from 0 to 1.
	VerifiedRatio float64         `json:"verified_ratio"`
	Items         []GroundingItem `json:"items"`
}

// GroundingItem is the quote behind one extracted field.
type GroundingItem struct {
	// Path is a JSON Pointer into ScrapeData.Extracted, such as "/plans/0".
	Path  string `json:"path"`
	Quote string `json:"quote"`
	// Section is the headings above the quote, such as "Pricing > Plus".
	Section string `json:"section"`
	// CharSpan is the start and end of the quote in the page's Markdown, or nil.
	CharSpan []int `json:"char_span"`
	// Status is "verified", "unverified", "cross_section" or
	// "currency_mismatch".
	Status   string          `json:"status"`
	Checks   GroundingChecks `json:"checks"`
	Warnings []string        `json:"warnings,omitempty"`
}

// GroundingChecks are the checks a quote went through.
type GroundingChecks struct {
	QuoteExact   bool `json:"quote_exact"`
	ValueInQuote bool `json:"value_in_quote"`
	SameSection  bool `json:"same_section"`
	// CurrencyMatchesCountry is nil when the field has no currency.
	CurrencyMatchesCountry *bool `json:"currency_matches_country"`
}
