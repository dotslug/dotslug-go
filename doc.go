// Package dotslug is the official Go client for the Dotslug domain and
// username availability API (https://dotslug.com).
//
// One call checks a candidate name across up to 30 TLDs and 30 handle
// platforms (GitHub, npm, PyPI, X, Bluesky, Discord, YouTube and more) and
// returns neutral first-year, renewal and 3-year pricing from 7 registrars
// with zero affiliate links.
//
// Every verdict is 3-state: [StatusAvailable], [StatusTaken] or
// [StatusUncertain]. Treat uncertain as unknown; never coerce it to available.
//
// # Authentication
//
// An API key is optional. Without one the client runs anonymously
// (15 Core units per 24h per IP, batch of up to 3 names). [NewClient] reads
// the DOTSLUG_API_KEY environment variable by default; pass [WithAPIKey] to
// set a key explicitly. Create keys at https://dotslug.com/account.
//
// # Quick start
//
//	client := dotslug.NewClient()
//	res, err := client.Check(ctx, "launchgrid", &dotslug.CheckOptions{
//		TLDs:    []string{"com", "ai", "dev"},
//		Handles: []dotslug.HandlePlatform{dotslug.HandleGitHub, dotslug.HandleNPM},
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	for _, d := range res.AvailableDomains() {
//		if q := d.BestThreeYearQuote(); q != nil {
//			fmt.Printf("%s %s $%.2f / 3y\n", d.Domain, q.RegistrarName, q.ThreeYearTotalUSD())
//		}
//	}
//
// # Errors
//
// Non-2xx responses are returned as [*APIError]. Use [IsAuthError],
// [IsInsufficientCredits] and [IsRateLimited] to branch on the common cases.
//
// Docs: https://dotslug.com/docs · OpenAPI: https://dotslug.com/openapi.json
package dotslug
