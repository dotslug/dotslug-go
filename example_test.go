package dotslug_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/dotslug/dotslug-go"
)

func ExampleNewClient() {
	// Reads DOTSLUG_API_KEY when set; otherwise runs anonymously
	// (15 Core units per 24h per IP).
	client := dotslug.NewClient(
		dotslug.WithTimeout(30 * time.Second),
	)
	_ = client
}

func ExampleClient_Check() {
	client := dotslug.NewClient()
	res, err := client.Check(context.Background(), "launchgrid", &dotslug.CheckOptions{
		TLDs:    []string{"com", "ai", "dev"},
		Handles: []dotslug.HandlePlatform{dotslug.HandleGitHub, dotslug.HandleNPM, dotslug.HandleX},
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, d := range res.Domains {
		switch d.Status {
		case dotslug.StatusAvailable:
			if q := d.BestThreeYearQuote(); q != nil {
				fmt.Printf("%s available: %s $%.2f first year, $%.2f over 3 years\n",
					d.Domain, q.RegistrarName, q.FirstYearUSD, q.ThreeYearTotalUSD())
			}
		case dotslug.StatusTaken:
			fmt.Printf("%s taken\n", d.Domain)
		case dotslug.StatusUncertain:
			// Unknown: re-check later or verify at a registrar.
			fmt.Printf("%s uncertain (%s)\n", d.Domain, d.Reason)
		}
	}
	for _, h := range res.AvailableHandles() {
		fmt.Printf("@%s free on %s\n", h.Handle, h.PlatformLabel)
	}
	if res.Usage != nil && res.Usage.Remaining != nil {
		fmt.Printf("units remaining: %d\n", *res.Usage.Remaining)
	}
}

func ExampleClient_CheckBatch() {
	client := dotslug.NewClient()
	res, err := client.CheckBatch(context.Background(),
		[]string{"launchgrid", "shipframe", "namepulse"},
		&dotslug.CheckOptions{
			TldPreset: dotslug.TldPresetCore,
			Handles:   []dotslug.HandlePlatform{}, // skip handle checks
		})
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range res.Results {
		fmt.Printf("%s: %d available, %d uncertain domains\n",
			r.Slug, r.Summary.AvailableDomains, r.Summary.UncertainDomains)
	}
}

func ExampleClient_CheckAll() {
	// CheckAll splits large lists into batches of 50 (10 with DeepSocial)
	// and merges the results. Batches above 5 names need prepaid credits.
	client := dotslug.NewClient(dotslug.WithAPIKey("dsl_live_your_key"))
	names := []string{"launchgrid", "shipframe", "namepulse" /* ... */}
	res, err := client.CheckAll(context.Background(), names, &dotslug.CheckOptions{
		TLDs:           []string{"com"},
		IncludeHandles: dotslug.Bool(false),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.Count, "names checked")
}

func ExampleAPIError() {
	client := dotslug.NewClient()
	_, err := client.Check(context.Background(), "launchgrid", nil)

	var apiErr *dotslug.APIError
	switch {
	case err == nil:
		return
	case dotslug.IsRateLimited(err):
		errors.As(err, &apiErr)
		fmt.Println("rate limited; retry after", apiErr.RetryAfter)
	case dotslug.IsInsufficientCredits(err):
		errors.As(err, &apiErr)
		fmt.Println("out of units:", apiErr.Message, "->", apiErr.UpgradeURL)
	case dotslug.IsAuthError(err):
		errors.As(err, &apiErr)
		fmt.Println("check your API key:", apiErr.AccountURL)
	case errors.As(err, &apiErr):
		fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
	default:
		fmt.Println("network error:", err)
	}
}

func ExampleRegistrarPriceQuote_ThreeYearTotalUSD() {
	q := dotslug.RegistrarPriceQuote{FirstYearUSD: 9.73, RenewalUSD: 11.08}
	fmt.Printf("%.2f\n", q.ThreeYearTotalUSD())
	// Output: 31.89
}
