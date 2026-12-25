package gainflow

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	trustedBatchExportHost = "storage.googleapis.com"
	defaultExportPollEvery = 2 * time.Second
	defaultExportMaxWait   = 120 * time.Second
	acceptBatchExport      = "application/x-ndjson, application/json, */*"
)

// BatchExportMetadata is the lightweight export status summary attached to
// [BatchDetail] for terminal non-ZDR batches. It never contains signed URLs.
type BatchExportMetadata struct {
	ExportID     string     `json:"export_id"`
	Status       string     `json:"status"`
	StatusFilter string     `json:"status_filter"`
	Format       string     `json:"format"`
	TotalItems   int        `json:"total_items"`
	TotalBytes   int64      `json:"total_bytes"`
	PartCount    int        `json:"part_count"`
	ExpiresAt    *time.Time `json:"expires_at"`
	StatusURL    string     `json:"status_url"`
}

// BatchExportFile describes one gzipped NDJSON part stored in private Google
// Cloud Storage. DownloadURL is a 15-minute V4 signed URL and must be fetched
// without sending the Gainflow Authorization header.
type BatchExportFile struct {
	Part        int    `json:"part"`
	Items       int    `json:"items"`
	Bytes       int64  `json:"bytes"`
	SHA256      string `json:"sha256"`
	DownloadURL string `json:"download_url"`
}

// BatchExportResponse is returned by [BatchesService.CreateExport] and
// [BatchesService.GetExport].
type BatchExportResponse struct {
	BatchExportMetadata
	Mode               string            `json:"mode"`
	BatchID            string            `json:"batch_id"`
	CreatedAt          time.Time         `json:"created_at"`
	CompletedAt        *time.Time        `json:"completed_at"`
	SignedURLExpiresAt *time.Time        `json:"signed_url_expires_at,omitempty"`
	Files              []BatchExportFile `json:"files,omitempty"`
	Error              string            `json:"error,omitempty"`
}

// CreateBatchExportRequest configures [BatchesService.CreateExport].
type CreateBatchExportRequest struct {
	// Status filters exported items: "all" (default), "completed", or "failed".
	Status string `json:"status,omitempty"`
}

// BatchExportParams configures [BatchesService.Export].
type BatchExportParams struct {
	// Status filters exported items: "all" (default), "completed", or "failed".
	Status string
	// Mode is "auto" (default: inline <=100 items, auto fallback to async >100)
	// or "async" (always use gzipped GCS export parts).
	Mode string
	// PollInterval overrides the wait between async export status polls (default 2s).
	PollInterval time.Duration
	// MaxWait overrides the total wait for an async export to finish (default 120s).
	MaxWait time.Duration
}

