package gainflow

// BrandProfile is a brand kit: name, logos, colors, fonts, styleguide, company
// facts, social links, contact details and, when asked for, a KYB audit.
// Text fields the API leaves null decode to an empty string.
type BrandProfile struct {
	Domain         string            `json:"domain"`
	URL            string            `json:"url"`
	Name           string            `json:"name"`
	Slogan         string            `json:"slogan,omitempty"`
	InlineSVG      string            `json:"inline_svg,omitempty"`
	InlineSVGColor string            `json:"inline_svg_color,omitempty"`
	Description    string            `json:"description"`
	Language       string            `json:"language"`
	Logos          []BrandLogo       `json:"logos"`
	Assets         *BrandAssets      `json:"assets,omitempty"`
	Colors         []BrandColor      `json:"colors"`
	Fonts          []BrandFont       `json:"fonts"`
	Styleguide     *BrandStyleguide  `json:"styleguide,omitempty"`
	Company        *BrandCompany     `json:"company,omitempty"`
	SocialLinks    map[string]string `json:"social_links"`
	Contact        BrandContact      `json:"contact"`
	// Context and ContextMarkdown are set when the lookup included IncludeContext.
	Context         *BrandContext `json:"context,omitempty"`
	ContextMarkdown string        `json:"context_markdown,omitempty"`
	// KYB is set when the lookup included IncludeKYB.
	KYB *KYBAudit `json:"kyb,omitempty"`
	// ResolutionStatus says how far the brand's own site confirms the
	// profile: "verified", "partial", "login_wall", "parked" or
	// "redirected_other_brand".
	ResolutionStatus string `json:"resolution_status,omitempty"`
	// Provenance says where the logo and the colors came from.
	Provenance *BrandProvenance `json:"provenance,omitempty"`
}

// BrandProvenance says where a profile's logo and colors came from.
type BrandProvenance struct {
	// Engine is "visual" or "structured".
	Engine             string   `json:"engine"`
	VisualJudge        string   `json:"visual_judge,omitempty"`
	LogoSource         string   `json:"logo_source,omitempty"`
	PrimaryColorSource string   `json:"primary_color_source,omitempty"`
	RegistrySources    []string `json:"registry_sources,omitempty"`
	// ButtonOnContrastingSurface is true when a light main button was checked
	// against the darker area around it.
	ButtonOnContrastingSurface bool `json:"button_on_contrasting_surface,omitempty"`
}

// BrandLogo is a logo, icon or social image found on the site.
type BrandLogo struct {
	URL string `json:"url"`
	// Type is "logo", "icon" or "og_image".
	Type string `json:"type"`
	Alt  string `json:"alt,omitempty"`
	// Mode is the background the logo is made for: "light", "dark" or
	// "has_opaque_background" when it carries its own.
	Mode string `json:"mode,omitempty"`
	// Format is "svg", "png", "webp", "jpeg", "ico", "gif" or "avif".
	Format string `json:"format,omitempty"`
	Width  *int   `json:"width,omitempty"`
	Height *int   `json:"height,omitempty"`
}

// BrandAssets are ready-to-use image URLs for the brand.
type BrandAssets struct {
	LogoURL       string `json:"logo_url"`
	LogoCDNURL    string `json:"logo_cdn_url,omitempty"`
	IconURL       string `json:"icon_url"`
	BannerURL     string `json:"banner_url"`
	LettermarkSVG string `json:"lettermark_svg"`
	// SymbolURL and SymbolSVG are the mark without the wordmark. SymbolDarkSVG
	// is set when dark backgrounds need another version.
	SymbolURL     string `json:"symbol_url,omitempty"`
	SymbolSVG     string `json:"symbol_svg,omitempty"`
	SymbolDarkSVG string `json:"symbol_dark_svg,omitempty"`
	// ScreenshotURL is the homepage as an image, set when the lookup included
	// IncludeScreenshot. With ZDR the image comes in ScreenshotDataURL instead.
	ScreenshotURL     string `json:"screenshot_url,omitempty"`
	ScreenshotDataURL string `json:"screenshot_data_url,omitempty"`
}

