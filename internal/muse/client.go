package muse

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// BaseURL is the Muse API root.
	BaseURL = "https://api.meta.ai"
	// quotaPath is the key reconciliation endpoint — returns subscription usage
	// without running a model turn.
	quotaPath = "/muse-code/key"
)

// Client talks to the Muse API.
type Client struct {
	http *http.Client
}

// New creates a Client.
func New() *Client {
	return &Client{
		http: &http.Client{Timeout: 20 * time.Second},
	}
}

var defaultClient = New()

// FetchQuota retrieves one account's subscription quota.
// It POSTs to /muse-code/key with an empty body — the endpoint is idempotent
// and returns the same API key every time, plus usage snapshots.
func FetchQuota(ctx context.Context, accessToken string) (Snapshot, error) {
	return defaultClient.fetchQuota(ctx, accessToken)
}

func (c *Client) fetchQuota(ctx context.Context, accessToken string) (Snapshot, error) {
	body, err := json.Marshal(map[string]any{})
	if err != nil {
		return Snapshot{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+quotaPath, bytes.NewReader(body))
	if err != nil {
		return Snapshot{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return Snapshot{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return Snapshot{}, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return Snapshot{}, fmt.Errorf("muse: %d: %s", resp.StatusCode, string(raw))
	}

	var out Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return Snapshot{}, err
	}
	return out, nil
}

// Snapshot is the quota state of one account.
//
// Field names match Muse's response. `used_percent` is already a percentage
// (0 = untouched, 100 = exhausted), not a fraction. Zero is a real reading.
type Snapshot struct {
	IsSubsActive bool    `json:"is_subs_active"`
	SubsTierName string  `json:"subs_tier_name"`
	SubsUsage    *Usage  `json:"subs_usage"`

	AccountName string `json:"account_name"`
	Email       string `json:"email"`
	APIKey      string `json:"api_key"`
	BaseURL     string `json:"base_url"`
}

// Usage holds the two independent quota windows.
//
// Muse omits `subs_usage` entirely while the 5-hour window is idle, even when
// the weekly limit has usage. Nil means "no data", not "zero".
type Usage struct {
	Window *Window `json:"window"`
	Weekly *Window `json:"weekly"`
}

// Window is one quota window: used percent + reset time.
type Window struct {
	UsedPercent       int   `json:"used_percent"`
	WindowDurationMins int  `json:"window_duration_mins"`
	ResetsAt          int64 `json:"resets_at"`
}

// TierName returns the plan name, or "unknown" if absent.
func (s Snapshot) TierName() string {
	if s.SubsTierName == "" {
		return "unknown"
	}
	return s.SubsTierName
}

var ErrUnauthorized = fmt.Errorf("muse: token rejected — akun perlu re-login")
