package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"sync/atomic"
	"time"
)

// Poller periodically calls the Anthropic Admin API and converts
// usage/cost data into internal Events that are pushed to the Store.
type Poller struct {
	cfg    *Config
	store  *Store
	client *http.Client
	ticker *time.Ticker
	done chan struct{}
	ok   atomic.Bool // last poll succeeded — atomic to avoid data race between poll goroutine and IsOK callers
}

func NewPoller(cfg *Config, store *Store) *Poller {
	return &Poller{
		cfg:   cfg,
		store: store,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
		done: make(chan struct{}),
	}
}

func (p *Poller) Start() {
	if p.cfg.AnthropicAdminKey == "" {
		log.Println("[poller] ANTHROPIC_ADMIN_KEY not set — polling disabled")
		return
	}
	log.Printf("[poller] Starting — interval=%s window=%dmin", p.cfg.PollIntervalSec, p.cfg.UsageWindowMinutes)

	// Run one poll immediately, then on interval
	go func() {
		p.poll()
		p.ticker = time.NewTicker(p.cfg.PollIntervalSec)
		defer p.ticker.Stop()
		for {
			select {
			case <-p.ticker.C:
				p.poll()
			case <-p.done:
				return
			}
		}
	}()
}

func (p *Poller) Stop() {
	close(p.done)
}

func (p *Poller) IsOK() bool { return p.ok.Load() }

// ── Poll ──────────────────────────────────────────────────────────────────────

func (p *Poller) poll() {
	if err := p.pollUsage(); err != nil {
		log.Printf("[poller] usage poll error: %v", err)
		p.ok.Store(false)
	} else {
		p.ok.Store(true)
	}

	if err := p.pollCost(); err != nil {
		log.Printf("[poller] cost poll error: %v", err)
	}
}

// ── Usage Report ──────────────────────────────────────────────────────────────
// Docs: GET /v1/organizations/usage_report/messages

type usageCacheCreation struct {
	Ephemeral1hInputTokens int `json:"ephemeral_1h_input_tokens"`
	Ephemeral5mInputTokens int `json:"ephemeral_5m_input_tokens"`
}

type usageResult struct {
	Model                string             `json:"model"`
	WorkspaceID          string             `json:"workspace_id"`
	UncachedInputTokens  int                `json:"uncached_input_tokens"`
	OutputTokens         int                `json:"output_tokens"`
	CacheReadInputTokens int                `json:"cache_read_input_tokens"`
	CacheCreation        usageCacheCreation `json:"cache_creation"`
}

type usageBucket struct {
	StartingAt string        `json:"starting_at"`
	EndingAt   string        `json:"ending_at"`
	Results    []usageResult `json:"results"`
}

type usageResponse struct {
	Data    []usageBucket `json:"data"`
	HasMore bool          `json:"has_more"`
}

func (p *Poller) pollUsage() error {
	since := time.Now().Add(-time.Duration(p.cfg.UsageWindowMinutes) * time.Minute)

	params := url.Values{}
	params.Set("starting_at", since.UTC().Format(time.RFC3339))
	params.Set("ending_at", time.Now().UTC().Format(time.RFC3339))
	params.Set("bucket_width", "1h")
	params.Add("group_by[]", "model")
	params.Add("group_by[]", "workspace_id")

	endpoint := fmt.Sprintf("%s/v1/organizations/usage_report/messages?%s",
		p.cfg.AnthropicBaseURL, params.Encode())

	body, err := p.get(endpoint)
	if err != nil {
		return err
	}

	var resp usageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("decode usage response: %w", err)
	}

	total := 0
	for _, bucket := range resp.Data {
		ts, _ := time.Parse(time.RFC3339, bucket.StartingAt)
		if ts.IsZero() {
			ts = time.Now()
		}
		for _, row := range bucket.Results {
			cacheCreation := row.CacheCreation.Ephemeral1hInputTokens + row.CacheCreation.Ephemeral5mInputTokens
			ev := Event{
				Type:         EvUsagePoll,
				Timestamp:    ts,
				Model:        row.Model,
				Workspace:    row.WorkspaceID,
				InputTokens:  row.UncachedInputTokens + row.CacheReadInputTokens,
				OutputTokens: row.OutputTokens,
				CachedTokens: row.CacheReadInputTokens,
				Status:       "ok",
				Source:       "admin_api",
				Meta: map[string]interface{}{
					"cache_creation_tokens": cacheCreation,
				},
			}
			p.store.AddEvent(ev)
			total++
		}
	}

	log.Printf("[poller] usage: ingested %d rows from %d buckets", total, len(resp.Data))
	return nil
}

