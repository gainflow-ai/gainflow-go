package gainflow

// BrandTypeStyle is one step of the type scale measured on the page.
type BrandTypeStyle struct {
	// Role is "h1", "h2", "h3", "body", "button" or "small".
	Role          string   `json:"role"`
	Family        string   `json:"family,omitempty"`
	SizePX        float64  `json:"size_px"`
	Weight        *int     `json:"weight,omitempty"`
	LineHeightPX  *float64 `json:"line_height_px,omitempty"`
	LetterSpacing string   `json:"letter_spacing,omitempty"`
}

// BrandSpacing is the spacing rhythm of the page.
type BrandSpacing struct {
	ScalePX             []int `json:"scale_px"`
	ContainerMaxWidthPX *int  `json:"container_max_width_px"`
	SectionPaddingYPX   *int  `json:"section_padding_y_px"`
	GridGapsPX          []int `json:"grid_gaps_px"`
}

// BrandShadow is a CSS box-shadow and how often the page uses it.
type BrandShadow struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// BrandRadius is a CSS border-radius, what it is used for (such as "button",
// "card", "input" or "pill") and how often.
type BrandRadius struct {
	Role  string `json:"role"`
	Value string `json:"value"`
	Count int    `json:"count"`
}

// BrandButton is one button style.
type BrandButton struct {
	Variant       string   `json:"variant"`
	BgHex         string   `json:"bg_hex"`
	TextHex       string   `json:"text_hex"`
	BorderHex     string   `json:"border_hex"`
	BorderWidthPX float64  `json:"border_width_px"`
	BorderRadius  string   `json:"border_radius"`
	Padding       string   `json:"padding"`
	FontFamily    string   `json:"font_family,omitempty"`
	FontSizePX    *float64 `json:"font_size_px,omitempty"`
	FontWeight    *int     `json:"font_weight,omitempty"`
	BoxShadow     string   `json:"box_shadow,omitempty"`
	SampleText    string   `json:"sample_text,omitempty"`
	// Hover is set when the stylesheet declares a hover style for the button.
	Hover *BrandButtonHover `json:"hover,omitempty"`
}

// BrandButtonHover is what changes on a button under the pointer.
type BrandButtonHover struct {
	BgHex     string `json:"bg_hex,omitempty"`
	TextHex   string `json:"text_hex,omitempty"`
	BorderHex string `json:"border_hex,omitempty"`
	Opacity   string `json:"opacity,omitempty"`
	Transform string `json:"transform,omitempty"`
}

// BrandCard is one card or surface style.
type BrandCard struct {
	BgHex        string `json:"bg_hex"`
	BorderHex    string `json:"border_hex"`
	BorderRadius string `json:"border_radius"`
	Padding      string `json:"padding"`
	BoxShadow    string `json:"box_shadow,omitempty"`
}

// BrandInput is one form field style.
type BrandInput struct {
	BgHex         string   `json:"bg_hex"`
	TextHex       string   `json:"text_hex"`
	BorderHex     string   `json:"border_hex"`
	BorderWidthPX float64  `json:"border_width_px"`
	BorderRadius  string   `json:"border_radius"`
	Padding       string   `json:"padding"`
	HeightPX      *float64 `json:"height_px"`
}

// BrandBadge is one badge, tag or chip style.
type BrandBadge struct {
	BgHex        string   `json:"bg_hex"`
	TextHex      string   `json:"text_hex"`
	BorderHex    string   `json:"border_hex"`
	BorderRadius string   `json:"border_radius"`
	FontSizePX   *float64 `json:"font_size_px"`
	SampleText   string   `json:"sample_text"`
}

// BrandPalette says where colors are used and how they work together.
type BrandPalette struct {
	Usage         []BrandColorUsage   `json:"usage"`
	ContrastPairs []BrandContrastPair `json:"contrast_pairs"`
	Gradients     []BrandGradient     `json:"gradients,omitempty"`
	// ThemeTokens is set when the page declares light or dark theme variables.
	ThemeTokens *BrandThemeTokens `json:"theme_tokens,omitempty"`
}

// BrandColorUsage lists where a color appears.
type BrandColorUsage struct {
	Hex    string   `json:"hex"`
	UsedIn []string `json:"used_in"`
}

// BrandContrastPair is the WCAG 2.1 contrast of a text and background color.
type BrandContrastPair struct {
	Role       string  `json:"role"`
	Foreground string  `json:"foreground"`
	Background string  `json:"background"`
	Ratio      float64 `json:"ratio"`
	AANormal   bool    `json:"aa_normal"`
	AALarge    bool    `json:"aa_large"`
	AAANormal  bool    `json:"aaa_normal"`
}

// BrandGradient is a CSS gradient and its colors.
type BrandGradient struct {
	CSSValue string   `json:"css_value"`
	Role     string   `json:"role"`
	Stops    []string `json:"stops"`
}

// BrandThemeTokens holds the colors the page declares for its light and dark
// themes. A theme it does not declare is nil.
type BrandThemeTokens struct {
	Light *BrandThemeColors `json:"light,omitempty"`
	Dark  *BrandThemeColors `json:"dark,omitempty"`
}

// BrandThemeColors are the colors of one theme.
type BrandThemeColors struct {
	Background string `json:"background,omitempty"`
	Surface    string `json:"surface,omitempty"`
	Text       string `json:"text,omitempty"`
	Primary    string `json:"primary,omitempty"`
}

// BrandLayout is how the homepage is built.
type BrandLayout struct {
	Nav      *BrandNavLayout      `json:"nav,omitempty"`
	Hero     *BrandHeroLayout     `json:"hero,omitempty"`
	Sections []BrandSectionLayout `json:"sections,omitempty"`
}

// BrandNavLayout is the navigation bar.
type BrandNavLayout struct {
	HeightPX  float64 `json:"height_px"`
	Sticky    bool    `json:"sticky"`
	BgHex     string  `json:"bg_hex"`
	TextHex   string  `json:"text_hex"`
	LinkCount int     `json:"link_count"`
	HasSearch bool    `json:"has_search"`
	HasCTA    bool    `json:"has_cta"`
}

// BrandHeroLayout is the first section of the homepage.
type BrandHeroLayout struct {
	HeightPX float64 `json:"height_px"`
	// Alignment is "left", "center" or "right".
	Alignment   string `json:"alignment"`
	HasBgImage  bool   `json:"has_bg_image"`
	HasGradient bool   `json:"has_gradient"`
	Columns     int    `json:"columns"`
	BgHex       string `json:"bg_hex"`
}

// BrandSectionLayout is one section of the homepage.
type BrandSectionLayout struct {
	Tag        string  `json:"tag"`
	Landmark   string  `json:"landmark"`
	HeightPX   float64 `json:"height_px"`
	BgHex      string  `json:"bg_hex"`
	Columns    int     `json:"columns"`
	HasGrid    bool    `json:"has_grid"`
	HasBgImage bool    `json:"has_bg_image"`
}