// BrandColor is a brand color in three notations.
type BrandColor struct {
	Hex   string `json:"hex"`
	RGB   string `json:"rgb,omitempty"`
	OKLCH string `json:"oklch,omitempty"`
	// Role is "primary", "accent", "background" or "detected".
	Role string `json:"role,omitempty"`
}

// BrandFont is a font family the site uses.
type BrandFont struct {
	Family string `json:"family"`
	// Source is "google_fonts" or "css".
	Source string `json:"source,omitempty"`
	// Role is the font's main use: "heading", "body", "button", "nav" or
	// "code". Roles lists every use seen on the page.
	Role    string   `json:"role,omitempty"`
	Roles   []string `json:"roles,omitempty"`
	Weights []int    `json:"weights,omitempty"`
	// Origin is "google", "adobe", "system" or "custom".
	Origin    string   `json:"origin,omitempty"`
	Fallbacks []string `json:"fallbacks,omitempty"`
	FontFiles []string `json:"font_files,omitempty"`
}

// BrandStyleguide is how the site looks: theme, colors by role, fonts, shapes.
type BrandStyleguide struct {
	// ThemeMode is "dark_first" or "light_first".
	ThemeMode          string            `json:"theme_mode"`
	ColorsByRole       BrandColorsByRole `json:"colors_by_role"`
	FontStylesheetURLs []string          `json:"font_stylesheet_urls"`
	BorderRadius       string            `json:"border_radius"`
	// ButtonShape is "pill", "rounded" or "sharp".
	ButtonShape string `json:"button_shape"`
	// The fields below are measured on the rendered page and are empty when it
	// could not be measured.
	TypographyScale []BrandTypeStyle `json:"typography_scale,omitempty"`
	Spacing         *BrandSpacing    `json:"spacing,omitempty"`
	Shadows         []BrandShadow    `json:"shadows,omitempty"`
	Radii           []BrandRadius    `json:"radii,omitempty"`
	Buttons         []BrandButton    `json:"buttons,omitempty"`
	Cards           []BrandCard      `json:"cards,omitempty"`
	Inputs          []BrandInput     `json:"inputs,omitempty"`
	Badges          []BrandBadge     `json:"badges,omitempty"`
	Palette         *BrandPalette    `json:"palette,omitempty"`
	Layout          *BrandLayout     `json:"layout,omitempty"`
}

// BrandColorsByRole maps UI roles to hex colors.
type BrandColorsByRole struct {
	Background string `json:"background"`
	Text       string `json:"text"`
	Primary    string `json:"primary"`
	Accent     string `json:"accent"`
	ButtonBg   string `json:"button_bg"`
	ButtonText string `json:"button_text"`
}

// BrandCompany is what the site says about the company.
type BrandCompany struct {
	LegalName   string `json:"legal_name"`
	FoundedYear *int   `json:"founded_year"`
	City        string `json:"city"`
	Country     string `json:"country"`
	Industry    string `json:"industry,omitempty"`
	Employees   *int   `json:"employees,omitempty"`
}

// BrandContact lists public e-mail addresses and phone numbers.
type BrandContact struct {
	Emails []string `json:"emails"`
	Phones []string `json:"phones"`
}

