package gainflow

import "time"

// MonitorThresholdOp compares a watched numeric value against a target.
type MonitorThresholdOp string

// Numeric threshold comparison operators.
const (
	ThresholdLT  MonitorThresholdOp = "lt"
	ThresholdLTE MonitorThresholdOp = "lte"
	ThresholdGT  MonitorThresholdOp = "gt"
	ThresholdGTE MonitorThresholdOp = "gte"
)

// MonitorThresholdInput sets a deterministic numeric threshold rule on a
// monitor without using AI credits per check.
type MonitorThresholdInput struct {
	// PartKey names the watched part to compare against. Optional when the
	// monitor watches a single alerting part.
	PartKey  *string            `json:"part_key,omitempty"`
	Op       MonitorThresholdOp `json:"op"`
	Value    float64            `json:"value"`
	Currency *string            `json:"currency,omitempty"`
}

// MonitorRuleKind classifies a compiled monitor rule.
type MonitorRuleKind string

// Compiled monitor rule kinds.
const (
	RuleAnyChange        MonitorRuleKind = "any_change"
	RuleDirection        MonitorRuleKind = "direction"
	RulePresence         MonitorRuleKind = "presence"
	RuleNumericThreshold MonitorRuleKind = "numeric_threshold"
	RuleTextMatch        MonitorRuleKind = "text_match"
	RuleSemanticLLM      MonitorRuleKind = "semantic_llm"
)

// MonitorRuleEvaluationMode says whether a rule runs deterministically at 0
// extra AI credits or invokes the semantic AI judge on changes.
type MonitorRuleEvaluationMode string

// Rule evaluation modes.
const (
	RuleModeDeterministic MonitorRuleEvaluationMode = "deterministic"
	RuleModeAI            MonitorRuleEvaluationMode = "ai"
)

// MonitorValueKind classifies an observed value detected on a watched page.
type MonitorValueKind string

// Observed value kinds.
const (
	ValueKindPrice   MonitorValueKind = "price"
	ValueKindNumber  MonitorValueKind = "number"
	ValueKindPercent MonitorValueKind = "percentage"
	ValueKindStatus  MonitorValueKind = "status"
	ValueKindText    MonitorValueKind = "text"
)

// CompiledMonitorRule is the server-compiled intermediate representation of a
// monitor's alert condition. Which variant fields are set depends on Kind.
type CompiledMonitorRule struct {
	V             int             `json:"v"`
	Kind          MonitorRuleKind `json:"kind"`
	PartKey       *string         `json:"part_key,omitempty"`
	Direction     string          `json:"direction,omitempty"`
	Presence      string          `json:"presence,omitempty"`
	Op            string          `json:"op,omitempty"`
	OpLabel       string          `json:"op_label,omitempty"`
	Value         *float64        `json:"value,omitempty"`
	Currency      *string         `json:"currency,omitempty"`
	HysteresisPct *float64        `json:"hysteresis_pct,omitempty"`
	NewExtremePct *float64        `json:"new_extreme_pct,omitempty"`
	Needle        string          `json:"needle,omitempty"`
	Prompt        string          `json:"prompt,omitempty"`
	Fingerprint   string          `json:"fingerprint"`
}

// MonitorRuleEvaluation reports how a monitor's compiled rule executes and
// whether it matches the latest observed value.
type MonitorRuleEvaluation struct {
	Mode                MonitorRuleEvaluationMode `json:"mode"`
	Kind                MonitorRuleKind           `json:"kind"`
	MatchesCurrentValue *bool                     `json:"matches_current_value"`
}

// MonitorObservedValue is one live value extracted from a watched page or feed.
type MonitorObservedValue struct {
	Key          string           `json:"key"`
	Label        string           `json:"label"`
	Value        string           `json:"value"`
	ValueKind    MonitorValueKind `json:"value_kind,omitempty"`
	NumericValue *float64         `json:"numeric_value,omitempty"`
	Currency     *string          `json:"currency,omitempty"`
	URL          string           `json:"url,omitempty"`
	Date         string           `json:"date,omitempty"`
	// Evidence is the quote that shows the value on the page, and Section the
	// headings above it, such as "Pricing > Plus".
	Evidence string `json:"evidence,omitempty"`
	Section  string `json:"section,omitempty"`
}

// MonitorObserved is the latest observed snapshot of what a monitor is tracking.
type MonitorObserved struct {
	Strategy      string                 `json:"strategy"`
	PageKind      string                 `json:"page_kind,omitempty"`
	FetchMode     string                 `json:"fetch_mode,omitempty"`
	ObservedAt    *time.Time             `json:"observed_at"`
	Values        []MonitorObservedValue `json:"values"`
	TotalDetected int                    `json:"total_detected"`
	TextPreview   string                 `json:"text_preview,omitempty"`
	Warnings      []string               `json:"warnings,omitempty"`
}

// MonitorBox is the bounding box of a watched element on the page.
type MonitorBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}
