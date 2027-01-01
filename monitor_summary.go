package gainflow

import "time"

// MonitorPage is one page of monitors. Pass NextCursor as ListParams.Cursor
// while HasMore is true.
type MonitorPage struct {
	Page[Monitor]
	// SummaryWindow names the days that MonitorActivity counts.
	SummaryWindow *MonitorSummaryWindow `json:"summary_window,omitempty"`
}

// MonitorSummaryWindow is the 14 days covered by MonitorSummary.Activity, in
// the account's time zone. Dates are written as "2027-01-31".
type MonitorSummaryWindow struct {
	Timezone string `json:"timezone"`
	Days     int    `json:"days"`
	From     string `json:"from"`
	To       string `json:"to"`
	// Dates lists every day from the oldest to today.
	Dates []string `json:"dates"`
}

// MonitorSummary says what a monitor has seen lately.
type MonitorSummary struct {
	// State is "pending" (nothing checked yet), "unchanged", "changed" or
	// "failing".
	State      string             `json:"state"`
	LastChange *MonitorLastChange `json:"last_change,omitempty"`
	// Failing is set while checks fail.
	Failing  *MonitorFailing `json:"failing,omitempty"`
	Activity MonitorActivity `json:"activity"`
}

// MonitorLastChange is the newest change. Kind says which fields are set.
type MonitorLastChange struct {
	At time.Time `json:"at"`
	// Kind is "field" (Label, Before, After), "missing_field" (Label) or
	// "content" (Added, Removed, Updated, ItemURL and the counts).
	Kind   string `json:"kind"`
	Label  string `json:"label,omitempty"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	// MoreCount is how many other fields changed in the same check.
	MoreCount int `json:"more_count,omitempty"`
	// Added and Removed are the first added and removed lines or feed items.
	Added        string              `json:"added,omitempty"`
	Removed      string              `json:"removed,omitempty"`
	Updated      *MonitorUpdatedLine `json:"updated,omitempty"`
	ItemURL      string              `json:"item_url,omitempty"`
	AddedCount   int                 `json:"added_count,omitempty"`
	RemovedCount int                 `json:"removed_count,omitempty"`
	UpdatedCount int                 `json:"updated_count,omitempty"`
	// Truncated is true when a text above was shortened.
	Truncated bool `json:"truncated,omitempty"`
}

// MonitorUpdatedLine is a line before and after a change.
type MonitorUpdatedLine struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

// MonitorFailing describes the failed checks since the last good one.
type MonitorFailing struct {
	Count      int       `json:"count"`
	At         time.Time `json:"at"`
	ReasonCode string    `json:"reason_code"`
	AutoPaused bool      `json:"auto_paused"`
	// More is true when there were more failures than Count.
	More bool `json:"more,omitempty"`
}

// MonitorActivity marks the days with changes and failures. The numbers are
// indexes into MonitorSummaryWindow.Dates.
type MonitorActivity struct {
	Changed []int `json:"changed,omitempty"`
	Failed  []int `json:"failed,omitempty"`
	// KnownSince is set when the history does not cover all 14 days.
	KnownSince *time.Time `json:"known_since,omitempty"`
}
