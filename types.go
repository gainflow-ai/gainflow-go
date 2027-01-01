package gainflow

// ListParams pages through a list. A zero value asks for the first page with
// the API's default size (50).
type ListParams struct {
	// Limit is the page size: up to 100, or up to 500 for Account.Usage.
	Limit int
	// Cursor is NextCursor from the previous page.
	Cursor string
}

// Page is one page of a list. Pass NextCursor as ListParams.Cursor while
// HasMore is true.
type Page[T any] struct {
	Data       []T    `json:"data"`
	HasMore    bool   `json:"has_more"`
	NextCursor string `json:"next_cursor"`
}

// ScrapeFormat is an output a page read can return.
type ScrapeFormat string

// Page formats.
const (
	FormatMarkdown   ScrapeFormat = "markdown"
	FormatHTML       ScrapeFormat = "html"
	FormatRawHTML    ScrapeFormat = "raw_html"
	FormatLinks      ScrapeFormat = "links"
	FormatImages     ScrapeFormat = "images"
	FormatScreenshot ScrapeFormat = "screenshot"
	FormatStructured ScrapeFormat = "structured"
	FormatFile       ScrapeFormat = "file"
	FormatTranscript ScrapeFormat = "transcript"
)

// SiteOutcome says whether a site answered with usable content.
type SiteOutcome string

// Site outcomes.
const (
	OutcomeOK       SiteOutcome = "ok"
	OutcomeBlocked  SiteOutcome = "blocked"
	OutcomeEmpty    SiteOutcome = "empty"
	OutcomeNotFound SiteOutcome = "not_found"
)

// LinkItem is a link found on a page.
type LinkItem struct {
	URL   string `json:"url"`
	Text  string `json:"text,omitempty"`
	Title string `json:"title,omitempty"`
}

// ImageItem is an image found on a page.
type ImageItem struct {
	URL string `json:"url"`
	Alt string `json:"alt,omitempty"`
}

// CitationMetadata holds scholarly fields extracted from Highwire Press /
// Google Scholar <meta name="citation_*"> tags on academic paper pages.
type CitationMetadata struct {
	Title    string   `json:"title,omitempty"`
	Authors  []string `json:"authors,omitempty"`
	Date     string   `json:"date,omitempty"`
	PDFURL   string   `json:"pdf_url,omitempty"`
	HTMLURL  string   `json:"html_url,omitempty"`
	DOI      string   `json:"doi,omitempty"`
	ArXivID  string   `json:"arxiv_id,omitempty"`
	PMID     string   `json:"pmid,omitempty"`
	Journal  string   `json:"journal,omitempty"`
	Abstract string   `json:"abstract,omitempty"`
}

// PageMetadata is what a page says about itself in its head.
type PageMetadata struct {
	Description   string              `json:"description,omitempty"`
	Language      string              `json:"language,omitempty"`
	CanonicalURL  string              `json:"canonical_url,omitempty"`
	Author        string              `json:"author,omitempty"`
	SiteName      string              `json:"site_name,omitempty"`
	OGImage       string              `json:"og_image,omitempty"`
	Favicon       string              `json:"favicon,omitempty"`
	PublishedTime string              `json:"published_time,omitempty"`
	ThemeColor    string              `json:"theme_color,omitempty"`
	JSONLD        []map[string]any    `json:"json_ld,omitempty"`
	Transcript    *TranscriptMetadata `json:"transcript,omitempty"`
	Citation      *CitationMetadata   `json:"citation,omitempty"`
}

// CreditsBreakdown splits the credits a call used by what they paid for.
type CreditsBreakdown struct {
	Base      int `json:"base"`
	Extract   int `json:"extract,omitempty"`
	OCR       int `json:"ocr,omitempty"`
	PDFPages  int `json:"pdf_pages,omitempty"`
	RuleJudge int `json:"rule_judge,omitempty"`
	// Context is the AI brand context of a brand lookup.
	Context int `json:"context,omitempty"`
	KYB     int `json:"kyb,omitempty"`
}

// JobStatus is the state of a crawl or batch.
type JobStatus string

// Crawl and batch states.
const (
	JobQueued    JobStatus = "queued"
	JobRunning   JobStatus = "running"
	JobCompleted JobStatus = "completed"
	JobCanceled  JobStatus = "canceled"
	JobFailed    JobStatus = "failed"
)

// Done reports whether the job has stopped (completed, canceled or failed).
func (s JobStatus) Done() bool {
	return s == JobCompleted || s == JobCanceled || s == JobFailed
}

// CancelResult is the answer to cancelling a crawl or batch.
type CancelResult struct {
	ID     string    `json:"id"`
	Status JobStatus `json:"status"`
}

// ProxyMode is how pages are fetched. ProxyAuto, the default, moves to a full
// browser only when a page needs it; a page read that way costs 2 credits.
type ProxyMode string

const (
	ProxyAuto    ProxyMode = "auto"
	ProxyBasic   ProxyMode = "basic"
	ProxyStealth ProxyMode = "stealth"
)
