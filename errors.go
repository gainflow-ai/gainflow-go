package gainflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Stable error codes from the API's problem details. Compare them with
// [*Error].Code or [IsCode].
const (
	CodeUnauthorized = "UNAUTHORIZED"
	CodeForbidden    = "FORBIDDEN"
	// CodeFreeStealthLimit means a free account used this month's reads with
	// the full browser.
	CodeFreeStealthLimit   = "FREE_STEALTH_LIMIT_REACHED"
	CodeSiteNotSupported   = "SITE_NOT_SUPPORTED"
	CodeInsufficientCredit = "INSUFFICIENT_CREDITS"
	CodeRateLimited        = "RATE_LIMITED"
	CodeValidationError    = "VALIDATION_ERROR"
	CodeNotFound           = "NOT_FOUND"
	CodeConflict           = "CONFLICT"
	CodeResultZDR          = "RESULT_ZDR"
	CodeResultExpired      = "RESULT_EXPIRED"
	CodeResultUnavailable  = "RESULT_UNAVAILABLE"
	CodeServiceUnavailable = "SERVICE_UNAVAILABLE"
	// CodeZDRIncompatible means the call stores its result, which zero data
	// retention does not allow.
	CodeZDRIncompatible = "ZDR_INCOMPATIBLE_WITH_PERSISTENT_ARCHIVE"
	CodeUpstreamFailed  = "UPSTREAM_FAILED"
	CodeInternalError   = "INTERNAL_ERROR"
)

// Error is a non-2xx answer from the API (RFC 9457 problem details). Every
// method returns it wrapped as an error; read it with [errors.As]:
//
//	var apiErr *gainflow.Error
//	if errors.As(err, &apiErr) && apiErr.Code == gainflow.CodeInsufficientCredit {
//		// top up, then retry
//	}
type Error struct {
	// StatusCode is the HTTP status, such as 402.
	StatusCode int
	// Code is a stable machine-readable code, such as INSUFFICIENT_CREDITS.
	Code string
	// Title is a short human summary.
	Title string
	// Detail explains this occurrence, when the API sent one.
	Detail string
	// Type is the problem type URI.
	Type string
	// RequestID identifies the call in support requests and in Results.Get.
	RequestID string
	// RetryAfter is how long to wait before retrying, from the body or the
	// Retry-After header (0 when neither was sent).
	RetryAfter time.Duration
	// RateLimitPerMinute is the account's request limit on 429 answers.
	RateLimitPerMinute int
	// Plan is the account's plan, sent with plan limits.
	Plan string
	// ExpiredAt is when a stored result expired (RESULT_EXPIRED).
	ExpiredAt string
	// Domain is the site a SITE_NOT_SUPPORTED answer refers to.
	Domain string
	// ContactEmail is where to ask for access to a site that is not supported.
	ContactEmail string
	// Reason is a machine-readable sub-reason when a finer classification than Code applies.
	Reason string
	// AttemptsRemaining reports remaining verification attempts before a flow locks.
	AttemptsRemaining *int
	// SignInURL is the console sign-in URL when an anonymous trial needs an account.
	SignInURL string
}

func (e *Error) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "gainflow: %d %s: %s", e.StatusCode, e.Code, e.Title)
	if e.Detail != "" {
		b.WriteString(": ")
		b.WriteString(e.Detail)
	}
	if e.RequestID != "" {
		fmt.Fprintf(&b, " (request_id=%s)", e.RequestID)
	}
	return b.String()
}

// IsCode reports whether err is an API [*Error] with the given code.
func IsCode(err error, code string) bool {
	var apiErr *Error
	return errors.As(err, &apiErr) && apiErr.Code == code
}

type problemBody struct {
	Type               string `json:"type"`
	Title              string `json:"title"`
	Status             int    `json:"status"`
	Detail             string `json:"detail"`
	Code               string `json:"code"`
	RequestID          string `json:"request_id"`
	RateLimitPerMinute int    `json:"rate_limit_per_minute"`
	RetryAfterSec      *int   `json:"retry_after_sec"`
	Plan               string `json:"plan"`
	ExpiredAt          string `json:"expired_at"`
	Domain             string `json:"domain"`
	ContactEmail       string `json:"contact_email"`
	Reason             string `json:"reason"`
	AttemptsRemaining  *int   `json:"attempts_remaining"`
	SignInURL          string `json:"sign_in_url"`
}

func newError(resp *http.Response, body []byte, retryAfter time.Duration, hasRetryAfter bool) *Error {
	var p problemBody
	if err := json.Unmarshal(body, &p); err != nil {
		p = problemBody{Detail: truncate(strings.TrimSpace(string(body)), 300)}
	}
	e := &Error{
		StatusCode:         resp.StatusCode,
		Code:               p.Code,
		Title:              p.Title,
		Detail:             p.Detail,
		Type:               p.Type,
		RequestID:          p.RequestID,
		RateLimitPerMinute: p.RateLimitPerMinute,
		Plan:               p.Plan,
		ExpiredAt:          p.ExpiredAt,
		Domain:             p.Domain,
		ContactEmail:       p.ContactEmail,
		Reason:             p.Reason,
		AttemptsRemaining:  p.AttemptsRemaining,
		SignInURL:          p.SignInURL,
	}
	if p.Status != 0 {
		e.StatusCode = p.Status
	}
	if e.Code == "" {
		e.Code = CodeInternalError
	}
	if e.Title == "" {
		e.Title = http.StatusText(resp.StatusCode)
		if e.Title == "" {
			e.Title = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
	}
	if e.Type == "" {
		e.Type = "about:blank"
	}
	if e.RequestID == "" {
		e.RequestID = resp.Header.Get("X-Request-Id")
	}
	switch {
	case p.RetryAfterSec != nil && *p.RetryAfterSec >= 0:
		e.RetryAfter = time.Duration(*p.RetryAfterSec) * time.Second
	case hasRetryAfter:
		e.RetryAfter = retryAfter
	}
	return e
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "")
}
