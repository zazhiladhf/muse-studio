package proxy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"muse-studio/internal/db"
)

// Proxy is one SOCKS5/HTTP proxy with health state.
type Proxy struct {
	ID          string
	Name        string
	Host        string
	Port        int
	Username    *string
	Password    *string
	Region      *string

	IsActive            bool
	LastCheckAt         *int64
	LatencyMs           *int64
	ConsecutiveFailures int
	CreatedAt           int64
}

// Manager owns proxies and their health.
type Manager struct {
	db *db.DB
}

// NewManager creates a Proxy manager.
func NewManager(database *db.DB) *Manager {
	return &Manager{db: database}
}

// List returns all proxies, ordered by latency (fastest first).
func (m *Manager) List(ctx context.Context) ([]Proxy, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, host, port, username, password_enc, region,
		       is_active, last_check_at, latency_ms, consecutive_failures,
		       created_at
		FROM proxies
		ORDER BY is_active DESC,
		         CASE WHEN latency_ms IS NULL THEN 1 ELSE 0 END,
		         latency_ms ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Proxy
	for rows.Next() {
		var p Proxy
		var (
			user, pass, region sql.NullString
			lastCheck, latency sql.NullInt64
			active             int
		)

		err := rows.Scan(
			&p.ID, &p.Name, &p.Host, &p.Port,
			&user, &pass, &region,
			&active, &lastCheck, &latency,
			&p.ConsecutiveFailures, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if user.Valid {
			p.Username = &user.String
		}
		if pass.Valid {
			p.Password = &pass.String
		}
		if region.Valid {
			p.Region = &region.String
		}
		if lastCheck.Valid {
			v := lastCheck.Int64
			p.LastCheckAt = &v
		}
		if latency.Valid {
			v := latency.Int64
			p.LatencyMs = &v
		}
		p.IsActive = active == 1

		out = append(out, p)
	}

	return out, rows.Err()
}

// Get returns one proxy by ID.
func (m *Manager) Get(ctx context.Context, id string) (Proxy, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, host, port, username, password_enc, region,
		       is_active, last_check_at, latency_ms, consecutive_failures,
		       created_at
		FROM proxies WHERE id = ?
	`, id)
	if err != nil {
		return Proxy{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		return Proxy{}, ErrNotFound
	}

	var p Proxy
	var (
		user, pass, region sql.NullString
		lastCheck, latency sql.NullInt64
		active             int
	)

	err = rows.Scan(
		&p.ID, &p.Name, &p.Host, &p.Port,
		&user, &pass, &region,
		&active, &lastCheck, &latency,
		&p.ConsecutiveFailures, &p.CreatedAt,
	)
	if err != nil {
		return Proxy{}, err
	}

	if user.Valid {
		p.Username = &user.String
	}
	if pass.Valid {
		p.Password = &pass.String
	}
	if region.Valid {
		p.Region = &region.String
	}
	if lastCheck.Valid {
		v := lastCheck.Int64
		p.LastCheckAt = &v
	}
	if latency.Valid {
		v := latency.Int64
		p.LatencyMs = &v
	}
	p.IsActive = active == 1

	return p, nil
}

// Create inserts a new proxy.
func (m *Manager) Create(ctx context.Context, p Proxy) (Proxy, error) {
	p.ID = newID()
	p.CreatedAt = time.Now().Unix()

	_, err := m.db.ExecContext(ctx, `
		INSERT INTO proxies (
			id, name, host, port, username, password_enc, region,
			is_active, last_check_at, latency_ms, consecutive_failures,
			created_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
	`,
		p.ID, p.Name, p.Host, p.Port,
		p.Username, p.Password, p.Region,
		boolInt(p.IsActive), p.LastCheckAt, p.LatencyMs,
		p.ConsecutiveFailures, p.CreatedAt,
	)
	if err != nil {
		return Proxy{}, err
	}

	return m.Get(ctx, p.ID)
}

// Update patches mutable fields.
func (m *Manager) Update(ctx context.Context, id string, patch ProxyPatch) error {
	sets := []string{}
	args := []any{}

	if patch.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *patch.Name)
	}
	if patch.Host != nil {
		sets = append(sets, "host = ?")
		args = append(args, *patch.Host)
	}
	if patch.Port != nil {
		sets = append(sets, "port = ?")
		args = append(args, *patch.Port)
	}
	if patch.IsActive != nil {
		sets = append(sets, "is_active = ?")
		args = append(args, boolInt(*patch.IsActive))
	}
	if patch.Region != nil {
		sets = append(sets, "region = ?")
		args = append(args, *patch.Region)
	}

	if len(sets) == 0 {
		return nil
	}

	args = append(args, id)
	q := fmt.Sprintf("UPDATE proxies SET %s WHERE id = ?", join(sets, ", "))
	_, err := m.db.ExecContext(ctx, q, args...)
	return err
}

// Delete removes a proxy.
func (m *Manager) Delete(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `DELETE FROM proxies WHERE id = ?`, id)
	return err
}

// Check measures latency to the proxy and updates health state.
// 3 consecutive failures -> mark unhealthy.
func (m *Manager) Check(ctx context.Context, id string) (int64, error) {
	p, err := m.Get(ctx, id)
	if err != nil {
		return 0, err
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", p.Host, p.Port), 5*time.Second)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		// Failure: increment counter
		_, _ = m.db.ExecContext(ctx, `
			UPDATE proxies SET
				consecutive_failures = consecutive_failures + 1,
				last_check_at = ?
			WHERE id = ?
		`, time.Now().Unix(), id)

		// Re-read to check if now unhealthy
		updated, _ := m.Get(ctx, id)
		if updated.ConsecutiveFailures >= 3 {
			_, _ = m.db.ExecContext(ctx,
				`UPDATE proxies SET is_active = 0 WHERE id = ?`, id)
		}

		return latency, err
	}
	conn.Close()

	// Success: reset failures, update latency, mark active
	_, err = m.db.ExecContext(ctx, `
		UPDATE proxies SET
			latency_ms = ?,
			consecutive_failures = 0,
			is_active = 1,
			last_check_at = ?
		WHERE id = ?
	`, latency, time.Now().Unix(), id)

	return latency, err
}

// CheckAll measures latency for every proxy in parallel.
func (m *Manager) CheckAll(ctx context.Context) map[string]int64 {
	proxies, err := m.List(ctx)
	if err != nil {
		return map[string]int64{}
	}

	results := make(chan result, len(proxies))
	var wg sync.WaitGroup

	for _, p := range proxies {
		wg.Add(1)
		go func(p Proxy) {
			defer wg.Done()
			lat, _ := m.Check(ctx, p.ID)
			results <- result{id: p.ID, latency: lat}
		}(p)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make(map[string]int64)
	for r := range results {
		out[r.id] = r.latency
	}
	return out
}

type result struct {
	id      string
	latency int64
}

// ProxyPatch holds optional fields for Update.
type ProxyPatch struct {
	Name     *string
	Host     *string
	Port     *int
	IsActive *bool
	Region   *string
}

var ErrNotFound = errors.New("proxy not found")

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func join(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += sep + p
	}
	return out
}

// HTTPClient returns an http.Client that routes through the proxy.
// Useful for health-checking the proxy with an actual HTTP request
// instead of just a TCP dial.
func (p Proxy) HTTPClient() *http.Client {
	transport := &http.Transport{}

	if p.Host != "" && p.Port > 0 {
		proxyURL := &url.URL{
			Scheme: "http",
			Host:   fmt.Sprintf("%s:%d", p.Host, p.Port),
		}
		if p.Username != nil && p.Password != nil {
			proxyURL.User = url.UserPassword(*p.Username, *p.Password)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	return &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}
}
