package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"muse-studio/internal/db"
)

// Project groups generated content under one effort.
type Project struct {
	ID          string
	Name        string
	Description *string
	AccountID   *string
	PromptID    *string
	Status      string // 'drafting'|'generating'|'done'|'archived'
	CreatedAt   int64
	UpdatedAt   int64
}

// Manager owns projects.
type Manager struct {
	db *db.DB
}

// NewManager creates a project manager.
func NewManager(database *db.DB) *Manager {
	return &Manager{db: database}
}

// List returns all projects, newest first.
func (m *Manager) List(ctx context.Context) ([]Project, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, description, account_id, prompt_id, status,
		       created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Project
	for rows.Next() {
		var p Project
		var desc, acct, prj sql.NullString

		err := rows.Scan(
			&p.ID, &p.Name, &desc, &acct, &prj, &p.Status,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if desc.Valid {
			p.Description = &desc.String
		}
		if acct.Valid {
			p.AccountID = &acct.String
		}
		if prj.Valid {
			p.PromptID = &prj.String
		}

		out = append(out, p)
	}

	return out, rows.Err()
}

// Get returns one project by ID.
func (m *Manager) Get(ctx context.Context, id string) (Project, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, description, account_id, prompt_id, status,
		       created_at, updated_at
		FROM projects WHERE id = ?
	`, id)
	if err != nil {
		return Project{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		return Project{}, ErrNotFound
	}

	var p Project
	var desc, acct, prj sql.NullString

	err = rows.Scan(
		&p.ID, &p.Name, &desc, &acct, &prj, &p.Status,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return Project{}, err
	}

	if desc.Valid {
		p.Description = &desc.String
	}
	if acct.Valid {
		p.AccountID = &acct.String
	}
	if prj.Valid {
		p.PromptID = &prj.String
	}

	return p, nil
}

// Create inserts a new project.
func (m *Manager) Create(ctx context.Context, p Project) (Project, error) {
	p.ID = newID()
	p.CreatedAt = time.Now().Unix()
	p.UpdatedAt = p.CreatedAt
	if p.Status == "" {
		p.Status = "drafting"
	}

	_, err := m.db.ExecContext(ctx, `
		INSERT INTO projects (
			id, name, description, account_id, prompt_id, status,
			created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?)
	`,
		p.ID, p.Name, p.Description, p.AccountID, p.PromptID, p.Status,
		p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return Project{}, err
	}

	return m.Get(ctx, p.ID)
}

// Update patches mutable fields.
func (m *Manager) Update(ctx context.Context, id string, patch ProjectPatch) error {
	sets := []string{"updated_at = ?"}
	args := []any{time.Now().Unix()}

	if patch.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *patch.Name)
	}
	if patch.Description != nil {
		sets = append(sets, "description = ?")
		args = append(args, *patch.Description)
	}
	if patch.AccountID != nil {
		sets = append(sets, "account_id = ?")
		args = append(args, *patch.AccountID)
	}
	if patch.PromptID != nil {
		sets = append(sets, "prompt_id = ?")
		args = append(args, *patch.PromptID)
	}
	if patch.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *patch.Status)
	}

	args = append(args, id)
	q := fmt.Sprintf("UPDATE projects SET %s WHERE id = ?", join(sets, ", "))
	_, err := m.db.ExecContext(ctx, q, args...)
	return err
}

// Delete removes a project and its assets.
func (m *Manager) Delete(ctx context.Context, id string) error {
	// Delete assets first (cascade would be nicer, but SQLite
	// foreign keys need PRAGMA foreign_keys = ON which we set in DSN)
	if _, err := m.db.ExecContext(ctx,
		`DELETE FROM assets WHERE project_id = ?`, id,
	); err != nil {
		return err
	}
	_, err := m.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	return err
}

// ProjectPatch holds optional fields for Update.
type ProjectPatch struct {
	Name        *string
	Description *string
	AccountID   *string
	PromptID    *string
	Status      *string
}

var ErrNotFound = errors.New("project not found")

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