// KYBAudit is a know-your-business review of the site: business model,
// industry codes (NAICS, SIC, MCC), policies, legal entity and risk signals.
type KYBAudit struct {
	// BusinessModel is "SaaS", "B2B", "B2C", "B2B2C", "Marketplace", "Agency"
	// or "NonProfit".
	BusinessModel       string            `json:"business_model"`
	NAICS2022           KYBCode           `json:"naics_2022"`
	PKD2025             KYBCode           `json:"pkd_2025"`
	SIC                 KYBCode           `json:"sic"`
	MCC                 KYBMCC            `json:"mcc"`
	ProductsAndServices []string          `json:"products_and_services"`
	Compliance          KYBCompliance     `json:"compliance"`
	Evidence            KYBEvidence       `json:"evidence"`
	Entity              *KYBEntity        `json:"entity,omitempty"`
	Policies            *KYBPolicies      `json:"policies,omitempty"`
	Underwriting        *KYBUnderwriting  `json:"underwriting,omitempty"`
	PagesAnalyzed       []KYBAnalyzedPage `json:"pages_analyzed,omitempty"`
	AuditedAt           string            `json:"audited_at,omitempty"`
	// DomainRegistration is the domain's public RDAP record.
	DomainRegistration *KYBDomainRegistration `json:"domain_registration,omitempty"`
	// RegistryVerification lists matches in official company registries
	// (SEC EDGAR, GLEIF LEI, UK Companies House, PL KRS, PL VAT).
	RegistryVerification []KYBRegistryRecord `json:"registry_verification,omitempty"`
	// SanctionsScreening checks the entity, its aliases and the domain against
	// the OFAC and UN sanctions lists.
	SanctionsScreening *KYBSanctionsScreening `json:"sanctions_screening,omitempty"`
}

// KYBDomainRegistration is the domain's registration age, registrar and status.
// Dates are RFC 3339 strings as the registry publishes them.
type KYBDomainRegistration struct {
	Domain        string   `json:"domain"`
	RegisteredAt  string   `json:"registered_at"`
	ExpiresAt     string   `json:"expires_at"`
	DomainAgeDays *int     `json:"domain_age_days"`
	Registrar     string   `json:"registrar"`
	DNSSECSigned  *bool    `json:"dnssec_signed"`
	Statuses      []string `json:"statuses"`
	SourceURL     string   `json:"source_url"`
}

// KYBRegistryRecord is a company found in an official registry.
type KYBRegistryRecord struct {
	// Registry is "pl_krs", "pl_vat_mf", "sec_edgar", "gleif_lei" or
	// "uk_companies_house".
	Registry          string   `json:"registry"`
	EntityID          string   `json:"entity_id"`
	LegalName         string   `json:"legal_name"`
	Status            string   `json:"status"`
	Jurisdiction      string   `json:"jurisdiction"`
	IndustryCodes     []string `json:"industry_codes"`
	RegisteredAddress string   `json:"registered_address"`
	SourceURL         string   `json:"source_url"`
	VerifiedAt        string   `json:"verified_at"`
}

// KYBSanctionsScreening is the result of screening against sanctions lists.
type KYBSanctionsScreening struct {
	// Status is "clear", "potential_match" or "unavailable".
	Status       string           `json:"status"`
	ListsChecked []string         `json:"lists_checked"`
	QueryNames   []string         `json:"query_names"`
	Matches      []SanctionsMatch `json:"matches"`
	CheckedAt    string           `json:"checked_at"`
}

// SanctionsMatch is one sanctions list entry that matched.
type SanctionsMatch struct {
	// List is "ofac_sdn", "ofac_consolidated" or "un_consolidated".
	List        string `json:"list"`
	EntityID    string `json:"entity_id"`
	MatchedName string `json:"matched_name"`
	Program     string `json:"program"`
	// MatchType is "exact_domain", "exact_entity" or "exact_alias".
	MatchType string `json:"match_type"`
	SourceURL string `json:"source_url"`
}

// KYBCode is an industry classification code and its title.
type KYBCode struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}

// KYBMCC is the card network merchant category code and its risk tier.
type KYBMCC struct {
	Code  string `json:"code"`
	Title string `json:"title"`
	// RiskTier is "standard", "elevated" or "restricted".
	RiskTier string `json:"risk_tier"`
}

// KYBCompliance lists the legal pages found and any restricted activity.
type KYBCompliance struct {
	HasTermsOfService bool                `json:"has_terms_of_service"`
	TermsOfServiceURL string              `json:"terms_of_service_url"`
	HasRefundPolicy   bool                `json:"has_refund_policy"`
	RefundPolicyURL   string              `json:"refund_policy_url"`
	HasPrivacyPolicy  bool                `json:"has_privacy_policy"`
	PrivacyPolicyURL  string              `json:"privacy_policy_url"`
	FooterLegalEntity string              `json:"footer_legal_entity"`
	RestrictedFlags   []KYBRestrictedFlag `json:"restricted_flags"`
}

