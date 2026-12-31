package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"muse-studio/internal/db"
)

//go:embed prompts.json
var seedFS embed.FS

// prompts.json di-copy ke cmd/seed/ saat build (lihat Dockerfile).
// Kalau tidak ada, fallback ke seed/prompts.json di root.
func init() {
	if _, err := seedFS.ReadDir("."); err != nil {
		// Embed gagal — prompts.json tidak di cmd/seed/
		// Build akan error di compile time, jadi ini safety net.
		log.Printf("warning: prompts.json not embedded: %v", err)
	}
}

type seedFile struct {
	Schema     string         `json:"$schema"`
	Note       string         `json:"note"`
	Categories []string       `json:"categories"`
	Prompts    []seedPrompt   `json:"prompts"`
}

type seedPrompt struct {
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Category  string   `json:"category"`
	Variables []string `json:"variables"`
}

func main() {
	dbPath := getenv("DB_PATH", "./data/studio.db")

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	data, err := seedFS.ReadFile("prompts.json")
	if err != nil {
		log.Fatalf("read seed: %v", err)
	}

	var sf seedFile
	if err := json.Unmarshal(data, &sf); err != nil {
		log.Fatalf("parse seed: %v", err)
	}

	ctx := context.Background()
	now := time.Now().Unix()

	inserted, skipped := 0, 0

	for _, p := range sf.Prompts {
		vars, err := json.Marshal(p.Variables)
		if err != nil {
			log.Printf("marshal vars for %q: %v", p.Title, err)
			continue
		}

		// Idempotent: skip kalau judul sudah ada
		var existing int
		err = database.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM prompts WHERE title = ? AND source = 'builtin'`,
			p.Title,
		).Scan(&existing)
		if err != nil {
			log.Printf("check %q: %v", p.Title, err)
			continue
		}
		if existing > 0 {
			skipped++
			continue
		}

		id := newID()
		_, err = database.ExecContext(ctx, `
			INSERT INTO prompts (
				id, title, body, category, source, variables,
				usage_count, avg_rating, last_used_at,
				created_at, updated_at
			) VALUES (?,?,?,?,?,?,?,?,?,?,?)
		`,
			id, p.Title, p.Body, p.Category, "builtin", string(vars),
			0, nil, nil,
			now, now,
		)
		if err != nil {
			log.Printf("insert %q: %v", p.Title, err)
			continue
		}
		inserted++
	}

	fmt.Printf("Seed complete: %d inserted, %d skipped (already exist)\n", inserted, skipped)
	fmt.Printf("Categories: %v\n", sf.Categories)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