// CreateExport starts (or reuses an existing) async gzipped GCS export job for
// a finished non-ZDR batch.
func (s *BatchesService) CreateExport(ctx context.Context, id string, req *CreateBatchExportRequest, opts ...RequestOption) (*BatchExportResponse, error) {
	if err := requireID("batch", id); err != nil {
		return nil, err
	}
	body := req
	if body == nil {
		body = &CreateBatchExportRequest{}
	}
	var out BatchExportResponse
	if err := s.c.Do(ctx, http.MethodPost, "/v1/batches/"+pathEscape(id)+"/exports", body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetExport fetches an async batch export job and freshly minted 15-minute V4
// signed download URLs once the export status is "ready".
func (s *BatchesService) GetExport(ctx context.Context, batchID, exportID string, opts ...RequestOption) (*BatchExportResponse, error) {
	if err := requireID("batch", batchID); err != nil {
		return nil, err
	}
	if err := requireID("export", exportID); err != nil {
		return nil, err
	}
	var out BatchExportResponse
	path := "/v1/batches/" + pathEscape(batchID) + "/exports/" + pathEscape(exportID)
	if err := s.c.Do(ctx, http.MethodGet, path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Export downloads all matching items of a batch as newline-delimited JSON.
// Batches up to 100 items stream inline; larger batches automatically switch to
// mode=async, poll until ready, download each .ndjson.gz part from Google Cloud
// Storage without forwarding the Gainflow Authorization header, verify SHA-256,
// and decompress.
func (s *BatchesService) Export(ctx context.Context, id string, params *BatchExportParams, opts ...RequestOption) (string, error) {
	if err := requireID("batch", id); err != nil {
		return "", err
	}
	var status, mode string
	pollEvery := defaultExportPollEvery
	maxWait := defaultExportMaxWait
	if params != nil {
		status = strings.TrimSpace(params.Status)
		mode = strings.TrimSpace(params.Mode)
		if params.PollInterval > 0 {
			pollEvery = params.PollInterval
		}
		if params.MaxWait > 0 {
			maxWait = params.MaxWait
		}
	}

	buildExportPath := func(m string) string {
		q := url.Values{}
		if status != "" {
			q.Set("status", status)
		}
		if m != "" {
			q.Set("mode", m)
		}
		return withQuery("/v1/batches/"+pathEscape(id)+"/export", q)
	}

	data, contentType, err := s.c.sendWithContentType(ctx, http.MethodGet, buildExportPath(mode), acceptBatchExport, nil, opts)
	if err != nil {
		var apiErr *Error
		if mode != "async" && errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest &&
			apiErr.Code == CodeValidationError && strings.Contains(apiErr.Detail, "mode=async") {
			data, contentType, err = s.c.sendWithContentType(ctx, http.MethodGet, buildExportPath("async"), acceptJSON, nil, opts)
		}
		if err != nil {
			return "", err
		}
	}

	if !strings.Contains(strings.ToLower(contentType), "application/json") {
		return string(data), nil
	}

	var manifest BatchExportResponse
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", fmt.Errorf("gainflow: decode batch export manifest: %w", err)
	}

	deadline := time.Now().Add(maxWait)
	for manifest.Status == "queued" || manifest.Status == "running" {
		if time.Now().After(deadline) {
			return "", fmt.Errorf("gainflow: batch export %s timed out", manifest.ExportID)
		}
		statusURL, err := validateExportStatusURL(manifest.StatusURL)
		if err != nil {
			return "", err
		}
		if err := s.c.sleep(ctx, pollEvery); err != nil {
			return "", err
		}
		var next BatchExportResponse
		if err := s.c.Do(ctx, http.MethodGet, statusURL, nil, &next, opts...); err != nil {
			return "", err
		}
		manifest = next
	}

	if manifest.Status != "ready" {
		return "", fmt.Errorf("gainflow: batch export %s ended with status %q (%s)", manifest.ExportID, manifest.Status, manifest.Error)
	}

	var combined strings.Builder
	for _, part := range manifest.Files {
		chunk, err := s.downloadExportPart(ctx, part)
		if err != nil {
			return "", err
		}
		combined.WriteString(chunk)
	}
	return combined.String(), nil
}

func validateSignedExportURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || !strings.EqualFold(parsed.Hostname(), trustedBatchExportHost) {
		return fmt.Errorf("gainflow: refusing untrusted batch export download host: %q", rawURL)
	}
	return nil
}

func validateExportStatusURL(raw string) (string, error) {
	if !strings.HasPrefix(raw, "/v1/batches/") || strings.HasPrefix(raw, "//") {
		return "", fmt.Errorf("gainflow: refusing untrusted batch export status_url: %q", raw)
	}
	return raw, nil
}

// downloadExportPart fetches a signed GCS object without any Gainflow
// Authorization header, refuses HTTP redirects, verifies SHA-256, and gunzips.
func (s *BatchesService) downloadExportPart(ctx context.Context, part BatchExportFile) (string, error) {
	if err := validateSignedExportURL(part.DownloadURL); err != nil {
		return "", err
	}
	dlClient := &http.Client{
		Timeout:   s.c.httpClient.Timeout,
		Transport: s.c.httpClient.Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, part.DownloadURL, nil)
	if err != nil {
		return "", fmt.Errorf("gainflow: build export part request: %w", err)
	}
	resp, err := dlClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("gainflow: download export part %d: %w", part.Part, err)
	}
	gzBytes, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if readErr != nil {
		return "", fmt.Errorf("gainflow: read export part %d: %w", part.Part, readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gainflow: download export part %d failed (HTTP %d)", part.Part, resp.StatusCode)
	}
	return verifyAndDecompressExportPart(gzBytes, part.SHA256, part.Part)
}

func verifyAndDecompressExportPart(gzBytes []byte, expectedSHA string, partNum int) (string, error) {
	sum := sha256.Sum256(gzBytes)
	actualSHA := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actualSHA, expectedSHA) {
		return "", fmt.Errorf("gainflow: SHA-256 mismatch on batch export part %d", partNum)
	}
	gr, err := gzip.NewReader(bytes.NewReader(gzBytes))
	if err != nil {
		return "", fmt.Errorf("gainflow: open gzip export part %d: %w", partNum, err)
	}
	defer func() { _ = gr.Close() }()
	raw, err := io.ReadAll(gr)
	if err != nil {
		return "", fmt.Errorf("gainflow: decompress export part %d: %w", partNum, err)
	}
	return string(raw), nil
}
