package asset

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"muse-studio/internal/db"
)

// Asset is one generated file (image or video).
type Asset struct {
	ID            string
	ProjectID     *string
	AccountID     *string
	PromptID      *string

	Type          string // 'image' | 'video'
	Filename      string
	Mime          string
	SizeBytes     int64
	StoragePath   string
	ThumbnailPath *string

	Rating        *int
	PostedAt      *int64
	PostedURL     *string
	CreatedAt     int64
}

// Store manages assets and their files on disk.
type Store struct {
	db      *db.DB
	filesPath string
}

// NewStore creates an asset store.
func NewStore(database *db.DB, filesPath string) *Store {
	return &Store{db: database, filesPath: filesPath}
}

// List returns all assets, newest first.
func (s *Store) List(ctx context.Context, projectID string) ([]Asset, error) {
	q := `
		SELECT id, project_id, account_id, prompt_id,
		       type, filename, mime, size_bytes, storage_path, thumbnail_path,
		       rating, posted_at, posted_url, created_at
		FROM assets
	`
	args := []any{}

	if projectID != "" {
		q += ` WHERE project_id = ?`
		args = append(args, projectID)
	}

	q += ` ORDER BY created_at DESC`

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Asset
	for rows.Next() {
		var a Asset
		var (
			prj, acct, prm sql.NullString
			thumb          sql.NullString
			rating         sql.NullInt64
			postedAt       sql.NullInt64
			postedURL      sql.NullString
		)

		err := rows.Scan(
			&a.ID, &prj, &acct, &prm,
			&a.Type, &a.Filename, &a.Mime, &a.SizeBytes, &a.StoragePath, &thumb,
			&rating, &postedAt, &postedURL, &a.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if prj.Valid {
			a.ProjectID = &prj.String
		}
		if acct.Valid {
			a.AccountID = &acct.String
		}
		if prm.Valid {
			a.PromptID = &prm.String
		}
		if thumb.Valid {
			a.ThumbnailPath = &thumb.String
		}
		if rating.Valid {
			v := int(rating.Int64)
			a.Rating = &v
		}
		if postedAt.Valid {
			v := postedAt.Int64
			a.PostedAt = &v
		}
		if postedURL.Valid {
			a.PostedURL = &postedURL.String
		}

		out = append(out, a)
	}

	return out, rows.Err()
}

// Get returns one asset by ID.
func (s *Store) Get(ctx context.Context, id string) (Asset, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, project_id, account_id, prompt_id,
		       type, filename, mime, size_bytes, storage_path, thumbnail_path,
		       rating, posted_at, posted_url, created_at
		FROM assets WHERE id = ?
	`, id)
	if err != nil {
		return Asset{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		return Asset{}, ErrNotFound
	}

	var a Asset
	var (
		prj, acct, prm sql.NullString
		thumb          sql.NullString
		rating         sql.NullInt64
		postedAt       sql.NullInt64
		postedURL      sql.NullString
	)

	err = rows.Scan(
		&a.ID, &prj, &acct, &prm,
		&a.Type, &a.Filename, &a.Mime, &a.SizeBytes, &a.StoragePath, &thumb,
		&rating, &postedAt, &postedURL, &a.CreatedAt,
	)
	if err != nil {
		return Asset{}, err
	}

	if prj.Valid {
		a.ProjectID = &prj.String
	}
	if acct.Valid {
		a.AccountID = &acct.String
	}
	if prm.Valid {
		a.PromptID = &prm.String
	}
	if thumb.Valid {
		a.ThumbnailPath = &thumb.String
	}
	if rating.Valid {
		v := int(rating.Int64)
		a.Rating = &v
	}
	if postedAt.Valid {
		v := postedAt.Int64
		a.PostedAt = &v
	}
	if postedURL.Valid {
		a.PostedURL = &postedURL.String
	}

	return a, nil
}

// Save writes a file to disk and inserts the DB record.
func (s *Store) Save(ctx context.Context, a Asset, data io.Reader) (Asset, error) {
	a.ID = newID()
	a.CreatedAt = time.Now().Unix()

	// Generate storage path: files/{id}{ext}
	ext := extFromMime(a.Mime)
	a.StoragePath = filepath.Join(s.filesPath, a.ID+ext)

	// Write file
	if err := os.MkdirAll(s.filesPath, 0o755); err != nil {
		return Asset{}, err
	}

	f, err := os.Create(a.StoragePath)
	if err != nil {
		return Asset{}, err
	}
	defer f.Close()

	written, err := io.Copy(f, data)
	if err != nil {
		return Asset{}, err
	}
	a.SizeBytes = written

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO assets (
			id, project_id, account_id, prompt_id,
			type, filename, mime, size_bytes, storage_path, thumbnail_path,
			rating, posted_at, posted_url, created_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	`,
		a.ID, a.ProjectID, a.AccountID, a.PromptID,
		a.Type, a.Filename, a.Mime, a.SizeBytes, a.StoragePath, a.ThumbnailPath,
		a.Rating, a.PostedAt, a.PostedURL, a.CreatedAt,
	)
	if err != nil {
		return Asset{}, err
	}

	return a, nil
}

// Update patches mutable fields.
func (s *Store) Update(ctx context.Context, id string, patch AssetPatch) error {
	sets := []string{}
	args := []any{}

	if patch.Rating != nil {
		sets = append(sets, "rating = ?")
		args = append(args, *patch.Rating)
	}
	if patch.PostedURL != nil {
		sets = append(sets, "posted_url = ?")
		args = append(args, *patch.PostedURL)
	}
	if patch.PostedAt != nil {
		sets = append(sets, "posted_at = ?")
		args = append(args, *patch.PostedAt)
	}

	if len(sets) == 0 {
		return nil
	}

	args = append(args, id)
	q := fmt.Sprintf("UPDATE assets SET %s WHERE id = ?", join(sets, ", "))
	_, err := s.db.ExecContext(ctx, q, args...)
	return err
}

// Delete removes the DB record and the file.
func (s *Store) Delete(ctx context.Context, id string) error {
	a, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	if _, err := s.db.ExecContext(ctx, `DELETE FROM assets WHERE id = ?`, id); err != nil {
		return err
	}

	// Remove file (best effort — don't fail if missing)
	_ = os.Remove(a.StoragePath)
	if a.ThumbnailPath != nil {
		_ = os.Remove(*a.ThumbnailPath)
	}

	return nil
}

// Open returns the file for serving.
func (s *Store) Open(ctx context.Context, id string) (*os.File, Asset, error) {
	a, err := s.Get(ctx, id)
	if err != nil {
		return nil, Asset{}, err
	}
	f, err := os.Open(a.StoragePath)
	if err != nil {
		return nil, Asset{}, err
	}
	return f, a, nil
}

// AssetPatch holds optional fields for Update.
type AssetPatch struct {
	Rating    *int
	PostedURL *string
	PostedAt  *int64
}

var ErrNotFound = errors.New("asset not found")

func extFromMime(mime string) string {
	switch mime {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/svg+xml":
		return ".svg"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	default:
		return ".bin"
	}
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
