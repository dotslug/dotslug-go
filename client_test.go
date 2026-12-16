package dotslug

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func nameResult(name string) map[string]any {
	return map[string]any{
		"query":        name,
		"slug":         name,
		"requestedTld": nil,
		"domains": []any{
			map[string]any{
				"domain": name + ".com", "tld": "com", "status": "available", "method": "rdap",
				"cached": false, "checkedAt": "2026-01-02T03:04:05.678Z", "latencyMs": 120,
				"registrars": []any{
					map[string]any{"registrar": "cloudflare", "registrarName": "Cloudflare", "tld": "com", "firstYearUsd": 10.44, "renewalUsd": 10.44, "currency": "USD", "atCost": true, "buyUrl": "https://example.com/cf"},
					map[string]any{"registrar": "porkbun", "registrarName": "Porkbun", "tld": "com", "firstYearUsd": 9.73, "renewalUsd": 11.08, "currency": "USD", "atCost": false, "buyUrl": "https://example.com/pb"},
				},
				"cheapestFirstYear": nil, "cheapestRenewal": nil, "vaneformSlug": nil, "vaneformUrl": nil,
			},
			map[string]any{
				"domain": name + ".ai", "tld": "ai", "status": "uncertain", "method": "whois",
				"cached": true, "checkedAt": "2026-01-02T03:04:05Z", "latencyMs": 900,
				"registrars": []any{}, "cheapestFirstYear": nil, "cheapestRenewal": nil,
				"vaneformSlug": nil, "vaneformUrl": nil, "reason": "timeout",
			},
		},
		"handles": []any{
			map[string]any{"platform": "github", "platformLabel": "GitHub", "category": "dev", "tier": "direct", "handle": name, "status": "taken", "profileUrl": "https://github.com/" + name, "method": "http", "cached": false, "checkedAt": "2026-01-02T03:04:05Z", "latencyMs": 50},
			map[string]any{"platform": "npm", "platformLabel": "npm", "handle": name, "status": "available", "profileUrl": "https://www.npmjs.com/~" + name, "method": "registry", "cached": false, "checkedAt": "2026-01-02T03:04:05Z", "latencyMs": 40},
		},
		"summary":    map[string]any{"availableDomains": 1, "takenDomains": 0, "uncertainDomains": 1, "availableHandles": 1, "takenHandles": 1, "uncertainHandles": 0},
		"checkedAt":  "2026-01-02T03:04:05Z",
		"durationMs": 950,
		"meta":       map[string]any{"tldPreset": "core", "unitsCharged": 1},
	}
}

type recorded struct {
	header http.Header
	body   map[string]any
}

