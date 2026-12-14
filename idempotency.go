package gainflow

import (
	"crypto/rand"
	"fmt"
	"net/http"
)

// inProgressPolls is how many times a 409 "already in progress" answer is
// polled (about a minute at the API's Retry-After of 2 seconds).
const inProgressPolls = 30

const idempotencyHeader = "Idempotency-Key"

// newIdempotencyKey returns a random UUID v4.
//
// Every POST without a key of its own gets one, sent again on each retry of
// that call, as Stripe's SDKs do: a retry after a timeout then returns the
// first attempt's answer instead of paying twice. While the first attempt
// still runs, the API answers 409 with Retry-After and the client waits for it.
func newIdempotencyKey() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// resolveIdempotencyKey fills in a key for a POST that may be retried and
// reports whether the call carries one.
func (c *Client) resolveIdempotencyKey(method string, rc *requestConfig) bool {
	if rc.idempotencyKey != "" || rc.headers.Get(idempotencyHeader) != "" {
		return true
	}
	if method == http.MethodPost && c.maxRetries > 0 {
		rc.idempotencyKey = newIdempotencyKey()
		return true
	}
	return false
}

// isInProgress reports the API's answer while the first attempt with the same
// key still runs: 409 with a Retry-After header.
func isInProgress(status int, hasRetryAfter bool) bool {
	return status == http.StatusConflict && hasRetryAfter
}
