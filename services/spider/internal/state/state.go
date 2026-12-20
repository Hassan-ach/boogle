package state

import (
	"context"
	"errors"
	"time"
)

type MarkerKind int

const (
	MarkerCooldown MarkerKind = iota
	MarkerDead
	MarkerCold
)

const (
	StatusReady    = "ready"
	StatusDegraded = "degraded"
)

var ErrEmptyHost = errors.New("empty host")

var AllMarkers = [...]MarkerKind{MarkerDead, MarkerCold, MarkerCooldown}

var (
	errMemoryClosed  = errors.New("state is closed")
	errUnknownMarker = errors.New("unknown marker kind")
)

type State interface {
	MarkVisited(ctx context.Context, urls ...string) error
	IsVisited(ctx context.Context, url string) (bool, error)

	Enqueue(ctx context.Context, urls ...string) error
	EnqueueAt(ctx context.Context, url string, priority float64) error
	EnqueueDelayed(ctx context.Context, url string, due time.Time) error
	FrontierLen(ctx context.Context) (int64, error)

	PopFrontier(ctx context.Context, budget int) (PopResult, error)
	PromoteDelayed(ctx context.Context, now time.Time, batch int) (int, error)

	URLState(ctx context.Context, url string) (URLState, error)
	BumpAttempts(ctx context.Context, url string) (int, error)
	ClearURLState(ctx context.Context, url string) error

	HostState(ctx context.Context, host string) (HostState, error)
	// SaveHostState must not disturb the counter-owned fields (PagesCrawled,
	// ConsecFailures, LastSuccess, SiteMapsClaimedAt).
	SaveHostState(ctx context.Context, host string, st HostState) error

	RecordSuccess(ctx context.Context, host string, at time.Time) error
	RecordFailure(ctx context.Context, host string) (int, error)
	ResetWindow(ctx context.Context, host string, at time.Time) error
	ClaimSiteMaps(ctx context.Context, host string, at time.Time) (bool, error)

	Markers(ctx context.Context, host string) (map[MarkerKind]time.Duration, error)
	SetMarker(ctx context.Context, host string, kind MarkerKind, ttl time.Duration) error
	ClearMarker(ctx context.Context, host string, kind MarkerKind) error

	CountReason(ctx context.Context, host string, reason Reason) error

	Close() error
}

type HostState struct {
	Name              string
	CrawlDelay        time.Duration
	MaxPages          int
	PagesCrawled      int
	WindowStartedAt   time.Time
	ConsecFailures    int
	Status            string
	RobotsFetchedAt   time.Time
	FirstSeen         time.Time
	LastSuccess       time.Time
	Allow             []string
	Disallow          []string
	SiteMaps          []string
	SiteMapsClaimedAt time.Time

	compiled PathRules
}

type PathRules interface {
	Allows(path string) (allowed bool, rule string)
	Refuses(path string) bool
}

func (h HostState) Rules() PathRules { return h.compiled }

func (h HostState) WithCompiled(rules PathRules) HostState {
	h.compiled = rules
	return h
}

func (h HostState) WithRobots(name string, allow, disallow, siteMaps []string, crawlDelay time.Duration, fetchedAt time.Time) HostState {
	out := h
	out.Name = name
	out.Allow = allow
	out.Disallow = disallow
	out.SiteMaps = siteMaps
	out.CrawlDelay = crawlDelay
	out.RobotsFetchedAt = fetchedAt
	if out.WindowStartedAt.IsZero() {
		out.WindowStartedAt = fetchedAt
	}
	return out
}

func (h HostState) BudgetExhausted(globalMax int) bool {
	limit := globalMax
	if h.MaxPages > 0 && (limit <= 0 || h.MaxPages < limit) {
		limit = h.MaxPages
	}
	if limit <= 0 {
		return false
	}
	return h.PagesCrawled >= limit
}

type PopResult struct {
	URL            string
	Found          bool
	Exhausted      bool
	VisitedSkipped int
}

type URLState struct {
	URL        string
	Attempts   int
	LastStatus int
	LastError  string
	EnqueuedAt time.Time
}

type Reason string