// ── Cost Report ───────────────────────────────────────────────────────────────
// Docs: GET /v1/organizations/cost_report

type costResult struct {
	Amount      string `json:"amount"` // cents as decimal string, e.g. "123.45" = $1.2345
	Currency    string `json:"currency"`
	WorkspaceID string `json:"workspace_id"`
	Description string `json:"description"`
}

type costBucket struct {
	StartingAt string       `json:"starting_at"`
	EndingAt   string       `json:"ending_at"`
	Results    []costResult `json:"results"`
}

type costResponse struct {
	Data    []costBucket `json:"data"`
	HasMore bool         `json:"has_more"`
}

func (p *Poller) pollCost() error {
	now := time.Now().UTC()

	// For daily buckets, the Admin API snaps timestamps to the start of the UTC day.
	// If starting_at and ending_at fall on the same day after snapping, the API
	// returns "Invalid date range: ending date must be after starting date".
	//
	// To avoid this, we:
	//   - snap ending_at to *today's* UTC midnight (start of current day, never in the future)
	//   - compute starting_at as N full days before that (N derived from UsageWindowMinutes, min 1)
	windowDays := int(math.Ceil(float64(p.cfg.UsageWindowMinutes) / float64(60*24)))
	if windowDays < 1 {
		windowDays = 1
	}

	// todayMidnight is the start of the current UTC day; always <= now
	todayMidnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endingAt := todayMidnight

	params := url.Values{}
	params.Set("starting_at", endingAt.Add(-time.Duration(windowDays)*24*time.Hour).Format(time.RFC3339))
	params.Set("ending_at", endingAt.Format(time.RFC3339))
	params.Set("bucket_width", "1d")
	params.Add("group_by[]", "workspace_id")

	endpoint := fmt.Sprintf("%s/v1/organizations/cost_report?%s",
		p.cfg.AnthropicBaseURL, params.Encode())

	body, err := p.get(endpoint)
	if err != nil {
		return err
	}

	var resp costResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("decode cost response: %w", err)
	}

	total := 0
	var totalCost float64
	for _, bucket := range resp.Data {
		ts, _ := time.Parse(time.RFC3339, bucket.StartingAt)
		if ts.IsZero() {
			ts = time.Now()
		}
		for _, row := range bucket.Results {
			// amount is in lowest currency units (cents) as a decimal string
			cents, _ := strconv.ParseFloat(row.Amount, 64)
			costUSD := cents / 100.0

			ev := Event{
				Type:      EvCostPoll,
				Timestamp: ts,
				Workspace: row.WorkspaceID,
				CostUSD:   costUSD,
				Status:    "ok",
				Source:    "admin_api",
				Meta: map[string]interface{}{
					"description": row.Description,
					"currency":    row.Currency,
				},
			}
			p.store.AddEvent(ev)
			totalCost += costUSD
			total++
		}
	}

	log.Printf("[poller] cost: ingested %d rows from %d buckets, total=$%.6f", total, len(resp.Data), totalCost)
	return nil
}

// ── HTTP helper ───────────────────────────────────────────────────────────────

func (p *Poller) get(endpoint string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("x-api-key", p.cfg.AnthropicAdminKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api error %d: %s", resp.StatusCode, truncate(string(body), 200))
	}

	return body, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// fmtFloat helper used across files
func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
