package policy

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Hassan-ach/boogle/services/spider/internal/state"
)

type VerdictKind int

const (
	Allow VerdictKind = iota
	Defer
	Skip
)

func (k VerdictKind) String() string {
	switch k {
	case Allow:
		return "allow"
	case Defer:
		return "defer"
	case Skip:
		return "skip"
	}
	return "unknown"
}

type Verdict struct {
	Kind   VerdictKind
	Reason Reason
	Until  time.Time
}

type ActionKind int

const (
	ActSuccess ActionKind = iota
	ActBackoff
	ActPermanent
)

func (k ActionKind) String() string {
	switch k {
	case ActSuccess:
		return "success"
	case ActBackoff:
		return "backoff"
	case ActPermanent:
		return "permanent"
	}
	return "unknown"
}

type Action struct {
	Kind       ActionKind
	Reason     Reason
	RetryAfter time.Duration
}

type Outcome struct {
	StatusCode  int
	Err         error
	ContentType string
	BytesRead   int
	Redirects   int
	FinalURL    string
}

type Reason = state.Reason

const (
	ReasonOK Reason = "ok"

	ReasonVisited                 Reason = "visited"
	ReasonMalformedURL            Reason = "malformed_url"
	ReasonNonHTTPScheme           Reason = "non_http_scheme"
	ReasonHostDead                Reason = "host_dead"
	ReasonHostCold                Reason = "host_cold"
	ReasonHostCoolingDown         Reason = "host_cooling_down"
	ReasonHostBudgetExhausted     Reason = "host_budget_exhausted"
	ReasonHostMetadataUnknown     Reason = "host_metadata_unavailable"
	ReasonRobotsDisallow          Reason = "robots_disallow"
	ReasonPathDisallowed          Reason = "path_disallowed"
	ReasonExtensionSkipped        Reason = "extension_skipped"
	ReasonLanguageNotEnglish      Reason = "language_not_english"
	ReasonNotInScope              Reason = "not_in_scope"
	ReasonQueryParamFiltered      Reason = "query_param_filtered"
	ReasonPolicyUnavailable       Reason = "policy_unavailable"
	ReasonRobotsUnreachableReason Reason = "robots_unreachable"

	ReasonFetchOK             Reason = "fetch_ok"
	ReasonNotFound            Reason = "not_found"
	ReasonGone                Reason = "gone"
	ReasonForbidden           Reason = "forbidden"
	ReasonUnauthorized        Reason = "unauthorized"
	ReasonBadRequest          Reason = "bad_request"
	ReasonServerError         Reason = "server_error"
	ReasonRateLimited         Reason = "rate_limited"
	ReasonDNSFailure          Reason = "dns_failure"
	ReasonConnectionRefused   Reason = "connection_refused"
	ReasonTLSError            Reason = "tls_error"
	ReasonTimeout             Reason = "timeout"
	ReasonRedirectLoop        Reason = "redirect_loop"
	ReasonBodyTooLarge        Reason = "body_too_large"
	ReasonTruncatedBody       Reason = "truncated_body"
	ReasonContentTypeRejected Reason = "content_type_unsupported"
	ReasonAttemptsExhausted   Reason = "attempts_exhausted"
	ReasonBodyUnparseable     Reason = "body_unparseable"
)

type BackoffConfig struct {
	DeadHostBase   time.Duration
	DeadHostMaxExp int
	DeadProbeAfter time.Duration

	HostCooldownBase   time.Duration
	HostCooldownMaxExp int

	URLBackoffBase time.Duration
	URLBackoffMax  time.Duration
}

func DefaultBackoffConfig() BackoffConfig {
	return BackoffConfig{
		DeadHostBase:       60 * time.Second,
		DeadHostMaxExp:     6,
		DeadProbeAfter:     300 * time.Second,
		HostCooldownBase:   10 * time.Second,
		HostCooldownMaxExp: 3,
		URLBackoffBase:     30 * time.Second,
		URLBackoffMax:      900 * time.Second,
	}
}

type Config struct {
	BackoffConfig
	RedisPrefix         string
	UserAgent           string
	Rules               RuleSet
	MaxPagesPerHost     int
	URLMaxAttempts      int
	HostColdPeriod      time.Duration
	MinCrawlDelay       time.Duration
	RobotsTTL           time.Duration
	URLStateTTL         time.Duration
	FrontierPopBatch    int
	DelayedPromoteBatch int
	MaxRedirects        int
	MaxBodyBytes        int
}

func DefaultConfig() Config {
	return Config{
		BackoffConfig:       DefaultBackoffConfig(),
		RedisPrefix:         "boogle:spider",
		UserAgent:           defaultBotUserAgent,
		Rules:               DefaultRules(),
		MaxPagesPerHost:     5000,
		URLMaxAttempts:      3,
		HostColdPeriod:      time.Hour,
		MinCrawlDelay:       time.Second,
		RobotsTTL:           24 * time.Hour,
		URLStateTTL:         7 * 24 * time.Hour,
		FrontierPopBatch:    16,
		DelayedPromoteBatch: 100,
		MaxRedirects:        10,
		MaxBodyBytes:        10 << 20,
	}
}

