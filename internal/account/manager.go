package account

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"muse-studio/internal/db"
	"muse-studio/internal/muse"
)

// Account is one Muse account with its credentials and quota snapshot.
type Account struct {
	ID          string
	Name        string
	Email       *string
	Tier        *string

	AccessToken string // decrypted
	APIKey      *string

	AuthMethod string // 'device' | 'apikey'
	ProxyID    *string

	QuotaWindowPct      *int
	QuotaWindowResetsAt *int64
	QuotaWeeklyPct      *int
	QuotaWeeklyResetsAt *int64
	QuotaCheckedAt      *int64

	IsActive   bool
	LastUsedAt *int64
	CreatedAt  int64
	UpdatedAt  int64
}

// Manager owns accounts and keeps their quota fresh.
type Manager struct {
	db     *db.DB
	gcm    cipher.AEAD
	mu     sync.RWMutex
	cancel context.CancelFunc
}

// NewManager creates a Manager. encKey is the MUSE_ENCRYPTION_KEY hex string.
func NewManager(database *db.DB, encKey string) *Manager {
	key := sha256.Sum256([]byte(encKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		panic(fmt.Sprintf("account: bad encryption key: %v", err))
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(fmt.Sprintf("account: gcm: %v", err))
	}
	return &Manager{db: database, gcm: gcm}
}

// --- Encryption ---

func (m *Manager) encrypt(plain string) string {
	nonce := make([]byte, m.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		panic(err)
	}
	sealed := m.gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed)
}

