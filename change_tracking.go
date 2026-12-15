package gainflow

import "time"

// ChangeTrackingOptions asks for a page to be compared with the account's last
// read of it. An empty value, &ChangeTrackingOptions{}, compares with the
// defaults. The page is always read fresh, at no extra credits.
type ChangeTrackingOptions struct {
	// Enabled set to Ptr(false) turns the comparison off.
	Enabled *bool `json:"enabled,omitempty"`
	// Tag keeps a separate history of the same page: letters, digits and
	// "._:-", up to 64.
	Tag string `json:"tag,omitempty"`
	// Diff set to Ptr(false) leaves out the changed lines (default true).
	Diff *bool `json:"diff,omitempty"`
}

// ChangeTrackingStatus says how a page compares with the last read of it.
type ChangeTrackingStatus string

const (
	// ChangeTrackingNew is the first read of a page.
	ChangeTrackingNew       ChangeTrackingStatus = "new"
	ChangeTrackingChanged   ChangeTrackingStatus = "changed"
	ChangeTrackingUnchanged ChangeTrackingStatus = "unchanged"
	// ChangeTrackingUnavailable is a page that was not compared; see
	// ChangeTracking.Error.
	ChangeTrackingUnavailable ChangeTrackingStatus = "unavailable"
)

// ChangeTracking is the comparison of a page with the last read of it.
type ChangeTracking struct {
	Status ChangeTrackingStatus `json:"status"`
	// Tag is the history it was compared in, empty for the default one.
	Tag string `json:"tag"`
	// PreviousScrapeAt is nil on the first read.
	PreviousScrapeAt    *time.Time `json:"previous_scrape_at"`
	LastChangedAt       *time.Time `json:"last_changed_at,omitempty"`
	ContentHash         string     `json:"content_hash,omitempty"`
	PreviousContentHash string     `json:"previous_content_hash,omitempty"`
	// Diff is set when Status is ChangeTrackingChanged and the lines are
	// known.
	Diff *ChangeTrackingDiff `json:"diff,omitempty"`
	// Error is set when Status is ChangeTrackingUnavailable.
	Error *ChangeTrackingError `json:"error,omitempty"`
}

// ChangeTrackingDiff is a unified diff with three lines of context, up to 400
// lines or 64 KB.
type ChangeTrackingDiff struct {
	// Format is "unified".
	Format       string `json:"format"`
	Text         string `json:"text"`
	AddedLines   int    `json:"added_lines"`
	RemovedLines int    `json:"removed_lines"`
	// Truncated says part of the change is not in Text.
	Truncated bool `json:"truncated"`
}

// ChangeTrackingError says why a page was not compared. The scrape itself is
// answered as usual.
type ChangeTrackingError struct {
	// Code is ZDR_CONFLICT, SCRAPE_FAILED, NO_TEXT_CONTENT,
	// CHANGE_TRACKING_LIMIT_REACHED or CONCURRENT_UPDATE.
	Code    string `json:"code"`
	Message string `json:"message"`
}