func (c BackoffConfig) DeadHostTTL(attempts int) time.Duration {
	return scale(c.DeadHostBase, attempts, c.DeadHostMaxExp)
}

func (c BackoffConfig) HostCooldown(attempts int, crawlDelay time.Duration) time.Duration {
	floor := c.HostCooldownBase
	if crawlDelay > floor {
		floor = crawlDelay
	}
	return scale(floor, attempts, c.HostCooldownMaxExp)
}

func (c BackoffConfig) URLBackoff(attempt int) time.Duration {
	d := scale(c.URLBackoffBase, attempt, -1)
	if c.URLBackoffMax > 0 && d > c.URLBackoffMax {
		return c.URLBackoffMax
	}
	return d
}

func scale(base time.Duration, n, maxExp int) time.Duration {
	if base <= 0 {
		base = time.Second
	}
	if n < 0 {
		n = 0
	}
	if maxExp >= 0 && n > maxExp {
		n = maxExp
	}
	// 62 is the largest shift that keeps base << n inside int64; shifting a
	// duration by 63 sets the sign bit, which the overflow check below catches.
	const maxShift = 62
	if n > maxShift {
		n = maxShift
	}
	d := base << uint(n)
	if d <= 0 {
		return time.Duration(1<<62 - 1)
	}
	return d
}

type PolicyManager struct {
	cfg             Config
	st              state.State
	log             *slog.Logger
	now             func() time.Time
	fetchRobots     RobotsFetcher
	fetch           Fetcher
	fetchClient     *http.Client
	resolveSiteMaps SiteMapResolver
}

func New(cfg Config, st state.State, logger *slog.Logger) *PolicyManager {
	if logger == nil {
		logger = slog.Default()
	}
	fetchClient := &http.Client{Timeout: defaultFetchTimeout}
	return &PolicyManager{
		cfg: cfg,
		st:  st,
		log: logger,
		now: time.Now,
		fetchRobots: robotsFetcherFrom(
			nil, defaultUserAgent(cfg)),
		fetch:       NewHTTPFetcher(fetchClient, cfg),
		fetchClient: fetchClient,
	}
}

func defaultUserAgent(cfg Config) string {
	ua := strings.TrimSpace(cfg.UserAgent)
	if ua == "" {
		return defaultBotUserAgent
	}
	if strings.ContainsAny(ua, "/ \t") {
		return ua
	}
	return ua + "/1.0 (+https://boogle.example/bot)"
}

const defaultBotUserAgent = "BoogleBot"

func (m *PolicyManager) WithClock(now func() time.Time) *PolicyManager {
	cp := *m
	if now != nil {
		cp.now = now
	}
	return &cp
}

func (m *PolicyManager) Config() Config { return m.cfg }

func (m *PolicyManager) Now() time.Time { return m.now() }

func (m *PolicyManager) WithConfig(cfg Config) *PolicyManager {
	cp := *m
	cp.cfg = cfg
	if m.fetchClient != nil {
		cp.fetch = NewHTTPFetcher(m.fetchClient, cfg)
	}
	return &cp
}

func (m *PolicyManager) State() state.State { return m.st }

func (m *PolicyManager) refuse(ctx context.Context, host, url string, kind VerdictKind, reason Reason, until time.Time) (*Verdict, error) {
	if err := m.st.CountReason(ctx, host, reason); err != nil {
		m.log.Warn("could not record refusal reason",
			"host", host, "url", url, "reason", reason, "error", err)
	}
	return &Verdict{Kind: kind, Reason: reason, Until: until}, nil
}

func (m *PolicyManager) unavailable(ctx context.Context, host, url string, err error) (*Verdict, error) {
	m.log.Error("policy state unavailable, refusing to crawl blind",
		"host", host, "url", url, "error", err)
	return m.refuse(ctx, host, url, Defer, ReasonPolicyUnavailable,
		m.now().Add(m.cfg.URLBackoff(1)))
}

// hostGate applies the host-level gates in severity order: dead, cold, then cooling down.
func (m *PolicyManager) hostGate(ctx context.Context, host string) (state.HostState, *Verdict, error) {
	markers, err := m.st.Markers(ctx, host)
	if err != nil {
		v, verr := m.unavailable(ctx, host, "", err)
		return state.HostState{}, v, verr
	}

	for _, gate := range hostGates {
		if ttl, ok := markers[gate.marker]; ok {
			return state.HostState{}, &Verdict{Kind: gate.kind, Reason: gate.reason, Until: m.now().Add(ttl)}, nil
		}
	}

	st, err := m.st.HostState(ctx, host)
	if err != nil {
		v, verr := m.unavailable(ctx, host, "", err)
		return state.HostState{}, v, verr
	}
	return st, nil, nil
}

var hostGates = [...]struct {
	marker state.MarkerKind
	kind   VerdictKind
	reason Reason
}{
	{state.MarkerDead, Skip, ReasonHostDead},
	{state.MarkerCold, Skip, ReasonHostCold},
	{state.MarkerCooldown, Defer, ReasonHostCoolingDown},
}