func (m *Manager) decrypt(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	ns := m.gcm.NonceSize()
	if len(raw) < ns {
		return "", errors.New("ciphertext too short")
	}
	plain, err := m.gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// --- CRUD ---

// List returns all accounts, ordered by most recently used.
func (m *Manager) List(ctx context.Context) ([]Account, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, email, tier,
		       access_token_enc, api_key_enc, auth_method, proxy_id,
		       quota_window_pct, quota_window_resets_at,
		       quota_weekly_pct, quota_weekly_resets_at,
		       quota_checked_at, is_active, last_used_at,
		       created_at, updated_at
		FROM accounts
		ORDER BY is_active DESC, last_used_at DESC, created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Account
	for rows.Next() {
		a, err := m.scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Get returns one account by ID.
func (m *Manager) Get(ctx context.Context, id string) (Account, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, email, tier,
		       access_token_enc, api_key_enc, auth_method, proxy_id,
		       quota_window_pct, quota_window_resets_at,
		       quota_weekly_pct, quota_weekly_resets_at,
		       quota_checked_at, is_active, last_used_at,
		       created_at, updated_at
		FROM accounts WHERE id = ?
	`, id)
	if err != nil {
		return Account{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		return Account{}, ErrNotFound
	}
	return m.scan(rows)
}

// Create inserts a new account.
func (m *Manager) Create(ctx context.Context, a Account) (Account, error) {
	a.ID = newID()
	a.CreatedAt = time.Now().Unix()
	a.UpdatedAt = a.CreatedAt

	if a.AuthMethod == "" {
		a.AuthMethod = "device"
	}

	_, err := m.db.ExecContext(ctx, `
		INSERT INTO accounts (
			id, name, email, tier,
			access_token_enc, api_key_enc, auth_method, proxy_id,
			quota_window_pct, quota_window_resets_at,
			quota_weekly_pct, quota_weekly_resets_at,
			quota_checked_at, is_active, last_used_at,
			created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	`,
		a.ID, a.Name, a.Email, a.Tier,
		m.encrypt(a.AccessToken), encString(a.APIKey), a.AuthMethod, a.ProxyID,
		a.QuotaWindowPct, a.QuotaWindowResetsAt,
		a.QuotaWeeklyPct, a.QuotaWeeklyResetsAt,
		a.QuotaCheckedAt, boolInt(a.IsActive), a.LastUsedAt,
		a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		return Account{}, err
	}
	return m.Get(ctx, a.ID)
}

// Update patches mutable fields.
func (m *Manager) Update(ctx context.Context, id string, patch AccountPatch) error {
	sets := []string{"updated_at = ?"}
	args := []any{time.Now().Unix()}

	add := func(col string, val any) {
		sets = append(sets, col+" = ?")
		args = append(args, val)
	}

	if patch.Name != nil {
		add("name", *patch.Name)
	}
	if patch.ProxyID != nil {
		add("proxy_id", *patch.ProxyID)
	}
	if patch.AccessToken != nil {
		add("access_token_enc", m.encrypt(*patch.AccessToken))
	}
	if patch.APIKey != nil {
		add("api_key_enc", encString(patch.APIKey))
	}

	args = append(args, id)
	q := fmt.Sprintf("UPDATE accounts SET %s WHERE id = ?", strings.Join(sets, ", "))
	_, err := m.db.ExecContext(ctx, q, args...)
	return err
}

// Delete removes an account.
func (m *Manager) Delete(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `DELETE FROM accounts WHERE id = ?`, id)
	return err
}

// Activate sets this account as the single active one.
func (m *Manager) Activate(ctx context.Context, id string) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE accounts SET is_active = 0`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE accounts SET is_active = 1, last_used_at = ?, updated_at = ? WHERE id = ?`,
		time.Now().Unix(), time.Now().Unix(), id,
	); err != nil {
		return err
	}
	return tx.Commit()
}

// Touch updates last_used_at without changing anything else.
func (m *Manager) Touch(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx,
		`UPDATE accounts SET last_used_at = ?, updated_at = ? WHERE id = ?`,
		time.Now().Unix(), time.Now().Unix(), id,
	)
	return err
}

// --- Quota ---

// RefreshQuota polls one account's quota from the Muse API and stores the snapshot.
func (m *Manager) RefreshQuota(ctx context.Context, id string) (*QuotaSnapshot, error) {
	a, err := m.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	token := a.AccessToken
	if token == "" {
		return nil, errors.New("no access token")
	}

	msnap, err := muse.FetchQuota(ctx, token)
	if err != nil {
		return nil, err
	}

	// Konversi muse.Snapshot -> account.QuotaSnapshot.
	// Muse mengirim pointer yang bisa nil (subs_usage di-omit saat window idle),
	// jadi cek dulu sebelum akses.
	qs := QuotaSnapshot{
		TierName: msnap.TierName(),
	}
	if msnap.SubsUsage != nil {
		if msnap.SubsUsage.Window != nil {
			pct := msnap.SubsUsage.Window.UsedPercent
			resets := msnap.SubsUsage.Window.ResetsAt
			qs.WindowPct = &pct
			qs.WindowResetsAt = &resets
		}
		if msnap.SubsUsage.Weekly != nil {
			pct := msnap.SubsUsage.Weekly.UsedPercent
			resets := msnap.SubsUsage.Weekly.ResetsAt
			qs.WeeklyPct = &pct
			qs.WeeklyResetsAt = &resets
		}
	}

	now := time.Now().Unix()
	_, err = m.db.ExecContext(ctx, `
		UPDATE accounts SET
			tier = ?,
			quota_window_pct = ?,
			quota_window_resets_at = ?,
			quota_weekly_pct = ?,
			quota_weekly_resets_at = ?,
			quota_checked_at = ?,
			updated_at = ?
		WHERE id = ?
	`,
		qs.TierName,
		qs.WindowPct, qs.WindowResetsAt,
		qs.WeeklyPct, qs.WeeklyResetsAt,
		now, now, id,
	)
	if err != nil {
		return nil, err
	}

	return &qs, nil
}

// RefreshAllQuotas polls every account in parallel.
func (m *Manager) RefreshAllQuotas(ctx context.Context) map[string]*QuotaSnapshot {
	accounts, err := m.List(ctx)
	if err != nil {
		return map[string]*QuotaSnapshot{}
	}

	results := make(chan result, len(accounts))
	var wg sync.WaitGroup

	for _, a := range accounts {
		wg.Add(1)
		go func(a Account) {
			defer wg.Done()
			snap, err := m.RefreshQuota(ctx, a.ID)
			results <- result{id: a.ID, snap: snap, err: err}
		}(a)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make(map[string]*QuotaSnapshot)
	for r := range results {
		if r.err == nil {
			out[r.id] = r.snap
		}
	}
	return out
}

// QuotaSummary aggregates account health for the dashboard.
func (m *Manager) QuotaSummary(ctx context.Context) (QuotaSummary, error) {
	accounts, err := m.List(ctx)
	if err != nil {
		return QuotaSummary{}, err
	}

	var s QuotaSummary
	s.Total = len(accounts)

	for _, a := range accounts {
		if a.QuotaCheckedAt == nil {
			s.NeedsCheck++
			continue
		}
		stale := time.Now().Unix()-*a.QuotaCheckedAt > 300 // 5 min
		if stale {
			s.Stale++
			continue
		}
		// Healthy if weekly usage under 90%
		if a.QuotaWeeklyPct != nil && *a.QuotaWeeklyPct >= 90 {
			s.Exhausted++
			continue
		}
		s.Ready++
	}

	return s, nil
}

// --- Poller ---

// StartQuotaPoller runs a background goroutine refreshing quotas on interval.
// It also refreshes immediately on start, staggered to avoid a thundering herd.
// Blocks until ctx is cancelled or Stop is called.
func (m *Manager) StartQuotaPoller(ctx context.Context, interval time.Duration) {
	c, cancel := context.WithCancel(ctx)
	m.mu.Lock()
	m.cancel = cancel
	m.mu.Unlock()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Initial staggered refresh
	go func() {
		accounts, err := m.List(ctx)
		if err != nil {
			return
		}
		for i, a := range accounts {
			select {
			case <-c.Done():
				return
			case <-time.After(time.Duration(i) * 200 * time.Millisecond):
			}
			m.RefreshQuota(ctx, a.ID)
		}
	}()

	for {
		select {
		case <-c.Done():
			return
		case <-ticker.C:
			m.RefreshAllQuotas(ctx)
		}
	}
}

// Stop halts the quota poller.
func (m *Manager) Stop() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.cancel != nil {
		m.cancel()
	}
}

// --- helpers ---

type result struct {
	id   string
	snap *QuotaSnapshot
	err  error
}

// QuotaSummary is the dashboard aggregate.
type QuotaSummary struct {
	Total      int
	Ready      int
	Exhausted  int
	Stale      int
	NeedsCheck int
}

// QuotaSnapshot is one account's quota state.
type QuotaSnapshot struct {
	TierName         string
	WindowPct        *int
	WindowResetsAt   *int64
	WeeklyPct        *int
	WeeklyResetsAt   *int64
}

func (m *Manager) scan(rows *sql.Rows) (Account, error) {
	var a Account
	var (
		email, tier, proxyID sql.NullString
		tokenEnc, apiKeyEnc  sql.NullString
		windowPct, weeklyPct sql.NullInt64
		windowResets         sql.NullInt64
		weeklyResets         sql.NullInt64
		checkedAt, lastUsed  sql.NullInt64
		active               int
	)

	err := rows.Scan(
		&a.ID, &a.Name, &email, &tier,
		&tokenEnc, &apiKeyEnc, &a.AuthMethod, &proxyID,
		&windowPct, &windowResets,
		&weeklyPct, &weeklyResets,
		&checkedAt, &active, &lastUsed,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return Account{}, err
	}

	token, err := m.decrypt(tokenEnc.String)
	if err != nil {
		return Account{}, fmt.Errorf("decrypt token for %s: %w", a.ID, err)
	}
	a.AccessToken = token

	if email.Valid {
		a.Email = &email.String
	}
	if tier.Valid {
		a.Tier = &tier.String
	}
	if apiKeyEnc.Valid {
		k, err := m.decrypt(apiKeyEnc.String)
		if err == nil {
			a.APIKey = &k
		}
	}
	if proxyID.Valid {
		a.ProxyID = &proxyID.String
	}
	if windowPct.Valid {
		v := int(windowPct.Int64)
		a.QuotaWindowPct = &v
	}
	if windowResets.Valid {
		v := windowResets.Int64
		a.QuotaWindowResetsAt = &v
	}
	if weeklyPct.Valid {
		v := int(weeklyPct.Int64)
		a.QuotaWeeklyPct = &v
	}
	if weeklyResets.Valid {
		v := weeklyResets.Int64
		a.QuotaWeeklyResetsAt = &v
	}
	if checkedAt.Valid {
		v := checkedAt.Int64
		a.QuotaCheckedAt = &v
	}
	if lastUsed.Valid {
		v := lastUsed.Int64
		a.LastUsedAt = &v
	}
	a.IsActive = active == 1

	return a, nil
}

// AccountPatch holds optional fields for Update.
type AccountPatch struct {
	Name        *string
	ProxyID     *string
	AccessToken *string
	APIKey      *string
}

var ErrNotFound = errors.New("account not found")

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func encString(s *string) *string { return s }
