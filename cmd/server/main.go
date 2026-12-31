package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"muse-studio/internal/account"
	"muse-studio/internal/api"
	"muse-studio/internal/db"
)

func main() {
	// Config
	port := getenv("PORT", "8080")
	dbPath := getenv("DB_PATH", "./data/studio.db")
	encKey := getenv("MUSE_ENCRYPTION_KEY", "")
	if encKey == "" {
		log.Fatal("MUSE_ENCRYPTION_KEY is required — generate with: openssl rand -hex 32")
	}

	// DB
	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// Account manager + quota poller
	accMgr := account.NewManager(database, encKey)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pollInterval := getDuration("QUOTA_POLL_INTERVAL", 5*time.Minute)
	go accMgr.StartQuotaPoller(ctx, pollInterval)

	// HTTP server
	router := api.NewRouter(accMgr, database)

	// Serve React build di /app/web/dist.
	// Kenapa di Go, bukan Caddy? Container caddy tidak punya akses ke
	// filesystem app. Satu container = satu sumber truth.
	//
	// SPA fallback: kalau file tidak ada, serve index.html supaya
	// client-side routing (/accounts, /studio) tidak 404.
	webDir := getenv("WEB_DIR", "./web/dist")
	fileServer := http.FileServer(http.Dir(webDir))
	router.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Asset dengan hash (Vite) — serve langsung, ada di disk
		path := filepath.Join(webDir, r.URL.Path)
		if _, err := os.Stat(path); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}
		// Route SPA — serve index.html, biarkan React yang routing
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	}))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Muse Studio backend listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	cancel()
	log.Println("bye")
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