// KYBRestrictedFlag is a restricted or elevated-risk activity seen on the site.
type KYBRestrictedFlag struct {
	Category string `json:"category"`
	// Severity is "elevated" or "restricted".
	Severity  string `json:"severity"`
	Reason    string `json:"reason"`
	SourceURL string `json:"source_url"`
	// Evidence is the excerpt that supports the flag.
	Evidence string `json:"evidence,omitempty"`
}

// KYBEvidence is the quote the classification rests on.
type KYBEvidence struct {
	EvidenceURL   string  `json:"evidence_url"`
	EvidenceQuote string  `json:"evidence_quote"`
	QuoteVerified bool    `json:"quote_verified"`
	Confidence    float64 `json:"confidence"`
	Rationale     string  `json:"rationale"`
}

// KYBEntity is the legal entity behind the site.
type KYBEntity struct {
	LegalName           string                  `json:"legal_name"`
	LegalNameSourceURL  string                  `json:"legal_name_source_url"`
	RegistrationNumbers []KYBRegistrationNumber `json:"registration_numbers"`
	RegisteredAddress   string                  `json:"registered_address"`
	OperatingCountry    string                  `json:"operating_country"`
}

// KYBRegistrationNumber is a company or tax number found on the site.
type KYBRegistrationNumber struct {
	// Type is "NIP", "KRS", "REGON", "EU_VAT", "DE_HRB", "UK_COMPANY_NO",
	// "US_NMLS", "UK_FCA" or "LEI".
	Type      string `json:"type"`
	Value     string `json:"value"`
	SourceURL string `json:"source_url"`
}

// KYBPolicies says which policies were read and what they contain.
type KYBPolicies struct {
	TermsVerified            bool     `json:"terms_verified"`
	PrivacyVerified          bool     `json:"privacy_verified"`
	RefundVerified           bool     `json:"refund_verified"`
	RefundSummary            string   `json:"refund_summary"`
	ShippingPolicyURL        string   `json:"shipping_policy_url"`
	ImpressumURL             string   `json:"impressum_url"`
	ContactURL               string   `json:"contact_url"`
	SupportEmail             string   `json:"support_email"`
	SupportPhone             string   `json:"support_phone"`
	PricingURL               string   `json:"pricing_url"`
	CurrenciesDetected       []string `json:"currencies_detected"`
	RecurringBillingDetected bool     `json:"recurring_billing_detected"`
}

// KYBUnderwriting is a readiness verdict with its red flags and good signals.
type KYBUnderwriting struct {
	// Readiness is "pass", "review" or "fail".
	Readiness           string       `json:"readiness"`
	RiskScore           int          `json:"risk_score"`
	IsUnderConstruction bool         `json:"is_under_construction"`
	HasSSL              bool         `json:"has_ssl"`
	InternalLinksCount  int          `json:"internal_links_count"`
	RedFlags            []KYBRedFlag `json:"red_flags"`
	PositiveSignals     []string     `json:"positive_signals"`
}

// KYBRedFlag is a risk signal found during the audit.
type KYBRedFlag struct {
	Code string `json:"code"`
	// Severity is "info", "warning" or "high".
	Severity  string `json:"severity"`
	Message   string `json:"message"`
	SourceURL string `json:"source_url,omitempty"`
	// Evidence is the excerpt, registration record, page list or sanctions
	// record that supports the flag.
	Evidence string `json:"evidence,omitempty"`
}

// KYBAnalyzedPage is a page the audit read.
type KYBAnalyzedPage struct {
	URL string `json:"url"`
	// Role is "homepage", "terms", "privacy", "refund", "about", "pricing",
	// "contact" or "impressum".
	Role       string `json:"role"`
	StatusCode int    `json:"status_code"`
	Chars      int    `json:"chars"`
}
