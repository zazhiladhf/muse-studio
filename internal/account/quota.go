package account

import (
	"context"
	"time"
)

// StaleAfter is how old a quota snapshot can be before we consider it stale.
const StaleAfter = 5 * time.Minute

// IsStale reports whether this account's quota snapshot needs refreshing.
func (a Account) IsStale() bool {
	if a.QuotaCheckedAt == nil {
		return true
	}
	return time.Now().Unix()-*a.QuotaCheckedAt > int64(StaleAfter.Seconds())
}

// RemainingPct returns the remaining weekly quota as a percentage.
// Returns nil if no snapshot exists.
func (a Account) RemainingPct() *int {
	if a.QuotaWeeklyPct == nil {
		return nil
	}
	rem := 100 - *a.QuotaWeeklyPct
	if rem < 0 {
		rem = 0
	}
	return &rem
}

// BestCandidate returns the account with the most remaining weekly quota.
// Accounts with no snapshot are skipped — they need a refresh first.
// Returns nil if no account qualifies.
func (m *Manager) BestCandidate(ctx context.Context) (*Account, error) {
	accounts, err := m.List(ctx)
	if err != nil {
		return nil, err
	}

	var best *Account
	var bestRem = -1

	for i := range accounts {
		a := &accounts[i]
		if a.IsStale() {
			continue
		}
		rem := a.RemainingPct()
		if rem == nil {
			continue
		}
		if *rem > bestRem {
			bestRem = *rem
			best = a
		}
	}

	return best, nil
}

// RefreshStale refreshes only accounts whose snapshot is older than StaleAfter.
// Useful on app start — cheaper than refreshing everything.
func (m *Manager) RefreshStale(ctx context.Context) map[string]any {
	accounts, err := m.List(ctx)
	if err != nil {
		return map[string]any{}
	}

	out := make(map[string]any)
	for _, a := range accounts {
		if !a.IsStale() {
			continue
		}
		snap, err := m.RefreshQuota(ctx, a.ID)
		if err == nil {
			out[a.ID] = snap
		}
	}
	return out
}
