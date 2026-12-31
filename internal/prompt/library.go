package prompt

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"muse-studio/internal/db"
)

// Prompt is one reusable content prompt.
type Prompt struct {
	ID       string
	Title    string
	Body     string
	Category string
	Source   string // 'builtin' | 'user'
	Variables []string

	UsageCount  int
	AvgRating   *float64
	LastUsedAt  *int64
	CreatedAt   int64
	UpdatedAt   *int64
}

// Library owns prompts.
type Library struct {
	db *db.DB
}

// NewLibrary creates a prompt library.
func NewLibrary(database *db.DB) *Library {
	return &Library{db: database}
}

// List returns prompts, optionally filtered by category.
// Ordered by usage (most used first), then newest.
func (l *Library) List(ctx context.Context, category string) ([]Prompt, error) {
	q := `
		SELECT id, title, body, category, source, variables,
		       usage_count, avg_rating, last_used_at,
		       created_at, updated_at
		FROM prompts
	`
	args := []any{}

	if category != "" && category != "all" {
		q += ` WHERE category = ?`
		args = append(args, category)
	}

	q += ` ORDER BY usage_count DESC, created_at ASC`

	rows, err := l.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Prompt
	for rows.Next() {
		var p Prompt
		var varsJSON, rating sql.NullString
		var lastUsed sql.NullInt64
		var updatedAt sql.NullInt64

		err := rows.Scan(
			&p.ID, &p.Title, &p.Body, &p.Category, &p.Source, &varsJSON,
			&p.UsageCount, &rating, &lastUsed,
			&p.CreatedAt, &updatedAt,
		)
		if err != nil {
			return nil, err
		}

		if varsJSON.Valid {
			var vars []string
			if err := json.Unmarshal([]byte(varsJSON.String), &vars); err == nil {
				p.Variables = vars
			}
		}
		if rating.Valid {
			var f float64
			if err := json.Unmarshal([]byte(rating.String), &f); err == nil {
				p.AvgRating = &f
			}
		}
		if lastUsed.Valid {
			v := lastUsed.Int64
			p.LastUsedAt = &v
		}
		if updatedAt.Valid {
			v := updatedAt.Int64
			p.UpdatedAt = &v
		}

		out = append(out, p)
	}

	return out, rows.Err()
}

// Get returns one prompt by ID.
func (l *Library) Get(ctx context.Context, id string) (Prompt, error) {
	rows, err := l.db.QueryContext(ctx, `
		SELECT id, title, body, category, source, variables,
		       usage_count, avg_rating, last_used_at,
		       created_at, updated_at
		FROM prompts WHERE id = ?
	`, id)
	if err != nil {
		return Prompt{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		return Prompt{}, ErrNotFound
	}

	var p Prompt
	var varsJSON, rating sql.NullString
	var lastUsed sql.NullInt64
	var updatedAt sql.NullInt64

	err = rows.Scan(
		&p.ID, &p.Title, &p.Body, &p.Category, &p.Source, &varsJSON,
		&p.UsageCount, &rating, &lastUsed,
		&p.CreatedAt, &updatedAt,
	)
	if err != nil {
		return Prompt{}, err
	}

	if varsJSON.Valid {
		var vars []string
		if err := json.Unmarshal([]byte(varsJSON.String), &vars); err == nil {
			p.Variables = vars
		}
	}
	if rating.Valid {
		var f float64
		if err := json.Unmarshal([]byte(rating.String), &f); err == nil {
			p.AvgRating = &f
		}
	}
	if lastUsed.Valid {
		v := lastUsed.Int64
		p.LastUsedAt = &v
	}
	if updatedAt.Valid {
		v := updatedAt.Int64
		p.UpdatedAt = &v
	}

	return p, nil
}

// Create inserts a new user prompt.
func (l *Library) Create(ctx context.Context, p Prompt) (Prompt, error) {
	p.ID = newID()
	p.Source = "user"
	p.CreatedAt = time.Now().Unix()

	vars, err := json.Marshal(p.Variables)
	if err != nil {
		return Prompt{}, err
	}

	_, err = l.db.ExecContext(ctx, `
		INSERT INTO prompts (
			id, title, body, category, source, variables,
			usage_count, avg_rating, last_used_at,
			created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?)
	`,
		p.ID, p.Title, p.Body, p.Category, p.Source, string(vars),
		0, nil, nil,
		p.CreatedAt, p.CreatedAt,
	)
	if err != nil {
		return Prompt{}, err
	}

	return l.Get(ctx, p.ID)
}

// Update patches a user prompt.
func (l *Library) Update(ctx context.Context, id string, patch PromptPatch) error {
	sets := []string{"updated_at = ?"}
	args := []any{time.Now().Unix()}

	if patch.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, *patch.Title)
	}
	if patch.Body != nil {
		sets = append(sets, "body = ?")
		args = append(args, *patch.Body)
	}
	if patch.Category != nil {
		sets = append(sets, "category = ?")
		args = append(args, *patch.Category)
	}
	if patch.Variables != nil {
		vars, err := json.Marshal(patch.Variables)
		if err != nil {
			return err
		}
		sets = append(sets, "variables = ?")
		args = append(args, string(vars))
	}

	args = append(args, id)
	q := fmt.Sprintf("UPDATE prompts SET %s WHERE id = ?", join(sets, ", "))
	_, err := l.db.ExecContext(ctx, q, args...)
	return err
}

// Delete removes a prompt. Built-ins can be deleted too — user chose to.
func (l *Library) Delete(ctx context.Context, id string) error {
	_, err := l.db.ExecContext(ctx, `DELETE FROM prompts WHERE id = ?`, id)
	return err
}

// Use increments usage_count and updates last_used_at.
func (l *Library) Use(ctx context.Context, id string) error {
	_, err := l.db.ExecContext(ctx, `
		UPDATE prompts SET
			usage_count = usage_count + 1,
			last_used_at = ?
		WHERE id = ?
	`, time.Now().Unix(), id)
	return err
}

// Categories returns distinct category names.
func (l *Library) Categories(ctx context.Context) ([]string, error) {
	rows, err := l.db.QueryContext(ctx, `
		SELECT DISTINCT category FROM prompts ORDER BY category
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}

	return out, rows.Err()
}

// Seed imports built-in prompts if they don't exist.
// Idempotent: re-running skips existing titles.
func (l *Library) Seed(ctx context.Context, prompts []SeedPrompt) (inserted, skipped int) {
	now := time.Now().Unix()

	for _, p := range prompts {
		var existing int
		err := l.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM prompts WHERE title = ? AND source = 'builtin'`,
			p.Title,
		).Scan(&existing)
		if err != nil {
			continue
		}
		if existing > 0 {
			skipped++
			continue
		}

		vars, _ := json.Marshal(p.Variables)
		_, err = l.db.ExecContext(ctx, `
			INSERT INTO prompts (
				id, title, body, category, source, variables,
				usage_count, avg_rating, last_used_at,
				created_at, updated_at
			) VALUES (?,?,?,?,?,?,?,?,?,?,?)
		`,
			newID(), p.Title, p.Body, p.Category, "builtin", string(vars),
			0, nil, nil,
			now, now,
		)
		if err != nil {
			continue
		}
		inserted++
	}

	return inserted, skipped
}

// SeedPrompt is one entry from seed/prompts.json.
type SeedPrompt struct {
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Category  string   `json:"category"`
	Variables []string `json:"variables"`
}

// PromptPatch holds optional fields for Update.
type PromptPatch struct {
	Title     *string
	Body      *string
	Category  *string
	Variables []string
}

var ErrNotFound = errors.New("prompt not found")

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
