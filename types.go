package dotslug

import "time"

// Status is a 3-state availability verdict. Unknown values returned by a
// newer API version decode as-is.
type Status string

// Availability verdicts. StatusUncertain means the check could not reach a
// confident answer; it is never a synonym for available.
const (
	StatusAvailable Status = "available"
	StatusTaken     Status = "taken"
	StatusUncertain Status = "uncertain"
)

// RegistrarID identifies a registrar in a price quote.
type RegistrarID string

// Registrars covered by neutral price quotes.
const (
	RegistrarCloudflare RegistrarID = "cloudflare"
	RegistrarPorkbun    RegistrarID = "porkbun"
	RegistrarSpaceship  RegistrarID = "spaceship"
	RegistrarDynadot    RegistrarID = "dynadot"
	RegistrarNamecheap  RegistrarID = "namecheap"
	RegistrarNamecom    RegistrarID = "namecom"
	RegistrarGoDaddy    RegistrarID = "godaddy"
)

// HandlePlatform identifies a username/handle platform.
type HandlePlatform string

// Supported handle platforms (30). HandleProductHunt, HandleInstagram,
// HandleReddit and HandleLinkedIn are Deep Social platforms that require
// prepaid credits and CheckOptions.DeepSocial.
const (
	HandleX            HandlePlatform = "x"
	HandleGitHub       HandlePlatform = "github"
	HandleNPM          HandlePlatform = "npm"
	HandlePyPI         HandlePlatform = "pypi"
	HandleYouTube      HandlePlatform = "youtube"
	HandleBluesky      HandlePlatform = "bluesky"
	HandleTelegram     HandlePlatform = "telegram"
	HandleDiscord      HandlePlatform = "discord"
	HandleGitLab       HandlePlatform = "gitlab"
	HandleHuggingFace  HandlePlatform = "huggingface"
	HandleDockerHub    HandlePlatform = "dockerhub"
	HandleCrates       HandlePlatform = "crates"
	HandleRubyGems     HandlePlatform = "rubygems"
	HandleHomebrew     HandlePlatform = "homebrew"
	HandleDevTo        HandlePlatform = "devto"
	HandleHackerNews   HandlePlatform = "hackernews"
	HandleSubstack     HandlePlatform = "substack"
	HandleMedium       HandlePlatform = "medium"
	HandleFigma        HandlePlatform = "figma"
	HandleDribbble     HandlePlatform = "dribbble"
	HandleGumroad      HandlePlatform = "gumroad"
	HandleLinktree     HandlePlatform = "linktree"
	HandleBuyMeACoffee HandlePlatform = "buymeacoffee"
	HandleProductHunt  HandlePlatform = "producthunt"
	HandleTikTok       HandlePlatform = "tiktok"
	HandleTwitch       HandlePlatform = "twitch"
	HandlePinterest    HandlePlatform = "pinterest"
	HandleInstagram    HandlePlatform = "instagram"
	HandleReddit       HandlePlatform = "reddit"
	HandleLinkedIn     HandlePlatform = "linkedin"
)

// AllHandlePlatforms lists every supported handle platform in API order.
var AllHandlePlatforms = []HandlePlatform{
	HandleX, HandleGitHub, HandleNPM, HandlePyPI, HandleYouTube, HandleBluesky,
	HandleTelegram, HandleDiscord, HandleGitLab, HandleHuggingFace, HandleDockerHub,
	HandleCrates, HandleRubyGems, HandleHomebrew, HandleDevTo, HandleHackerNews,
	HandleSubstack, HandleMedium, HandleFigma, HandleDribbble, HandleGumroad,
	HandleLinktree, HandleBuyMeACoffee, HandleProductHunt, HandleTikTok, HandleTwitch,
	HandlePinterest, HandleInstagram, HandleReddit, HandleLinkedIn,
}

// TldPreset selects a curated TLD set.
type TldPreset string

// TLD presets.
const (
	TldPresetCore    TldPreset = "core"
	TldPresetBrand   TldPreset = "brand"
	TldPresetTech    TldPreset = "tech"
	TldPresetCreator TldPreset = "creator"
	TldPresetAll     TldPreset = "all"
)

// HandlePreset selects a curated handle platform set.
type HandlePreset string

// Handle presets.
const (
	HandlePresetCore    HandlePreset = "core"
	HandlePresetDev     HandlePreset = "dev"
	HandlePresetCreator HandlePreset = "creator"
	HandlePresetSocial  HandlePreset = "social"
	HandlePresetAll     HandlePreset = "all"
)

// HandleCategory groups handle platforms.
type HandleCategory string

// Handle categories.
const (
	HandleCategoryCore    HandleCategory = "core"
	HandleCategoryDev     HandleCategory = "dev"
	HandleCategoryCreator HandleCategory = "creator"
	HandleCategorySocial  HandleCategory = "social"
)

// HandleTransportTier describes how a handle platform is reached.
type HandleTransportTier string

// Handle transport tiers.
const (
	HandleTierDirect    HandleTransportTier = "direct"
	HandleTierXFeed     HandleTransportTier = "xfeed"
	HandleTierDeepProxy HandleTransportTier = "deep_proxy"
)

