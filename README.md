# dotslug-go

[![Go Reference](https://pkg.go.dev/badge/github.com/dotslug/dotslug-go.svg)](https://pkg.go.dev/github.com/dotslug/dotslug-go)
[![CI](https://github.com/dotslug/dotslug-go/actions/workflows/ci.yml/badge.svg)](https://github.com/dotslug/dotslug-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Official Go SDK for the [Dotslug](https://dotslug.com) domain and username availability API.

One call checks a name across **30 curated TLDs** (plus any ICANN TLD) and **30 handle platforms**
(GitHub, npm, PyPI, X, Bluesky, Discord, YouTube, Hugging Face, crates.io and more), with
**3-state verdicts** (`available` / `taken` / `uncertain`) and neutral first-year, renewal and
3-year pricing from **7 registrars** with zero affiliate links.

- Pure standard library, zero dependencies, Go 1.21+
- `context.Context` on every call
- Fully typed responses, typed errors, quota metadata from response headers
- Works anonymously; an API key unlocks larger batches and more units

## Install

```sh
go get github.com/dotslug/dotslug-go@v0.1.0
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/dotslug/dotslug-go"
)

func main() {
	client := dotslug.NewClient() // reads DOTSLUG_API_KEY if set; anonymous otherwise

	res, err := client.Check(context.Background(), "launchgrid", &dotslug.CheckOptions{
		TLDs:    []string{"com", "ai", "dev"},
		Handles: []dotslug.HandlePlatform{dotslug.HandleGitHub, dotslug.HandleNPM, dotslug.HandleX},
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, d := range res.AvailableDomains() {
		if q := d.BestThreeYearQuote(); q != nil {
			fmt.Printf("%s: %s $%.2f first year, $%.2f over 3 years -> %s\n",
				d.Domain, q.RegistrarName, q.FirstYearUSD, q.ThreeYearTotalUSD(), q.BuyURL)
		}
	}
	for _, h := range res.AvailableHandles() {
		fmt.Printf("@%s is free on %s\n", h.Handle, h.PlatformLabel)
	}
	if res.Usage != nil && res.Usage.Remaining != nil {
		fmt.Println("units remaining:", *res.Usage.Remaining)
	}
}
```

## Options

```go
opts := &dotslug.CheckOptions{
	TldPreset:    dotslug.TldPresetTech,     // core | brand | tech | creator | all
	HandlePreset: dotslug.HandlePresetDev,   // core | dev | creator | social | all
	TLDs:         []string{"com", "io"},     // explicit list, overrides the preset (max 30)
	Handles:      []dotslug.HandlePlatform{}, // non-nil empty slice = skip handle checks
	DeepSocial:   dotslug.Bool(true),        // Product Hunt, Instagram, Reddit, LinkedIn (prepaid)
	ForceRefresh: dotslug.Bool(false),       // optional bools are pointers so false is sendable
}
```

Client options: `WithAPIKey`, `WithBaseURL`, `WithHTTPClient`, `WithUserAgent`, `WithTimeout`
(default 60s per request).

## Batch

```go
res, err := client.CheckBatch(ctx, []string{"launchgrid", "shipframe", "namepulse"},
	&dotslug.CheckOptions{TldPreset: dotslug.TldPresetCore})
for _, r := range res.Results {
	fmt.Println(r.Slug, r.Summary.AvailableDomains, "available domains")
}
```

Batch limits: anonymous ≤ 3 names, free key ≤ 5, prepaid packs ≤ 50 (≤ 10 with Deep Social).
`CheckAll` splits longer lists into batches of 50 (10 with `DeepSocial`) and merges the results in
input order:

```go
res, err := client.CheckAll(ctx, names, &dotslug.CheckOptions{TLDs: []string{"com"}})
```

## 3-state verdicts

Every domain and handle has a `Status`:

| Status | Meaning |
| --- | --- |
| `dotslug.StatusAvailable` | Confirmed available |
| `dotslug.StatusTaken` | Confirmed registered / claimed |
| `dotslug.StatusUncertain` | The check could not reach a confident answer |

Treat `StatusUncertain` as unknown and never as available. Re-check later or verify at the
registrar. `UncertainDomains()` and `UncertainHandles()` list them; `Reason` explains why when the
API provides one. Checks that come back all-uncertain are not charged.

```go
for _, d := range res.Domains {
	switch d.Status {
	case dotslug.StatusAvailable:
		// register it
	case dotslug.StatusTaken:
		// pick another name
	case dotslug.StatusUncertain:
		// unknown: retry later, do not assume available
	}
}
```

## Pricing helpers

- `quote.ThreeYearTotalUSD()` = `firstYearUsd + 2 × renewalUsd`, rounded to cents
- `domain.BestThreeYearQuote()` returns the lowest 3-year total (ties: lower renewal, then lower
  first year, then at-cost registrars)
- `domain.CheapestFirstYear` / `domain.CheapestRenewal` come straight from the API

## Errors

Every non-2xx response is a `*dotslug.APIError` carrying `StatusCode`, `Code`, `Message`,
`AgentHint`, `UpgradeURL`, `AccountURL`, `Remaining`, `RequestedUnits`, `RecommendedPack`,
`RetryAfter`, `Usage` and the raw `Body`.

```go
_, err := client.Check(ctx, "launchgrid", nil)
var apiErr *dotslug.APIError
switch {
case dotslug.IsRateLimited(err): // 429 rate_limit_exceeded
	errors.As(err, &apiErr)
	time.Sleep(apiErr.RetryAfter)
case dotslug.IsInsufficientCredits(err): // 402 quota_exceeded, batch_upgrade_required, ...
	errors.As(err, &apiErr)
	fmt.Println("top up:", apiErr.UpgradeURL)
case dotslug.IsAuthError(err): // 401 api_key_required, invalid_api_key, ...
	fmt.Println("get a key at https://dotslug.com/account")
case errors.As(err, &apiErr): // 400 invalid_name, invalid_request, ...
	fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
}
```

## Plans and metering

- Anonymous: 15 units / 24h per IP, batch ≤ 3
- Free API key: 100 non-expiring signup units, batch ≤ 5, 20 req/min
- Prepaid packs: Launch $5 = 2,500 units · Builder $19 = 12,000 · Scale $49 = 40,000; batch ≤ 50

Core checks cost 1 unit per name; Extended (> 10 TLDs, > 8 non-deep handles, or `ForceRefresh`)
costs 2; Deep Social costs 3 (4 with Extended). All-uncertain results cost 0 units.
See [pricing](https://dotslug.com/pricing).

## Links

- Homepage: https://dotslug.com
- API docs: https://dotslug.com/docs
- OpenAPI: https://dotslug.com/openapi.json
- Pricing: https://dotslug.com/pricing
- API keys: https://dotslug.com/account
- MCP server: https://dotslug.com/mcp (setup: https://dotslug.com/mcp-server)
- CLI: `npx github:dotslug/dotslug` (`npx dotslug` pending npm publish; [github.com/dotslug/dotslug](https://github.com/dotslug/dotslug))

## License

[MIT](LICENSE)
