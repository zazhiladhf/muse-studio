package api

import (
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"muse-studio/internal/account"
	"muse-studio/internal/asset"
	"muse-studio/internal/db"
	"muse-studio/internal/project"
	"muse-studio/internal/prompt"
	"muse-studio/internal/proxy"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// NewRouter builds the HTTP router with all endpoints.
// Returns *chi.Router (not http.Handler) so callers can mount static
// file serving and SPA fallback on top.
func NewRouter(accMgr *account.Manager, database *db.DB) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	filesPath := getEnv("FILES_PATH", "./data/files")

	h := &handlers{
		accMgr:     accMgr,
		proxyMgr:   proxy.NewManager(database),
		promptLib:  prompt.NewLibrary(database),
		projMgr:    project.NewManager(database),
		assetStore: asset.NewStore(database, filesPath),
		db:         database,
	}

	// Basic auth — proteksi semua endpoint kecuali /api/health.
	// Cloudflare Tunnel sudah handle HTTPS, tapi auth tetap di app
	// supaya app bisa jalan tanpa Cloudflare juga.
	if auth := NewBasicAuth(getEnv("BASIC_AUTH_USER", "zazhil"), getEnv("BASIC_AUTH_HASH", "")); auth.Hash != "" {
		r.Use(auth.Wrap)
	}

	r.Route("/api", func(r chi.Router) {
		// System
		r.Get("/health", h.health)
		r.Post("/backup/export", h.exportBackup)
		r.Post("/backup/import", h.importBackup)

		// Auth — device flow
		r.Post("/auth/device/start", h.deviceStart)
		r.Post("/auth/device/poll", h.devicePoll)

		// Accounts
		r.Route("/accounts", func(r chi.Router) {
			r.Get("/", h.listAccounts)
			r.Post("/", h.createAccount)
			r.Get("/quota-summary", h.quotaSummary)

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", h.getAccount)
				r.Patch("/", h.updateAccount)
				r.Delete("/", h.deleteAccount)
				r.Post("/activate", h.activateAccount)
				r.Post("/refresh", h.refreshAccount)
			})
		})

		// Proxies
		r.Route("/proxies", func(r chi.Router) {
			r.Get("/", h.listProxies)
			r.Post("/", h.createProxy)
			r.Get("/health", h.proxyHealth)

			r.Route("/{id}", func(r chi.Router) {
				r.Patch("/", h.updateProxy)
				r.Delete("/", h.deleteProxy)
				r.Post("/check", h.checkProxy)
			})
		})

		// Prompts
		r.Route("/prompts", func(r chi.Router) {
			r.Get("/", h.listPrompts)
			r.Post("/", h.createPrompt)
			r.Get("/categories", h.promptCategories)

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", h.getPrompt)
				r.Patch("/", h.updatePrompt)
				r.Delete("/", h.deletePrompt)
				r.Post("/use", h.usePrompt)
			})
		})

		// Projects
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", h.listProjects)
			r.Post("/", h.createProject)

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", h.getProject)
				r.Patch("/", h.updateProject)
				r.Delete("/", h.deleteProject)
				r.Get("/assets", h.projectAssets)
				r.Post("/generate", h.generate)
			})
		})

		// Assets
		r.Get("/assets", h.listAssets)

		r.Route("/assets/{id}", func(r chi.Router) {
			r.Get("/", h.getAsset)
			r.Patch("/", h.updateAsset)
			r.Delete("/", h.deleteAsset)
			r.Get("/file", h.assetFile)
			r.Get("/thumbnail", h.assetThumbnail)
		})

		// WebSocket
		r.Get("/ws", h.websocket)
	})

	return r
}