// CheckOptions are the optional request parameters shared by single and
// batch checks. A nil *CheckOptions uses API defaults.
type CheckOptions struct {
	// TLDs is an explicit list of TLDs (2-24 lowercase letters, no leading
	// dot, max 30). Overrides TldPreset when set.
	TLDs []string
	// Handles is an explicit list of handle platforms (max 30). A non-nil
	// empty slice ([]dotslug.HandlePlatform{}) skips handle checks; nil uses
	// the API default.
	Handles []HandlePlatform
	// TldPreset selects a curated TLD set.
	TldPreset TldPreset
	// HandlePreset selects a curated handle platform set.
	HandlePreset HandlePreset
	// DeepSocial enables Deep Social platforms (prepaid credits only).
	DeepSocial *bool
	// IncludeDomains toggles domain checks.
	IncludeDomains *bool
	// IncludeHandles toggles handle checks.
	IncludeHandles *bool
	// ForceRefresh bypasses cached verdicts (Extended metering).
	ForceRefresh *bool
}

// Bool returns a pointer to v, for optional boolean fields.
func Bool(v bool) *bool { return &v }

// RegistrarPriceQuote is a direct official registrar price quote in USD.
type RegistrarPriceQuote struct {
	Registrar     RegistrarID `json:"registrar"`
	RegistrarName string      `json:"registrarName"`
	TLD           string      `json:"tld"`
	FirstYearUSD  float64     `json:"firstYearUsd"`
	RenewalUSD    float64     `json:"renewalUsd"`
	Currency      string      `json:"currency"`
	AtCost        bool        `json:"atCost"`
	BuyURL        string      `json:"buyUrl"`
	Note          string      `json:"note,omitempty"`
}

// DomainAvailabilityResult is the verdict for one domain.
type DomainAvailabilityResult struct {
	Domain            string                `json:"domain"`
	TLD               string                `json:"tld"`
	Status            Status                `json:"status"`
	Method            string                `json:"method"`
	Cached            bool                  `json:"cached"`
	CheckedAt         time.Time             `json:"checkedAt"`
	LatencyMs         float64               `json:"latencyMs"`
	Registrars        []RegistrarPriceQuote `json:"registrars"`
	CheapestFirstYear *RegistrarPriceQuote  `json:"cheapestFirstYear"`
	CheapestRenewal   *RegistrarPriceQuote  `json:"cheapestRenewal"`
	VaneformSlug      *string               `json:"vaneformSlug"`
	VaneformURL       *string               `json:"vaneformUrl"`
	Reason            string                `json:"reason,omitempty"`
}

// HandleAvailabilityResult is the verdict for one handle platform.
type HandleAvailabilityResult struct {
	Platform      HandlePlatform      `json:"platform"`
	PlatformLabel string              `json:"platformLabel"`
	Category      HandleCategory      `json:"category,omitempty"`
	Tier          HandleTransportTier `json:"tier,omitempty"`
	Handle        string              `json:"handle"`
	Status        Status              `json:"status"`
	ProfileURL    string              `json:"profileUrl"`
	Method        string              `json:"method"`
	Cached        bool                `json:"cached"`
	CheckedAt     time.Time           `json:"checkedAt"`
	LatencyMs     float64             `json:"latencyMs"`
	Reason        string              `json:"reason,omitempty"`
}

// NameCheckSummary counts verdicts per category.
type NameCheckSummary struct {
	AvailableDomains int `json:"availableDomains"`
	TakenDomains     int `json:"takenDomains"`
	UncertainDomains int `json:"uncertainDomains"`
	AvailableHandles int `json:"availableHandles"`
	TakenHandles     int `json:"takenHandles"`
	UncertainHandles int `json:"uncertainHandles"`
}

// NameCheckMeta carries request metadata echoed by the API.
type NameCheckMeta struct {
	TldPreset          TldPreset    `json:"tldPreset,omitempty"`
	HandlePreset       HandlePreset `json:"handlePreset,omitempty"`
	DeepSocialIncluded *bool        `json:"deepSocialIncluded,omitempty"`
	UnitsCharged       *int         `json:"unitsCharged,omitempty"`
}

// NameCheckResponse is the result of checking one name.
type NameCheckResponse struct {
	Query        string                     `json:"query"`
	Slug         string                     `json:"slug"`
	RequestedTLD *string                    `json:"requestedTld"`
	Domains      []DomainAvailabilityResult `json:"domains"`
	Handles      []HandleAvailabilityResult `json:"handles"`
	Summary      NameCheckSummary           `json:"summary"`
	CheckedAt    time.Time                  `json:"checkedAt"`
	DurationMs   float64                    `json:"durationMs"`
	Meta         *NameCheckMeta             `json:"meta,omitempty"`

	// Usage holds quota metadata from response headers. It is set on the
	// value returned by Client.Check; batch results carry it on
	// BatchCheckResponse instead.
	Usage *Usage `json:"-"`
}

// BatchCheckResponse is the result of checking several names.
type BatchCheckResponse struct {
	Results    []NameCheckResponse `json:"results"`
	Count      int                 `json:"count"`
	DurationMs float64             `json:"durationMs"`

	// Usage holds quota metadata from response headers. For CheckAll,
	// UnitsCharged is summed across chunks, RefundStatus keeps the highest
	// severity across chunks (debit_uncertain > refund_uncertain > open), and
	// the other fields come from the last chunk.
	Usage *Usage `json:"-"`
}

// Usage is quota metadata read from X-Dotslug-* response headers. Fields
// are nil when the header was absent.
type Usage struct {
	// Remaining units after this request (X-Dotslug-Remaining).
	Remaining *int
	// Plan is anonymous, free or prepaid (X-Dotslug-Plan).
	Plan *string
	// UnitsCharged by this request (X-Dotslug-Units-Charged).
	UnitsCharged *int
	// RefundStatus is non-nil when a transient settlement error leaves a
	// waiver refund or debit commit unresolved (open, refund_uncertain,
	// debit_uncertain) read from X-Dotslug-Refund-Status.
	RefundStatus *string
	// Warning is an optional low-quota or policy notice (X-Dotslug-Warning).
	Warning *string
}
