package gainflow

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func gzipNDJSON(t *testing.T, ndjson string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write([]byte(ndjson)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	sum := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(sum[:])
}

func TestBatchesExportAsyncFallbackAndVerification(t *testing.T) {
	ndjson := "{\"item_index\":0,\"url\":\"https://gainflow.ai/pricing\",\"status\":\"completed\"}\n"
	gzBytes, sha := gzipNDJSON(t, ndjson)
	signedURL := "https://storage.googleapis.com/gf-scrape-cache-prod/batch-exports/a/b/n/part-0001.ndjson.gz?X-Goog-Signature=sig"

	var gcsSawAuth bool
	var gcsFetched bool
	var seenPaths []string

	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "storage.googleapis.com" {
				gcsFetched = true
				gcsSawAuth = r.Header.Get("Authorization") != ""
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/gzip"}},
					Body:       io.NopCloser(bytes.NewReader(gzBytes)),
				}, nil
			}
			seenPaths = append(seenPaths, r.URL.RequestURI())
			switch r.URL.RequestURI() {
			case "/v1/batches/b-1/export":
				body, _ := json.Marshal(map[string]any{
					"status": 400,
					"code":   "VALIDATION_ERROR",
					"detail": "Inline NDJSON export supports up to 100 items. Pass mode=async.",
				})
				return &http.Response{
					StatusCode: http.StatusBadRequest,
					Header:     http.Header{"Content-Type": []string{"application/problem+json"}},
					Body:       io.NopCloser(bytes.NewReader(body)),
				}, nil
			case "/v1/batches/b-1/export?mode=async":
				body, _ := json.Marshal(map[string]any{
					"mode":          "async",
					"export_id":     "exp-1",
					"batch_id":      "b-1",
					"status":        "queued",
					"status_filter": "all",
					"format":        "ndjson.gz",
					"status_url":    "/v1/batches/b-1/exports/exp-1",
					"created_at":    time.Now().UTC().Format(time.RFC3339),
				})
				return &http.Response{
					StatusCode: http.StatusAccepted,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewReader(body)),
				}, nil
			case "/v1/batches/b-1/exports/exp-1":
				body, _ := json.Marshal(map[string]any{
					"mode":          "async",
					"export_id":     "exp-1",
					"batch_id":      "b-1",
					"status":        "ready",
					"status_filter": "all",
					"format":        "ndjson.gz",
					"total_items":   1,
					"total_bytes":   len(gzBytes),
					"part_count":    1,
					"status_url":    "/v1/batches/b-1/exports/exp-1",
					"created_at":    time.Now().UTC().Format(time.RFC3339),
					"files": []map[string]any{{
						"part":         1,
						"items":        1,
						"bytes":        len(gzBytes),
						"sha256":       sha,
						"download_url": signedURL,
					}},
				})
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewReader(body)),
				}, nil
			default:
				t.Fatalf("unexpected request: %s", r.URL.String())
				return nil, nil
			}
		}),
	}

	c, err := NewClient(
		WithAPIKey("gf_live_go_secret"),
		WithBaseURL("https://api.gainflow.ai"),
		WithHTTPClient(httpClient),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.sleep = func(context.Context, time.Duration) error { return nil }

	got, err := c.Batches.Export(context.Background(), "b-1", &BatchExportParams{PollInterval: time.Millisecond})
	if err != nil {
		t.Fatalf("Batches.Export: %v", err)
	}
	if got != ndjson {
		t.Fatalf("got %q, want %q", got, ndjson)
	}
	if !gcsFetched {
		t.Fatal("expected signed GCS URL download")
	}
	if gcsSawAuth {
		t.Fatal("Authorization header leaked to GCS signed URL")
	}
	if len(seenPaths) != 3 || seenPaths[0] != "/v1/batches/b-1/export" || seenPaths[1] != "/v1/batches/b-1/export?mode=async" {
		t.Fatalf("unexpected paths: %v", seenPaths)
	}
}

func TestBatchesExportSecurityGuards(t *testing.T) {
	if err := validateSignedExportURL("https://evil.example.com/part.ndjson.gz"); err == nil {
		t.Fatal("expected error on untrusted download host")
	}
	if err := validateSignedExportURL("http://storage.googleapis.com/part.ndjson.gz"); err == nil {
		t.Fatal("expected error on non-HTTPS download URL")
	}
	if _, err := validateExportStatusURL("https://evil.example.com/steal"); err == nil {
		t.Fatal("expected error on absolute status_url")
	}
	if _, err := validateExportStatusURL("//evil.example.com/steal"); err == nil {
		t.Fatal("expected error on protocol-relative status_url")
	}
	gzBytes, _ := gzipNDJSON(t, "{}\n")
	if _, err := verifyAndDecompressExportPart(gzBytes, strings.Repeat("0", 64), 1); err == nil {
		t.Fatal("expected error on SHA-256 mismatch")
	}
}