func newServer(t *testing.T, handler func(w http.ResponseWriter, body map[string]any)) (*httptest.Server, *[]recorded) {
	t.Helper()
	var mu sync.Mutex
	reqs := []recorded{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/check" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("bad request json: %v", err)
		}
		mu.Lock()
		reqs = append(reqs, recorded{header: r.Header.Clone(), body: body})
		mu.Unlock()
		handler(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, &reqs
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestCheckSingle(t *testing.T) {
	srv, reqs := newServer(t, func(w http.ResponseWriter, body map[string]any) {
		w.Header().Set("X-Dotslug-Remaining", "14")
		w.Header().Set("X-Dotslug-Plan", "anonymous")
		w.Header().Set("X-Dotslug-Units-Charged", "1")
		w.Header().Set("X-Dotslug-Warning", "low balance")
		writeJSON(w, 200, nameResult(body["name"].(string)))
	})
	c := NewClient(WithBaseURL(srv.URL+"/"), WithAPIKey("dsl_live_test"))
	res, err := c.Check(context.Background(), "launchgrid", &CheckOptions{
		TLDs:         []string{"com", "ai"},
		Handles:      []HandlePlatform{HandleGitHub, HandleNPM},
		TldPreset:    TldPresetCore,
		ForceRefresh: Bool(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	got := (*reqs)[0]
	if h := got.header.Get("Authorization"); h != "Bearer dsl_live_test" {
		t.Errorf("Authorization = %q", h)
	}
	if ua := got.header.Get("User-Agent"); ua != "dotslug-go/"+Version {
		t.Errorf("User-Agent = %q", ua)
	}
	if got.body["name"] != "launchgrid" || got.body["tldPreset"] != "core" {
		t.Errorf("body = %v", got.body)
	}
	if v, ok := got.body["forceRefresh"]; !ok || v != false {
		t.Errorf("forceRefresh false not sent: %v", got.body)
	}
	if _, ok := got.body["deepSocial"]; ok {
		t.Errorf("unset deepSocial was sent")
	}
	if res.Slug != "launchgrid" || len(res.Domains) != 2 || len(res.Handles) != 2 {
		t.Fatalf("decoded = %+v", res)
	}
	if res.RequestedTLD != nil {
		t.Errorf("requestedTld should be nil")
	}
	if res.Domains[0].CheckedAt.IsZero() || res.Domains[0].Registrars[1].Registrar != RegistrarPorkbun {
		t.Errorf("domain decode = %+v", res.Domains[0])
	}
	if res.Handles[0].Category != HandleCategoryDev || res.Handles[0].Tier != HandleTierDirect {
		t.Errorf("handle decode = %+v", res.Handles[0])
	}
	if res.Meta == nil || res.Meta.UnitsCharged == nil || *res.Meta.UnitsCharged != 1 {
		t.Errorf("meta = %+v", res.Meta)
	}
	u := res.Usage
	if u == nil || *u.Remaining != 14 || *u.Plan != "anonymous" || *u.UnitsCharged != 1 || *u.Warning != "low balance" {
		t.Errorf("usage = %+v", u)
	}
	if n := len(res.AvailableDomains()); n != 1 {
		t.Errorf("AvailableDomains = %d", n)
	}
	if d := res.UncertainDomains(); len(d) != 1 || d[0].Status != StatusUncertain || d[0].Reason != "timeout" {
		t.Errorf("UncertainDomains = %+v", d)
	}
	if h := res.AvailableHandles(); len(h) != 1 || h[0].Platform != HandleNPM {
		t.Errorf("AvailableHandles = %+v", h)
	}
	if h := res.TakenHandles(); len(h) != 1 || h[0].Platform != HandleGitHub {
		t.Errorf("TakenHandles = %+v", h)
	}
}

func TestAnonymousAndSkipHandles(t *testing.T) {
	t.Setenv("DOTSLUG_API_KEY", "dsl_live_env")
	srv, reqs := newServer(t, func(w http.ResponseWriter, body map[string]any) {
		writeJSON(w, 200, nameResult("a"))
	})
	c := NewClient(WithBaseURL(srv.URL), WithAPIKey(""), WithUserAgent("custom/1"))
	res, err := c.Check(context.Background(), "a", &CheckOptions{Handles: []HandlePlatform{}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Usage != nil {
		t.Errorf("usage without headers = %+v", res.Usage)
	}
	got := (*reqs)[0]
	if h := got.header.Get("Authorization"); h != "" {
		t.Errorf("anonymous sent Authorization %q", h)
	}
	if ua := got.header.Get("User-Agent"); ua != "custom/1" {
		t.Errorf("User-Agent = %q", ua)
	}
	h, ok := got.body["handles"].([]any)
	if !ok || len(h) != 0 {
		t.Errorf("handles: [] not sent: %v", got.body)
	}

	envClient := NewClient(WithBaseURL(srv.URL))
	if _, err := envClient.Check(context.Background(), "a", nil); err != nil {
		t.Fatal(err)
	}
	if h := (*reqs)[1].header.Get("Authorization"); h != "Bearer dsl_live_env" {
		t.Errorf("env key Authorization = %q", h)
	}
	if _, ok := (*reqs)[1].body["handles"]; ok {
		t.Errorf("nil handles was sent")
	}
}

func TestCheckBatch(t *testing.T) {
	srv, reqs := newServer(t, func(w http.ResponseWriter, body map[string]any) {
		names := body["names"].([]any)
		results := []any{}
		for _, n := range names {
			results = append(results, nameResult(n.(string)))
		}
		w.Header().Set("X-Dotslug-Units-Charged", fmt.Sprint(len(names)))
		writeJSON(w, 200, map[string]any{"results": results, "count": len(names), "durationMs": 1200})
	})
	c := NewClient(WithBaseURL(srv.URL), WithAPIKey(""))
	res, err := c.CheckBatch(context.Background(), []string{"a", "b", "c"}, &CheckOptions{HandlePreset: HandlePresetDev})
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 3 || len(res.Results) != 3 || res.Results[2].Query != "c" {
		t.Fatalf("batch = %+v", res)
	}
	if res.Usage == nil || *res.Usage.UnitsCharged != 3 {
		t.Errorf("usage = %+v", res.Usage)
	}
	if (*reqs)[0].body["handlePreset"] != "dev" {
		t.Errorf("body = %v", (*reqs)[0].body)
	}
	if _, err := c.CheckBatch(context.Background(), make([]string, 51), nil); err == nil {
		t.Error("expected error for 51 names")
	}
	if _, err := c.CheckBatch(context.Background(), nil, nil); err == nil {
		t.Error("expected error for empty batch")
	}
	if _, err := c.Check(context.Background(), " ", nil); err == nil {
		t.Error("expected error for empty name")
	}
}

func TestCheckAllChunks(t *testing.T) {
	handler := func(w http.ResponseWriter, body map[string]any) {
		names := body["names"].([]any)
		results := []any{}
		for _, n := range names {
			results = append(results, nameResult(n.(string)))
		}
		w.Header().Set("X-Dotslug-Units-Charged", fmt.Sprint(len(names)))
		w.Header().Set("X-Dotslug-Remaining", "100")
		writeJSON(w, 200, map[string]any{"results": results, "count": len(names), "durationMs": 10})
	}
	names := make([]string, 120)
	for i := range names {
		names[i] = fmt.Sprintf("n%03d", i)
	}

	srv, reqs := newServer(t, handler)
	c := NewClient(WithBaseURL(srv.URL), WithAPIKey("k"))
	res, err := c.CheckAll(context.Background(), names, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 3 {
		t.Fatalf("requests = %d, want 3", len(*reqs))
	}
	sizes := []int{}
	for _, r := range *reqs {
		sizes = append(sizes, len(r.body["names"].([]any)))
	}
	if fmt.Sprint(sizes) != "[50 50 20]" {
		t.Errorf("chunk sizes = %v", sizes)
	}

	srvDeep, reqsDeep := newServer(t, handler)
	cDeep := NewClient(WithBaseURL(srvDeep.URL), WithAPIKey("k"))
	if _, err := cDeep.CheckAll(context.Background(), names[:12], &CheckOptions{
		Handles: []HandlePlatform{HandleInstagram},
	}); err != nil {
		t.Fatal(err)
	}
	if len(*reqsDeep) != 2 || len((*reqsDeep)[0].body["names"].([]any)) != 10 || len((*reqsDeep)[1].body["names"].([]any)) != 2 {
		t.Errorf("deep handle chunking failed: got %d requests", len(*reqsDeep))
	}
	if res.Count != 120 || len(res.Results) != 120 || res.Results[119].Query != "n119" || res.Results[0].Query != "n000" {
		t.Errorf("merged count=%d len=%d", res.Count, len(res.Results))
	}
	if res.DurationMs != 30 || res.Usage == nil || *res.Usage.UnitsCharged != 120 || *res.Usage.Remaining != 100 {
		t.Errorf("merged usage = %+v duration=%v", res.Usage, res.DurationMs)
	}

	srv2, reqs2 := newServer(t, handler)
	c2 := NewClient(WithBaseURL(srv2.URL), WithAPIKey("k"))
	if _, err := c2.CheckAll(context.Background(), names[:25], &CheckOptions{DeepSocial: Bool(true)}); err != nil {
		t.Fatal(err)
	}
	if len(*reqs2) != 3 || len((*reqs2)[2].body["names"].([]any)) != 5 {
		t.Errorf("deep social chunks = %d", len(*reqs2))
	}
	if (*reqs2)[0].body["deepSocial"] != true {
		t.Errorf("deepSocial not sent")
	}
}

func TestCheckAllPreservesHighestRefundStatus(t *testing.T) {
	statuses := []string{"refund_uncertain", "debit_uncertain", "open", ""}
	callIdx := 0
	srv, _ := newServer(t, func(w http.ResponseWriter, body map[string]any) {
		names := body["names"].([]any)
		results := []any{}
		for _, n := range names {
			results = append(results, nameResult(n.(string)))
		}
		if s := statuses[callIdx]; s != "" {
			w.Header().Set("X-Dotslug-Refund-Status", s)
		}
		callIdx++
		w.Header().Set("X-Dotslug-Units-Charged", fmt.Sprint(len(names)))
		writeJSON(w, 200, map[string]any{"results": results, "count": len(names), "durationMs": 5})
	})

	names := make([]string, 160)
	for i := range names {
		names[i] = fmt.Sprintf("n%03d", i)
	}
	c := NewClient(WithBaseURL(srv.URL), WithAPIKey("k"))
	res, err := c.CheckAll(context.Background(), names, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Usage == nil || res.Usage.RefundStatus == nil || *res.Usage.RefundStatus != "debit_uncertain" {
		t.Fatalf("RefundStatus = %v, want debit_uncertain", res.Usage)
	}
}

func structuredError(code string) map[string]any {
	return map[string]any{"error": map[string]any{
		"code": code, "message": "msg " + code, "remaining": 0, "requestedUnits": 3,
		"upgradeUrl": "https://dotslug.com/pricing", "accountUrl": "https://dotslug.com/account",
		"recommendedPack": "starter_pack", "agentHint": "hint " + code,
	}}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		headers map[string]string
		check   func(t *testing.T, err error, e *APIError)
	}{
		{"401", 401, mustJSON(structuredError("invalid_api_key")), nil, func(t *testing.T, err error, e *APIError) {
			if !IsAuthError(err) || IsInsufficientCredits(err) || IsRateLimited(err) {
				t.Error("helpers wrong for 401")
			}
			if e.Code != "invalid_api_key" || e.AgentHint != "hint invalid_api_key" || e.AccountURL != "https://dotslug.com/account" {
				t.Errorf("401 = %+v", e)
			}
		}},
		{"402", 402, mustJSON(structuredError("quota_exceeded")), map[string]string{"X-Dotslug-Remaining": "0", "X-Dotslug-Plan": "free"}, func(t *testing.T, err error, e *APIError) {
			if !IsInsufficientCredits(err) {
				t.Error("IsInsufficientCredits false")
			}
			if e.Remaining == nil || *e.Remaining != 0 || e.RequestedUnits == nil || *e.RequestedUnits != 3 {
				t.Errorf("402 units = %+v", e)
			}
			if e.RecommendedPack == nil || *e.RecommendedPack != "starter_pack" || e.UpgradeURL != "https://dotslug.com/pricing" {
				t.Errorf("402 pack = %+v", e)
			}
			if e.Usage == nil || *e.Usage.Plan != "free" {
				t.Errorf("402 usage = %+v", e.Usage)
			}
		}},
		{"429", 429, mustJSON(structuredError("rate_limit_exceeded")), map[string]string{"Retry-After": "42"}, func(t *testing.T, err error, e *APIError) {
			if !IsRateLimited(err) || e.RetryAfter != 42*time.Second {
				t.Errorf("429 = %+v", e)
			}
		}},
		{"400", 400, `{"error":{"code":"invalid_name","message":"Name is invalid"}}`, nil, func(t *testing.T, err error, e *APIError) {
			if e.Code != "invalid_name" || e.Message != "Name is invalid" || e.Remaining != nil || e.RecommendedPack != nil {
				t.Errorf("400 = %+v", e)
			}
			if IsAuthError(err) || IsInsufficientCredits(err) || IsRateLimited(err) {
				t.Error("helpers true for 400")
			}
			if !strings.Contains(err.Error(), "HTTP 400 invalid_name: Name is invalid") {
				t.Errorf("Error() = %q", err.Error())
			}
		}},
		{"non-json", 502, "<html>" + strings.Repeat("x", 300) + "</html>", nil, func(t *testing.T, err error, e *APIError) {
			if e.Code != "" || len(e.Message) != 200 || !strings.HasPrefix(e.Message, "<html>") {
				t.Errorf("non-JSON message len=%d %q", len(e.Message), e.Message)
			}
			if !strings.HasSuffix(e.Body, "</html>") {
				t.Errorf("raw body not kept")
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newServer(t, func(w http.ResponseWriter, _ map[string]any) {
				for k, v := range tc.headers {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})
			c := NewClient(WithBaseURL(srv.URL), WithAPIKey(""))
			_, err := c.Check(context.Background(), "x", nil)
			wrapped := fmt.Errorf("wrapped: %w", err)
			var e *APIError
			if !errors.As(wrapped, &e) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if e.StatusCode != tc.status {
				t.Errorf("status = %d", e.StatusCode)
			}
			tc.check(t, wrapped, e)
		})
	}
}

func TestTimeout(t *testing.T) {
	srv, _ := newServer(t, func(w http.ResponseWriter, _ map[string]any) {
		time.Sleep(200 * time.Millisecond)
		writeJSON(w, 200, nameResult("a"))
	})
	c := NewClient(WithBaseURL(srv.URL), WithAPIKey(""), WithTimeout(20*time.Millisecond), WithHTTPClient(srv.Client()))
	if _, err := c.Check(context.Background(), "a", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want deadline exceeded", err)
	}
}

func TestThreeYearHelpers(t *testing.T) {
	q := RegistrarPriceQuote{FirstYearUSD: 9.73, RenewalUSD: 11.08}
	if got := q.ThreeYearTotalUSD(); got != 31.89 {
		t.Errorf("ThreeYearTotalUSD = %v", got)
	}
	d := DomainAvailabilityResult{Registrars: []RegistrarPriceQuote{
		{Registrar: RegistrarPorkbun, FirstYearUSD: 9.73, RenewalUSD: 11.08},     // 31.89
		{Registrar: RegistrarCloudflare, FirstYearUSD: 10.44, RenewalUSD: 10.44}, // 31.32
		{Registrar: RegistrarNamecheap, FirstYearUSD: 6.49, RenewalUSD: 16.88},   // 40.25
	}}
	if best := d.BestThreeYearQuote(); best == nil || best.Registrar != RegistrarCloudflare {
		t.Errorf("best = %+v", best)
	}
	tie := DomainAvailabilityResult{Registrars: []RegistrarPriceQuote{
		{Registrar: RegistrarDynadot, FirstYearUSD: 10, RenewalUSD: 10},
		{Registrar: RegistrarSpaceship, FirstYearUSD: 12, RenewalUSD: 9},
		{Registrar: RegistrarCloudflare, FirstYearUSD: 12, RenewalUSD: 9, AtCost: true},
	}}
	if best := tie.BestThreeYearQuote(); best == nil || best.Registrar != RegistrarCloudflare {
		t.Errorf("tie best = %+v", best)
	}
	if (DomainAvailabilityResult{}).BestThreeYearQuote() != nil {
		t.Error("empty registrars should return nil")
	}
	if len(AllHandlePlatforms) != 30 {
		t.Errorf("AllHandlePlatforms = %d", len(AllHandlePlatforms))
	}
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
