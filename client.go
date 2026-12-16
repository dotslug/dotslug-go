package dotslug

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Version is the SDK version, sent in the default User-Agent.
const Version = "0.1.0"

// DefaultBaseURL is the production API origin.
const DefaultBaseURL = "https://dotslug.com"

// DefaultTimeout bounds each request unless overridden with WithTimeout.
const DefaultTimeout = 60 * time.Second

// MaxBatchSize is the largest number of names accepted in one batch request
// (prepaid packs). Anonymous callers are limited to 3 and free keys to 5.
const MaxBatchSize = 50

// MaxDeepSocialBatchSize is the batch limit when DeepSocial is enabled.
const MaxDeepSocialBatchSize = 10

const checkPath = "/api/v1/check"

// maxResponseBytes caps how much of a response body is read.
const maxResponseBytes = 32 << 20

// Client calls the Dotslug API. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	userAgent  string
	timeout    time.Duration
}

// Option configures a Client.
type Option func(*Client)

// WithAPIKey sets the API key (dsl_live_...). An empty string forces
// anonymous access even when DOTSLUG_API_KEY is set.
func WithAPIKey(key string) Option {
	return func(c *Client) { c.apiKey = key }
}

// WithBaseURL overrides the API origin (default https://dotslug.com).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient sets the underlying *http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithUserAgent overrides the User-Agent header (default dotslug-go/<Version>).
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// WithTimeout sets the per-request timeout. Zero disables the SDK timeout and
// leaves deadlines to the context and the HTTP client.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

// NewClient returns a Client. The API key defaults to the DOTSLUG_API_KEY
// environment variable; without a key the client runs anonymously.
func NewClient(opts ...Option) *Client {
	c := &Client{
		apiKey:     os.Getenv("DOTSLUG_API_KEY"),
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{},
		userAgent:  "dotslug-go/" + Version,
		timeout:    DefaultTimeout,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{}
	}
	return c
}

// Check checks one name (a slug or an explicit domain such as
// "launchgrid.ai") across domains and handle platforms.
func (c *Client) Check(ctx context.Context, name string, opts *CheckOptions) (*NameCheckResponse, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("dotslug: name is required")
	}
	body := requestBody(opts)
	body["name"] = name
	var out NameCheckResponse
	usage, err := c.post(ctx, body, &out)
	if err != nil {
		return nil, err
	}
	out.Usage = usage
	return &out, nil
}

// CheckBatch checks up to MaxBatchSize names in one request. Plan limits
// apply: anonymous <= 3, free key <= 5, prepaid <= 50 (<= 10 with DeepSocial).
func (c *Client) CheckBatch(ctx context.Context, names []string, opts *CheckOptions) (*BatchCheckResponse, error) {
	if len(names) == 0 {
		return nil, errors.New("dotslug: at least one name is required")
	}
	if len(names) > MaxBatchSize {
		return nil, fmt.Errorf("dotslug: batch of %d names exceeds %d; use CheckAll to chunk", len(names), MaxBatchSize)
	}
	body := requestBody(opts)
	body["names"] = names
	var out BatchCheckResponse
	usage, err := c.post(ctx, body, &out)
	if err != nil {
		return nil, err
	}
	out.Usage = usage
	return &out, nil
}

// CheckAll checks any number of names by splitting them into sequential
// batches of MaxBatchSize (MaxDeepSocialBatchSize when DeepSocial is
// enabled) and merging the results in input order. It stops at the first
// error and returns it.
func (c *Client) CheckAll(ctx context.Context, names []string, opts *CheckOptions) (*BatchCheckResponse, error) {
	if len(names) == 0 {
		return nil, errors.New("dotslug: at least one name is required")
	}
	size := MaxBatchSize
	if hasDeepSocialTargets(opts) {
		size = MaxDeepSocialBatchSize
	}
	merged := &BatchCheckResponse{Results: make([]NameCheckResponse, 0, len(names))}
	var charged *int
	var refundStatus *string
	for start := 0; start < len(names); start += size {
		end := start + size
		if end > len(names) {
			end = len(names)
		}
		res, err := c.CheckBatch(ctx, names[start:end], opts)
		if err != nil {
			return nil, err
		}
		merged.Results = append(merged.Results, res.Results...)
		merged.Count += res.Count
		merged.DurationMs += res.DurationMs
		if res.Usage != nil {
			u := *res.Usage
			if u.UnitsCharged != nil {
				total := *u.UnitsCharged
				if charged != nil {
					total += *charged
				}
				charged = &total
			}
			refundStatus = pickHigherRefundStatus(refundStatus, u.RefundStatus)
			u.UnitsCharged = charged
			u.RefundStatus = refundStatus
			merged.Usage = &u
		}
	}
	return merged, nil
}

