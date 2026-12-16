package dotslug

import "math"

// ThreeYearTotalUSD returns firstYearUsd + 2 × renewalUsd, rounded to cents.
func (q RegistrarPriceQuote) ThreeYearTotalUSD() float64 {
	return math.Round((q.FirstYearUSD+2*q.RenewalUSD)*100) / 100
}

// BestThreeYearQuote returns the registrar quote with the lowest 3-year
// total. Ties break on lower renewal, then lower first year, then at-cost
// registrars. It returns nil when the domain has no quotes.
func (d DomainAvailabilityResult) BestThreeYearQuote() *RegistrarPriceQuote {
	var best *RegistrarPriceQuote
	for i := range d.Registrars {
		q := d.Registrars[i]
		if best == nil || betterThreeYear(q, *best) {
			c := q
			best = &c
		}
	}
	return best
}

func betterThreeYear(a, b RegistrarPriceQuote) bool {
	if at, bt := a.ThreeYearTotalUSD(), b.ThreeYearTotalUSD(); at != bt {
		return at < bt
	}
	if a.RenewalUSD != b.RenewalUSD {
		return a.RenewalUSD < b.RenewalUSD
	}
	if a.FirstYearUSD != b.FirstYearUSD {
		return a.FirstYearUSD < b.FirstYearUSD
	}
	return a.AtCost && !b.AtCost
}

// AvailableDomains returns the domains with StatusAvailable.
func (r NameCheckResponse) AvailableDomains() []DomainAvailabilityResult {
	return filterDomains(r.Domains, StatusAvailable)
}

// TakenDomains returns the domains with StatusTaken.
func (r NameCheckResponse) TakenDomains() []DomainAvailabilityResult {
	return filterDomains(r.Domains, StatusTaken)
}

// UncertainDomains returns the domains with StatusUncertain. Re-check these
// later or verify at a registrar; they are not confirmed available.
func (r NameCheckResponse) UncertainDomains() []DomainAvailabilityResult {
	return filterDomains(r.Domains, StatusUncertain)
}

// AvailableHandles returns the handles with StatusAvailable.
func (r NameCheckResponse) AvailableHandles() []HandleAvailabilityResult {
	return filterHandles(r.Handles, StatusAvailable)
}

// TakenHandles returns the handles with StatusTaken.
func (r NameCheckResponse) TakenHandles() []HandleAvailabilityResult {
	return filterHandles(r.Handles, StatusTaken)
}

// UncertainHandles returns the handles with StatusUncertain.
func (r NameCheckResponse) UncertainHandles() []HandleAvailabilityResult {
	return filterHandles(r.Handles, StatusUncertain)
}

func filterDomains(in []DomainAvailabilityResult, s Status) []DomainAvailabilityResult {
	out := make([]DomainAvailabilityResult, 0, len(in))
	for _, d := range in {
		if d.Status == s {
			out = append(out, d)
		}
	}
	return out
}

func filterHandles(in []HandleAvailabilityResult, s Status) []HandleAvailabilityResult {
	out := make([]HandleAvailabilityResult, 0, len(in))
	for _, h := range in {
		if h.Status == s {
			out = append(out, h)
		}
	}
	return out
}
