package gainflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	acceptJSON     = "application/json"
	acceptMarkdown = "text/markdown, text/plain, */*"
	maxRetryAfter  = 15 * time.Second
	maxErrorBody   = 1 << 20
)

// Do sends any API call with the client's key, retries and error handling, and
// decodes a JSON answer into out (skip decoding with a nil out). Use it for an
// endpoint this SDK does not wrap yet:
//
//	var brand map[string]any
//	err := gf.Do(ctx, http.MethodGet, "/v1/brands/stripe.com?include=kyb", nil, &brand)
//
// body is encoded as JSON unless it is nil.
func (c *Client) Do(ctx context.Context, method, path string, body, out any, opts ...RequestOption) error {
	data, err := c.send(ctx, method, path, acceptJSON, body, opts)
	if err != nil {
		return err
	}
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("gainflow: decode %s %s: %w", method, path, err)
	}
	return nil
}

func (c *Client) doText(ctx context.Context, method, path string, opts []RequestOption) (string, error) {
	data, err := c.send(ctx, method, path, acceptMarkdown, nil, opts)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *Client) send(ctx context.Context, method, path, accept string, body any, opts []RequestOption) ([]byte, error) {
	data, _, err := c.sendWithContentType(ctx, method, path, accept, body, opts)
	return data, err
}

func (c *Client) sendWithContentType(ctx context.Context, method, path, accept string, body any, opts []RequestOption) ([]byte, string, error) {
	var rc requestConfig
	for _, opt := range opts {
		opt(&rc)
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return nil, "", fmt.Errorf("gainflow: encode request body: %w", err)
		}
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	target := c.baseURL + path
	keyed := c.resolveIdempotencyKey(method, &rc)
	polls := 0

	httpClient := c.httpClient
	if rc.minTimeout > 0 && httpClient.Timeout > 0 && rc.minTimeout > httpClient.Timeout {
		hc := *httpClient
		hc.Timeout = rc.minTimeout
		httpClient = &hc
	}

	for attempt := 0; ; attempt++ {
		req, err := c.newRequest(ctx, method, target, accept, payload, &rc)
		if err != nil {
			return nil, "", err
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, "", ctx.Err()
			}
			if attempt < c.maxRetries {
				if serr := c.sleep(ctx, backoff(250*time.Millisecond, attempt)); serr != nil {
					return nil, "", serr
				}
				continue
			}
			return nil, "", fmt.Errorf("gainflow: %s %s: %w", method, path, err)
		}

		retryAfter, hasRetryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		if keyed && c.maxRetries > 0 && polls < inProgressPolls && isInProgress(resp.StatusCode, hasRetryAfter) {
			// The first attempt still runs on the server: wait for its answer
			// without spending a retry.
			drain(resp.Body)
			polls++
			attempt--
			if serr := c.sleep(ctx, retryAfter); serr != nil {
				return nil, "", serr
			}
			continue
		}
		if isRetryable(resp.StatusCode) && attempt < c.maxRetries {
			drain(resp.Body)
			wait := backoff(300*time.Millisecond, attempt)
			if hasRetryAfter {
				wait = retryAfter
			}
			if serr := c.sleep(ctx, wait); serr != nil {
				return nil, "", serr
			}
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			contentType := resp.Header.Get("Content-Type")
			data, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if err != nil {
				return nil, "", fmt.Errorf("gainflow: read %s %s: %w", method, path, err)
			}
			return data, contentType, nil
		}
		data, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		_ = resp.Body.Close()
		return nil, "", newError(resp, data, retryAfter, hasRetryAfter)
	}
}

type conditionalResponse struct {
	NotModified   bool
	Data          []byte
	ETag          string
	RetryAfter    time.Duration
	HasRetryAfter bool
}

// sendConditional performs a GET request with optional If-None-Match so polling
// loops can short-circuit unchanged state via HTTP 304 Not Modified while
// respecting server Retry-After hints and transient retries.
func (c *Client) sendConditional(ctx context.Context, path, ifNoneMatch string, opts []RequestOption) (*conditionalResponse, error) {
	var rc requestConfig
	for _, opt := range opts {
		opt(&rc)
	}
	if ifNoneMatch != "" {
		if rc.headers == nil {
			rc.headers = http.Header{}
		}
		rc.headers.Set("If-None-Match", ifNoneMatch)
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	target := c.baseURL + path

	for attempt := 0; ; attempt++ {
		req, err := c.newRequest(ctx, http.MethodGet, target, acceptJSON, nil, &rc)
		if err != nil {
			return nil, err
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if attempt < c.maxRetries {
				if serr := c.sleep(ctx, backoff(250*time.Millisecond, attempt)); serr != nil {
					return nil, serr
				}
				continue
			}
			return nil, fmt.Errorf("gainflow: GET %s: %w", path, err)
		}

		retryAfter, hasRetryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		if isRetryable(resp.StatusCode) && attempt < c.maxRetries {
			drain(resp.Body)
			wait := backoff(300*time.Millisecond, attempt)
			if hasRetryAfter {
				wait = retryAfter
			}
			if serr := c.sleep(ctx, wait); serr != nil {
				return nil, serr
			}
			continue
		}

		etag := strings.TrimSpace(resp.Header.Get("ETag"))
		if resp.StatusCode == http.StatusNotModified {
			drain(resp.Body)
			return &conditionalResponse{
				NotModified:   true,
				ETag:          etag,
				RetryAfter:    retryAfter,
				HasRetryAfter: hasRetryAfter,
			}, nil
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			data, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("gainflow: read GET %s: %w", path, err)
			}
			return &conditionalResponse{
				Data:          data,
				ETag:          etag,
				RetryAfter:    retryAfter,
				HasRetryAfter: hasRetryAfter,
			}, nil
		}
		data, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		_ = resp.Body.Close()
		return nil, newError(resp, data, retryAfter, hasRetryAfter)
	}
}

func (c *Client) newRequest(ctx context.Context, method, target, accept string, payload []byte, rc *requestConfig) (*http.Request, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, fmt.Errorf("gainflow: build request: %w", err)
	}
	for name, values := range rc.headers {
		for _, v := range values {
			req.Header.Add(name, v)
		}
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", c.userAgent)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if rc.idempotencyKey != "" {
		req.Header.Set(idempotencyHeader, rc.idempotencyKey)
	}
	return req, nil
}

func isRetryable(status int) bool {
	switch status {
	case http.StatusRequestTimeout, http.StatusTooManyRequests,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func backoff(base time.Duration, attempt int) time.Duration {
	return base << attempt
}

// parseRetryAfter reads seconds or an HTTP date, capped at 15 seconds.
func parseRetryAfter(header string) (time.Duration, bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0, false
	}
	if secs, err := strconv.ParseFloat(header, 64); err == nil {
		if secs < 0 {
			return 0, false
		}
		return min(time.Duration(secs*float64(time.Second)), maxRetryAfter), true
	}
	if at, err := http.ParseTime(header); err == nil {
		return min(max(time.Until(at), 0), maxRetryAfter), true
	}
	return 0, false
}

func drain(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, maxErrorBody))
	_ = body.Close()
}

// pathEscape escapes one path segment, such as an ID or a domain.
func pathEscape(s string) string { return url.PathEscape(strings.TrimSpace(s)) }

// listQuery encodes limit and cursor.
func listQuery(p *ListParams) url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	return q
}

func withQuery(path string, q url.Values) string {
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

var errEmptyID = errors.New("gainflow: empty ID")

func requireID(kind, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: %s", errEmptyID, kind)
	}
	return nil
}
