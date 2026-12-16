package dotslug

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// APIError is returned for any non-2xx API response.
//
// 401 codes: api_key_required, invalid_api_key, api_keys_unavailable.
// 402 codes: quota_exceeded, batch_upgrade_required,
// deep_social_upgrade_required, db_unavailable.
// 429 code: rate_limit_exceeded.
// 400/413/500 codes: invalid_request, invalid_json, invalid_name,
// batch_limit_exceeded, payload_too_large, internal_error.
type APIError struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// Code is the machine-readable error code ("" when the body was not a
	// Dotslug JSON error).
	Code string
	// Message is the human-readable message, or the first 200 characters of
	// a non-JSON body.
	Message string
	// AgentHint is guidance intended for AI agents and automation.
	AgentHint string
	// UpgradeURL points to pricing when credits are needed.
	UpgradeURL string
	// AccountURL points to API key management.
	AccountURL string
	// Remaining units, when reported.
	Remaining *int
	// RequestedUnits the rejected request would have cost, when reported.
	RequestedUnits *int
	// RecommendedPack is starter_pack, builder_pack or scale_pack, when suggested.
	RecommendedPack *string
	// RetryAfter is the Retry-After delay on 429 responses (0 when absent).
	RetryAfter time.Duration
	// Usage holds quota metadata from response headers, when present.
	Usage *Usage
	// Body is the raw response body.
	Body string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "dotslug: HTTP %d", e.StatusCode)
	if e.Code != "" {
		b.WriteString(" ")
		b.WriteString(e.Code)
	}
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	return b.String()
}

// IsAuthError reports whether err is a 401 authentication error.
func IsAuthError(err error) bool { return hasStatus(err, http.StatusUnauthorized) }

// IsInsufficientCredits reports whether err is a 402 error (quota exhausted
// or a feature that needs prepaid credits).
func IsInsufficientCredits(err error) bool { return hasStatus(err, http.StatusPaymentRequired) }

// IsRateLimited reports whether err is a 429 rate limit error. Inspect
// (*APIError).RetryAfter for the suggested delay.
func IsRateLimited(err error) bool { return hasStatus(err, http.StatusTooManyRequests) }

func hasStatus(err error, status int) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == status
}

type errorEnvelope struct {
	Error *struct {
		Code            string  `json:"code"`
		Message         string  `json:"message"`
		Remaining       *int    `json:"remaining"`
		RequestedUnits  *int    `json:"requestedUnits"`
		UpgradeURL      string  `json:"upgradeUrl"`
		AccountURL      string  `json:"accountUrl"`
		RecommendedPack *string `json:"recommendedPack"`
		AgentHint       string  `json:"agentHint"`
	} `json:"error"`
}

func newAPIError(resp *http.Response, raw []byte, usage *Usage) *APIError {
	e := &APIError{StatusCode: resp.StatusCode, Body: string(raw), Usage: usage}
	if ra := headerInt(resp.Header, "Retry-After"); ra != nil && *ra >= 0 {
		e.RetryAfter = time.Duration(*ra) * time.Second
	}
	var env errorEnvelope
	if err := json.Unmarshal(raw, &env); err == nil && env.Error != nil && (env.Error.Code != "" || env.Error.Message != "") {
		e.Code = env.Error.Code
		e.Message = env.Error.Message
		e.Remaining = env.Error.Remaining
		e.RequestedUnits = env.Error.RequestedUnits
		e.UpgradeURL = env.Error.UpgradeURL
		e.AccountURL = env.Error.AccountURL
		e.RecommendedPack = env.Error.RecommendedPack
		e.AgentHint = env.Error.AgentHint
		return e
	}
	e.Message = truncate(strings.TrimSpace(string(raw)), 200)
	if e.Message == "" {
		e.Message = http.StatusText(resp.StatusCode)
	}
	return e
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}