func hasDeepSocialTargets(opts *CheckOptions) bool {
	if opts == nil {
		return false
	}
	if opts.DeepSocial != nil && *opts.DeepSocial {
		return true
	}
	for _, h := range opts.Handles {
		switch HandlePlatform(strings.ToLower(strings.TrimSpace(string(h)))) {
		case HandleProductHunt, HandleInstagram, HandleReddit, HandleLinkedIn:
			return true
		}
	}
	return false
}

func requestBody(opts *CheckOptions) map[string]any {
	body := map[string]any{}
	if opts == nil {
		return body
	}
	if len(opts.TLDs) > 0 {
		body["tlds"] = opts.TLDs
	}
	if opts.Handles != nil {
		body["handles"] = opts.Handles
	}
	if opts.TldPreset != "" {
		body["tldPreset"] = opts.TldPreset
	}
	if opts.HandlePreset != "" {
		body["handlePreset"] = opts.HandlePreset
	}
	if opts.DeepSocial != nil {
		body["deepSocial"] = *opts.DeepSocial
	}
	if opts.IncludeDomains != nil {
		body["includeDomains"] = *opts.IncludeDomains
	}
	if opts.IncludeHandles != nil {
		body["includeHandles"] = *opts.IncludeHandles
	}
	if opts.ForceRefresh != nil {
		body["forceRefresh"] = *opts.ForceRefresh
	}
	return body
}

func (c *Client) post(ctx context.Context, body map[string]any, out any) (*Usage, error) {
	if ctx == nil {
		return nil, errors.New("dotslug: nil context")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("dotslug: encode request: %w", err)
	}
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+checkPath, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("dotslug: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("dotslug: request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("dotslug: read response: %w", err)
	}
	usage := usageFromHeaders(resp.Header)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, newAPIError(resp, raw, usage)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, fmt.Errorf("dotslug: decode response (HTTP %d): %w", resp.StatusCode, err)
	}
	return usage, nil
}

func usageFromHeaders(h http.Header) *Usage {
	u := &Usage{
		Remaining:    headerInt(h, "X-Dotslug-Remaining"),
		Plan:         headerString(h, "X-Dotslug-Plan"),
		UnitsCharged: headerInt(h, "X-Dotslug-Units-Charged"),
		RefundStatus: headerString(h, "X-Dotslug-Refund-Status"),
		Warning:      headerString(h, "X-Dotslug-Warning"),
	}
	if u.Remaining == nil && u.Plan == nil && u.UnitsCharged == nil && u.RefundStatus == nil && u.Warning == nil {
		return nil
	}
	return u
}

func refundStatusSeverity(status string) int {
	switch status {
	case "debit_uncertain":
		return 3
	case "refund_uncertain":
		return 2
	case "open":
		return 1
	default:
		return 0
	}
}

func pickHigherRefundStatus(a, b *string) *string {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if refundStatusSeverity(*b) > refundStatusSeverity(*a) {
		return b
	}
	return a
}

func headerString(h http.Header, key string) *string {
	v := strings.TrimSpace(h.Get(key))
	if v == "" {
		return nil
	}
	return &v
}

func headerInt(h http.Header, key string) *int {
	v := strings.TrimSpace(h.Get(key))
	if v == "" {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil
	}
	return &n
}
